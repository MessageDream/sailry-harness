package shell

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
)

// EnableFocusedPanels keeps the right column attached to the focused leaf,
// preserving each owner's tabs and width just as when switching standalone tabs.
func (a *App) EnableFocusedPanels() {
	a.panels.focusedOnly = true
}

// FocusedPaneTarget returns the current split destination, including the
// workspace target of a standalone native page. An empty target cannot split.
func (a *App) FocusedPaneTarget() panes.Target {
	if a.Page != ConversationPage {
		if binding := a.nativeWindowBindings[a.Page]; binding.WorkspaceTarget != nil {
			if t, ok := binding.WorkspaceTarget(); ok {
				return t
			}
		}
		return panes.Target{}
	}
	if t := a.ActiveWorkspacePane(); t.ID != "" {
		return t
	}
	if id := a.FocusedConversation(); id != "" {
		return session(id)
	}
	return panes.Target{}
}

// WorkspacePaneSplit reports whether a pane shares its tab with other panes.
func (a *App) WorkspacePaneSplit(kind panes.Kind, id string) bool {
	return a.panes.Group(panes.Target{Kind: kind, ID: id}) >= 0
}

// SplitWorkspaceTarget places target to the right of dest, or below it.
// A zero dest follows focus. Selecting a visible target only transfers focus.
func (a *App) SplitWorkspaceTarget(c *ui.Context, dest, target panes.Target, below bool) bool {
	if dest == (panes.Target{}) {
		dest = a.FocusedPaneTarget()
	}
	if !a.projectsEnabled || dest.ID == "" || target.ID == "" || !a.paneExists(dest) || !a.paneExists(target) {
		return false
	}
	side := panes.Right
	if below {
		side = panes.Bottom
	}
	visible := dest == target || a.WorkspacePaneVisible(target.Kind, target.ID)
	if !visible && (c == nil || !a.canPlacePane(c, dest, target, side)) {
		return false
	}
	a.Navigate(ConversationPage)
	a.panes.seen = a.Sidebar.Selected
	if visible {
		a.focusPane(target)
		a.MountPanel()
		a.requestPaneFocus(target)
	} else {
		a.dropPane(c, dest, target, "", side)
	}
	if a.panes.Active != target {
		return false
	}
	a.Sidebar.Acknowledge(a.paneSession(target))
	a.Notify()
	return true
}

// The same host can be presented by a standalone page and by a split pane.
// Keep captured browser and file handles valid across that transition.
func (a *App) panePanelHost(t panes.Target) PanelHost {
	if !a.panels.focusedOnly || a.Page != ConversationPage {
		return PanelHost{}
	}
	pane := a.workspacePane(t.Kind)
	if pane == nil || pane.PanelOwner == nil {
		return PanelHost{}
	}
	key := pane.PanelOwner(a, t.ID)
	if key == "" {
		return PanelHost{}
	}
	page := ConversationPage
	if name, ok := strings.CutPrefix(key, "page/"); ok {
		route, _, _ := strings.Cut(name, "#")
		page = Page(route)
	}
	return PanelHost{page: page, key: key}
}

// ModuleBrowserVisible allows a detached browser to render in a visible
// sibling without granting that sibling control of the right column.
func (a *App) ModuleBrowserVisible(host PanelHost) bool {
	if host.key == "" {
		return false
	}
	if a.ShowsPanelHost(host) {
		return true
	}
	if a.panels.focusedOnly && a.Page == ConversationPage {
		for _, target := range a.panes.Members(a.panes.Active) {
			if a.panePanelHost(target) == host {
				return true
			}
		}
	}
	return false
}
