package conversation

import (
	"strings"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/i18n"
	"github.com/sailry/sailry-harness/internal/desktop/rail"
)

// Layout metrics kept as aliases for conversation tests and layout helpers.
const (
	railWidth  = rail.RailWidth
	railHeader = rail.RailHeader
	railMin    = rail.MinWidth
	trackPad   = rail.TrackPad
	tickInset  = rail.TickInset
	tickHeight = rail.TickHeight
)

func tickY(h float32, n, i int) float32 { return rail.TickY(h, n, i) }

// navigation adapts a transcriptList to the shared desktop rail package.
type navigation struct {
	c          *ui.Context
	transcript *transcriptList
	state      *rail.State
}

// view builds the shared rail over the pane, after the transcript and composer.
func (u *navigation) view(c *ui.Context, l *transcriptList) {
	if u.state == nil {
		u.state = rail.New()
	}
	u.c, u.transcript = c, l
	aside := l.frame.aside
	u.state.View(c, rail.Source{
		Count:     func() int { return len(u.turns()) },
		TickTitle: u.title,
		FilterEntries: func(query string) []rail.Entry {
			return navigationMessages(u.turns(), query)
		},
		Visible:  func() (int, int) { return u.transcript.layout.Visible() },
		AtEnd:    func() bool { return u.transcript.layout.AtEnd() },
		Revision: func() uint64 { return l.mount.revision.Get() },
		ScrollY:  func() float32 { return l.scroll.Y() },
		Aside:    func() float32 { return aside },
		MinWidth: railMin,
		Navigate: func(row int, subID string) {
			u.navigate(row)
			if subID != "" && u.transcript != nil && u.transcript.mount != nil {
				u.transcript.mount.navigationInput.Set(subID)
			}
		},
	})
}

func (u *navigation) clear() {
	u.c, u.transcript = nil, nil
	if u.state != nil {
		u.state.Clear()
	}
}

func (u *navigation) turns() []Turn {
	if u.transcript == nil {
		return nil
	}
	return u.transcript.frame.turns
}

func (u *navigation) navigate(i int) {
	if i < 0 || i >= len(u.turns()) {
		return
	}
	u.transcript.cancelLatest()
	u.transcript.layout.ScrollTo(i, st.Start)
}

func (u *navigation) title(i int) string {
	text := u.turns()[i].User
	for text != "" {
		line, rest, _ := strings.Cut(text, "\n")
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
		text = rest
	}
	return i18n.T(u.c, "chat_new")
}
