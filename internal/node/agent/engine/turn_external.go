package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/sailry/sailry-harness/internal/node/agent/canonical"
	"github.com/sailry/sailry-harness/internal/node/contract"
	"github.com/sailry/sailry-harness/internal/node/store"
	"github.com/sailry/sailry-harness/internal/protocol"
	"lukechampine.com/blake3"
)

func (r *Runtime) matchExternalBackend(ctx context.Context, inv *store.AgentInvocation) contract.TurnBackend {
	if len(r.externalBackends) == 0 || inv == nil || inv.Run.Kind == protocol.ConversationRunKindCompaction {
		return nil
	}
	for _, backend := range r.externalBackends {
		if backend != nil && backend.Match(ctx, inv) {
			return backend
		}
	}
	return nil
}

func (r *Runtime) runExternalTurn(x *execution, backend contract.TurnBackend) error {
	inv := x.inv
	groupInput := inv.Turn.Roles.GroupReplyTo
	if groupInput == nil && !inv.Run.Notice && inv.Run.Kind != protocol.ConversationRunKindCompaction {
		if err := r.save(x.ctx, inv.Session.ID, r.invocationInput(inv)); err != nil {
			return wrapTurnStage("setup", "", err)
		}
	}
	var notes []string
	if r.modelContextForTurn != nil {
		mc, err := r.modelContextForTurn(x.ctx, inv)
		if err != nil {
			return wrapTurnStage("model_capture", "", err)
		}
		notes = append(notes, mc...)
	}
	for _, inst := range inv.Instructions {
		if t := strings.TrimSpace(inst.Text); t != "" {
			notes = append(notes, t)
		}
	}
	var projectID protocol.ProjectID
	if inv.Worktree.Project != nil {
		projectID = *inv.Worktree.Project
	}
	speaker := capturedReplySpeaker(inv)
	var speakerRole *protocol.RoleID
	if role := inv.GroupChatReplyRole(); role != nil {
		id := role.ID
		speakerRole = &id
	}
	req := contract.ExternalTurnRequest{
		Invocation:   inv,
		SessionID:    inv.Session.ID,
		TurnID:       inv.Run.Turn,
		ProjectID:    projectID,
		WorktreePath: inv.Worktree.Path,
		Prompt:       inv.Message.Text,
		Attachments:  inv.Message.Attachments,
		Mode:         inv.Turn.Config.Mode,
		Permission:   inv.Turn.Config.Permission,
		SystemNotes:  notes,
	}
	sink := newExternalTurnSink(r, x, speaker, speakerRole)
	r.mu.Lock()
	x.externalBackend = backend
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		x.externalBackend = nil
		r.mu.Unlock()
	}()
	execErr := backend.Execute(x.ctx, req, sink)
	finish := canonical.Completed
	if x.ctx.Err() != nil {
		finish = canonical.Interrupted
	} else if execErr != nil {
		finish = canonical.Failed
	}
	if err := sink.flushAssistant(context.WithoutCancel(x.ctx), finish, execErr); err != nil && execErr == nil {
		execErr = err
	}
	if execErr != nil {
		return wrapTurnStage("external_backend", backend.ID(), execErr)
	}
	return nil
}

type externalTurnSink struct {
	r           *Runtime
	x           *execution
	speaker     string
	speakerRole *protocol.RoleID

	mu         sync.Mutex
	recordID   string
	thinking   strings.Builder
	text       strings.Builder
	toolCalls  []canonical.ToolRequest
	toolNames  map[string]string
	usage      *canonical.Usage
	hasContent bool
}

func newExternalTurnSink(r *Runtime, x *execution, speaker string, speakerRole *protocol.RoleID) *externalTurnSink {
	return &externalTurnSink{
		r:           r,
		x:           x,
		speaker:     speaker,
		speakerRole: speakerRole,
		recordID:    canonical.NewRecord(x.inv.Run.Turn, "message", canonical.NewMessage(canonical.Assistant), r.clock.Now()).ID,
		toolNames:   make(map[string]string),
	}
}

func (s *externalTurnSink) TextDelta(delta string) error {
	if delta == "" {
		return nil
	}
	s.mu.Lock()
	s.text.WriteString(delta)
	s.hasContent = true
	id := s.recordID
	s.mu.Unlock()
	return s.r.feed.Delta(s.x.inv.Session.ID, protocol.ConversationDraft{
		ID: id, Turn: s.x.inv.Run.Turn, Author: "assistant",
		Speaker: s.speaker, SpeakerRole: s.speakerRole,
		Parts: []protocol.ConversationPart{{Kind: "text", Data: delta}},
	})
}

