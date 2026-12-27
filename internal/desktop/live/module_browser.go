package live

import (
	"github.com/egoist/mygo"
	"github.com/sailry/sailry-harness/internal/desktop/shell"
	"github.com/sailry/sailry-harness/internal/protocol"
)

func (r *Runtime) moduleBrowserTab(host shell.PanelHost, id string) *browserTab {
	if !r.App.ModuleBrowserVisible(host) {
		return nil
	}
	tab := r.bindBrowserTab(id, protocol.NodeID{}, "", nil)
	if tab != nil && tab.moduleSession == nil {
		// Keep cookies and site storage out of agent-controlled tabs. MyGo
		// releases the private store when the tab's WebView is destroyed.
		tab.moduleSession = mygo.NewEphemeralSession()
	}
	return tab
}

func (r *Runtime) browserPageSession(tab *browserTab) *mygo.Session {
	if tab.moduleSession != nil {
		return tab.moduleSession
	}
	return r.browserSession()
}
