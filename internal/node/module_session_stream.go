package node

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"sync"

	"github.com/sailry/sailry-harness/internal/node/moduleapi"
	"github.com/sailry/sailry-harness/internal/node/store"
	"github.com/sailry/sailry-harness/internal/protocol"
)

func (h nodeModuleHost) SubscribeSessionStream(ctx context.Context, session protocol.SessionID, onEvent func(moduleapi.SessionStreamEvent)) (func(), error) {
	if h.node == nil {
		return nil, &protocol.Fault{Code: protocol.ErrorCodeUnavailable, Message: "node is unavailable"}
	}
	if onEvent == nil {
		return func() {}, nil
	}
	if err := h.node.profile.Store.Node.Read(ctx, func(db *sql.Conn) error {
		return store.CheckSessionAccess(ctx, db, session)
	}); err != nil {
		return nil, err
	}
	subCtx, cancelCtx := context.WithCancel(ctx)
	sub, err := h.node.subscribeConversation(subCtx, session)
	if err != nil {
		cancelCtx()
		return nil, err
	}

	done := make(chan struct{})
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			cancelCtx()
			_ = sub.Close()
		})
	}

	go func() {
		defer close(done)
		defer stop()
		for {
			update, err := sub.Next(subCtx)
			if err != nil {
				return
			}
			if update.Kind == "reset_required" {
				return
			}
			nowMs := h.Now().UnixMilli()
			for _, ev := range decodeSessionStreamUpdate(update, nowMs) {
				if subCtx.Err() != nil {
					return
				}
				onEvent(ev)
			}
		}
	}()

	return func() {
		stop()
		<-done
	}, nil
}

func decodeSessionStreamUpdate(update protocol.Update, nowMs int64) []moduleapi.SessionStreamEvent {
	var out []moduleapi.SessionStreamEvent
	switch update.Kind {
	case "conversation_snapshot":
		var snap protocol.ConversationSnapshot
		switch v := update.Data.(type) {
		case protocol.ConversationSnapshot:
			snap = v
		case *protocol.ConversationSnapshot:
			if v != nil {
				snap = *v
			}
		default:
			return nil
		}
		for _, draft := range snap.Drafts {
			out = append(out, emitDraftStreamEvents(draft, nowMs)...)
		}
	case "conversation_frame":
		var frame protocol.ConversationFrame
		switch v := update.Data.(type) {
		case protocol.ConversationFrame:
			frame = v
		case *protocol.ConversationFrame:
			if v != nil {
				frame = *v
			}
		default:
			return nil
		}
		switch frame.Change.Kind {
		case "delta":
			switch d := frame.Change.Data.(type) {
			case protocol.ConversationDraft:
				out = append(out, emitDraftStreamEvents(d, nowMs)...)
			case *protocol.ConversationDraft:
				if d != nil {
					out = append(out, emitDraftStreamEvents(*d, nowMs)...)
				}
			}
		case "entry":
			switch e := frame.Change.Data.(type) {
			case protocol.ConversationEntry:
				out = append(out, emitEntryStreamEvents(e, nowMs)...)
			case *protocol.ConversationEntry:
				if e != nil {
					out = append(out, emitEntryStreamEvents(*e, nowMs)...)
				}
			}
		}
	}
	return out
}

