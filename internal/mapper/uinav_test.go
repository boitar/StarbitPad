package mapper

import (
	"path/filepath"
	"testing"
	"time"

	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/model"
	"example.com/petit-planet-suite/internal/uinav"
)

type navigationFixture struct{ captures int }

func (*navigationFixture) Window() uinav.Window {
	return uinav.Window{ID: 17, Client: uinav.Client{Width: 1920, Height: 1080}, CursorVisible: true}
}

func (*navigationFixture) OwnsCursor(uinav.Window) bool { return true }

func (fixture *navigationFixture) Sample(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
	fixture.captures++
	settings := map[uinav.Point]uinav.RGB{
		{X: 77, Y: 216}:   {238, 236, 213},
		{X: 1843, Y: 216}: {238, 236, 213},
		{X: 755, Y: 67}:   {62, 61, 57},
		{X: 1165, Y: 67}:  {59, 58, 54},
		{X: 960, Y: 32}:   {43, 42, 38},
		{X: 960, Y: 102}:  {61, 60, 56},
		{X: 960, Y: 67}:   {250, 215, 99},
	}
	pixels := make([]uinav.RGB, len(points))
	for index, point := range points {
		pixels[index] = settings[point]
	}
	return pixels, true
}

func TestNavigationConsumesTabAndScrollInputs(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	desktop := &navigationFixture{}
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	settings := config.Defaults()
	settings.Layers["menu"]["rb"] = model.Action{Key: "E", Mode: "hold"}
	now := time.Unix(1, 0)
	buttons := map[string]bool{"rb": true}
	pad := model.GamepadState{Buttons: buttons, Axes: [4]float64{0, 1, 0, 0}}
	out := engine.Step(pad, settings, true, now)
	if !out.Navigation.Click || out.Navigation.Move == nil || *out.Navigation.Move != (uinav.Point{X: 1043, Y: 67}) ||
		len(out.Events) != 0 || desktop.captures != 1 || out.Layer != "menu" {
		t.Fatalf("RB action was duplicated or not routed: %+v (captures %d)", out, desktop.captures)
	}
	buttons["rb"] = false
	for range 50 {
		now = now.Add(4 * time.Millisecond)
		out = engine.Step(pad, settings, true, now)
		if len(out.Events) != 0 || len(out.Wheels) != 0 || desktop.captures != 1 {
			t.Fatalf("menu stick or RB release fell through: %+v (captures %d)", out, desktop.captures)
		}
		if out.Navigation.Wheel != 0 {
			if out.Navigation.Wheel != 24 {
				t.Fatalf("wheel = %d, want smooth sub-detent 24", out.Navigation.Wheel)
			}
			return
		}
	}
	t.Fatal("menu left stick did not produce a wheel event")
}

type customPixelsFixture struct {
	pixels   map[uinav.Point]uinav.RGB
	captures int
}

func (*customPixelsFixture) Window() uinav.Window {
	return uinav.Window{ID: 19, Client: uinav.Client{Width: 1920, Height: 1080}, CursorVisible: true}
}

func (*customPixelsFixture) OwnsCursor(uinav.Window) bool { return true }

func (f *customPixelsFixture) Sample(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
	f.captures++
	out := make([]uinav.RGB, len(points))
	for index, point := range points {
		out[index] = f.pixels[point]
	}
	return out, true
}

