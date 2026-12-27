package panel

import (
	"slices"
	"testing"
)

func TestCollapseFilePreview(t *testing.T) {
	const path = "example.txt"
	for _, mode := range []string{"clean", "edited", "pinned", "saving"} {
		t.Run(mode, func(t *testing.T) {
			pr := editorFixture(path, "initial")
			s := NewSample(pr.Data)
			s.Sync(pr)
			tab := Tab{Kind: Files, ID: path}
			s.Show(tab)
			switch mode {
			case "edited":
				pr.FileChanged(path, "draft")
			case "pinned":
				pr.keep(Files, path)
			case "saving":
				pr.SetFileStatus(path, true, false)
			}
			s.CollapseFilePreview("stale.txt")
			if s.Active != tab {
				t.Fatal("stale action changed active file")
			}
			s.CollapseFilePreview(path)
			s.Sync(pr)
			if s.Active != (Tab{Kind: Files}) || pr.closing != nil {
				t.Fatalf("expected tree without confirmation, got %+v", s.Active)
			}
			if slices.Contains(s.Tabs, tab) != (mode != "clean") {
				t.Fatalf("unexpected tabs %v", s.Tabs)
			}
			if mode == "edited" {
				s.Show(tab)
				if text, dirty := pr.FileDraft(path); !dirty || text != "draft" {
					t.Fatalf("lost draft: %q, dirty=%t", text, dirty)
				}
			}
		})
	}
}