func (s *externalTurnSink) ReasoningDelta(delta string) error {
	if delta == "" {
		return nil
	}
	s.mu.Lock()
	s.thinking.WriteString(delta)
	s.hasContent = true
	id := s.recordID
	s.mu.Unlock()
	return s.r.feed.Delta(s.x.inv.Session.ID, protocol.ConversationDraft{
		ID: id, Turn: s.x.inv.Run.Turn, Author: "assistant",
		Speaker: s.speaker, SpeakerRole: s.speakerRole,
		Parts: []protocol.ConversationPart{{Kind: "thinking", Data: delta}},
	})
}

func (s *externalTurnSink) ToolStarted(call contract.ExternalToolCall) error {
	args := normalizeToolJSON(call.Arguments)
	name := call.Name
	if name == "" {
		name = call.Title
	}
	if name == "" {
		name = "external_tool"
	}
	s.mu.Lock()
	s.toolNames[call.CallID] = name
	s.toolCalls = append(s.toolCalls, canonical.ToolRequest{
		ID: call.CallID, Name: name, Arguments: args,
	})
	s.hasContent = true
	s.mu.Unlock()

	s.x.observedMu.Lock()
	if s.x.observed.Tools == nil {
		s.x.observed.Tools = map[string]int{}
	}
	s.x.observed.Tools[name]++
	s.x.observedMu.Unlock()

	return s.publishToolProgress(call.CallID, name, "tool_started")
}

func (s *externalTurnSink) ToolUpdated(call contract.ExternalToolCall) error {
	name := call.Name
	if name == "" {
		name = call.Title
	}
	s.mu.Lock()
	if name != "" {
		s.toolNames[call.CallID] = name
	} else {
		name = s.toolNames[call.CallID]
	}
	s.mu.Unlock()
	return s.publishToolProgress(call.CallID, name, "tool_updated")
}

func (s *externalTurnSink) publishToolProgress(callID, name, kind string) error {
	data, _ := json.Marshal(struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		Name string `json:"name"`
	}{kind, callID, name})
	_ = s.r.feed.Delta(s.x.inv.Session.ID, protocol.ConversationDraft{
		ID: "ext-tool:" + callID, Turn: s.x.inv.Run.Turn, Author: "sailry",
		Parts: []protocol.ConversationPart{{Kind: "resource", Data: json.RawMessage(data)}},
	})
	return nil
}

func (s *externalTurnSink) ToolFinished(res contract.ExternalToolResult) error {
	s.mu.Lock()
	name := s.toolNames[res.CallID]
	s.mu.Unlock()
	if name == "" {
		name = "external_tool"
	}
	if err := s.flushAssistant(context.WithoutCancel(s.x.ctx), canonical.Completed, nil); err != nil {
		return err
	}
	status := canonical.ToolSuccess
	if res.IsError || res.Status == "failed" || res.Status == "cancelled" {
		status = canonical.ToolErrorStatus
	}
	raw, _ := json.Marshal(map[string]any{"output": res.Output, "status": res.Status})
	sum := blake3.Sum256(raw)
	block := canonical.Block{
		Index: 0,
		Kind:  "tool_response",
		Data: &canonical.ToolResponse{
			ID: res.CallID, Name: name, Status: status,
			Result: canonical.Payload{Value: raw}, Revision: fmt.Sprintf("%x", sum),
		},
	}
	rec := canonical.NewRecord(s.x.inv.Run.Turn, "message", canonical.NewMessage(canonical.User, block), s.r.clock.Now())
	rec.Provenance.Author = "tool"
	if err := s.r.save(context.WithoutCancel(s.x.ctx), s.x.inv.Session.ID, rec); err != nil {
		return err
	}
	s.r.feed.Publish(s.x.inv.Session.ID, protocol.ConversationChange{
		Kind: "hidden", Data: protocol.ConversationChangeHiddenPayload{Turn: s.x.inv.Run.Turn, ID: "ext-tool:" + res.CallID},
	})
	return nil
}

