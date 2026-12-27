package panel

import "github.com/egoist/mygo/ui"

// ModuleFiles uses the standard resizable file drawer for module-owned trees.
func ModuleFiles(c *ui.Context, empty func() bool, tree, preview func()) {
	side := float32(sideWidth)
	mountPair(c, "files", &side, filesLeast, empty, func(_, _ bool) {
		preview()
	}, func(bool) { tree() })
}
