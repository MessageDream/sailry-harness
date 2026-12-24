package live

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/client"
	"github.com/sailry/sailry-harness/internal/desktop/composer"
	"github.com/sailry/sailry-harness/internal/desktop/preferences"
	"github.com/sailry/sailry-harness/internal/desktop/shell"
)

func TestWindowServicesBindComposerDictation(t *testing.T) {
	controller := client.New(&conversationTestTransport{snapshot: conversationDefaultsSnapshot()})
	if err := controller.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controller.Close() })

	t.Run("returns nil when dictation is not registered", func(t *testing.T) {
		assembly := shell.Assembly{}
		assembly.SetComposerEndControl(composer.EndControl{
			ID:     composer.VoiceChatID,
			Render: func(*ui.Context, composer.ControlContext) {},
		})
		r, err := NewWithAssembly(t.Context(), controller, preferences.Open(filepath.Join(t.TempDir(), "prefs.json")), assembly)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.workers.Wait(); _ = r.Close() })

		host := &windowViewHost{runtime: r}
		state := composer.New("model")
		ctx := &composer.Context{}
		if fn := host.bindComposerDictation(nil, state, ctx); fn != nil {
			t.Fatal("expected nil handler when DictationID is not registered")
		}
		if len(ctx.EndControls) != 0 {
			t.Fatalf("expected no end controls copied, got %+v", ctx.EndControls)
		}
	})

	t.Run("copies only dictation control and deduplicates", func(t *testing.T) {
		assembly := shell.Assembly{}
		assembly.SetComposerEndControl(composer.EndControl{
			ID:     composer.VoiceChatID,
			Render: func(*ui.Context, composer.ControlContext) {},
		})
		assembly.SetComposerEndControl(composer.EndControl{
			ID:     composer.DictationID,
			Render: func(*ui.Context, composer.ControlContext) {},
		})
		r, err := NewWithAssembly(t.Context(), controller, preferences.Open(filepath.Join(t.TempDir(), "prefs.json")), assembly)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.workers.Wait(); _ = r.Close() })

		host := &windowViewHost{runtime: r}
		state := composer.New("model")
		ctx := &composer.Context{}
		fn := host.bindComposerDictation(nil, state, ctx)
		if fn == nil {
			t.Fatal("expected non-nil dictation handler")
		}
		if len(ctx.EndControls) != 1 || ctx.EndControls[0].ID != composer.DictationID {
			t.Fatalf("expected only DictationID end control, got %+v", ctx.EndControls)
		}
		// Calling again must not duplicate the control.
		if fn2 := host.bindComposerDictation(nil, state, ctx); fn2 == nil {
			t.Fatal("expected non-nil dictation handler on second bind")
		}
		if len(ctx.EndControls) != 1 {
			t.Fatalf("expected deduplicated end controls, got %d", len(ctx.EndControls))
		}
		// Standalone composers reject continuous voice chat commands cleanly.
		var dict composer.Dictation
		fn(&dict, int(composer.StartVoiceChat))
		if dict.Phase != composer.Idle {
			t.Fatalf("expected StartVoiceChat ignored, got phase %v", dict.Phase)
		}
	})
}