func TestNavigationLBPrevTabWinsOverToolRingAcrossPages(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		pixels    map[uinav.Point]uinav.RGB
		wantMove  *uinav.Point
		wantClick bool
	}{
		{
			name: "settings",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 77, Y: 216}: {238, 236, 213}, {X: 1843, Y: 216}: {238, 236, 213},
				{X: 755, Y: 67}: {62, 61, 57}, {X: 1165, Y: 67}: {59, 58, 54},
				{X: 960, Y: 32}: {43, 42, 38}, {X: 960, Y: 102}: {61, 60, 56},
				{X: 960, Y: 67}: {250, 215, 99},
			},
			wantMove: &uinav.Point{X: 876, Y: 67}, wantClick: true,
		},
		{
			name: "events",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 60, Y: 56}: {253, 219, 86}, {X: 72, Y: 156}: {65, 64, 59}, {X: 256, Y: 156}: {255, 216, 85},
				{X: 80, Y: 247}: {255, 216, 85}, {X: 80, Y: 343}: {54, 46, 43}, {X: 80, Y: 443}: {54, 46, 43}, {X: 80, Y: 535}: {54, 46, 43},
			},
			wantMove: &uinav.Point{X: 104, Y: 156}, wantClick: true,
		},
		{
			name: "shop-wrap-left",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 340, Y: 55}: {229, 226, 211}, {X: 1250, Y: 55}: {230, 228, 207}, {X: 200, Y: 1045}: {237, 235, 214},
				{X: 797, Y: 60}: {65, 64, 59}, {X: 1122, Y: 60}: {65, 64, 59},
				{X: 834, Y: 88}: {248, 210, 101}, {X: 918, Y: 88}: {65, 64, 60}, {X: 1002, Y: 88}: {65, 64, 60}, {X: 1086, Y: 88}: {65, 64, 60},
			},
			wantMove: &uinav.Point{X: 1086, Y: 60}, wantClick: true,
		},
		{
			name: "shop-tab-4-return-left",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 340, Y: 55}: {229, 226, 211}, {X: 1250, Y: 55}: {230, 228, 207}, {X: 200, Y: 1045}: {237, 235, 214},
				{X: 797, Y: 60}: {65, 64, 59}, {X: 1122, Y: 60}: {71, 66, 37}, {X: 1086, Y: 60}: {94, 65, 23},
				{X: 834, Y: 88}: {65, 64, 60}, {X: 918, Y: 88}: {65, 64, 60}, {X: 1002, Y: 88}: {65, 64, 60}, {X: 1086, Y: 88}: {248, 210, 101},
			},
			wantMove: &uinav.Point{X: 1002, Y: 60}, wantClick: true,
		},
		{
			name: "footprints-daily-back-to-permanent",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 960, Y: 55}: {73, 129, 144},
				{X: 345, Y: 22}: {69, 91, 89}, {X: 345, Y: 100}: {68, 92, 92},
				{X: 180, Y: 20}: {66, 92, 93}, {X: 495, Y: 20}: {66, 92, 91},
				{X: 1834, Y: 62}: {255, 250, 218}, {X: 1805, Y: 62}: {54, 46, 43},
				{X: 110, Y: 62}: {68, 92, 92}, {X: 420, Y: 62}: {244, 200, 93},
			},
			wantMove: &uinav.Point{X: 200, Y: 62}, wantClick: true,
		},
		{
			name: "star-voyage-lb-wrap",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 1280, Y: 988}: {244, 200, 93}, {X: 1605, Y: 988}: {244, 200, 93},
				{X: 1742, Y: 888}: {55, 50, 48}, {X: 1834, Y: 62}: {255, 250, 218},
				{X: 56, Y: 267}: {255, 250, 218}, {X: 56, Y: 437}: {55, 46, 43},
				{X: 56, Y: 600}: {55, 46, 43}, {X: 56, Y: 850}: {55, 46, 43}, {X: 56, Y: 1005}: {55, 46, 43},
			},
			wantMove: &uinav.Point{X: 220, Y: 1005}, wantClick: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desktop := &customPixelsFixture{pixels: tc.pixels}
			engine := NewEngine()
			engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
			settings := config.Defaults()
			now := time.Unix(10, 0)
			pad := model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"lb": true}}
			out := engine.Step(pad, settings, true, now)
			if out.ToolRing || out.Layer != "menu" || !out.CursorMode || len(out.Events) != 0 {
				t.Fatalf("LB triggered toolRing or leaked TAB on %s: %+v", tc.name, out)
			}
			if out.Navigation.Click != tc.wantClick || out.Navigation.Move == nil || *out.Navigation.Move != *tc.wantMove {
				t.Fatalf("LB navigation on %s = (%v, click=%v), want (%v, click=%v)", tc.name, out.Navigation.Move, out.Navigation.Click, tc.wantMove, tc.wantClick)
			}
			// Holding LB on subsequent frames must remain suppressed without activating toolRing.
			held := engine.Step(pad, settings, true, now.Add(4*time.Millisecond))
			if held.ToolRing || len(held.Events) != 0 || held.Layer != "menu" {
				t.Fatalf("held LB leaked toolRing on %s: %+v", tc.name, held)
			}
		})
	}
}