func emitDraftStreamEvents(draft protocol.ConversationDraft, nowMs int64) []moduleapi.SessionStreamEvent {
	if draft.Author == "user" {
		return nil
	}
	var out []moduleapi.SessionStreamEvent
	for _, part := range draft.Parts {
		switch part.Kind {
		case "thinking":
			if text, ok := stringPart(part.Data); ok && text != "" {
				out = append(out, moduleapi.SessionStreamEvent{
					Kind:   "thinking",
					StepID: draft.ID + ":thinking",
					Text:   text,
					AtMs:   nowMs,
				})
			}
		case "text":
			if text, ok := stringPart(part.Data); ok && text != "" {
				out = append(out, moduleapi.SessionStreamEvent{
					Kind:   "text",
					StepID: draft.ID + ":text",
					Text:   text,
					AtMs:   nowMs,
				})
			}
		case "resource":
			raw, ok := rawJSONPart(part.Data)
			if !ok {
				continue
			}
			var msg struct {
				Type string `json:"type"`
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			if json.Unmarshal(raw, &msg) != nil {
				continue
			}
			if (msg.Type == "tool_started" || msg.Type == "tool_updated") && msg.ID != "" {
				name := strings.TrimSpace(msg.Name)
				if name == "" {
					name = "tool"
				}
				out = append(out, moduleapi.SessionStreamEvent{
					Kind:     "tool_start",
					StepID:   "tool:" + msg.ID,
					ToolName: name,
					AtMs:     nowMs,
				})
			}
		}
	}
	return out
}

func emitEntryStreamEvents(entry protocol.ConversationEntry, nowMs int64) []moduleapi.SessionStreamEvent {
	if entry.Author == "user" {
		return nil
	}
	atMs := entry.TimestampMs
	if atMs <= 0 {
		atMs = nowMs
	}
	var out []moduleapi.SessionStreamEvent
	for _, part := range entry.Parts {
		switch part.Kind {
		case "tool_call":
			var p protocol.ConversationPartToolCallPayload
			switch v := part.Data.(type) {
			case protocol.ConversationPartToolCallPayload:
				p = v
			case *protocol.ConversationPartToolCallPayload:
				if v != nil {
					p = *v
				} else {
					continue
				}
			default:
				continue
			}
			out = append(out, moduleapi.SessionStreamEvent{
				Kind:     "tool_start",
				StepID:   "tool:" + derefOr(p.ID, p.Name),
				ToolName: p.Name,
				ToolArgs: toolDetailText(p.Summary),
				AtMs:     atMs,
			})
		case "tool_result":
			var p protocol.ConversationPartToolResultPayload
			switch v := part.Data.(type) {
			case protocol.ConversationPartToolResultPayload:
				p = v
			case *protocol.ConversationPartToolResultPayload:
				if v != nil {
					p = *v
				} else {
					continue
				}
			default:
				continue
			}
			out = append(out, moduleapi.SessionStreamEvent{
				Kind:     "tool_end",
				StepID:   "tool:" + derefOr(p.ID, p.Name),
				ToolName: p.Name,
				Text:     toolDetailText(p.Summary),
				Failed:   toolDetailFailed(p.Summary),
				AtMs:     atMs,
			})
		}
	}
	return out
}

func stringPart(v any) (string, bool) {
	switch s := v.(type) {
	case string:
		return s, true
	case *string:
		if s != nil {
			return *s, true
		}
	}
	return "", false
}

func rawJSONPart(v any) (json.RawMessage, bool) {
	switch r := v.(type) {
	case json.RawMessage:
		return r, len(r) > 0
	case *json.RawMessage:
		if r != nil && len(*r) > 0 {
			return *r, true
		}
	}
	return nil, false
}

func derefOr(p *string, fallback string) string {
	if p != nil && strings.TrimSpace(*p) != "" {
		return strings.TrimSpace(*p)
	}
	return fallback
}

func toolDetailText(summary *protocol.ToolDetailSummary) string {
	if summary == nil {
		return ""
	}
	if summary.Error != nil && strings.TrimSpace(*summary.Error) != "" {
		return strings.TrimSpace(*summary.Error)
	}
	if summary.Title != nil && strings.TrimSpace(*summary.Title) != "" {
		return strings.TrimSpace(*summary.Title)
	}
	if summary.Path != nil && strings.TrimSpace(*summary.Path) != "" {
		return strings.TrimSpace(*summary.Path)
	}
	if summary.Resource != nil && strings.TrimSpace(*summary.Resource) != "" {
		return strings.TrimSpace(*summary.Resource)
	}
	return ""
}

func toolDetailFailed(summary *protocol.ToolDetailSummary) bool {
	if summary == nil {
		return false
	}
	return summary.Failure != nil || (summary.Error != nil && strings.TrimSpace(*summary.Error) != "")
}

var _ moduleapi.SessionStreamHost = nodeModuleHost{}
