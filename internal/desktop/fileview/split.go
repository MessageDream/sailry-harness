package fileview

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
)

// SplitAction lets the host choose the destination for this preview.
type SplitAction struct {
	Label string
	Open  func(path string)
}

func (a *SplitAction) Button(c *ui.Context, path string) {
	if a != nil && a.Open != nil && path != "" {
		kit.IconButton(c, icons.PanelRight, a.Label, 28, false).Key("split").OnClick(func() { a.Open(path) })
	}
}
