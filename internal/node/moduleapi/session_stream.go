package moduleapi

import (
	"context"

	"github.com/sailry/sailry-harness/internal/protocol"
)

// SessionStreamEvent describes one ephemeral streaming delta or tool event
// observed on a session's live conversation feed.
type SessionStreamEvent struct {
	Kind     string // "thinking" | "text" | "tool_start" | "tool_end"
	StepID   string
	Text     string
	ToolName string
	ToolArgs string
	Failed   bool
	AtMs     int64
}

// SessionStreamHost is optionally implemented by a module Host that exposes
// live ephemeral session deltas without persisting them to module storage.
type SessionStreamHost interface {
	SubscribeSessionStream(ctx context.Context, session protocol.SessionID, onEvent func(SessionStreamEvent)) (cancel func(), err error)
}
