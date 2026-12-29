package shell

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
)

type workspaceOverlay struct {
	id    uint64
	next  uint64
	show  func(*ui.Context) bool
	close func()
}

func (a *App) resetWorkspaceOverlay() {
	release := a.workspaceOverlay.close
	a.workspaceOverlay.id = 0
	a.workspaceOverlay.show = nil
	a.workspaceOverlay.close = nil
	if release != nil {
		release()
	}
}

func (a *App) SetWorkspaceOverlay(show func(*ui.Context) bool, close func()) {
	a.resetWorkspaceOverlay()
	if show == nil {
		a.Notify()
		return
	}
	a.workspaceOverlay.next++
	a.workspaceOverlay.id = a.workspaceOverlay.next
	a.workspaceOverlay.show = show
	a.workspaceOverlay.close = close
	a.Notify()
}

func (a *App) closeWorkspaceOverlay() {
	wasOpen := a.workspaceOverlay.id != 0 || a.workspaceOverlay.show != nil || a.workspaceOverlay.close != nil
	a.resetWorkspaceOverlay()
	if wasOpen {
		a.Notify()
	}
}

func (a *App) renderWorkspaceOverlay(c *ui.Context) {
	if show := a.workspaceOverlay.show; show != nil && !show(c) {
		a.resetWorkspaceOverlay()
	}
}

func (a *App) WorkspaceMount(kind panel.Kind) panel.GitWorkspaceMount {
	if mount := a.Panel.WorkspaceMount(kind); mount != nil {
		return mount
	}
	for _, page := range a.nativePages {
		if page.Resource == kind && page.BindWorkspace != nil {
			return page.BindWorkspace
		}
	}
	return nil
}
