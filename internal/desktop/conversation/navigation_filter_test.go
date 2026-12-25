package conversation_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/conversation"
	"github.com/sailry/sailry-harness/internal/desktop/preview"
	"github.com/sailry/sailry-harness/internal/protocol"
)

func TestNavigationMessageFilter(t *testing.T) {
	turns := preview.PlainTurns("filter", 60, 0)
	turns[10].User = "Check filter Alpha"
	turns[20].User = "Check filter Beta"
	turns[30].Reply.Blocks[0].Text = "Check filter assistant"
	turns[31].User = "Check filter inbox"
	turns[31].Origin = &conversation.Marker{Label: "Inbox"}
	turns[31].ExternalSender = &protocol.ConversationExternalSender{ExternalID: "system:inbox"}
	cv := &preview.Conversation{ID: "filter", Turns: turns}
	state, _, tt := show(cv)
	defer tt.Close()
	tt.SetLocale("en")
	const label = "Filter your messages"
	const empty = "No matching messages in loaded history"

	toggle := func() {
		t.Helper()
		button, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatal("the rail has no filter toggle")
		}
		tt.ClickAt(button.Bounds.Center())
		tt.Frame()
	}

	toggle()
	if !tt.Focused(label) {
		t.Fatal("opening the filter did not focus its input")
	}
	tt.Type("assistant")
	tt.Frame()
	if !tt.HasText(empty) {
		t.Fatal("the filter matched assistant output")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("FILTER")
	tt.Frame()
	if !tt.HasText(turns[10].User) || !tt.HasText(turns[20].User) || tt.HasText(turns[31].User) || tt.HasText(empty) {
		t.Fatal("the filter did not show both matching user messages")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if first, _ := state.List(cv.ID).Visible(); first != 20 {
		t.Fatalf("keyboard activation showed turn %d, want 20", first)
	}

	hit, ok := tt.AccessByRole(ui.RoleButton, turns[10].User)
	if !ok {
		t.Fatal("the first result could not be clicked")
	}
	tt.ClickAt(hit.Bounds.Center())
	tt.Frame()
	if first, _ := state.List(cv.ID).Visible(); first != 10 {
		t.Fatalf("click showed turn %d, want 10", first)
	}
	toggle()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close"); ok {
		t.Fatal("the rail button did not close the filter")
	}
	toggle()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close"); ok {
		t.Fatal("Escape did not close the filter")
	}
}

func TestNavigationMessageFilterRevealsGuidance(t *testing.T) {
	turns := preview.PlainTurns("guidance", 60, 0)
	turn := &turns[4]
	turn.Origin = &conversation.Marker{Label: "Inbox"}
	turn.ExternalSender = &protocol.ConversationExternalSender{ExternalID: "system:inbox"}
	turn.Reply.Blocks[0].Text = strings.Repeat("Earlier reply paragraph.\n\n", 100)
	turn.Reply.Blocks = append(turn.Reply.Blocks, conversation.Block{Text: "Later reply."})
	turn.Segments = []conversation.Segment{
		{Inputs: []conversation.Input{{ID: turn.ID, User: "Inbox notice", Origin: turn.Origin, ExternalSender: turn.ExternalSender}}},
		{From: 1, Inputs: []conversation.Input{{ID: "guidance-input", User: "Specific follow-up"}}},
	}
	cv := &preview.Conversation{ID: "guidance", Turns: turns}
	state, _, tt := show(cv)
	defer tt.Close()
	tt.SetLocale("en")
	toggle, ok := tt.AccessByRole(ui.RoleButton, "Filter your messages")
	if !ok {
		t.Fatal("the rail has no filter toggle")
	}
	tt.ClickAt(toggle.Bounds.Center())
	tt.Frame()
	tt.Type("specific")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if first, _ := state.List(cv.ID).Visible(); first != 4 {
		t.Fatalf("guidance activation showed turn %d, want 4", first)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	bubble, ok := tt.AccessNamed("Specific follow-up")
	if !ok || bubble.Bounds.Y < 0 || bubble.Bounds.Y > 180 {
		t.Fatalf("the guidance bubble was not revealed near the top: %+v", bubble.Bounds)
	}
}

func TestNavigationMessageFilterRestartsResultsAtTop(t *testing.T) {
	turns := preview.PlainTurns("filter", 60, 0)
	for i := range turns {
		turns[i].User = fmt.Sprintf("Message %d", i)
		if i < 40 {
			turns[i].User += " keyword"
		}
	}
	_, _, tt := show(&preview.Conversation{ID: "filter", Turns: turns})
	defer tt.Close()
	tt.SetLocale("en")

	toggle, ok := tt.AccessByRole(ui.RoleButton, "Filter your messages")
	if !ok {
		t.Fatal("the rail has no filter toggle")
	}
	tt.ClickAt(toggle.Bounds.Center())
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleButton, turns[2].User)
	if !ok {
		t.Fatal("the filter opened without results")
	}
	tt.Scroll(row.Bounds.Center(), 0, 5000)
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleButton, turns[0].User); ok && row.Bounds.H > 0 {
		t.Fatal("scrolling did not move past the first result")
	}
	tt.Type("keyword")
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleButton, turns[0].User); !ok || row.Bounds.H == 0 {
		t.Fatal("the first result stayed offscreen after the query changed")
	}
}
