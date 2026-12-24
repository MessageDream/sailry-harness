package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/sdk/desktop/composer"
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
			{Kind: composer.Agent, ID: "agent:lead", Label: "案卷主助理"},
			{Kind: composer.Agent, ID: "agent:evidence", Label: "证据核对席位"},
			{Kind: composer.File, ID: "证据/时间线.md", Label: "证据/时间线.md"},
		},
	}
	actions := composer.BaseActions{
		OnSend: func(m composer.Message) {
			sent = append(sent, m)
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			composer.View(c, state, ctx, actions)
		})
	}, 800, 320)
	tt.Frame()

	if !state.InsertMention(composer.Reference{Kind: composer.Agent, ID: "agent:lead", Label: "案卷主助理"}, true) {
		t.Fatal("failed to insert first agent mention")
	}
	if !state.InsertMention(composer.Reference{Kind: composer.Agent, ID: "agent:evidence", Label: "证据核对席位"}, true) {
		t.Fatal("failed to insert second agent mention")
	}
	if !state.InsertReference(composer.Reference{Kind: composer.File, ID: "证据/时间线.md", Label: "证据/时间线.md"}) {
		t.Fatal("failed to insert file reference")
	}
	state.Draft += "请核对关键时间点"
	state.Focus()
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if len(sent) != 1 {
		t.Fatalf("expected 1 sent message, got %d (draft=%q)", len(sent), state.Draft)
	}
	msg := sent[0]
	if !strings.Contains(msg.Text, "请核对关键时间点") {
		t.Fatalf("unexpected message text: %q", msg.Text)
	}
	if len(msg.References) != 3 {
		t.Fatalf("expected 3 references (2 agents + 1 file), got %+v", msg.References)
	}
	wantIDs := []string{"agent:lead", "agent:evidence", "证据/时间线.md"}
	for i, want := range wantIDs {
		if msg.References[i].ID != want {
			t.Fatalf("ref[%d].ID = %q, want %q (all=%+v)", i, msg.References[i].ID, want, msg.References)
		}
	}
}
