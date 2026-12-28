package controls

import (
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
	"github.com/sailry/sailry-harness/internal/desktop/markdown"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
)

// ContentWidth is shared by the native transcript and composer.
const ContentWidth = theme.ContentWidth

// MessageTextSize follows the window's conversation text preference.
func MessageTextSize(c *ui.Context) float32 { return kit.MessageTextSize(c) }

// MessageMarkdown uses the native chat theme at the selected message size.
// Call within a reactive body to follow preference and theme changes.
func MessageMarkdown(c *ui.Context, src string) ui.Element {
	base := *kit.MarkdownTheme(c, kit.Chat)
	base.FontSize = kit.MessageTextSize(c)
	return kit.Markdown(c, src, MarkdownProps{
		Variant: kit.Chat,
		Options: &markdown.Options{Theme: &base},
	}).Element
}
