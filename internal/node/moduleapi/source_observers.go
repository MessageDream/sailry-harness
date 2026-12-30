package moduleapi

import (
	"context"

	"github.com/sailry/sailry-harness/internal/protocol"
)

type BrowserSourceEvent struct {
	Session protocol.SessionID
	URL     string
}

type BrowserSourceObserver interface {
	OnBrowserSource(context.Context, Host, BrowserSourceEvent)
}
