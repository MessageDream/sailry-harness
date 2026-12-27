package panel

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/conversation"
	"github.com/sailry/sailry-harness/internal/desktop/fileview"
	"github.com/sailry/sailry-harness/internal/desktop/i18n"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
)

func TestFilePreviewSplitFollowsMountedResource(t *testing.T) {
	const first, second, doc = "notes/first.md", "notes/second.txt", "docs/brief.docx"
	const label = "Open beside"
	pr := editorFixture(first, "# First")
	pr.SetFile(second, "Second")
	s := NewSample(pr.Data)
	s.Sync(pr)
	s.Show(Tab{Kind: Files, ID: first})
	bound := ui.NewSignal(true)
	var opened string
	tt := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply(c, "", theme.Dark)
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			ui.DynamicOn(bound.Get, func(enabled bool) {
				if enabled {
					BindFilePreviewSplit(c, label, func(path string) { opened = path })
				}
				RenderFilePanelResource(c, s, s.Active, func(_ *Project, _ *ui.Context, _ bool, _ func(string)) {
					ui.Box().Style(style.Height(120))
				})
			})
		})
	}, 330, 700)
	defer tt.Close()
	defer uitest.CheckSignals(t, tt)
	tt.SetLocale("en")
	for _, path := range []string{first, second, doc} {
		if path == doc {
			pr.ShowFilePreview(doc, func(c *ui.Context, view *fileview.View, stacked bool) {
				cb := fileview.Callbacks{Split: view.Split}
				if stacked {
					cb.PopOut = func() {}
				}
				ui.Row().Children(func() { fileview.Tools(c, conversation.File{Path: doc}, cb) })
			}, func() {})
		}
		s.Show(Tab{Kind: Files, ID: path})
		for _, width := range []float32{330, 920} {
			tt.Resize(width, 700)
			for range 4 {
				tt.Frame()
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || btn.Bounds.W < 28 {
				t.Fatalf("%s at %v missing split button: %v", path, width, btn.Bounds)
			}
			if width == 330 {
				pop, ok := tt.AccessByRole(ui.RoleButton, i18n.In("en", "artifact_preview"))
				if !ok || pop.Bounds.X < btn.Bounds.X+btn.Bounds.W {
					t.Fatalf("%s split %v should precede popout %v", path, btn.Bounds, pop.Bounds)
				}
			}
			opened = ""
			if err := tt.Click(label); err != nil || opened != path {
				t.Fatalf("click %s at %v opened %q: %v", path, width, opened, err)
			}
		}
	}
	bound.Set(false)
	tt.Resize(330, 700)
	for range 4 {
		tt.Frame()
	}
	if _, ok := tt.AccessNamed(label); ok {
		t.Fatal("unbound resource retained split button")
	}
}

func TestFilePreviewSplitIsLocalToOneMount(t *testing.T) {
	const label, path = "Open beside", "src/example.go"
	pr := editorFixture(path, "package example")
	s := NewSample(pr.Data)
	s.Sync(pr)
	s.Show(Tab{Kind: Files, ID: path})
	tt := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply(c, "", theme.Light)
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			BindFilePreviewSplit(c, label, func(string) {})
			RenderFilePanelResource(c, s, s.Active, nil)
			ui.Column().Key("other").Style(style.Grow(1)).Children(func() {
				pr.FileEditor(c, path, false)
			})
		})
	}, 850, 800)
	defer tt.Close()
	defer uitest.CheckSignals(t, tt)
	for range 4 {
		tt.Frame()
	}
	var count int
	for _, control := range tt.AccessAll() {
		if control.Role == ui.RoleButton && control.Name == label {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("got %d split actions, want only the bound preview", count)
	}
}
