package sidebar

import (
	"cmp"
	"slices"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
)

const groupMin = 32 + kit.SidebarParentHeight + kit.SidebarRowGap

type groupView struct {
	element ui.Element
	height  *ui.Signal[float32]
}

func (s *State) sizeGroup(c *ui.Context, key string, group ui.Element) {
	if s.groups == nil {
		s.groups = map[string]groupView{}
	}
	height := ui.NewSignal(s.GroupHeights[key])
	s.groups[key] = groupView{group, height}
	ui.OnCleanup(func() {
		if s.groups[key].height == height {
			delete(s.groups, key)
		}
	})
	open := s.opened(key)
	if key == "projects" {
		// The final group absorbs free space and window size changes.
		group.Style(st.Basis(0), st.When(open, st.MinHeight(groupMin)))
		return
	}
	group.Style(st.Dynamic(func() st.Attr {
		if open.Get() && height.Get() >= groupMin {
			return st.Height(height.Get())
		}
		return st.MaxHeight(st.Percent(45))
	}))
	ui.Box().Key("divider/"+key).Style(st.Height(12), st.Shrink(0), st.MarginX(12), st.Justify(st.Center)).Children(func() {
		ui.Box().Style(st.Height(1), st.Background(func() st.Color { return theme.Of(c).WorkspaceBorder() })).PassThrough(true)
		kit.DockHandle(c, true, func() float32 { return 12 }, 0, func() bool { return !open.Get() }, func(delta float32) bool { return s.resizeGroup(key, delta) }, []func(){s.changed}).Style(st.Position(st.Absolute), st.Top(0), st.Left(0), st.Right(0))
	})
}

// Borrow from the next expanded group first. At its minimum the drag
// continues into the following group, keeping all disclosures reachable.
func (s *State) resizeGroup(key string, delta float32) bool {
	g := s.groups[key]
	_, y := g.element.LocalToWindow(0, 0)
	type item struct {
		key  string
		y, h float32
	}
	var below []item
	for k, v := range s.groups {
		_, top := v.element.LocalToWindow(0, 0)
		if top > y && s.expanded(k) {
			below = append(below, item{k, top, v.element.LayoutBounds().H})
		}
	}
	slices.SortFunc(below, func(a, b item) int { return cmp.Compare(a.y, b.y) })
	if len(below) == 0 {
		return false
	}
	set := func(k string, h float32) {
		if k == "projects" {
			return
		}
		if s.GroupHeights == nil {
			s.GroupHeights = map[string]float32{}
		}
		s.GroupHeights[k] = h
		s.groups[k].height.Set(h)
	}
	start := g.element.LayoutBounds().H
	left := max(delta, groupMin-start)
	delta = left
	for _, v := range below {
		take := min(left, max(0, v.h-groupMin))
		if take != 0 {
			set(v.key, v.h-take)
			left -= take
		}
		if left == 0 {
			break
		}
	}
	if left == delta {
		return false
	}
	set(key, start+delta-left)
	return true
}
