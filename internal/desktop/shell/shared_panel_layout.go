package shell

// EnableSharedPanelLayout keeps the right column in place when focus changes.
// The window owns visibility and preferred width; each pane owns its tabs.
func (a *App) EnableSharedPanelLayout() {
	a.EnableFocusedPanels()
	a.panels.sharedLayout = true
	a.PanelOpen = true
}

func (a *App) restoreSharedPanelLayout(p Prefs) {
	if !a.panels.sharedLayout {
		return
	}
	// Older profiles have no window preference. Import the last visible
	// owner's settings, or show the default panel on a clean launch.
	a.PanelOpen = p.PanelOpen || (!p.SharedPanelLayout && p.PanelOf == "")
	a.PanelWidth = max(p.PanelWidth, PanelMin)
	a.panelAutoWidth = PanelMin
	a.panelResized = a.PanelWidth != PanelMin
}

func (a *App) usesPluginPanelWidth() bool {
	if a.panels.sharedLayout && a.Page == ConversationPage {
		return false
	}
	return a.workspaceDetails() || a.wideNativePanel() || a.scopedNativePanelWidth()
}
