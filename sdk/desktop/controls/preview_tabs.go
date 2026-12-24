package controls

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
)

// StripTabHeight is the height of a strip's tab.
const StripTabHeight = kit.StripTabHeight

// StripGap is the room on each side of a strip's divider.
const StripGap = kit.StripGap

// StripTab is the button of a tab in a strip of closable tabs.
func StripTab(c *ui.Context, key any, label string, active bool, width float32) (ui.Element, ui.Reader[bool]) {
	return kit.StripTab(c, key, label, active, width)
}

// StripTabBody fills a StripTab with its icon, label, optional busy indicator, and close button.
func StripTabBody(c *ui.Context, b ui.Element, icon *ui.SVG, label string, active bool, hovered ui.Reader[bool], busy bool, closeLabel string, close func()) ui.Element {
	return kit.StripTabBody(c, b, icon, label, active, hovered, busy, closeLabel, close)
}

// StripDivider is the short vertical divider between strip tabs.
func StripDivider(c *ui.Context, key any) {
	kit.StripDivider(c, key)
}

// Copied shows the transient copied confirmation feedback.
func Copied(c *ui.Context) {
	kit.Copied(c)
}

type ImageVariant = kit.ImageVariant
type ImageProps = kit.ImageProps

const (
	ImageFilled     = kit.ImageFilled
	ImageOutlined   = kit.ImageOutlined
	ImageBorderless = kit.ImageBorderless
)

// Image renders an image source inside a rounded frame.
func Image(c *ui.Context, src ui.ImageSource, p ImageProps) ui.Element {
	return kit.Image(c, src, p)
}
