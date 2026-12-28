package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/composer"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
	"github.com/sailry/sailry-harness/internal/desktop/preview"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
)

func TestSharedPanelLayout(t *testing.T) {
	assembly := TestHarnessAssembly()
	room := panes.Target{Kind: "review", ID: "room"}
	contact := panes.Target{Kind: "review", ID: "contact"}
	other := panes.Target{Kind: "review", ID: "other"}
	assembly.SetWorkspacePane(WorkspacePane{
		Kind: room.Kind, Icon: icons.Folder,
		Exists: func(*App, string) bool { return true },
		Title:  func(_ *App, _ *ui.Context, id string) string { return id },
		Render: func(a *App, c *ui.Context, id string) {
			ui.Text(id)
			if id != room.ID {
				a.PublishOverview(c, ownerKey(panes.Target{Kind: contact.Kind, ID: id}), &composer.Overview{
					Title: "Details", Icon: icons.Bot, CustomBody: func(*ui.Context, func()) { ui.Text("Contact details") },
				})
			}
		},
		PanelOwner: func(_ *App, id string) string {
			if id == room.ID {
				return "page/page:rooms#room:a"
			}
			return ""
		},
		Close: func(*App, string) {},
	})
	newApp := func() *App {
		a := NewWithAssembly(preview.Load(), assembly)
		a.EnableSharedPanelLayout()
		a.EnableWorkspaceRestore()
		return a
	}
	a := newApp()
	a.SetPrefs(DefaultPrefs())
	a.OpenWorkspaceTarget(room, true)
	tt := uitest.Fast(a.View, 1686, 950, "en")
	defer tt.Close()
	tt.Frame()
	a.Panel.Open(panel.Browser)
	a.Notify()
	tt.Frame()
	check := func(w float32, open bool, kind panel.Kind) {
		t.Helper()
		tt.Frame()
		if a.PanelWidth != w || a.PanelOpen != open || a.Panel.Active.Kind != kind {
			t.Fatalf("owner=%q width=%v open=%v tab=%v, want %v %v %v", a.PanelOwner(), a.PanelWidth, a.PanelOpen, a.Panel.Active.Kind, w, open, kind)
		}
	}
	check(PanelMin, true, panel.Browser)
	a.resizeColumn(false, -90, false)
	a.foldConversationPanel()
	if !a.SplitWorkspaceTarget(a.context, room, contact, false) {
		t.Fatal("split")
	}
	check(450, false, overviewKind)
	a.togglePanel()
	a.Notify()
	check(450, true, overviewKind)
	a.OpenWorkspaceTarget(room, true)
	check(450, true, panel.Browser)
	a.OpenWorkspaceTarget(other, true)
	check(450, true, overviewKind)
	a.resizeColumn(false, -50, false)
	a.Notify()
	check(500, true, overviewKind)
	tt.Resize(1024, 900)
	check(500, true, overviewKind)
	if a.geometry.Peek().panelW >= 500 {
		t.Fatal("narrow window did not clamp width")
	}
	tt.Resize(1686, 950)
	check(500, true, overviewKind)
	if a.geometry.Peek().panelW != 500 {
		t.Fatal("preferred width was lost")
	}
	a.OpenWorkspaceTarget(room, true)
	check(500, true, panel.Browser)
	a.foldConversationPanel()
	check(500, false, panel.Browser)
	dir := t.TempDir()
	if err := SavePrefs(dir, a.Prefs()); err != nil {
		t.Fatal(err)
	}
	b := newApp()
	b.SetPrefs(LoadPrefs(dir))
	win := uitest.Fast(b.View, 1686, 950, "en")
	defer win.Close()
	win.Frame()
	b.OpenWorkspaceTarget(contact, true)
	win.Frame()
	if b.PanelOpen || b.PanelWidth != 500 || b.Panel.Active.Kind != overviewKind {
		t.Fatalf("relaunch lost layout: %v %v %v", b.PanelWidth, b.PanelOpen, b.Panel.Active.Kind)
	}
	b.togglePanel()
	b.Notify()
	win.Frame()
	b.resizeColumn(false, 0, true)
	b.OpenWorkspaceTarget(room, true)
	win.Frame()
	if !b.PanelOpen || b.PanelWidth != PanelMin || b.Panel.Active.Kind != panel.Browser {
		t.Fatalf("reset lost layout: %v %v %v", b.PanelWidth, b.PanelOpen, b.Panel.Active.Kind)
	}
}