type mutableCursorFixture struct {
	pixels map[uinav.Point]uinav.RGB
	cursor uinav.Point
}

func (f *mutableCursorFixture) Window() uinav.Window {
	return uinav.Window{ID: 21, Client: uinav.Client{Width: 1920, Height: 1080}, Cursor: f.cursor, CursorVisible: true}
}

func (*mutableCursorFixture) OwnsCursor(window uinav.Window) bool {
	return window.Cursor.X >= 0 && window.Cursor.X < window.Client.Width &&
		window.Cursor.Y >= 0 && window.Cursor.Y < window.Client.Height
}

func (f *mutableCursorFixture) Sample(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
	out := make([]uinav.RGB, len(points))
	for i, pt := range points {
		out[i] = f.pixels[pt]
	}
	return out, true
}

func TestPhoneAcceptDriftFallsBackToCursorClick(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	desktop := &mutableCursorFixture{
		cursor: uinav.Point{X: 960, Y: 540},
		pixels: map[uinav.Point]uinav.RGB{
			{X: 450, Y: 140}: {236, 234, 213},
			{X: 200, Y: 922}: {65, 64, 60},
			{X: 700, Y: 922}: {65, 64, 60},
			{X: 450, Y: 956}: {65, 64, 60},
		},
	}
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	settings := config.Defaults()
	now := time.Unix(20, 0)

	// Press DPadDown on phone without pressing View first.
	out := engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"dpadDown": true}}, settings, true, now)
	if out.Navigation.Move == nil || *out.Navigation.Move != (uinav.Point{X: 659, Y: 486}) || out.Navigation.Click {
		t.Fatalf("phone DPadDown did not snap without View: %+v", out.Navigation)
	}
	desktop.cursor = *out.Navigation.Move

	// Release DPadDown, then move cursor >6px away with right stick and press A (south).
	now = now.Add(20 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)
	desktop.cursor = uinav.Point{X: 700, Y: 520}
	now = now.Add(20 * time.Millisecond)
	out = engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"south": true}}, settings, true, now)
	if out.Navigation.Click {
		t.Fatalf("drifted cursor should not produce synthetic nav click: %+v", out.Navigation)
	}
	gotLeftDown := false
	for _, ev := range out.Events {
		if ev.Action == "MOUSE_LEFT" && ev.Down {
			gotLeftDown = true
		}
	}
	if !gotLeftDown {
		t.Fatalf("drifted Accept was swallowed instead of falling back to cursor MOUSE_LEFT: events=%+v", out.Events)
	}
}

