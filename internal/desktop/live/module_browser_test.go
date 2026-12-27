package live

import (
	"maps"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
	"github.com/sailry/sailry-harness/internal/desktop/shell"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
	"github.com/sailry/sailry-harness/internal/protocol"
)

func TestModuleBrowser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const route shell.Page = "example.com/desk"
		scope := "first"
		r, _, _ := browserSourceFixture(t, shell.NativePage{
			Page: route, Feature: shell.Feature{ID: string(route), Label: "Desk", Icon: icons.Terminal},
			BindWindow: func(shell.WindowContext) shell.WindowBinding {
				return shell.WindowBinding{
					Render: func(*ui.Context) {},
					Slots: func() shell.WorkspaceSlots {
						return shell.WorkspaceSlots{PanelScope: func() string { return scope }}
					},
				}
			},
		})
		r.SetWebViewWindow(new(mygo.Window))
		app := r.App
		app.Navigate(route)
		app.SyncNativePages()
		r.browser.available = false
		if render, close := shell.NewModuleBrowser(app); render != nil || close != nil {
			t.Fatal("unavailable window offered a module browser")
		}
		r.browser.available = true
		primary := app.Panel.AddBrowser(true)
		render, close := shell.NewModuleBrowser(app)
		if render == nil || close == nil {
			t.Fatal("registered browser unavailable on a module page")
		}
		defer close()
		mount := func() {
			tt := uitest.Fast(render, 640, 400, "en")
			defer tt.Close()
			tt.Frame()
		}
		mount()
		if len(r.browser.tabs) != 1 {
			t.Fatalf("mounted %d pages, want one", len(r.browser.tabs))
		}
		open := panel.Tab{Kind: panel.Browser, ID: slices.Collect(maps.Keys(r.browser.tabs))[0]}
		tab := r.browser.tabs[open.ID]
		if tab.conversation != "" || tab.node != (protocol.NodeID{}) || tab.source != nil {
			t.Fatal("module browser bound to a conversation")
		}
		if !app.HasPanelTab(open) || app.Panel.Active != primary || !slices.Equal(app.AllPanelTabs(), []panel.Tab{primary}) {
			t.Fatal("module browser changed the panel or became visible to agents")
		}
		session := r.browserPageSession(tab)
		if session == nil || !session.IsEphemeral() || session == r.browserSession() {
			t.Fatal("module browser shares website data with agents")
		}
		plan := r.planBrowserCall(r.controller.Target(), app.Sidebar.Selected, browserRequest{Action: "close", Tab: &tab.id})
		if plan.result == nil || plan.result.Err == nil || plan.result.Err.Code != protocol.ErrorCodeNotFound {
			t.Fatal("agent could target the module browser by ID")
		}
		if !r.browserNavigate(open.ID, "https://example.invalid/") {
			t.Fatal("module browser refused navigation")
		}
		scope = "other"
		drainRuntimeQueue(r, nil)
		r.browserFrame()
		if tab.url != "" || r.browserTabFor(open.ID) != nil {
			t.Fatal("another scope could navigate or mount the browser")
		}
		scope = "first"
		mount()
		if r.browserTabFor(open.ID) != tab || r.browserPageSession(tab) != session {
			t.Fatal("remount lost the module browser")
		}
		r.browserAdopt("", app.Sidebar.Selected)
		if tab.conversation != "" {
			t.Fatal("empty draft adopted a module tab")
		}
		close()
		close()
		mount()
		if app.HasPanelTab(open) || len(r.browser.tabs) != 0 || app.Panel.Active != primary {
			t.Fatal("close retained the browser or disturbed the primary tab")
		}
	})
}
