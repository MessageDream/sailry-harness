package shell

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
	"github.com/sailry/sailry-harness/internal/desktop/preview"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
	"github.com/sailry/sailry-harness/internal/desktop/viewmodel"
)

func TestWorkspaceNavigationPreview(t *testing.T) {
	a := NewWithAssembly(preview.Load(), Assembly{EnableProjects: true})
	a.EnableWorkspaceNavigation()
	a.Sidebar.Show(a.Data.Find(preview.Big))
	a.followSelection()
	target := session(preview.Big)
	if tabs := a.headerTabs(nil); len(tabs) != 1 || tabs[0].kept || tabs[0].alone != target {
		t.Fatalf("row should open a passing tab: %#v", tabs)
	}
	if !a.tabClosable() {
		t.Fatal("passing tab should be closable")
	}
	tabs := a.headerTabs(nil)
	a.closeHeaderTab(nil, tabs[0], tabs)
	if len(a.headerTabs(nil)) > 0 {
		t.Fatal("closing last passing tab reopened it")
	}
}

func TestWorkspaceNavigationSection(t *testing.T) {
	target := panes.Target{Kind: "fixture", ID: "notes"}
	resolved, opened := 0, 0
	assembly := Assembly{EnableProjects: true, WorkspacePages: []NativePage{{
		Page: "notes", Feature: Feature{ID: "notes", Label: "Fixture", Icon: icons.Folder},
		BindWindow: func(WindowContext) WindowBinding {
			return WindowBinding{
				Render: func(*ui.Context) {},
				SidebarSections: func(*ui.Context) []SidebarSection {
					return []SidebarSection{{Rows: []SidebarSectionRow{{
						Key: "notes", Title: "Notes", Open: func() { opened++ }, Drag: &panes.Drag{Target: target},
						WorkspaceTarget: func() (panes.Target, bool) { resolved++; return target, true },
					}}}}
				},
			}
		},
	}}}
	assembly.RegisterWorkspacePane(WorkspacePane{Kind: target.Kind, Icon: icons.Folder,
		Exists: func(_ *App, id string) bool { return id == target.ID }, Title: func(*App, *ui.Context, string) string { return "Notes" },
		Render: func(*App, *ui.Context, string) {}, Close: func(*App, string) {}})
	a := NewLiveWithAssembly(preview.Load(), assembly)
	a.BindWindow(t.Context())
	defer a.CloseWindowBindings()
	var ctx *ui.Context
	tt := uitest.Fast(func(c *ui.Context) { ctx = c }, 1440, 900, "en")
	defer tt.Close()
	tt.Frame()
	row := func() SidebarSectionRow { return a.sidebarSections(ctx)[0].Rows[0] }
	row().Open()
	if opened != 1 || resolved != 0 {
		t.Fatal("legacy rows should open the original page")
	}
	a.EnableWorkspaceNavigation()
	r := row()
	if resolved != 0 {
		t.Fatal("the menu must not open a pane")
	}
	r.Open()
	a.syncSidebar()
	if resolved != 1 || opened != 1 || !row().Selected || !a.Sidebar.SectionShown || a.ActiveWorkspacePane() != target || slices.Contains(a.panes.Kept, target) {
		t.Fatalf("wrong preview %d %d %v %v", resolved, opened, a.panes.Active, a.panes.Kept)
	}
	row().KeepOpen()
	if !slices.Contains(a.panes.Kept, target) {
		t.Fatal("double click did not keep tab")
	}
	if !a.OpenWorkspaceTarget(session(preview.Big), false) || row().Selected || len(a.headerTabs(nil)) != 2 {
		t.Fatal("passing session displaced kept tab")
	}
	a.mainLayoutWidth = 1200
	menu := row().Menu
	if len(menu) < 3 {
		t.Fatalf("expected open-in-tab entry below split down, got %+v", menu)
	}
	menu[1].Run()
	if g := a.panes.Displayed(); g == nil || g.Axis != panes.Column || !slices.Contains(a.panes.Kept, session(preview.Big)) {
		t.Fatal("split did not retain both surfaces")
	}
	// Even while target is focused inside the split, open-in-tab remains offered.
	if len(row().Menu) == 0 || row().Menu[0].Label != menu[2].Label {
		t.Fatalf("expected open-in-tab entry for focused split pane, got %+v", row().Menu)
	}
	row().Menu[0].Run()
	if a.panes.Group(target) >= 0 || a.ActiveWorkspacePane() != target || !slices.Contains(a.panes.Kept, target) {
		t.Fatalf("open in tab did not detach and focus kept tab: group=%d active=%v kept=%v", a.panes.Group(target), a.ActiveWorkspacePane(), a.panes.Kept)
	}
}

func TestWorkspaceNavigationEditKeepsTab(t *testing.T) {
	a := NewWithAssembly(preview.Load(), TestHarnessAssembly())
	a.EnableWorkspaceNavigation()
	first, next := session(preview.Big), session(themeChat)
	if !a.OpenWorkspaceTarget(first, false) || !a.Composer(first.ID).FillPrompt("Please review") {
		t.Fatal("unable to edit passing conversation")
	}
	a.OpenWorkspaceTarget(next, false)
	if !slices.Equal(a.panes.Kept, []panes.Target{first}) || len(a.headerTabs(nil)) != 2 {
		t.Fatalf("editing should have kept the first tab, got %v", a.panes.Kept)
	}
}

func TestWorkspaceNavigationDoubleClick(t *testing.T) {
	cv := &viewmodel.Conversation{ID: "selected", Title: "Selected conversation"}
	pr := &viewmodel.Project{ID: "project", Name: "Example project", Conversations: []*viewmodel.Conversation{cv}}
	a := NewLive(&viewmodel.Data{Workspace: &viewmodel.Workspace{}, Projects: []*viewmodel.Project{pr}})
	a.Sidebar.Selected = cv.ID
	a.focusPane(session(cv.ID))
	a.EnableWorkspaceNavigation()
	tt := uitest.New(a.View, 1280, 1280, 1, "en", opaque)
	t.Cleanup(tt.Close)
	settle(tt)
	row := sidebarRow(t, tt, cv.Title).Bounds
	point := ui.Point{X: row.X + row.W/4, Y: row.Y + row.H/2}
	tt.ClickAt(point)
	settle(tt)
	if !a.isPassingTab(session(cv.ID)) || slices.Contains(a.panes.Kept, session(cv.ID)) {
		t.Fatalf("single click did not preview %s", cv.ID)
	}
	tt.ClickCount(point, 2)
	settle(tt)
	if !slices.Contains(a.panes.Kept, session(cv.ID)) {
		t.Fatalf("double click did not keep %s", cv.ID)
	}
}
