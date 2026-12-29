package shell

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/composer"
	"github.com/sailry/sailry-harness/internal/desktop/i18n"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
	"github.com/sailry/sailry-harness/internal/desktop/panes"
	"github.com/sailry/sailry-harness/internal/desktop/sidebar"
)

type workspaceNavigation struct {
	passing          panes.Target
	restore, resumed bool
}

// EnableWorkspaceNavigation opts this window into a shared passing tab for
// sidebar sessions and module surfaces. Call before mounting the window.
func (a *App) EnableWorkspaceNavigation() {
	if a.navigation == nil {
		a.navigation = &workspaceNavigation{}
		for _, draft := range a.drafts {
			a.bindWorkspaceDraft(draft)
		}
	}
	a.Sidebar.KeepSession = func(node, id string) {
		if cv := a.Data.Resolve(node, id); cv != nil && (node == "" || cv.Node == node) {
			a.panes.Keep(session(id))
			a.Notify()
		}
	}
	a.Sidebar.SplitSession = func(c *ui.Context, m *ui.Menu, row sidebar.SessionMenuTarget) {
		target := session(row.Session)
		if !a.canOfferSidebarSplit(target) {
			return
		}
		for _, item := range a.splitEntries(c, func() (panes.Target, bool) {
			if row.Node != "" && a.Data.FindOn(row.Node, row.Session) == nil {
				return panes.Target{}, false
			}
			a.panes.bind(target, row.Node)
			return target, true
		}) {
			m.Item(item.Label).OnClick(item.Run)
		}
		m.Separator()
	}
}

func (a *App) bindWorkspaceDraft(draft *composer.State) {
	draft.OnDraftAction = func() {
		t := a.panes.Active
		if a.Page != ConversationPage || t.ID == "" || a.panes.Group(t) >= 0 || slices.Contains(a.panes.Kept, t) {
			return
		}
		if t.Kind == panes.Session && (!a.isPassingTab(t) || a.DraftComposer(t.ID) != draft) {
			return
		}
		a.panes.Keep(t)
		a.Notify()
	}
}

// OpenWorkspaceTarget focuses an existing surface without visiting its
// module page. Passing selections never dislodge an already kept tab.
func (a *App) OpenWorkspaceTarget(t panes.Target, keep bool) bool {
	if !a.projectsEnabled || t.ID == "" || !a.paneExists(t) {
		return false
	}
	a.Navigate(ConversationPage)
	a.panes.seen = a.Sidebar.Selected
	a.focusPane(t)
	if t.Kind == panes.Session {
		a.Sidebar.Acknowledge(a.paneSession(t))
	}
	a.trackWorkspaceTab(t, keep || (a.navigation == nil && t.Kind == panes.Session))
	a.Notify()
	return true
}

func (a *App) trackWorkspaceTab(t panes.Target, keep bool) {
	if keep {
		a.panes.Keep(t)
	}
	if a.navigation == nil || a.panes.Group(t) >= 0 || slices.Contains(a.panes.Kept, t) {
		return
	}
	a.navigation.passing = t
}

func (a *App) isPassingTab(t panes.Target) bool {
	return a.navigation != nil && t.ID != "" && a.navigation.passing == t
}

func (a *App) forgetPassingTab(t panes.Target) {
	if a.isPassingTab(t) {
		a.navigation.passing = panes.Target{}
	}
}

func (a *App) passingWorkspaceTab(alone panes.Target) panes.Target {
	if a.HasWorkspacePane(alone.Kind) && !slices.Contains(a.panes.Kept, alone) {
		return alone
	}
	if a.navigation != nil {
		if t := a.navigation.passing; t.ID != "" && a.panes.Group(t) < 0 && a.paneExists(t) {
			return t
		}
	}
	return panes.Target{}
}

func (a *App) workspaceRow(c *ui.Context, row *SidebarSectionRow, open func()) {
	resolve := row.WorkspaceTarget
	activate := func(keep bool) {
		if t, ok := resolve(); ok {
			a.OpenWorkspaceTarget(t, keep)
		}
	}
	row.KeepOpen = func() { activate(true) }
	if row.OpenInPlace && open != nil {
		row.Open = open
	} else {
		row.Open = func() { activate(false) }
	}
	var target panes.Target
	if row.Drag != nil {
		target = row.Drag.Target
	}
	if a.canOfferSidebarSplit(target) {
		row.Menu = append(a.splitEntries(c, resolve), row.Menu...)
	} else if a.panes.Group(target) >= 0 {
		row.Menu = append([]SidebarMenuEntry{a.openInTabEntry(c, resolve)}, row.Menu...)
	}
}

func (a *App) openInTabEntry(c *ui.Context, resolve func() (panes.Target, bool)) SidebarMenuEntry {
	return SidebarMenuEntry{Label: i18n.T(c, "workspace_open_in_tab"), Run: func() {
		if t, ok := resolve(); ok {
			a.panes.Detach(t)
			a.OpenWorkspaceTarget(t, true)
		}
	}}
}

// A native page can allocate its surface when resolving a split destination.
// Only ask for that destination once a menu item is chosen.
func (a *App) canOfferSidebarSplit(target panes.Target) bool {
	if a.Page != ConversationPage {
		return a.nativeWindowBindings[a.Page].WorkspaceTarget != nil
	}
	dest := a.FocusedPaneTarget()
	return dest.ID != "" && dest != target
}

func (a *App) splitEntries(c *ui.Context, resolve func() (panes.Target, bool)) []SidebarMenuEntry {
	entries := make([]SidebarMenuEntry, 0, 3)
	for i, key := range []string{"workspace_split_right", "workspace_split_down"} {
		entries = append(entries, SidebarMenuEntry{Label: i18n.T(c, key), Run: func() {
			dest := a.FocusedPaneTarget()
			if dest.ID == "" {
				return
			}
			if t, ok := resolve(); ok && !a.SplitWorkspaceTarget(c, dest, t, i == 1) {
				kit.Toast(c, kit.Failed, i18n.T(c, "pane_too_narrow"))
			}
		}})
	}
	entries = append(entries, a.openInTabEntry(c, resolve))
	return entries
}
