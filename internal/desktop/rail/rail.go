// Package rail renders a message navigation tick rail with optional message filtering.
package rail

import (
	"math"
	"strconv"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/i18n"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
)

// Layout metrics shared by transcripts and custom message feeds.
const (
	RailWidth  = 50
	RailHeader = 44
	MinWidth   = theme.ContentWidth + 2*RailWidth

	TrackPad   = 12 // the rail's left padding, before its track
	tickSlot   = 10 // a tick's share of the track at most
	tickHit    = 4  // the hit margin around a tick
	TickInset  = 2
	TickHeight = 2.5
	tickReach  = 10  // how far from the hover ticks still widen visibly
	previewW   = 280 // the hovered tick's preview
)

const (
	trackPad   = TrackPad
	tickInset  = TickInset
	tickHeight = TickHeight
)

// Entry is one searchable row returned by Source.FilterEntries.
type Entry struct {
	Row         int
	Position    int
	SubID       string
	Text        string
	Subtitle    string
	Attachments int
}

// Source binds a virtualized message feed to a navigation rail.
type Source struct {
	Count         func() int
	TickTitle     func(i int) string
	FilterEntries func(query string) []Entry
	Visible       func() (first, last int)
	AtEnd         func() bool
	Revision      func() uint64
	ScrollY       func() float32
	Aside         func() float32
	MinWidth      float32
	Navigate      func(row int, subID string)

	RailLabel   string
	FilterLabel string
	EmptyLabel  string
}

func (s Source) count() int {
	if s.Count == nil {
		return 0
	}
	return s.Count()
}

func (s Source) minWidth() float32 {
	if s.MinWidth > 0 {
		return s.MinWidth
	}
	return MinWidth
}

func (s Source) aside() float32 {
	if s.Aside == nil {
		return 0
	}
	return s.Aside()
}

func (s Source) revision() uint64 {
	if s.Revision == nil {
		return 0
	}
	return s.Revision()
}

func (s Source) scrollY() float32 {
	if s.ScrollY == nil {
		return 0
	}
	return s.ScrollY()
}

// State owns one navigation rail overlay's ephemeral hover, drag, and paint state.
type State struct {
	c   *ui.Context
	src Source
	box ui.Element

	hover  int
	drag   bool
	went   int
	active int
	width  float32
	height float32
	tick   st.Color
	muted  st.Color

	value   string
	valueOf [2]int

	paint func(*ui.Painter, ui.Rect)
	hit   func(x, y float32, r ui.Rect) bool
	build func()
}

// New allocates a navigation rail state.
func New() *State {
	return &State{hover: -1, went: -1}
}

// Clear drops UI and source references when the hosting feed unmounts.
func (u *State) Clear() {
	if u == nil {
		return
	}
	u.c = nil
	u.src = Source{}
}

func (u *State) wide() bool { return u.width >= u.src.minWidth() }

// View mounts the rail overlay over its parent pane (placed after the list and composer).
func (u *State) View(c *ui.Context, src Source) {
	if u.paint == nil {
		u.paint, u.hit, u.build, u.went = u.draw, u.hits, u.children, -1
	}
	u.c, u.src = c, src
	aside := src.aside()
	u.box = ui.Box().Key("navigation").Style(st.Position(st.Absolute), st.Left(0), st.Top(0), st.Right(aside), st.Bottom(0)).PassThrough(true)
	u.box.Draw(u.paint).Children(u.build)

	type ticks struct {
		count, current int
		tick, muted    st.Color
	}
	ui.Watch(func() ticks {
		u.src.revision()
		u.src.scrollY()
		p := theme.Of(c)
		return ticks{u.src.count(), u.current(), p.Foreground, p.MutedForeground}
	}, func(t, _ ticks) {
		u.tick, u.muted = t.tick, t.muted
		u.box.Repaint()
	})
}

