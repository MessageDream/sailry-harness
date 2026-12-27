package shell

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
)

// ModuleBrowserHost returns the owner of an embedded page. These pages are
// intentionally absent from AllPanelTabs, which agents can enumerate.
func (a *App) ModuleBrowserHost(tab panel.Tab) PanelHost {
	return a.panels.moduleBrowsers[tab]
}

func NewModuleBrowser(a *App) (render func(*ui.Context), close func()) {
	if a == nil || a.Panel == nil {
		return nil, nil
	}
	if a.nativeWorkspacePage != a.Page {
		a.syncNativeWorkspace()
	}
	return a.newHostedBrowser(a.CaptureActiveModulePanelHost())
}

func (a *App) newHostedBrowser(host PanelHost) (render func(*ui.Context), close func()) {
	if host == (PanelHost{}) {
		return nil, nil
	}
	tab, view, release := a.Panel.DetachedBrowser()
	if view == nil {
		return nil, nil
	}
	if a.panels.moduleBrowsers == nil {
		a.panels.moduleBrowsers = make(map[panel.Tab]PanelHost)
	}
	a.panels.moduleBrowsers[tab] = host
	render = func(c *ui.Context) {
		if a.ModuleBrowserHost(tab) == host && a.ModuleBrowserVisible(host) {
			view(c)
		}
	}
	close = func() {
		if a.ModuleBrowserHost(tab) == host {
			delete(a.panels.moduleBrowsers, tab)
			release()
		}
	}
	return render, close
}
