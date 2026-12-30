package rail_test

import (
	"fmt"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/rail"
)

func TestRailNavigatesAndFiltersWithSubtitles(t *testing.T) {
	items := make([]struct{ sender, text string }, 40)
	for i := range items {
		items[i].sender = "Alice"
		items[i].text = fmt.Sprintf("Message %d", i)
	}
	items[12].sender = "Reviewer"
	items[12].text = "Special target note"

	rev := ui.NewSignal(uint64(1))
	visible := 0
	var navRow int
	var navSub string
	navCalls := 0

	state := rail.New()
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Box().Style(st.Size(st.Fill)).Children(func() {
			state.View(c, rail.Source{
				Count:     func() int { return len(items) },
				TickTitle: func(i int) string { return items[i].sender + ": " + items[i].text },
				FilterEntries: func(q string) []rail.Entry {
					q = strings.ToLower(strings.TrimSpace(q))
					var out []rail.Entry
					for i, it := range items {
						hay := strings.ToLower(it.sender + " " + it.text)
						if q == "" || strings.Contains(hay, q) {
							out = append(out, rail.Entry{
								Row:      i,
								Position: len(out),
								SubID:    fmt.Sprintf("sub-%d", i),
								Text:     it.text,
								Subtitle: it.sender,
							})
						}
					}
					return out
				},
				Visible:     func() (int, int) { return visible, visible },
				AtEnd:       func() bool { return false },
				Revision:    rev.Get,
				ScrollY:     func() float32 { return 0 },
				RailLabel:   "Feed navigation",
				FilterLabel: "Filter feed",
				EmptyLabel:  "No matches",
				Navigate: func(row int, subID string) {
					navRow = row
					navSub = subID
					visible = row
					navCalls++
				},
			})
		})
	}, 1200, 640)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	slider, ok := tt.AccessByRole(ui.RoleSlider, "Feed navigation")
	if !ok || slider.Value != "1/40" {
		t.Fatalf("expected slider 1/40, got ok=%v value=%q", ok, slider.Value)
	}
	toggle, ok := tt.AccessByRole(ui.RoleButton, "Filter feed")
	if !ok {
		t.Fatal("missing filter toggle button")
	}
	tt.ClickAt(toggle.Bounds.Center())
	tt.Frame()
	tt.Type("special target")
	tt.Frame()
	if !tt.HasText("Reviewer") || !tt.HasText("Special target note") {
		t.Fatal("expected matching subtitle and message text")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if navCalls != 1 || navRow != 12 || navSub != "sub-12" {
		t.Fatalf("unexpected navigate call: count=%d row=%d sub=%q", navCalls, navRow, navSub)
	}
}