func (u *State) children() {
	c := u.c
	size := u.box.Size()
	ui.Show(func() bool {
		minW := u.src.minWidth()
		w := size.Get().Width
		return w >= minW || w == 0 && c.Size().Get().Width >= minW
	}, func() {
		hover := ui.NewSignal(-1)
		filterOpen := ui.NewSignal(false)
		railLabel := func() string {
			if u.src.RailLabel != "" {
				return u.src.RailLabel
			}
			return i18n.T(c, "chat_navigation")
		}
		rail := ui.Box().Key("rail").Style(st.Position(st.Absolute), st.Left(0), st.Top(RailHeader), st.Bottom(0), st.Width(RailWidth)).HitTest(u.hit).Role(ui.RoleSlider).Label(railLabel).Focusable()
		rail.Value(func() string {
			u.src.revision()
			u.src.scrollY()
			n := u.src.count()
			return u.valueText(min(u.current(), n-1)+1, n)
		})
		move := func(i int) {
			if u.hover != i || hover.Peek() != i {
				u.hover = i
				hover.Set(i)
				u.box.Repaint()
			}
		}
		rail.OnHover(func(in bool) {
			if !in && !u.drag {
				move(-1)
			}
		}).OnPointerMove(func(x, y float32) {
			if !u.drag {
				move(u.at(x, y, u.src.count()))
			}
		})
		rail.OnPointer(func(e ui.PointerEvent) {
			if e.Button != 0 {
				return
			}
			switch e.Kind {
			case ui.PointerPress:
				u.drag = true
				rail.Focus()
			case ui.PointerRelease, ui.PointerCancel:
				u.drag = false
				u.went = -1
				return
			}
			if u.drag {
				i := indexAt(e.Y, u.height, u.src.count())
				move(i)
				if u.went != i {
					u.went = i
					u.navigate(i, "")
				}
			}
		})
		rail.OnKey(func(e ui.KeyEvent) bool {
			if e.Mods != 0 {
				return false
			}
			last := u.src.count() - 1
			if last < 0 {
				return false
			}
			switch e.Key {
			case ui.KeyUp:
				u.navigate(max(u.active-1, 0), "")
			case ui.KeyDown:
				u.navigate(min(u.active+1, last), "")
			case ui.KeyHome:
				u.navigate(0, "")
			case ui.KeyEnd:
				u.navigate(last, "")
			default:
				return false
			}
			return true
		})

		type preview struct {
			title string
			top   float32
		}
		tick := ui.NewMemo(func() preview {
			i := hover.Get()
			if i < 0 || filterOpen.Get() || kit.TipsHidden(c) {
				return preview{}
			}
			u.src.revision()
			n := u.src.count()
			if i >= n {
				return preview{}
			}
			return preview{u.title(i), RailHeader + tickY(max(0, size.Get().Height-RailHeader), n, i)}
		})
		ui.Show(func() bool { return tick.Get().title != "" }, func() {
			anchor := ui.Box().Key("tick").Style(st.Position(st.Absolute), st.Left(trackPad), st.Dynamic(func() st.Attr {
				return st.Top(tick.Get().top)
			}), st.Width(RailWidth-trackPad), st.Height(0)).PassThrough(true)
			kit.Attach(anchor, kit.Right, 8, func(tip ui.Element) {
				kit.Floating(c, tip).Style(st.Dynamic(func() st.Attr {
					t := c.Theme()
					return st.Of(st.Radius(theme.Of(c).Radius), st.Width(previewW+2*t.Space(2)), st.Padding(t.Space(1.25), t.Space(2)), st.FontSize(t.FontSize))
				})).Children(func() { ui.Text(func() string { return tick.Get().title }) })
			})
		})
		if u.src.FilterEntries != nil {
			u.messageFilter(c, size, filterOpen)
		}
	})
}

func (u *State) valueText(i, n int) string {
	if u.valueOf != [2]int{i, n} {
		u.value, u.valueOf = strconv.Itoa(i)+"/"+strconv.Itoa(n), [2]int{i, n}
	}
	return u.value
}

