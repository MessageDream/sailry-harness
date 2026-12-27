package panel

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// DetachedBrowser shares the window's tab allocator and native browser, but
// keeps the address field and its lifetime independent of the panel strip.
func (s *State) DetachedBrowser() (Tab, func(*ui.Context), func()) {
	resource, ok := s.resource(Browser)
	if !ok || !resource.Numbered || resource.Render == nil || resource.Release == nil ||
		!s.Live || s.BrowserActions == nil || !s.Offers(Browser) {
		return Tab{}, nil, nil
	}
	actions := *s.BrowserActions
	if actions.Available == nil || !actions.Available() {
		return Tab{}, nil, nil
	}
	actions.Pick = nil // Selection requires a conversation composer.
	s.pages++
	tab := Tab{Kind: Browser, ID: strconv.Itoa(s.pages)}
	state := &State{Live: true, BrowserActions: &actions, Active: tab}
	return tab, func(c *ui.Context) {
		if actions.Available() {
			resource.Render(c, state, tab)
		}
	}, func() { resource.Release(state, tab, TabRemoved) }
}
