package shell

import (
	"slices"

	"github.com/sailry/sailry-harness/internal/desktop/panes"
)

// Overview tabs are live module renderers. Keep the user's selection, then
// reattach the renderer once its owner publishes in the new window.
type overviewChoice struct {
	Active bool `json:"active,omitempty"`
	Open   bool `json:"open,omitempty"`
}

func (a *App) saveOverview(r *workspaceResume, t panes.Target) {
	if !a.panels.focusedOnly || !a.HasWorkspacePane(t.Kind) {
		return
	}
	key := panePanelKey(t)
	choice, pending := a.panels.pendingOverview[key]
	if !pending {
		tabs, active, open := a.Panel.Tabs, a.Panel.Active, a.PanelOpen
		if a.panels.mounted != key {
			other := a.panels.parked[key]
			if other == nil {
				return
			}
			tabs, active, open = other.Tabs, other.Active, other.Open
		}
		tab := overviewTab(PanelHost{key: key})
		if !slices.Contains(tabs, tab) {
			return
		}
		choice = overviewChoice{Active: active == tab, Open: !a.panels.sharedLayout && open}
	}
	if r.Overviews == nil {
		r.Overviews = map[string]overviewChoice{}
	}
	r.Overviews[key] = choice
}

// A newly published overview and a previously mounted sibling gaining focus
// must follow the same rule. Never replay the default after a user action.
func (a *App) syncFocusedOverview() {
	p := &a.panels
	if !p.focusedOnly || a.Page != ConversationPage || !a.HasWorkspacePane(a.panes.Active.Kind) {
		return
	}
	key := panePanelKey(a.panes.Active)
	if p.mounted != key || p.overviewSeen[key] {
		return
	}
	entry := a.overviews[key]
	if entry == nil || !entry.shown || entry.observed == nil || entry.observed.CustomBody == nil || !a.ShowsPanelHost(entry.host) {
		return
	}
	if p.overviewSeen == nil {
		p.overviewSeen = map[string]bool{}
	}
	p.overviewSeen[key] = true
	saved, restoring := p.pendingOverview[key]
	delete(p.pendingOverview, key)
	previous := a.Panel.Active
	if !restoring && len(a.Panel.Tabs) > 0 {
		return
	}
	wasOpen := a.PanelOpen
	if !a.openOverview(key) {
		delete(p.overviewSeen, key)
		return
	}
	if restoring {
		if !saved.Active && previous.Kind != "" {
			a.Panel.Show(previous)
		}
		a.PanelOpen = saved.Open
	}
	if p.sharedLayout {
		a.PanelOpen = wasOpen
	}
}

// Only workspace-owned page scopes survive launch, never arbitrary page dialogs.
func (a *App) keepsWorkspaceScope(id string) bool {
	if !a.panels.focusedOnly || !a.WorkspaceRestoreEnabled() {
		return false
	}
	owns := func(t panes.Target) bool {
		pane := a.workspacePane(t.Kind)
		return pane != nil && pane.PanelOwner != nil && pane.Exists(a, t.ID) && pane.PanelOwner(a, t.ID) == id
	}
	if owns(a.panes.Active) || slices.ContainsFunc(a.panes.Kept, owns) || owns(a.navigation.passing) {
		return true
	}
	for _, g := range a.panes.Groups {
		if slices.ContainsFunc(g.Targets(), owns) {
			return true
		}
	}
	return false
}
