package controls_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
	"github.com/sailry/sailry-harness/sdk/desktop/controls"
)

func TestMessageTypographyFollowsWindowPreference(t *testing.T) {
	size := ui.NewSignal(uint8(14))
	tt := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply(c, "", theme.System)
		ui.Watch(size.Get, func(next, _ uint8) {
			kit.SetPreferences(c, kit.Preferences{MessageTextSize: next})
		})
		ui.Dynamic(func() {
			if got := controls.MessageTextSize(c); got != float32(size.Get()) {
				t.Fatalf("message size = %v, want %v", got, size.Get())
			}
			controls.MessageMarkdown(c, "Typography sample")
			if got := kit.MarkdownTheme(c, kit.Chat).FontSize; got != 14 {
				t.Fatalf("shared Markdown theme was modified: %v", got)
			}
		})
	}, 500, 250)
	t.Cleanup(tt.Close)
	tt.Frame()
	small, ok := tt.Find("Typography sample")
	if !ok {
		t.Fatal("missing message")
	}
	size.Set(18)
	tt.Frame()
	large, ok := tt.Find("Typography sample")
	if !ok || large.H <= small.H {
		t.Fatalf("message did not grow with its preference: small=%+v large=%+v", small, large)
	}
	tt.SetDark(true)
	tt.Frame()
	if !tt.HasText("Typography sample") {
		t.Fatal("theme change removed the message")
	}
}