func (u *State) navigate(row int, subID string) {
	if row < 0 || row >= u.src.count() {
		return
	}
	u.active = row
	if u.src.Navigate != nil {
		u.src.Navigate(row, subID)
	}
}

func (u *State) current() int {
	n := u.src.count()
	if n == 0 {
		return -1
	}
	if u.src.AtEnd != nil && u.src.AtEnd() {
		return n - 1
	}
	if u.src.Visible != nil {
		if first, last := u.src.Visible(); last >= first {
			return min(max(first, 0), n-1)
		}
	}
	return min(u.active, n-1)
}

func (u *State) draw(pt *ui.Painter, r ui.Rect) {
	u.width, u.height = r.W, max(0, r.H-RailHeader)
	r.Y += RailHeader
	r.H = u.height
	n := u.src.count()
	if !u.wide() || n == 0 || r.H == 0 {
		return
	}
	cur := u.current()
	u.active = cur
	x := r.X + trackPad + tickInset
	spacing := min(r.H, float32(n)*tickSlot) / float32(n)
	var band st.Color
	if spacing < tickHeight {
		band = u.muted.Alpha(float32(1 - math.Pow(1-0.32, float64(tickHeight/spacing))))
	}
	for i := 0; i < n; {
		near := u.hover >= 0 && i-u.hover <= tickReach && u.hover-i <= tickReach
		if band.A != 0 && i != cur && !near {
			to := n
			if cur > i {
				to = min(to, cur)
			}
			if start := u.hover - tickReach; start > i {
				to = min(to, start)
			}
			y := r.Y + tickY(r.H, n, i)
			pt.Fill(ui.Rect{X: x, Y: y, W: 5, H: r.Y + tickY(r.H, n, to-1) + tickHeight - y}, band, 0)
			i = to
			continue
		}
		s := strength(i, u.hover)
		col := u.tick
		if i != cur {
			col = u.muted.Alpha(0.32 + s*0.46)
		}
		pt.Fill(ui.Rect{X: x, Y: r.Y + tickY(r.H, n, i), W: 5 + 25*s, H: tickHeight}, col, 0)
		i++
	}
}

func (u *State) hits(x, y float32, r ui.Rect) bool {
	return u.wide() && u.at(x-r.X, y-r.Y, u.src.count()) >= 0
}

func (u *State) at(x, y float32, n int) int {
	h := u.height
	if n == 0 || h <= 0 || x < trackPad || x > RailWidth || y < 0 || y > h {
		return -1
	}
	i := indexAt(y, h, n)
	dx := x - trackPad - tickInset
	dy := y - tickY(h, n, i)
	w := 5 + 25*strength(i, u.hover)
	if dx < -tickHit || dx > w+tickHit || abs(dy) > min(h/float32(n), tickSlot)/2+1e-3 {
		return -1
	}
	return i
}

func (u *State) title(i int) string {
	if u.src.TickTitle != nil {
		if t := u.src.TickTitle(i); t != "" {
			return t
		}
	}
	return i18n.T(u.c, "chat_new")
}

func indexAt(y, h float32, n int) int {
	if n == 0 || h <= 0 {
		return 0
	}
	extent := min(h, float32(n)*tickSlot)
	i := int(max(0, float32(math.Floor(float64((y-(h-extent)/2)/extent*float32(n))))))
	return min(i, n-1)
}

// TickY returns the top offset of tick i on a track h tall.
func TickY(h float32, n, i int) float32 {
	return tickY(h, n, i)
}

func tickY(h float32, n, i int) float32 {
	extent := min(h, float32(n)*tickSlot)
	return (h-extent)/2 + extent*(float32(i)+0.5)/float32(max(n, 1))
}

func strength(i, hover int) float32 {
	if hover < 0 {
		return 0
	}
	d := float64(i - hover)
	return float32(math.Exp(-d * d / 12))
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
