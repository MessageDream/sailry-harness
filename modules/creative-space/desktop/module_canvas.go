package desktop

import (
	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/sdk/desktop/native"
)

// RenderModuleCanvas mounts the active module project's canvas in a secondary
// tab. Mount it only while the tab is visible. The sidebar keeps its own tabs
// and shows the board list if it also opens the canvas.
func RenderModuleCanvas(c *ui.Context, state *native.PanelState) {
	value, ok := windows.Load(state)
	if !ok {
		return
	}
	w := value.(*workspace)
	if !w.app.IsModulePanelPage() || w.app.DemoOn() {
		return
	}
	mount := ui.Column().Key("module-canvas").Style(st.Size(st.Fill), st.MinWidth(0), st.MinHeight(0), st.Overflow(st.Clip))
	w.moduleCanvas = mount
	w.sync()
	// Mount and cleanup run while the view is being built. Refresh the
	// sidebar's board list after layout, outside the reactive render pass.
	refresh := func() {
		if w.ctx.Err() == nil {
			w.app.Notify()
		}
	}
	w.app.AfterPresentation(refresh)
	ui.OnCleanup(func() {
		if w.moduleCanvas == mount {
			w.moduleCanvas = ui.Element{}
			w.app.AfterPresentation(refresh)
		}
	})
	mount.Children(func() { w.renderPanelWithKey(c, w.boardKey) })
}

func (w *workspace) moduleCanvasVisible() bool {
	return w.moduleCanvas != (ui.Element{}) && w.app.IsModulePanelPage() && !w.app.DemoOn()
}

func (w *workspace) canvasTarget() (native.PanelTab, bool) {
	a := w.app
	if w.moduleCanvasVisible() {
		host, id := a.ModulePanelProjectRef()
		key := projectScope(host, id, w.services.Node)
		if key.project == "" {
			return native.PanelTab{}, true
		}
		return key.panelTab(), true
	}
	return a.Panel.Active, (a.Page == native.ConversationPage || a.IsModulePanelPage()) && a.PanelOpen && a.Panel.Active.Kind == panelKind && !a.DemoOn()
}

func (w *workspace) sidebarBoardKey() boardKey {
	key := w.boardKey()
	key.docked = key.docked || w.moduleCanvasVisible()
	return key
}
