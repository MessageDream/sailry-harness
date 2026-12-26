package desktop

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/shell"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
	"github.com/sailry/sailry-harness/internal/desktop/viewmodel"
	"github.com/sailry/sailry-harness/internal/protocol"
	"github.com/sailry/sailry-harness/modules/creative-space/model"
	"github.com/sailry/sailry-harness/sdk/desktop/icons"
)

func TestModuleCanvas(t *testing.T) {
	const route shell.Page = "page:studio"
	node := protocol.NodeID{5}
	project := &viewmodel.Project{ID: testProject, Host: node.String(), Name: "Studio"}
	show := ui.NewSignal(false)
	assembly := shell.Assembly{EnableProjects: true}
	Register(&assembly)
	assembly.WorkspacePages = append(assembly.WorkspacePages, shell.NativePage{
		Page: route, Feature: shell.Feature{ID: string(route), Label: "Studio", Icon: icons.Cards},
		BindWindow: func(b shell.WindowContext) shell.WindowBinding {
			return shell.WindowBinding{Render: func(c *ui.Context) {
				ui.DynamicOn(show.Get, func(visible bool) {
					if visible {
						RenderModuleCanvas(c, b.App.Panel)
					}
				})
			}, Slots: func() shell.WorkspaceSlots {
				return shell.WorkspaceSlots{PanelScope: func() string { return "art" }}
			}}
		},
	})
	f := panelAppWithAssembly(t, node, "", assembly, project)
	app := f.App
	app.Navigate(route)
	tt := uitest.New(app.View, 1600, 850, uitest.Scale, "en", uitest.Quiet)
	t.Cleanup(tt.Close)
	frame := func() { tt.Frame(); tt.Frame() }
	frame()
	host := app.CaptureActiveModulePanelHost()
	app.SetModulePanelProject(host, app.Projects.Of(project.ID))
	app.SetModulePanelProjectRef(host, project.Host, project.ID)
	app.PanelOpen = false
	app.Notify()
	frame()
	w := workspaceFor(app)
	show.Set(true)
	frame()
	if w.current == nil || w.current.project != project.ID || app.PanelOpen || len(app.Panel.Tabs) != 0 {
		t.Fatalf("split failed to mount independently: %v", tt.Texts())
	}
	board := model.Canvas{ID: "test-board", Name: "Draft", Revision: 1}
	reply := func(action string, result model.Result) {
		t.Helper()
		f.next(t, project.ID, action).reply <- result
		f.post(t)
		frame()
	}
	second := model.Canvas{ID: "other-board", Name: "Cover", Revision: 2}
	reply("list", model.Result{Canvases: []model.Summary{board.Summary(), second.Summary()}})
	reply("read", model.Result{Canvas: &board})
	tab := w.current.active
	if tab == nil || !tt.HasText(board.Name) || tab.editor.stage == (ui.Element{}) {
		t.Fatal("no editor", tt.Texts())
	}
	stage := tab.editor.stage
	app.RevealPanel()
	app.Panel.ShowChild("other", "Other")
	app.Notify()
	tt.Advance(time.Second)
	frame()
	if tab.editor.stage != stage || w.current != tab.owner {
		t.Fatal("unrelated panel displaced editor", tt.Texts())
	}
	app.Panel.Open(panelKind)
	app.Notify()
	frame()
	if tab.editor.stage != stage || !tt.HasText(board.Name) || app.Panel.Active.Kind != panelKind {
		t.Fatal("sidebar mounted a second editor", tt.Texts())
	}
	if err := tt.Click("Cover, 0"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	frame()
	reply("read", model.Result{Canvas: &second})
	if app.Page != route || w.current.active.canvas.ID != second.ID || tab.editor.stage != (ui.Element{}) {
		t.Fatal("board switch left the module split", tt.Texts())
	}
	tab = w.current.active
	stage = tab.editor.stage
	show.Set(false)
	frame()
	if w.current != tab.owner || tab.editor.stage == (ui.Element{}) || tab.editor.stage == stage {
		t.Fatal("sidebar did not reclaim editor", tt.Texts())
	}
	app.PanelOpen = false
	app.Notify()
	tt.Advance(time.Second)
	frame()
	if w.current != nil || tab.editor.stage != (ui.Element{}) {
		t.Fatal("hidden editor still mounted", tt.Texts())
	}
	show.Set(true)
	frame()
	reply("list", model.Result{Canvases: []model.Summary{second.Summary()}})
	if w.current != tab.owner || w.current.active != tab || tab.editor.stage == (ui.Element{}) {
		t.Fatal("lost board on reopen", tt.Texts())
	}
	app.SetModulePanelProjectRef(host, "", "")
	app.Notify()
	frame()
	if w.current != nil || tab.editor.stage != (ui.Element{}) || tt.HasText(second.Name) {
		t.Fatal("old project remained on screen", tt.Texts())
	}
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Fatal(reads)
	}
}