func (s *externalTurnSink) RequestPermission(ctx context.Context, req contract.ExternalPermissionRequest) (contract.ExternalPermissionDecision, error) {
	pick := func(kinds ...string) (contract.ExternalPermissionDecision, bool) {
		for _, k := range kinds {
			for _, opt := range req.Options {
				if opt.Kind == k {
					return contract.ExternalPermissionDecision{OptionID: opt.ID}, true
				}
			}
		}
		return contract.ExternalPermissionDecision{Cancelled: true}, false
	}
	if s.x.inv.Turn.Config.Permission == protocol.PermissionFull {
		d, _ := pick("allow_once", "allow_always")
		return d, nil
	}
	if s.x.inv.Turn.Config.Mode == protocol.WorkModePlan {
		d, _ := pick("reject_once", "reject_always")
		return d, nil
	}
	args := normalizeToolJSON(req.Arguments)
	name := req.ToolName
	if name == "" {
		name = req.Title
	}
	if name == "" {
		name = "external_tool"
	}
	call := canonical.ToolRequest{ID: req.CallID, Name: name, Arguments: args}
	s.mu.Lock()
	found := false
	for _, existing := range s.toolCalls {
		if existing.ID == req.CallID {
			found = true
			break
		}
	}
	if !found {
		s.toolCalls = append(s.toolCalls, call)
		s.toolNames[req.CallID] = name
		s.hasContent = true
	}
	s.mu.Unlock()
	if err := s.flushAssistant(context.WithoutCancel(s.x.ctx), canonical.Completed, nil); err != nil {
		return contract.ExternalPermissionDecision{Cancelled: true}, err
	}
	step, endStep := s.r.beginToolStep(s.x)
	defer endStep()
	stop := context.AfterFunc(ctx, func() { endStep() })
	defer stop()
	approved, err := s.r.approval(s.x, step, call, &Tool{Approval: true})
	if err != nil {
		if faultErr, ok := err.(*protocol.Fault); ok && faultErr.Code == protocol.ErrorCodePermissionDenied {
			d, _ := pick("reject_once", "reject_always")
			return d, nil
		}
		return contract.ExternalPermissionDecision{Cancelled: true}, err
	}
	if approved {
		d, _ := pick("allow_once", "allow_always")
		return d, nil
	}
	d, _ := pick("reject_once", "reject_always")
	return d, nil
}

func (s *externalTurnSink) Usage(u contract.ExternalUsage) {
	in := uint64(max(0, u.InputTokens))
	out := uint64(max(0, u.OutputTokens))
	total := in + out
	reas := uint64(max(0, u.ReasoningTokens))
	cacheRead := uint64(max(0, u.CacheReadTokens))
	s.mu.Lock()
	s.usage = &canonical.Usage{
		Input:      &in,
		Output:     &out,
		Total:      &total,
		Reasoning:  &reas,
		CacheRead:  &cacheRead,
	}
	s.mu.Unlock()
}

func (s *externalTurnSink) flushAssistant(ctx context.Context, finish canonical.Finish, execErr error) error {
	s.mu.Lock()
	if !s.hasContent && s.usage == nil && execErr == nil {
		s.mu.Unlock()
		return nil
	}
	id := s.recordID
	thinkText := s.thinking.String()
	bodyText := s.text.String()
	calls := append([]canonical.ToolRequest(nil), s.toolCalls...)
	usage := s.usage

	s.thinking.Reset()
	s.text.Reset()
	s.toolCalls = nil
	s.usage = nil
	s.hasContent = false
	s.recordID = canonical.NewRecord(s.x.inv.Run.Turn, "message", canonical.NewMessage(canonical.Assistant), s.r.clock.Now()).ID
	s.mu.Unlock()

	var blocks []canonical.Block
	if thinkText != "" {
		blocks = append(blocks, canonical.Block{Index: uint64(len(blocks)), Kind: "thinking", Data: &canonical.Thinking{Text: thinkText}})
	}
	if bodyText != "" {
		blocks = append(blocks, canonical.Block{Index: uint64(len(blocks)), Kind: "text", Data: &canonical.TextContent{Text: bodyText}})
	}
	for i := range calls {
		call := calls[i]
		blocks = append(blocks, canonical.Block{Index: uint64(len(blocks)), Kind: "tool_request", Data: &call})
	}
	msg := canonical.NewMessage(canonical.Assistant, blocks...)
	msg.Usage = usage
	if finish != "" {
		f := finish
		msg.Finish = &f
	}
	if execErr != nil && finish == canonical.Failed {
		msg.Error = &canonical.ResponseError{Message: execErr.Error()}
	}
	rec := canonical.NewRecord(s.x.inv.Run.Turn, "message", msg, s.r.clock.Now())
	rec.ID = id
	rec.Provenance.Author = "assistant"
	rec.Metadata.Runtime = &canonical.Runtime{UserVisible: true, AgentVisible: true}
	if s.speaker != "" {
		rec.Metadata.Presentation = &canonical.Presentation{Speaker: s.speaker, SpeakerRole: s.speakerRole}
	}
	return s.r.save(ctx, s.x.inv.Session.ID, rec)
}

func normalizeToolJSON(raw json.RawMessage) json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(trimmed)
}
