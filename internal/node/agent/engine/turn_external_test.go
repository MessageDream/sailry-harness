package engine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sailry/sailry-harness/internal/node/contract"
	"github.com/sailry/sailry-harness/internal/node/store"
	"github.com/sailry/sailry-harness/internal/protocol"
)

type fakeTurnBackend struct {
	id      string
	match   func(context.Context, *store.AgentInvocation) bool
	execute func(context.Context, contract.ExternalTurnRequest, contract.TurnSink) error
	steer   func(context.Context, protocol.SessionID, protocol.TurnID, string) error
	calls   atomic.Int32
}

func (b *fakeTurnBackend) ID() string { return b.id }
func (b *fakeTurnBackend) Match(ctx context.Context, inv *store.AgentInvocation) bool {
	if b.match != nil {
		return b.match(ctx, inv)
	}
	return true
}
func (b *fakeTurnBackend) Execute(ctx context.Context, req contract.ExternalTurnRequest, sink contract.TurnSink) error {
	b.calls.Add(1)
	return b.execute(ctx, req, sink)
}
func (b *fakeTurnBackend) Steer(ctx context.Context, sid protocol.SessionID, turn protocol.TurnID, text string) error {
	if b.steer != nil {
		return b.steer(ctx, sid, turn, text)
	}
	return contract.ErrSteerUnsupported
}

func TestExternalTurnBackendStreamingToolsAndUsage(t *testing.T) {
	t.Parallel()
	f := newFixture(t, &scriptedModel{scripts: []script{response(text("builtin"), finish())}})
	backend := &fakeTurnBackend{
		id: "fake-ext",
		execute: func(_ context.Context, req contract.ExternalTurnRequest, sink contract.TurnSink) error {
			if !strings.Contains(req.Prompt, "hello external") {
				return errors.New("missing prompt")
			}
			if err := sink.ReasoningDelta("thinking step"); err != nil {
				return err
			}
			if err := sink.ToolStarted(contract.ExternalToolCall{CallID: "tc1", Name: "legal_verify_citations", Arguments: json.RawMessage(`{"text":"民法典1086条"}`)}); err != nil {
				return err
			}
			if err := sink.ToolFinished(contract.ExternalToolResult{CallID: "tc1", Status: "completed", Output: "verified"}); err != nil {
				return err
			}
			if err := sink.TextDelta("外部引擎回复完成"); err != nil {
				return err
			}
			sink.Usage(contract.ExternalUsage{InputTokens: 12, OutputTokens: 34})
			return nil
		},
	}
	f.r.externalBackends = []contract.TurnBackend{backend}
	turn := f.submit("hello external")
	f.start()
	f.waitRun(turn, protocol.ConversationStatusCompleted)
	if backend.calls.Load() != 1 {
		t.Fatalf("expected 1 external call, got %d", backend.calls.Load())
	}
	state, err := f.r.load(f.ctx, f.session.ID)
	if err != nil {
		t.Fatal(err)
	}
	var sawText, sawToolResp, sawUsage bool
	for _, rec := range state.Records {
		msg := rec.Message()
		if msg == nil {
			continue
		}
		if msg.Usage != nil && msg.Usage.Input != nil && *msg.Usage.Input == 12 {
			sawUsage = true
		}
		for _, blk := range msg.Content {
			if tc, ok := blk.Data.(interface{ GetText() string }); ok && tc.GetText() != "" {
				sawText = true
			}
			if raw, err := json.Marshal(blk.Data); err == nil {
				if strings.Contains(string(raw), "外部引擎回复完成") {
					sawText = true
				}
				if strings.Contains(string(raw), "verified") && blk.Kind == "tool_response" {
					sawToolResp = true
				}
			}
		}
	}
	if !sawText || !sawToolResp || !sawUsage {
		t.Fatalf("missing persisted external artifacts: text=%v toolResp=%v usage=%v", sawText, sawToolResp, sawUsage)
	}
}

func TestExternalTurnBackendMatchFalseFallsBackToBuiltin(t *testing.T) {
	t.Parallel()
	f := newFixture(t, &scriptedModel{scripts: []script{response(text("from-builtin"), finish())}})
	backend := &fakeTurnBackend{
		id:      "skip-me",
		match:   func(context.Context, *store.AgentInvocation) bool { return false },
		execute: func(context.Context, contract.ExternalTurnRequest, contract.TurnSink) error { return errors.New("should not run") },
	}
	f.r.externalBackends = []contract.TurnBackend{backend}
	turn := f.submit("use builtin")
	f.start()
	f.waitRun(turn, protocol.ConversationStatusCompleted)
	if backend.calls.Load() != 0 {
		t.Fatalf("expected external backend skipped, got %d calls", backend.calls.Load())
	}
}

func TestExternalTurnBackendSteerAndCancel(t *testing.T) {
	t.Parallel()
	f := newFixture(t, &scriptedModel{})
	started := make(chan struct{})
	steered := make(chan string, 1)
	backend := &fakeTurnBackend{
		id: "steer-ext",
		steer: func(_ context.Context, _ protocol.SessionID, _ protocol.TurnID, text string) error {
			steered <- text
			return nil
		},
		execute: func(ctx context.Context, _ contract.ExternalTurnRequest, sink contract.TurnSink) error {
			close(started)
			select {
			case msg := <-steered:
				_ = sink.TextDelta("steered:" + msg)
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	f.r.externalBackends = []contract.TurnBackend{backend}
	turn := f.submit("start")
	f.start()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("external turn did not start")
	}
	f.r.GuideCommittedWithText(protocol.QueuedTurn{Session: f.session.ID}, turn, "pivot")
	f.waitRun(turn, protocol.ConversationStatusCompleted)
}

func TestExternalTurnBackendRequestPermissionBridgesApproval(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		decision string
		wantOpt  string
	}{
		{name: "approve", decision: "approve", wantOpt: "allow-1"},
		{name: "deny", decision: "deny", wantOpt: "reject-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, &scriptedModel{})
			gotOpt := make(chan string, 1)
			backend := &fakeTurnBackend{
				id: "perm-ext",
				execute: func(ctx context.Context, _ contract.ExternalTurnRequest, sink contract.TurnSink) error {
					dec, err := sink.RequestPermission(ctx, contract.ExternalPermissionRequest{
						CallID:    "perm-call-1",
						ToolName:  "bash",
						Title:     "Run external tool",
						Kind:      "execute",
						Arguments: json.RawMessage(`{"cmd":"echo hi"}`),
						Options: []contract.ExternalPermissionOption{
							{ID: "allow-1", Label: "Allow", Kind: "allow_once"},
							{ID: "reject-1", Label: "Deny", Kind: "reject_once"},
						},
					})
					if err != nil {
						return err
					}
					gotOpt <- dec.OptionID
					return nil
				},
			}
			f.r.externalBackends = []contract.TurnBackend{backend}
			turn := f.submit("run tool")
			f.start()
			approval := f.waitingApproval()
			f.command("resolve_approval", &protocol.CommandResolveApprovalPayload{
				Session:  f.session.ID,
				Approval: approval.ID,
				Decision: protocol.ConversationDecision{Kind: tc.decision},
			})
			f.waitRun(turn, protocol.ConversationStatusCompleted)
			select {
			case got := <-gotOpt:
				if got != tc.wantOpt {
					t.Fatalf("decision option = %q, want %q", got, tc.wantOpt)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for permission result")
			}
		})
	}
}
