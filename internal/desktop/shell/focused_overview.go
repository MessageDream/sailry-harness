package shell

// OverviewHost identifies the publisher, including an unfocused sibling in
// the visible split. ShowsPanelHost still gates display and panel actions.
func (a *App) OverviewHost(scope string) PanelHost {
	host := a.CapturePanelHost(scope)
	if host.key != "" || scope == "" || !a.panels.focusedOnly || a.Page != ConversationPage {
		return host
	}
	for _, t := range a.panes.Members(a.panes.Active) {
		if owner := a.panePanelHost(t); owner.key != "" {
			if owner.key == scope || owner.key == "page/"+string(owner.page)+"#"+scope {
				return owner
			}
		} else if ownerKey(t) == scope {
			return PanelHost{page: ConversationPage, key: scope}
		}
	}
	return PanelHost{}
}
