package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/composer"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
	"github.com/sailry/sailry-harness/internal/desktop/preview"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
)

func TestFocusedSplitOverviewRetainsPublisher(t *testing.T) {
	left := panes.Target{Kind: "room", ID: "a"}
	right := panes.Target{Kind: "contact", ID: "b"}
	scope := ownerKey(right)
	assembly := TestHarnessAssembly()
	assembly.SetWorkspacePane(WorkspacePane{
		Kind: left.Kind, Icon: icons.Folder,
		Exists:     func(*App, string) bool { return true },
		Title:      func(*App, *ui.Context, string) string { return "Room" },
		PanelOwner: func(*App, string) string { return "page/page:rooms#room:a" },
		Render:     func(*App, *ui.Context, string) { ui.Text("Room body") },
		Close:      func(*App, string) {},
	})
	assembly.SetWorkspacePane(WorkspacePane{
		Kind: right.Kind, Icon: icons.Bot,
		Exists: func(*App, string) bool { return true },
		Title:  func(*App, *ui.Context, string) string { return "Contact" },
		Render: func(a *App, c *ui.Context, _ string) {
			ui.Text("Contact body")
			// A docked conversation republishes its overview even while unfocused.
			ui.Dynamic(func() {
				a.Observe()
				a.PublishOverview(c, scope, &composer.Overview{
					Title: "Details", Icon: icons.Bot,
					CustomBody: func(*ui.Context, func()) { ui.Text("Contact details") },
				})
			})
		},
		Close: func(*App, string) {},
	})
	a := NewWithAssembly(preview.Load(), assembly)
	a.EnableFocusedPanels()
	if !a.OpenWorkspaceTarget(left, true) {
		t.Fatal("open room")
	}
	tt := uitest.Fast(a.View, 1686, 950, "en")
	t.Cleanup(tt.Close)
	tt.Frame()
	if !a.SplitWorkspaceTarget(a.context, left, right, false) {
		t.Fatal("split")
	}
	tt.Frame()
	if !a.RevealOverview(scope) {
		t.Fatal("open overview")
	}
	a.Notify()
	tt.Frame()
	if !tt.HasText("Contact details") {
		t.Fatal("initial overview missing")
	}
	entry := a.overviews[scope]
	if got := a.OverviewHost("room:a"); got != a.panePanelHost(left) || a.ShowsPanelHost(got) {
		t.Fatal("room must keep its custom host without owning the active panel")
	}
	if got := a.OverviewHost("contact-pane/absent"); got.key != "" {
		t.Fatal("unmounted contact acquired an overview host")
	}
	for range 3 {
		if !a.OpenWorkspaceTarget(left, true) {
			t.Fatal("focus room")
		}
		tt.Frame()
		if a.overviews[scope] != entry || entry.host.key != scope {
			t.Fatal("unfocused publisher lost its owner")
		}
		if a.CapturePanelHost(scope).key != "" || a.ShowsPanelHost(entry.host) || a.RevealOverview(scope) || tt.HasText("Contact details") {
			t.Fatal("background contact took over the room panel")
		}
		if !a.OpenWorkspaceTarget(right, true) {
			t.Fatal("focus contact")
		}
		tt.Frame()
		if !tt.HasText("Contact details") || tt.HasText("Unavailable") {
			t.Fatal("contact overview required a second notification")
		}
	}
}
