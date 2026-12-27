package panel

// CollapseFilePreview returns to the tree after the host has opened a copy.
// Keep edited and pinned documents available without a save/discard prompt.
func (s *State) CollapseFilePreview(path string) {
	tab := s.Active
	if tab.Kind != Files || path == "" || tab.ID != path {
		return
	}
	pr := s.projectOf(tab)
	if pr == nil {
		return
	}
	if item := pr.Files.items[path]; item != nil {
		pr.syncDocument(path, item)
	}
	s.Show(Tab{Kind: Files, Owner: tab.Owner})
	if s.Active.Kind != Files || s.Active.ID != "" {
		return
	}
	if s.passes(tab) {
		item := pr.Files.items[path]
		if item == nil || !item.dirty && (item.document == nil || !item.document.saving && !item.document.pendingEdit) {
			s.Close(tab)
		}
	}
	// Sync would otherwise immediately replace the tree with the last file.
	pr.Files.file = ""
}
