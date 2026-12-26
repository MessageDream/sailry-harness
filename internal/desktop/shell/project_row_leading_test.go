package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/uitest"
	"github.com/sailry/sailry-harness/internal/desktop/viewmodel"
)

func TestNativeProjectRowLeadingAndFallback(t *testing.T) {
	const route Page = "fixture/leading"
	projectA := &viewmodel.Project{ID: "p-a", Host: "host", Name: "Alpha"}
	projectB := &viewmodel.Project{ID: "p-b", Host: "host", Name: "Beta"}
	page := NativePage{
		Page:     route,
		HideRail: true,
		Feature:  Feature{ID: string(route)},
		BindWindow: func(WindowContext) WindowBinding {
			return WindowBinding{
				Render: func(*ui.Context) {},
				ProjectRowLeading: func(_ *ui.Context, p *viewmodel.Project) bool {
					if p.ID == "p-a" {
						ui.Text("LEAD:" + p.Name)
						return true
					}
					return false
				},
			}
		},
	}
	a := NewLive(&viewmodel.Data{Workspace: &viewmodel.Workspace{}, Projects: []*viewmodel.Project{projectA, projectB}}, page)
	a.BindWindow(t.Context())
	tt := uitest.New(a.View, 1280, 820, 1, "en", opaque)
	t.Cleanup(tt.Close)
	still(tt)
	if !tt.HasText("LEAD:Alpha") {
		t.Fatalf("expected custom leading artwork for Alpha, texts=%q", tt.Texts())
	}
	if tt.HasText("LEAD:Beta") {
		t.Fatalf("did not expect custom leading artwork for Beta when returning false")
	}
}