func TestAutoGridAndMenusKeepLeftWheelAndRightStickY(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name           string
		pixels         map[uinav.Point]uinav.RGB
		startCursor    uinav.Point
		triggerButton  string
		wantFirstMove  uinav.Point
		wantScrollMove *uinav.Point
	}{
		{
			name: "phone-auto-grid",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 450, Y: 140}: {236, 234, 213},
				{X: 200, Y: 922}: {65, 64, 60},
				{X: 700, Y: 922}: {65, 64, 60},
				{X: 450, Y: 956}: {65, 64, 60},
			},
			startCursor:    uinav.Point{X: 960, Y: 540},
			triggerButton:  "dpadDown",
			wantFirstMove:  uinav.Point{X: 659, Y: 486},
			wantScrollMove: &uinav.Point{X: 450, Y: 520},
		},
		{
			name: "settings-auto-grid",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 77, Y: 216}: {238, 236, 213}, {X: 1843, Y: 216}: {238, 236, 213},
				{X: 755, Y: 67}: {62, 61, 57}, {X: 1165, Y: 67}: {59, 58, 54},
				{X: 960, Y: 32}: {43, 42, 38}, {X: 960, Y: 102}: {61, 60, 56},
				{X: 960, Y: 67}: {250, 215, 99},
			},
			startCursor:    uinav.Point{X: 960, Y: 67},
			triggerButton:  "dpadRight",
			wantFirstMove:  uinav.Point{X: 1043, Y: 67},
			wantScrollMove: nil,
		},
		{
			name: "footprints",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 345, Y: 22}: {72, 92, 93}, {X: 345, Y: 100}: {70, 91, 92},
				{X: 180, Y: 20}: {66, 95, 91}, {X: 495, Y: 20}: {69, 93, 95},
				{X: 1834, Y: 62}: {255, 250, 218}, {X: 1805, Y: 62}: {54, 46, 43},
				{X: 110, Y: 62}: {244, 200, 93}, {X: 420, Y: 62}: {68, 92, 92},
			},
			startCursor:    uinav.Point{X: 99, Y: 262},
			triggerButton:  "dpadDown",
			wantFirstMove:  uinav.Point{X: 100, Y: 349},
			wantScrollMove: &uinav.Point{X: 1060, Y: 540},
		},
		{
			name: "shop",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 340, Y: 55}: {229, 226, 211}, {X: 1250, Y: 55}: {230, 228, 207}, {X: 200, Y: 1045}: {237, 235, 214},
				{X: 797, Y: 60}: {65, 64, 59}, {X: 1122, Y: 60}: {65, 64, 59},
				{X: 834, Y: 88}: {65, 64, 60}, {X: 918, Y: 88}: {65, 64, 60}, {X: 1002, Y: 88}: {248, 210, 101}, {X: 1086, Y: 88}: {65, 64, 60},
			},
			startCursor:    uinav.Point{X: 960, Y: 540},
			triggerButton:  "rb",
			wantFirstMove:  uinav.Point{X: 1086, Y: 60},
			wantScrollMove: &uinav.Point{X: 960, Y: 600},
		},
		{
			name: "emotes-auto-grid",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 1834, Y: 62}: {255, 251, 216}, {X: 1805, Y: 62}: {54, 46, 43},
				{X: 1265, Y: 148}: {92, 98, 94}, {X: 1760, Y: 148}: {92, 98, 94},
				{X: 1430, Y: 495}: {92, 98, 94}, {X: 1265, Y: 865}: {92, 98, 94}, {X: 1760, Y: 865}: {92, 98, 94},
			},
			startCursor:    uinav.Point{X: 1313, Y: 205},
			triggerButton:  "dpadRight",
			wantFirstMove:  uinav.Point{X: 1478, Y: 205},
			wantScrollMove: &uinav.Point{X: 1560, Y: 554},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desktop := &mutableCursorFixture{cursor: tc.startCursor, pixels: tc.pixels}
			engine := NewEngine()
			engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
			settings := config.Defaults()
			now := time.Unix(30, 0)

			// Trigger page detection (and auto-grid on phone/settings).
			out := engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{tc.triggerButton: true}}, settings, true, now)
			if out.Navigation.Move == nil || *out.Navigation.Move != tc.wantFirstMove {
				t.Fatalf("%s trigger move = %v, want %v", tc.name, out.Navigation.Move, tc.wantFirstMove)
			}
			desktop.cursor = *out.Navigation.Move

			// Release trigger, then push RightY: mapper must output non-zero MouseY and zero Wheel.
			now = now.Add(8 * time.Millisecond)
			engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)
			gotMouseY := false
			for range 20 {
				now = now.Add(4 * time.Millisecond)
				out = engine.Step(model.GamepadState{CursorVisible: true, Axes: [4]float64{0, 0, 0, -1}}, settings, true, now)
				if out.Navigation.Wheel != 0 {
					t.Fatalf("%s hijacked RightY into Wheel: %+v", tc.name, out.Navigation)
				}
				if out.MouseY != 0 {
					gotMouseY = true
				}
			}
			if !gotMouseY {
				t.Fatalf("%s zeroed out RightY MouseY movement", tc.name)
			}

			// Push LeftY: must emit Wheel without hijacking RightY.
			gotWheel := false
			for range 50 {
				now = now.Add(4 * time.Millisecond)
				out = engine.Step(model.GamepadState{CursorVisible: true, Axes: [4]float64{0, -1, 0, 0}}, settings, true, now)
				if out.Navigation.Wheel != 0 {
					if out.Navigation.Wheel != -24 {
						t.Fatalf("%s wheel = %d, want smooth sub-detent -24", tc.name, out.Navigation.Wheel)
					}
					if tc.wantScrollMove == nil {
						if out.Navigation.Move != nil {
							t.Fatalf("%s unexpectedly moved cursor on scroll: %v", tc.name, *out.Navigation.Move)
						}
					} else if out.Navigation.Move == nil || *out.Navigation.Move != *tc.wantScrollMove {
						t.Fatalf("%s scroll move = %v, want %v", tc.name, out.Navigation.Move, *tc.wantScrollMove)
					}
					gotWheel = true
					break
				}
			}
			if !gotWheel {
				t.Fatalf("%s did not produce wheel from LeftY", tc.name)
			}
		})
	}
}

