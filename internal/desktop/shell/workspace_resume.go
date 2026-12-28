package shell

import (
	"maps"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
)

type paneLocator struct {
	Target panes.Target `json:"target"`
	State  string       `json:"state"`
}

type workspaceResume struct {
	Overviews map[string]overviewChoice `json:"overviews,omitempty"`
	Active    panes.Target              `json:"active,omitzero"`
	Passing   panes.Target              `json:"passing,omitzero"`
	Focus     []panes.Target            `json:"focus,omitempty"`
	Surfaces  []paneLocator             `json:"surfaces,omitempty"`
}

// EnableWorkspaceRestore opts a window into resuming its workspace instead
// of discarding all tabs on launch. Called while binding native pages.
func (a *App) EnableWorkspaceRestore() {
	a.EnableWorkspaceNavigation()
	a.navigation.restore = true
}

func (a *App) WorkspaceRestoreEnabled() bool { return a.navigation != nil && a.navigation.restore }
func (a *App) WorkspaceResumed() bool        { return a.WorkspaceRestoreEnabled() && a.navigation.resumed }

func (a *App) workspaceSnapshot(p Prefs) *workspaceResume {
	if !a.WorkspaceRestoreEnabled() {
		return nil
	}
	r := &workspaceResume{Passing: a.navigation.passing}
	if a.Page == ConversationPage {
		r.Active = a.panes.Active
	}
	seen := map[panes.Target]bool{}
	save := func(t panes.Target) {
		if t.ID == "" || seen[t] {
			return
		}
		seen[t] = true
		a.saveOverview(r, t)
		if pane := a.workspacePane(t.Kind); pane != nil && pane.Save != nil && pane.Exists(a, t.ID) {
			if state := pane.Save(a, t.ID); state != "" {
				r.Surfaces = append(r.Surfaces, paneLocator{t, state})
			}
		}
	}
	for _, g := range p.Panes {
		r.Focus = append(r.Focus, a.workspaceGroupTarget(g))
		for _, t := range g.Targets() {
			save(t)
		}
	}
	for _, t := range p.Tabs {
		save(t)
	}
	save(r.Passing)
	save(r.Active)
	return r
}

func (a *App) restoreWorkspace(r *workspaceResume) {
	if r == nil || !a.WorkspaceRestoreEnabled() {
		a.prunePanes()
		return
	}
	if !a.WorkspaceResumed() {
		a.panels.pendingOverview = maps.Clone(r.Overviews)
	}
	w := &a.panes
	valid := func(t panes.Target) bool {
		return t.ID != "" && (w.Group(t) >= 0 || slices.Contains(w.Kept, t) || t == r.Passing || t == r.Active)
	}
	for _, loc := range r.Surfaces {
		t := loc.Target
		if pane := a.workspacePane(t.Kind); pane != nil && pane.Restore != nil && valid(t) && !pane.Exists(a, t.ID) {
			pane.Restore(a, t.ID, loc.State)
		}
	}
	a.prunePanes()
	w.Kept = slices.DeleteFunc(w.Kept, func(t panes.Target) bool { return t.Kind != panes.Session && !a.paneExists(t) })
	for _, t := range r.Focus {
		a.rememberGroupFocus(t)
	}
	if r.Passing.ID != "" && a.paneExists(r.Passing) {
		a.navigation.passing = r.Passing
	}
	active := r.Active
	if active.ID == "" {
		return
	}
	if !a.paneExists(active) {
		for _, g := range w.Groups {
			if len(g.Children) > 0 {
				active = a.workspaceGroupTarget(g)
				break
			}
		}
		if !a.paneExists(active) {
			return
		}
	}
	a.Navigate(ConversationPage)
	w.seen = a.Sidebar.Selected
	if active.Kind != panes.Session {
		// followPanes compares both fields when detecting a sidebar click.
		w.bind(session(w.seen), a.Sidebar.SelectedNode())
	}
	// The launch selection was never focused by the user. Do not let
	// focusPane remember it over the restored focus of a background tab.
	w.Active = panes.Target{}
	a.focusPane(active)
	a.navigation.resumed = true
}

// NewWorkspaceBrowser binds a restored browser to its own visible pane,
// including when a different member of the group has focus.
func (a *App) NewWorkspaceBrowser(t panes.Target) (func(*ui.Context), func()) {
	if !a.WorkspacePaneVisible(t.Kind, t.ID) {
		return nil, nil
	}
	return a.newHostedBrowser(a.panePanelHost(t))
}
