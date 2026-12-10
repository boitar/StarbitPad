package quickmenu

import (
	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/model"
	"testing"
	"time"
)

func testMenu(style string) model.QuickMenu {
	menu := config.DefaultQuickMenu()
	menu.Style = style
	return menu
}

func TestShortTapAndLongRadialSelection(t *testing.T) {
	start := time.Unix(10, 0)
	menu := testMenu("radial")
	machine := New()
	if result := machine.Step(map[string]bool{"rb": true}, 0, 0, menu, true, start); !result.Blocked["rb"] {
		t.Fatalf("RB was not captured: %+v", result)
	}
	if result := machine.Step(nil, 0, 0, menu, true, start.Add(159*time.Millisecond)); !result.Tap || result.State.Visible {
		t.Fatalf("short press did not release the Q tap: %+v", result)
	}

	for slot, axes := range [][2]float64{{0, 1}, {1, 1}, {1, 0}, {1, -1}, {0, -1}, {-1, -1}, {-1, 0}, {-1, 1}} {
		machine = New()
		machine.Step(map[string]bool{"rb": true}, 0, 0, menu, true, start)
		opened := machine.Step(map[string]bool{"rb": true}, axes[0], axes[1], menu, true, start.Add(160*time.Millisecond))
		if !opened.State.Visible || opened.State.Selected != slot {
			t.Errorf("direction %v selected %+v, want slot %d", axes, opened.State, slot)
			continue
		}
		closed := machine.Step(nil, axes[0], axes[1], menu, true, start.Add(164*time.Millisecond))
		if closed.Action == nil || closed.Action.ID != menu.Sectors[slot].ID || closed.State.Visible {
			t.Errorf("release did not trigger slot %d: %+v", slot, closed)
		}
	}
}

func TestRadialDeadzoneHysteresisAndCenterCancellation(t *testing.T) {
	menu := testMenu("radial")
	machine := New()
	start := time.Unix(11, 0)
	machine.Step(map[string]bool{"rb": true}, 0, 0, menu, true, start)
	opened := machine.Step(map[string]bool{"rb": true}, 0, .3, menu, true, start.Add(160*time.Millisecond))
	if opened.State.Selected != -1 {
		t.Fatalf("initial deadzone accepted a weak axis: %+v", opened.State)
	}
	selected := machine.Step(map[string]bool{"rb": true}, 0, .5, menu, true, start.Add(164*time.Millisecond))
	if selected.State.Selected != 0 {
		t.Fatalf("upper sector not selected: %+v", selected.State)
	}
	hysteresis := machine.Step(map[string]bool{"rb": true}, 0, .2, menu, true, start.Add(168*time.Millisecond))
	if hysteresis.State.Selected != -1 {
		t.Fatalf("center deadzone did not clear selection: %+v", hysteresis.State)
	}
	closed := machine.Step(nil, 0, 0, menu, true, start.Add(172*time.Millisecond))
	if closed.Action != nil || closed.Tap || closed.State.Visible {
		t.Fatalf("return to center triggered an action: %+v", closed)
	}
	if Sector(0, 0, 0) != -1 || Sector(0, 1, 0) != 0 || Sector(1, 0, 0) != 2 || Sector(0, -1, 0) != 4 || Sector(-1, 0, 0) != 6 {
		t.Fatal("cardinal sector angles are incorrect")
	}
}

func TestShortcutConsumptionAndReleaseSuppression(t *testing.T) {
	start := time.Unix(12, 0)
	for _, test := range []struct{ style, button, id string }{
		{"radial", "west", "plant"}, {"radial", "north", "stow"}, {"radial", "south", "pattern"}, {"radial", "east", "guide"}, {"radial", "r3", "cursor"},
		{"direct", "dpadUp", "event"}, {"direct", "dpadLeft", "trail"}, {"direct", "dpadRight", "boat"}, {"direct", "dpadDown", "bay"},
		{"direct", "north", "bag"}, {"direct", "west", "camera"}, {"direct", "east", "build"}, {"direct", "south", "home"}, {"direct", "lb", "stow"}, {"direct", "r3", "cursor"},
		{"pad", "dpadUp", "event"}, {"pad", "south", "home"}, {"pad", "r3", "cursor"},
	} {
		t.Run(test.style+"/"+test.button, func(t *testing.T) {
			machine := New()
			menu := testMenu(test.style)
			machine.Step(map[string]bool{"rb": true}, 0, 0, menu, true, start)
			machine.Step(map[string]bool{"rb": true}, 0, 0, menu, true, start.Add(160*time.Millisecond))
			result := machine.Step(map[string]bool{"rb": true, test.button: true}, 0, 0, menu, true, start.Add(164*time.Millisecond))
			if result.Action == nil || result.Action.ID != test.id || result.State.Visible || !result.Blocked[test.button] {
				t.Fatalf("shortcut was not consumed: %+v", result)
			}
			if again := machine.Step(map[string]bool{test.button: true}, 0, 0, menu, true, start.Add(168*time.Millisecond)); !again.Blocked[test.button] {
				t.Fatalf("button leaked before physical release: %+v", again)
			}
			machine.Step(nil, 0, 0, menu, true, start.Add(172*time.Millisecond))
			if again := machine.Step(map[string]bool{test.button: true}, 0, 0, menu, true, start.Add(176*time.Millisecond)); again.Blocked[test.button] {
				t.Fatalf("button remained blocked after release: %+v", again)
			}
		})
	}
}

func TestFocusLossAndDisabledMenu(t *testing.T) {
	start := time.Unix(13, 0)
	menu := testMenu("direct")
	machine := New()
	machine.Step(map[string]bool{"rb": true, "south": true}, 0, 0, menu, true, start)
	closed := machine.Step(map[string]bool{"rb": true, "south": true}, 0, 0, menu, false, start.Add(160*time.Millisecond))
	if closed.State.Visible || !closed.Blocked["south"] {
		t.Fatalf("focus loss left the overlay or a held key active: %+v", closed)
	}
	menu.Enabled = false
	machine = New()
	machine.Step(map[string]bool{"rb": true}, 0, 0, menu, true, start)
	if result := machine.Step(nil, 0, 0, menu, true, start.Add(200*time.Millisecond)); !result.Tap || result.Captured {
		t.Fatalf("disabled menu did not preserve the normal RB tap: %+v", result)
	}
}