func TestBackpackDetailPopupHintsConsumeAndHideInMapper(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	bagPixels := map[uinav.Point]uinav.RGB{
		{X: 1498, Y: 38}: {229, 225, 202}, {X: 1368, Y: 43}: {229, 225, 202},
		{X: 1886, Y: 192}: {229, 225, 202}, {X: 1886, Y: 883}: {229, 225, 202},
		{X: 1728, Y: 42}: {53, 46, 42}, {X: 1830, Y: 42}: {68, 53, 34},
		{X: 1574, Y: 1018}: {218, 211, 188}, {X: 1833, Y: 350}: {89, 71, 49},
		{X: 1133, Y: 595}: {229, 225, 202}, {X: 922, Y: 365}: {229, 225, 202},
		{X: 1110, Y: 712}: {53, 46, 42}, {X: 1027, Y: 705}: {253, 233, 108},
	}
	desktop := &mutableCursorFixture{cursor: uinav.Point{X: 1384, Y: 153}, pixels: bagPixels}
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	settings := config.Defaults()
	now := time.Unix(50, 0)

	// Open backpack navigation with D-pad right; slot 0 prompt appears immediately.
	out := engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"dpadRight": true}}, settings, true, now)
	if len(out.ActionPrompts) != 1 || out.ActionPrompts[0].Slot != 0 {
		t.Fatalf("expected 1 backpack action prompt, got %+v", out.ActionPrompts)
	}
	now = now.Add(20 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)

	// Pressing west (X) triggers slot 0 click at (1133, 712) and consumes west.
	now = now.Add(20 * time.Millisecond)
	out = engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"west": true}}, settings, true, now)
	if !out.Navigation.Click || out.Navigation.Move == nil || *out.Navigation.Move != (uinav.Point{X: 1133, Y: 712}) || len(out.Events) != 0 {
		t.Fatalf("west did not click slot 0 cleanly: nav=%+v events=%+v", out.Navigation, out.Events)
	}

	// Turning mapping off immediately clears ActionPrompts.
	now = now.Add(20 * time.Millisecond)
	settings.MappingEnabled = false
	out = engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)
	if len(out.ActionPrompts) != 0 {
		t.Fatalf("disabling mapping did not clear ActionPrompts: %+v", out.ActionPrompts)
	}
}

