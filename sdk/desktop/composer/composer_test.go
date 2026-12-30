package composer_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/sdk/desktop/composer"
	view "github.com/sailry/sailry-harness/sdk/desktop/view"
)

func TestStandaloneComposerMentionsAndSendOrder(t *testing.T) {
	state := composer.New("room")
	var sent []composer.Message
	ctx := &composer.Context{
		Docked:                true,
		HideModeControls:      true,
		HideModelPicker:       true,
		HideDevelopment:       true,
		HideExecutionLocation: true,
		GroupMemberMentions:   true,
		ShowRosterAtRoot:      true,
		Models:                []composer.Model{{ID: "room", Name: "room"}},
		References: []composer.Reference{
			{Kind: composer.Agent, ID: "agent:lead", Label: "Lead Agent"},
			{Kind: composer.Agent, ID: "agent:reviewer", Label: "Reviewer Agent"},
			{Kind: composer.File, ID: "notes/timeline.md", Label: "notes/timeline.md"},
		},
	}
	actions := composer.BaseActions{
		OnSend: func(m composer.Message) {
			sent = append(sent, m)
		},
	}

	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			composer.View(c, state, ctx, actions)
		})
	}, 800, 320)
	t.Cleanup(tt.Close)
	tt.Frame()

	if !state.InsertMention(composer.Reference{Kind: composer.Agent, ID: "agent:lead", Label: "Lead Agent"}, true) {
		t.Fatal("failed to insert first agent mention")
	}
	if !state.InsertMention(composer.Reference{Kind: composer.Agent, ID: "agent:reviewer", Label: "Reviewer Agent"}, true) {
		t.Fatal("failed to insert second agent mention")
	}
	if !state.InsertReference(composer.Reference{Kind: composer.File, ID: "notes/timeline.md", Label: "notes/timeline.md"}) {
		t.Fatal("failed to insert file reference")
	}
	state.Draft += "please verify key dates"
	state.Focus()
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if len(sent) != 1 {
		t.Fatalf("expected 1 sent message, got %d (draft=%q)", len(sent), state.Draft)
	}
	msg := sent[0]
	if !strings.Contains(msg.Text, "please verify key dates") {
		t.Fatalf("unexpected message text: %q", msg.Text)
	}
	if len(msg.References) != 3 {
		t.Fatalf("expected 3 references (2 agents + 1 file), got %+v", msg.References)
	}
	wantIDs := []string{"agent:lead", "agent:reviewer", "notes/timeline.md"}
	for i, want := range wantIDs {
		if msg.References[i].ID != want {
			t.Fatalf("ref[%d].ID = %q, want %q (all=%+v)", i, msg.References[i].ID, want, msg.References)
		}
	}
}

func TestStandaloneComposerBindDictationAndMessageFields(t *testing.T) {
	state := composer.New("p1/model-a")
	state.Mode = composer.ModePlan
	state.Permission = composer.PermissionProjectAccess
	state.Host = "local"
	state.Project = "proj-1"
	state.Effort = 1
	var sent []composer.Message
	var dictated []composer.DictationCommand

	ctx := &composer.Context{
		Docked: true,
		Models: []composer.Model{{
			ID:            "p1/model-a",
			Name:          "Model A",
			Provider:      "Provider 1",
			Reasoning:     true,
			Efforts:       []string{"low", "high"},
			DefaultEffort: "high",
		}},
	}
	actions := composer.BaseActions{
		OnSend: func(m composer.Message) {
			sent = append(sent, m)
		},
	}
	services := view.Services{
		BindComposerDictation: func(_ *ui.Context, rawState, rawCtx any) func(any, int) {
			if rawState != state || rawCtx != ctx {
				t.Fatalf("unexpected state/ctx passed to BindComposerDictation")
			}
			c := rawCtx.(*composer.Context)
			c.EndControls = append(c.EndControls, composer.EndControl{
				ID: composer.DictationID,
				Render: func(uc *ui.Context, cc composer.ControlContext) {
					ui.ButtonBase().Key("mic").Label("Dictate").Style(s.Size(28)).OnClick(func() {
						cc.Dictate(composer.StartDictation)
					}).Children(func() { ui.Text("Mic") })
				},
			})
			return func(_ any, cmd int) {
				dictated = append(dictated, composer.DictationCommand(cmd))
			}
		},
	}

	tt := ui.NewTester(func() {
		c := ui.Current()
		ctx.EndControls = nil
		composer.BindDictation(c, services, state, ctx, &actions)
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			composer.View(c, state, ctx, actions)
		})
	}, 800, 320)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("Dictate"); err != nil {
		t.Fatalf("expected dictation control rendered: %v", err)
	}
	tt.Frame()
	if len(dictated) != 1 || dictated[0] != composer.StartDictation {
		t.Fatalf("expected StartDictation forwarded, got %+v", dictated)
	}

	state.Draft = "verify message execution fields"
	state.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(sent) != 1 {
		t.Fatalf("expected 1 sent message, got %d", len(sent))
	}
	got := sent[0]
	if got.Model != "p1/model-a" || got.Effort != "high" || got.Mode != composer.ModePlan || got.Permission != composer.PermissionProjectAccess {
		t.Fatalf("unexpected message execution fields: %+v", got)
	}
}
