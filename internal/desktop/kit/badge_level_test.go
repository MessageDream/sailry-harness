package kit

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
)

func TestBadgeAndTagOpticalPadding(t *testing.T) {
	cases := []struct {
		name string
		text string
		size float32
		padY float32
	}{
		{name: "numeric count", text: "4", size: CountFont, padY: 1},
		{name: "cjk label", text: "默认", size: BadgeFont, padY: 2},
		{name: "latin label", text: "Active", size: BadgeFont, padY: 2},
		{name: "empty", text: "", size: BadgeFont, padY: 2},
	}

	tt := uitest.Fast(func(c *ui.Context) {
		ui.Row().Style(style.Gap(8)).Children(func() {
			Tag(c, "4")
			Badge(c, "默认", Info)
			Badge(c, "Active", Positive)
			Badge(c, "", Neutral)
		})
		for _, tc := range cases {
			layout := c.ShapeText(tc.text, style.FontSize(tc.size), 0)
			top, bot := badgeOpticalPadding(c, tc.size, tc.padY, tc.text)
			if top < 0 || bot < 0 {
				t.Errorf("%s: negative padding top=%v bot=%v", tc.name, top, bot)
			}
			if layout != nil && len(layout.Lines) > 0 {
				line := layout.Lines[0]
				shift := (line.Baseline - line.Height/2) - (capHeight * tc.size / 2)
				if shift > 0.25 && top > bot {
					t.Errorf("%s: expected top <= bot for low baseline (shift=%v), got top=%v bot=%v", tc.name, shift, top, bot)
				}
				t.Logf("%s (%q size=%.0f padY=%.0f): lineH=%.2f baseline=%.2f shift=%.2f -> top=%.1f bot=%.1f",
					tc.name, tc.text, tc.size, tc.padY, line.Height, line.Baseline, shift, top, bot)
			} else {
				if top != tc.padY || bot != tc.padY {
					t.Errorf("%s: expected fallback padding %v, got top=%v bot=%v", tc.name, tc.padY, top, bot)
				}
				t.Logf("%s (%q): empty layout -> top=%.1f bot=%.1f", tc.name, tc.text, top, bot)
			}
		}
	}, 400, 100, "")
	t.Cleanup(tt.Close)
	tt.Frame()
}