func TestBackpackPopupSameFrameMultiSlotConsumesAllWithoutMapperLeak(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	bagPixels := map[uinav.Point]uinav.RGB{
		{X: 1498, Y: 38}: {229, 225, 202}, {X: 1368, Y: 43}: {229, 225, 202},
		{X: 1886, Y: 192}: {229, 225, 202}, {X: 1886, Y: 883}: {229, 225, 202},
		{X: 1728, Y: 42}: {53, 46, 42}, {X: 1830, Y: 42}: {68, 53, 34},
		{X: 1574, Y: 1018}: {218, 211, 188}, {X: 1833, Y: 350}: {89, 71, 49},
		{X: 1133, Y: 595}: {229, 225, 202}, {X: 922, Y: 365}: {229, 225, 202},
		// All 3 action buttons visible (slots 0, 1, 2).
		{X: 1110, Y: 712}: {53, 46, 42}, {X: 1027, Y: 705}: {253, 233, 108},
		{X: 1116, Y: 798}: {53, 46, 42}, {X: 1033, Y: 790}: {255, 233, 118},
		{X: 1133, Y: 881}: {53, 46, 42}, {X: 1050, Y: 874}: {253, 236, 110},
	}

	cases := []struct {
		name    string
		buttons map[string]bool
	}{
		{"west+north (X+Y)", map[string]bool{"west": true, "north": true}},
		{"west+lt (X+LT)", map[string]bool{"west": true, "lt": true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desktop := &mutableCursorFixture{cursor: uinav.Point{X: 1384, Y: 153}, pixels: bagPixels}
			engine := NewEngine()
			engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
			settings := config.Defaults()
			// Bind all three popup slot buttons in menu layer to prove none leak into normal mapping.
			settings.Layers["menu"]["west"] = model.Action{Key: "R", Mode: "hold"}
			settings.Layers["menu"]["north"] = model.Action{Key: "F", Mode: "hold"}
			settings.Layers["menu"]["lt"] = model.Action{Key: "MOUSE_RIGHT", Mode: "hold"}
			now := time.Unix(60, 0)

			// Activate backpack and populate all 3 visible popup slots.
			out := engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"dpadRight": true}}, settings, true, now)
			if len(out.ActionPrompts) != 3 {
				t.Fatalf("expected 3 backpack prompts, got %+v", out.ActionPrompts)
			}
			now = now.Add(20 * time.Millisecond)
			engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)

			// Press both visible popup slot buttons on the same frame.
			now = now.Add(20 * time.Millisecond)
			out = engine.Step(model.GamepadState{CursorVisible: true, Buttons: tc.buttons}, settings, true, now)
			if !out.Navigation.Click || out.Navigation.Move == nil || *out.Navigation.Move != (uinav.Point{X: 1133, Y: 712}) {
				t.Fatalf("%s did not emit single slot-0 click: nav=%+v", tc.name, out.Navigation)
			}
			if len(out.Events) != 0 || len(out.Pressed) != 0 {
				t.Fatalf("%s leaked secondary button into normal mapper output: events=%+v pressed=%+v", tc.name, out.Events, out.Pressed)
			}

			// Holding the same chord on the next frame must also leak nothing.
			now = now.Add(10 * time.Millisecond)
			held := engine.Step(model.GamepadState{CursorVisible: true, Buttons: tc.buttons}, settings, true, now)
			if len(held.Events) != 0 || len(held.Pressed) != 0 || held.Navigation.Click {
				t.Fatalf("%s leaked while held: events=%+v nav=%+v", tc.name, held.Events, held.Navigation)
			}
		})
	}
}

type toggleCursorFixture struct {
	pixels        map[uinav.Point]uinav.RGB
	cursor        uinav.Point
	cursorVisible bool
	captures      int
}

func (f *toggleCursorFixture) Window() uinav.Window {
	return uinav.Window{ID: 29, Client: uinav.Client{Width: 1920, Height: 1080}, Cursor: f.cursor, CursorVisible: f.cursorVisible}
}

func (*toggleCursorFixture) OwnsCursor(window uinav.Window) bool {
	return window.Cursor.X >= 0 && window.Cursor.X < window.Client.Width &&
		window.Cursor.Y >= 0 && window.Cursor.Y < window.Client.Height
}

func (f *toggleCursorFixture) Sample(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
	f.captures++
	out := make([]uinav.RGB, len(points))
	for i, pt := range points {
		out[i] = f.pixels[pt]
	}
	return out, true
}

