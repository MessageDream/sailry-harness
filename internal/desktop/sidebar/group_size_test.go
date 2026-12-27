package sidebar

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/viewmodel"
)

func TestResizeGroupByPointer(t *testing.T) {
	s := New(&viewmodel.Data{}, "")
	var rows []SectionRow
	for i := range 12 {
		rows = append(rows, SectionRow{Key: fmt.Sprint(i), Title: "Row"})
	}
	s.Sections = func(*ui.Context) []Section {
		return []Section{{Key: "one", Title: "One", Rows: rows}, {Key: "two", Title: "Two", Rows: rows}}
	}
	tt := selectionTester(s)
	defer tt.Close()
	first, second := s.groups["section/one"].element, s.groups["section/two"].element
	h, k := first.LayoutBounds().H, second.LayoutBounds().H
	x, y := first.LocalToWindow(120, h+6)
	tt.Drag(ui.Point{X: x, Y: y}, ui.Point{X: x, Y: y + 40})
	tt.Frame()
	if first.LayoutBounds().H != h+40 || second.LayoutBounds().H != k-40 || s.GroupHeights["section/one"] != h+40 {
		t.Fatalf("drag y=%v: %v/%v became %v/%v saved=%v", y, h, k, first.LayoutBounds().H, second.LayoutBounds().H, s.GroupHeights)
	}
	s.opened("section/one").Set(false)
	tt.Frame()
	if first.LayoutBounds().H > 40 {
		t.Fatal("folded section retained manual height")
	}
	s.opened("section/one").Set(true)
	tt.Frame()
	if first.LayoutBounds().H != h+40 {
		t.Fatal("expanded section lost manual height")
	}
}
