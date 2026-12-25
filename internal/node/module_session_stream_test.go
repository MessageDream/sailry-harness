package node

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/sailry/sailry-harness/internal/node/moduleapi"
	"github.com/sailry/sailry-harness/internal/protocol"
)

func TestModuleSessionStreamSubscribesAndCancels(t *testing.T) {
	n := nodeFixture(t)
	sid := sessionFixture(t, n).ID
	host := nodeModuleHost{node: n, moduleID: "test-stream"}

	ctx, cancelCtx := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelCtx()

	var mu sync.Mutex
	var got []moduleapi.SessionStreamEvent
	received := make(chan moduleapi.SessionStreamEvent, 16)

	cancel, err := host.SubscribeSessionStream(ctx, sid, func(ev moduleapi.SessionStreamEvent) {
		mu.Lock()
		got = append(got, ev)
		mu.Unlock()
		received <- ev
	})
	if err != nil {
		t.Fatalf("SubscribeSessionStream: %v", err)
	}

	turn := protocol.NewTurnID()
	run := protocol.DefaultConversationRun()
	run.Session = sid
	run.Turn = turn
	run.Worktree = protocol.NewWorktreeID()
	run.Kind = protocol.ConversationRunKindTask
	run.Status = protocol.ConversationStatusRunning
	n.feed.Publish(sid, protocol.ConversationChange{Kind: "run", Data: run})
	n.feed.Delta(sid, protocol.ConversationDraft{
		ID:     "d1",
		Turn:   turn,
		Author: "assistant",
		Parts: []protocol.ConversationPart{
			{Kind: "thinking", Data: "checking facts"},
			{Kind: "text", Data: "hello "},
			{Kind: "resource", Data: json.RawMessage(`{"type":"tool_started","id":"c1","name":"lookup"}`)},
		},
	})
	callID := "c1"
	path := "notes.md"
	errMsg := "not found"
	tc := protocol.DefaultConversationPartToolCallPayload()
	tc.ID = &callID
	tc.Name = "read_file"
	tc.Summary = &protocol.ToolDetailSummary{Path: &path}
	tr := protocol.DefaultConversationPartToolResultPayload()
	tr.ID = &callID
	tr.Name = "read_file"
	tr.Summary = &protocol.ToolDetailSummary{Error: &errMsg}
	n.feed.Publish(sid, protocol.ConversationChange{
		Kind: "entry",
		Data: protocol.ConversationEntry{
			ID:     "e1",
			Turn:   turn,
			Author: "assistant",
			Branch: "main",
			Parts: []protocol.ConversationPart{
				{Kind: "tool_call", Data: tc},
				{Kind: "tool_result", Data: tr},
			},
		},
	})
	n.feed.Publish(sid, protocol.ConversationChange{
		Kind: "entry",
		Data: protocol.ConversationEntry{
			ID:     "e-user",
			Turn:   turn,
			Author: "user",
			Branch: "main",
			Parts:  []protocol.ConversationPart{{Kind: "text", Data: "ignore me"}},
		},
	})

	deadline := time.After(3 * time.Second)
	for count := 0; count < 5; count++ {
		select {
		case <-received:
		case <-deadline:
			mu.Lock()
			defer mu.Unlock()
			t.Fatalf("timed out waiting for 5 stream events, got %+v", got)
		}
	}

	cancel()
	// Confirm post-cancel deltas do not panic or block.
	n.feed.Delta(sid, protocol.ConversationDraft{
		ID:     "d2",
		Turn:   turn,
		Author: "assistant",
		Parts:  []protocol.ConversationPart{{Kind: "text", Data: "after cancel"}},
	})

	mu.Lock()
	defer mu.Unlock()
	if got[0].Kind != "thinking" || got[0].StepID != "d1:thinking" || got[0].Text != "checking facts" {
		t.Fatalf("unexpected event 0: %+v", got[0])
	}
	if got[1].Kind != "text" || got[1].StepID != "d1:text" || got[1].Text != "hello " {
		t.Fatalf("unexpected event 1: %+v", got[1])
	}
	if got[2].Kind != "tool_start" || got[2].StepID != "tool:c1" || got[2].ToolName != "lookup" {
		t.Fatalf("unexpected event 2: %+v", got[2])
	}
	if got[3].Kind != "tool_start" || got[3].ToolName != "read_file" || got[3].ToolArgs != "notes.md" {
		t.Fatalf("unexpected event 3: %+v", got[3])
	}
	if got[4].Kind != "tool_end" || !got[4].Failed || got[4].Text != "not found" {
		t.Fatalf("unexpected event 4: %+v", got[4])
	}
}