func TestNonBackpackRepeatedEOutputsZeroGDICaptures(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	overworldPixels := map[uinav.Point]uinav.RGB{
		{X: 1498, Y: 38}: {80, 140, 90},
	}
	desktop := &toggleCursorFixture{
		cursor:        uinav.Point{X: 960, Y: 540},
		cursorVisible: true,
		pixels:        overworldPixels,
	}
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	settings := config.Defaults()
	settings.Layers["base"]["west"] = model.Action{Key: "E", Mode: "tap"}
	settings.Layers["menu"]["west"] = model.Action{Key: "E", Mode: "tap"}

	now := time.Unix(100, 0)
	ePresses := 0
	// Repeatedly emit E across >2.5 seconds in a non-backpack scene (both cursor visible and hidden).
	for cycle := range 6 {
		desktop.cursorVisible = cycle%2 == 0
		out := engine.Step(model.GamepadState{CursorVisible: desktop.cursorVisible, Buttons: map[string]bool{"west": true}}, settings, true, now)
		for _, key := range out.Pressed {
			if key == "E" {
				ePresses++
			}
		}
		if len(out.ActionPrompts) != 0 {
			t.Fatalf("cycle %d unexpectedly emitted prompts outside backpack: %+v", cycle, out.ActionPrompts)
		}
		for step := 0; step < 10; step++ {
			now = now.Add(45 * time.Millisecond)
			idle := engine.Step(model.GamepadState{CursorVisible: desktop.cursorVisible}, settings, true, now)
			if len(idle.ActionPrompts) != 0 {
				t.Fatalf("cycle %d step %d emitted prompts outside backpack: %+v", cycle, step, idle.ActionPrompts)
			}
		}
	}
	if ePresses == 0 {
		t.Fatal("test setup did not emit any E presses")
	}
	if desktop.captures != 0 {
		t.Fatalf("non-backpack E presses triggered GDI captures: got %d, want 0", desktop.captures)
	}
}

func TestQuickMenuBagActionProbesAtMostOnceOutsideBackpack(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	overworldPixels := map[uinav.Point]uinav.RGB{
		{X: 1498, Y: 38}: {80, 140, 90},
	}
	desktop := &toggleCursorFixture{
		cursor:        uinav.Point{X: 960, Y: 540},
		cursorVisible: false,
		pixels:        overworldPixels,
	}
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	settings := config.Defaults()
	now := time.Unix(200, 0)

	// Open direct quick menu in overworld (hold RB >= 160ms, cursor hidden) and trigger explicit "bag" action (north).
	engine.Step(model.GamepadState{CursorVisible: false, Buttons: map[string]bool{"rb": true}}, settings, true, now)
	now = now.Add(200 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: false, Buttons: map[string]bool{"rb": true}}, settings, true, now)
	now = now.Add(10 * time.Millisecond)
	out := engine.Step(model.GamepadState{CursorVisible: false, Buttons: map[string]bool{"rb": true, "north": true}}, settings, true, now)
	if len(out.Pressed) != 1 || out.Pressed[0] != "E" {
		t.Fatalf("quick menu bag action did not emit E: pressed=%v", out.Pressed)
	}
	if desktop.captures != 0 {
		t.Fatalf("quick menu open/trigger in overworld sampled unexpectedly: captures=%d", desktop.captures)
	}
	desktop.cursorVisible = true
	now = now.Add(10 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)

	// Advance >2.5 seconds on a non-backpack screen: must perform at most 1 single delayed probe and never keep polling.
	for range 26 {
		now = now.Add(100 * time.Millisecond)
		tick := engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)
		if len(tick.ActionPrompts) != 0 {
			t.Fatalf("non-backpack screen emitted prompts after quick menu bag: %+v", tick.ActionPrompts)
		}
	}
	if desktop.captures != 1 {
		t.Fatalf("quick menu bag action outside backpack captures = %d, want 1", desktop.captures)
	}
}

