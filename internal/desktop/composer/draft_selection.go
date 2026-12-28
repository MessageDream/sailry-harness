package composer

// ObserveDraftSelection lets host controls track the intended destination
// without replacing the native editor or subscribing to streaming updates.
func (s *State) ObserveDraftSelection() (model, draft string, hasInput bool) {
	s.observe(ToolbarPart)
	s.observe(DraftPart)
	s.observe(AttachmentsPart)
	s.observe(ReferencesPart)
	return s.Model, s.Draft, s.hasInput()
}
