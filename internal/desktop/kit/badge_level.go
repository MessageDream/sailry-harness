package kit

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
)

func badgeOpticalPadding(c *ui.Context, size, padY float32, text string) (top, bot float32) {
	layout := c.ShapeText(text, s.FontSize(size), 0)
	if layout == nil || len(layout.Lines) == 0 {
		return padY, padY
	}
	line := layout.Lines[0]
	// Positive shift means the cap/ideograph visual center sits below the line-box midpoint.
	shift := (line.Baseline - line.Height/2) - (capHeight * size / 2)
	top = float32(math.Round(float64(max(padY-shift, 0))*2) / 2)
	bot = float32(math.Round(float64(max(padY+shift, 0))*2) / 2)
	return top, bot
}

func badgePadding(c *ui.Context, size, padY, padX float32, text string) s.Attr {
	return s.Dynamic(func() s.Attr {
		_ = c.Theme()
		_ = c.Locale()
		top, bot := badgeOpticalPadding(c, size, padY, text)
		return s.Padding(top, padX, bot, padX)
	})
}

func badgeElement(c *ui.Context, text string, tone Tone, fontSize, padY, padX float32, extra ...s.Attr) ui.Element {
	attrs := make([]s.Attr, 0, len(extra)+5)
	attrs = append(attrs,
		s.FontSize(fontSize),
		s.SingleLine(true),
		badgePadding(c, fontSize, padY, padX, text),
		s.Radius(999),
		s.Dynamic(func() s.Attr { return badgeColors(tone.color(theme.Of(c))) }),
	)
	attrs = append(attrs, extra...)
	return ui.Text(text).Style(attrs...)
}
