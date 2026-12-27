package shell

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
	"github.com/sailry/sailry-harness/internal/desktop/preview"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
	"github.com/sailry/sailry-harness/internal/desktop/viewmodel"
)

func TestFocusedPanelsPreservePageOwner(t *testing.T) {
	const route Page = "page:review"
	const scope = "record:1"
	a := NewLive(&viewmodel.Data{Workspace: &viewmodel.Workspace{}}, NativePage{
		Page: route, Feature: Feature{ID: string(route), Label: "Review", Icon: icons.Terminal},
		BindWindow: func(WindowContext) WindowBinding {
			return WindowBinding{Render: func(*ui.Context) {}, Slots: func() WorkspaceSlots {
				return WorkspaceSlots{PanelScope: func() string { return scope }}
			}}
		},
	})
	a.EnableFocusedPanels()
	a.BindWindow(t.Context())
	t.Cleanup(a.CloseWindowBindings)
	a.Navigate(route)
	a.SyncNativePages()
	a.syncNativeWorkspace()
	host := a.CapturePanelHost(scope)
	pr := panel.NewProjects(&viewmodel.Workspace{}).Of("project")
	a.SetModulePanelProject(host, pr)
	a.SetModulePanelProjectRef(host, "node", "project")
	tab := panel.Tab{Kind: "record", ID: "1"}
	a.OpenModulePanelTab(tab, panel.ModuleTab{Title: "First"})
	a.PanelWidth = 550
	first, second := panes.Target{Kind: "review", ID: "1"}, panes.Target{Kind: "review", ID: "2"}
	a.workspacePanes = map[panes.Kind]*WorkspacePane{"review": {
		PanelOwner: func(_ *App, id string) string { return "page/" + string(route) + "#record:" + id },
		Exists:     func(*App, string) bool { return true },
	}}
	a.Page = ConversationPage
	a.panes.Drop(first, second, panes.Right)
	a.focusPane(second)
	a.MountPanel()
	if a.Panel.Scope != a.PanelOwner() || !a.WorkspacePaneSplit(second.Kind, second.ID) {
		t.Fatalf("module sync before render sees stale scope %q", a.Panel.Scope)
	}
	a.syncPanel()
	if a.panels.splitMounted || a.PanelOpen || len(a.Panel.Tabs) != 0 || a.ShowsPanelHost(host) || a.ModulePanelProject() != nil || a.CapturePanelHost(scope) != (PanelHost{}) {
		t.Fatalf("second inherited first's state: %q, %+v", a.PanelOwner(), a.Panel.Tabs)
	}
	if a.Panel.Data == pr.Data || a.Panel.HasProject || a.Panel.Actions != nil {
		t.Fatal("unbound pane retained project data or actions")
	}
	if !a.ModuleBrowserVisible(host) || a.ModuleBrowserVisible(PanelHost{}) {
		t.Fatal("a visible sibling must retain only its own embedded browser")
	}
	if !a.IsModulePanelPage() || a.CaptureActiveModulePanelHost() == (PanelHost{}) || a.Panel.Scope != "page/page:review#record:2" {
		t.Fatalf("missing scoped host: %q", a.Panel.Scope)
	}
	a.OpenModulePanelTab(panel.Tab{Kind: "record", ID: "2"}, panel.ModuleTab{Title: "Second"})
	a.focusPane(first)
	a.MountPanel()
	a.syncPanel()
	if !a.PanelOpen || a.PanelWidth != 550 || !slices.Equal(a.Panel.Tabs, []panel.Tab{tab}) || !a.PanelHostOwnsTab(host, tab) || a.CapturePanelHost(scope) != host || a.CaptureActiveModulePanelHost() != host {
		t.Fatalf("first not restored: %q, %+v, %v", a.PanelOwner(), a.Panel.Tabs, a.PanelWidth)
	}
	if n, p := a.ModulePanelProjectRef(); n != "node" || p != "project" || a.detailsProject() != pr || !a.Panel.HasProject || a.Panel.Data != pr.Data || a.project() != pr {
		t.Fatalf("wrong focused project %q/%q", n, p)
	}
	a.focusPane(second)
	a.panes.Detach(first)
	if a.ModuleBrowserVisible(host) {
		t.Fatal("browser still visible after its host left the split")
	}
}

func TestSplitWorkspaceTarget(t *testing.T) {
	assembly := TestHarnessAssembly()
	assembly.SetWorkspacePane(WorkspacePane{
		Kind: "review", Icon: icons.Terminal,
		Title:  func(*App, *ui.Context, string) string { return "Review" },
		Exists: func(_ *App, id string) bool { return id == "1" },
		Render: func(*App, *ui.Context, string) {}, Close: func(*App, string) {},
	})
	a := NewWithAssembly(preview.Load(), assembly)
	a.EnableFocusedPanels()
	var ctx *ui.Context
	tt := uitest.Fast(func(c *ui.Context) { ctx = c; a.View(c) }, 1640, 900, "en")
	t.Cleanup(tt.Close)
	tt.Frame()
	first, next, third := session(preview.Big), session(themeChat), panes.Target{Kind: "review", ID: "1"}
	if a.FocusedPaneTarget() != first || !a.SplitWorkspaceTarget(ctx, panes.Target{}, next, false) {
		t.Fatalf("split from %v failed", a.FocusedPaneTarget())
	}
	tt.Frame()
	if a.FocusedPaneTarget() != next || a.panels.splitMounted || a.panes.Displayed().Axis != panes.Row || a.PanelOwner() != next.ID {
		t.Fatalf("wrong session focus: %v", a.FocusedPaneTarget())
	}
	if !a.SplitWorkspaceTarget(ctx, first, third, true) {
		t.Fatal("failed module split")
	}
	tt.Frame()
	tree := a.panes.Displayed()
	if a.FocusedPaneTarget() != third || !slices.Equal(tree.Targets(), []panes.Target{first, third, next}) || tree.Children[0].Axis != panes.Column {
		t.Fatalf("wrong placement: %v", tree)
	}
	if !a.SplitWorkspaceTarget(ctx, third, next, true) || a.panes.Displayed() != tree || a.FocusedPaneTarget() != next {
		t.Fatal("visible target must be focused without changing the split")
	}
	if a.SplitWorkspaceTarget(ctx, next, session("missing"), false) || a.SplitWorkspaceTarget(ctx, session("missing"), third, false) {
		t.Fatal("invalid target accepted")
	}
}

func TestSplitWorkspaceTargetRejectsNarrowLayout(t *testing.T) {
	a := NewWithAssembly(preview.Load(), TestHarnessAssembly())
	var ctx *ui.Context
	tt := uitest.Fast(func(c *ui.Context) { ctx = c; a.View(c) }, 640, 820, "en")
	t.Cleanup(tt.Close)
	tt.Frame()
	start := a.FocusedPaneTarget()
	if a.SplitWorkspaceTarget(ctx, start, session(themeChat), false) || a.panes.Displayed() != nil || a.FocusedPaneTarget() != start {
		t.Fatal("invalid split changed the workspace")
	}
}
