package live

import (
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/shell"
)

func TestResumeModuleWithNoInitialSessionSelection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var assembly shell.Assembly
		assembly.RegisterWorkspacePane(shell.WorkspacePane{
			Kind: "fixture", Icon: icons.FileText,
			Exists: func(_ *shell.App, id string) bool { return id == "one" },
			Title:  func(*shell.App, *ui.Context, string) string { return "Fixture" },
			Render: func(*shell.App, *ui.Context, string) {},
			Close:  func(*shell.App, string) {},
		})
		snapshot, _, _ := conversationLinkSnapshot(1, conversationLinkFixtureDirectory(t))
		r, _ := conversationLinkRuntime(t, assembly, snapshot)
		a := r.App
		a.EnableWorkspaceRestore()
		if !a.OpenWorkspacePane("fixture", "one") {
			t.Fatal("open fixture")
		}
		saved := a.Prefs()
		a.Sidebar.SelectOn("", "")
		a.SetPrefs(saved)
		r.ensureConversationSelection()
		if a.Sidebar.Selected != "" {
			t.Fatal("startup fallback selected an unrelated session behind the restored pane")
		}
	})
}
