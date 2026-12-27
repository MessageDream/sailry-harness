package native

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
)

// BindFilePreviewSplit adds a split action to the immediately following
// RenderFilePanelResource mount. Open receives the workspace-relative path.
func BindFilePreviewSplit(c *ui.Context, label string, open func(path string)) {
	panel.BindFilePreviewSplit(c, label, open)
}
