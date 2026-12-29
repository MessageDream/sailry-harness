package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/panel"
)

func TestSetWorkspaceOverlayRemountsAfterPickerDismissal(t *testing.T) {
	a, tt := newFastTester(t)
	a.Preview = false

	pickerOne := panel.WorkspacePicker("Picker One", []panel.PickerRow{
		{Label: "Item A", Run: func(*ui.Context) {}},
	})
	a.SetWorkspaceOverlay(pickerOne, nil)
	tt.Frame()
	if !tt.HasText("Item A") {
		t.Fatalf("expected Item A visible after opening Picker One, got %v", tt.Texts())
	}

	if err := tt.Click("Item A"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("Item A") {
		t.Fatalf("expected Item A dismissed after selection, got %v", tt.Texts())
	}

	pickerTwo := panel.WorkspacePicker("Picker Two", []panel.PickerRow{
		{Label: "Item B", Run: func(*ui.Context) {
			pickerThree := panel.WorkspacePicker("Picker Three", []panel.PickerRow{
				{Label: "Item C", Run: func(*ui.Context) {}},
			})
			a.SetWorkspaceOverlay(pickerThree, nil)
		}},
	})
	a.SetWorkspaceOverlay(pickerTwo, nil)
	tt.Frame()
	if !tt.HasText("Item B") {
		t.Fatalf("expected Item B visible after reopening overlay without manual Notify, got %v", tt.Texts())
	}

	if err := tt.Click("Item B"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Item C") {
		t.Fatalf("expected Item C visible after chained replacement, got %v", tt.Texts())
	}

	a.closeWorkspaceOverlay()
	tt.Frame()
	if tt.HasText("Item C") {
		t.Fatalf("expected Item C hidden after closeWorkspaceOverlay, got %v", tt.Texts())
	}
}
