package shell

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
	"github.com/sailry/sailry-harness/internal/desktop/preview"
)

func TestWorkspaceResume(t *testing.T) {
	data := map[*App]map[string]string{}
	newWindow := func() *App {
		assembly := Assembly{EnableProjects: true}
		assembly.RegisterWorkspacePane(WorkspacePane{Kind: "doc", Icon: icons.Folder,
			Exists:  func(a *App, id string) bool { return data[a][id] != "" },
			Title:   func(*App, *ui.Context, string) string { return "Doc" },
			Render:  func(*App, *ui.Context, string) {},
			Close:   func(*App, string) {},
			Save:    func(a *App, id string) string { return data[a][id] },
			Restore: func(a *App, id, state string) { data[a][id] = state },
		})
		a := NewWithAssembly(preview.Load(), assembly)
		data[a] = map[string]string{}
		a.EnableWorkspaceRestore()
		return a
	}
	a := newWindow()
	x, y := panes.Target{Kind: "doc", ID: "1"}, panes.Target{Kind: "doc", ID: "2"}
	z := panes.Target{Kind: "doc", ID: "3"}
	data[a] = map[string]string{"1": "one", "2": "two", "3": "three", "4": "stale"}
	a.panes.Groups = []*panes.Node{
		{Children: []*panes.Node{{Target: x}, {Target: y}}, Sizes: []float32{.33, .67}},
		{Axis: panes.Column, Children: []*panes.Node{{Target: session(preview.Big)}, {Target: z}}, Sizes: []float32{.4, .6}},
	}
	a.panes.order = []panes.Target{session(preview.Big), x}
	a.Navigate(ConversationPage)
	a.focusPane(z)
	a.focusPane(y)
	a.Sidebar.GroupHeights = map[string]float32{"section/notes": 220}
	dir := t.TempDir()
	if err := SavePrefs(dir, a.Prefs()); err != nil {
		t.Fatal(err)
	}
	b := newWindow()
	b.Sidebar.SelectOn("previous-host", "background-session")
	b.SetPrefs(LoadPrefs(dir))
	b.followSelection()
	b.followPanes()
	if !b.WorkspaceResumed() || b.panes.Active != y || len(b.panes.Groups) != 2 || b.panes.Groups[0].Sizes[1] != .67 || b.panes.Groups[1].Axis != panes.Column || !slices.Equal(b.panes.order, a.panes.order) {
		t.Fatalf("lost layout: %+v", b.panes)
	}
	if b.workspaceGroupTarget(b.panes.Groups[0]) != y || b.workspaceGroupTarget(b.panes.Groups[1]) != z {
		t.Fatal("lost focus in active or background group")
	}
	if len(data[b]) != 3 || data[b]["1"] != "one" || b.Sidebar.GroupHeights["section/notes"] != 220 {
		t.Fatalf("wrong locators or heights: %v %v", data[b], b.Sidebar.GroupHeights)
	}
}