func TestMapperForwardsSyntheticMouseDownSource(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	footprints := map[uinav.Point]uinav.RGB{
		{X: 345, Y: 22}: {72, 92, 93}, {X: 345, Y: 100}: {70, 91, 92},
		{X: 180, Y: 20}: {66, 95, 91}, {X: 495, Y: 20}: {69, 93, 95},
		{X: 1834, Y: 62}: {255, 250, 218}, {X: 1805, Y: 62}: {54, 46, 43},
		{X: 110, Y: 62}: {244, 200, 93}, {X: 420, Y: 62}: {68, 92, 92},
	}
	phone := map[uinav.Point]uinav.RGB{
		{X: 450, Y: 140}: {236, 234, 213},
		{X: 200, Y: 922}: {65, 64, 60},
		{X: 700, Y: 922}: {65, 64, 60},
		{X: 450, Y: 956}: {65, 64, 60},
	}
	type mouseFixture struct {
		window   uinav.Window
		pixels   map[uinav.Point]uinav.RGB
		captures int
	}
	var mf mouseFixture
	mf.window = uinav.Window{ID: 33, Client: uinav.Client{Width: 1920, Height: 1080}, Cursor: uinav.Point{X: 99, Y: 262}, CursorVisible: true}
	mf.pixels = footprints
	desktop := &syntheticMouseTestDesktop{
		win: func() uinav.Window { return mf.window },
		sample: func(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
			mf.captures++
			out := make([]uinav.RGB, len(points))
			for i, pt := range points {
				out[i] = mf.pixels[pt]
			}
			return out, true
		},
	}
	synthetic := false
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	engine.SetSyntheticMouseDown(func() bool { return synthetic })
	settings := config.Defaults()
	now := time.Unix(300, 0)

	// Step down on footprints: moves & clicks 02 at (100, 349).
	out := engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"dpadDown": true}}, settings, true, now)
	if out.Navigation.Move == nil || *out.Navigation.Move != (uinav.Point{X: 100, Y: 349}) || !out.Navigation.Click {
		t.Fatalf("unexpected footprints move: %+v", out.Navigation)
	}
	mf.window.Cursor = *out.Navigation.Move
	callsAfterFirst := mf.captures

	// Synthetic MouseDown forwarded by mapper preserves footprints cache/node.
	synthetic = true
	mf.window.MouseDown = true
	now = now.Add(10 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)
	synthetic = false
	mf.window.MouseDown = false
	now = now.Add(10 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)

	// Real MouseDown at exact same pixel 10ms later invalidates footprints cache and detects phone.
	mf.pixels = phone
	mf.window.MouseDown = true
	now = now.Add(10 * time.Millisecond)
	engine.Step(model.GamepadState{CursorVisible: true}, settings, true, now)
	mf.window.MouseDown = false
	mf.window.Cursor = uinav.Point{X: 242, Y: 322}
	now = now.Add(10 * time.Millisecond)
	next := engine.Step(model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"dpadRight": true}}, settings, true, now)
	if mf.captures != callsAfterFirst+1 || next.Navigation.Move == nil || *next.Navigation.Move != (uinav.Point{X: 381, Y: 322}) {
		t.Fatalf("real click after synthetic click did not invalidate via mapper: captures=%d (was %d) nav=%+v", mf.captures, callsAfterFirst, next.Navigation)
	}
}

type syntheticMouseTestDesktop struct {
	win    func() uinav.Window
	sample func(uinav.Window, []uinav.Point) ([]uinav.RGB, bool)
}

func (d *syntheticMouseTestDesktop) Window() uinav.Window { return d.win() }
func (*syntheticMouseTestDesktop) OwnsCursor(window uinav.Window) bool {
	return window.Cursor.X >= 0 && window.Cursor.X < window.Client.Width &&
		window.Cursor.Y >= 0 && window.Cursor.Y < window.Client.Height
}
func (d *syntheticMouseTestDesktop) Sample(w uinav.Window, pts []uinav.Point) ([]uinav.RGB, bool) {
	return d.sample(w, pts)
}
