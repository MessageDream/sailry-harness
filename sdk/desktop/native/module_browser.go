package native

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/shell"
)

// NewModuleBrowser creates a browser for the current native page and panel
// scope. The browser owns a private, in-memory website data store. Render
// it in the module's own pane and call close on disposal.
// Both callbacks are nil when the host or live browser is unavailable.
func NewModuleBrowser(app *App) (render func(*ui.Context), close func()) {
	return shell.NewModuleBrowser(app)
}
