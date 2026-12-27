package panel

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/fileview"
)

// Only the next file panel consumes this binding. Dynamic children capture it
// at mount so other editors in the same window never inherit the action.
var pendingFileSplits = make(map[*ui.Context]*fileview.SplitAction)

func BindFilePreviewSplit(c *ui.Context, label string, open func(path string)) {
	if open == nil || label == "" {
		delete(pendingFileSplits, c)
		return
	}
	action := &fileview.SplitAction{Label: label, Open: open}
	pendingFileSplits[c] = action
	ui.OnCleanup(func() {
		if pendingFileSplits[c] == action {
			delete(pendingFileSplits, c)
		}
	})
}

func takeFilePreviewSplit(c *ui.Context) *fileview.SplitAction {
	action := pendingFileSplits[c]
	delete(pendingFileSplits, c)
	return action
}

func (pr *Project) fileDocument(c *ui.Context, path string, own bool, split *fileview.SplitAction) {
	ui.Column().Key("file-document").Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Align(style.Stretch), style.Overflow(style.Clip)).Children(func() {
		pr.fileEditor(c, path, own, false, split)
	})
}
