package native

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
)

// ModuleFiles mounts a file tree with the same drawer as the project file panel.
func ModuleFiles(c *ui.Context, empty func() bool, tree, preview func()) {
	panel.ModuleFiles(c, empty, tree, preview)
}
