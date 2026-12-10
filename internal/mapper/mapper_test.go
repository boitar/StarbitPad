package mapper

import (
	"slices"
	"testing"
	"time"

	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/input"
	"example.com/petit-planet-suite/internal/model"
)

func TestOctantKeys(t *testing.T) {
	tests := []struct {
		name string
		x, y float64
		want []string
	}{
		{"east", 1, 0, []string{"D"}}, {"north-east", 1, 1, []string{"D", "W"}},
		{"north", 0, 1, []string{"W"}}, {"north-west", -1, 1, []string{"W", "A"}},
		{"west", -1, 0, []string{"A"}}, {"south-west", -1, -1, []string{"A", "S"}},
		{"south", 0, -1, []string{"S"}}, {"south-east", 1, -1, []string{"D", "S"}},
		{"deadzone", 0.05, 0.03, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OctantKeys(tt.x, tt.y, 0.12); !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMouseCurveAndSensitivity(t *testing.T) {
	axes := [2]float64{0.75, 0.5}
	settings := config.Defaults()
	settings.CameraSensitivity = 12000
	settings.ResponseCurve = 2.5
	settings.VerticalScale = 0.5
	x, y := integrateMouse(settings, axes, false, false)
	if x < 1000 || y >= -100 {
		t.Fatalf("expected sustained curved motion toward right/up, got (%d,%d)", x, y)
	}
	ratio := float64(-y) / float64(x)
	if ratio < 0.30 || ratio > 0.37 {
		t.Fatalf("vertical ratio = %.3f, want approximately axis ratio × 0.5", ratio)
	}

	settings.InvertY = true
	_, invertedY := integrateMouse(settings, axes, false, true)
	if invertedY < 100 {
		t.Fatalf("expected sustained inverted vertical motion, got %d", invertedY)
	}

	settings.CameraSensitivity = 500
	lowX, lowY := integrateMouse(settings, axes, false, false)
	if lowX <= 0 || lowY >= 0 {
		t.Fatalf("low sensitivity lost fractional motion or vertical sign: (%d,%d)", lowX, lowY)
	}
	lowRatio := float64(-lowY) / float64(lowX)
	if lowRatio < 0.30 || lowRatio > 0.37 {
		t.Fatalf("low-sensitivity vertical ratio = %.3f, want approximately axis ratio × 0.5", lowRatio)
	}
}

func integrateMouse(settings model.Settings, axes [2]float64, slow, invert bool) (int, int) {
	settings.InvertY = invert
	engine := NewEngine()
	var totalX, totalY int
	start := time.Unix(400, 0)
	for frame := 0; frame < 250; frame++ {
		dx, dy := engine.mouseDelta(axes[0], axes[1], settings, slow, start.Add(time.Duration(frame*4)*time.Millisecond))
		totalX += dx
		totalY += dy
	}
	return totalX, totalY
}

func TestLayerBindingAndSafetyRelease(t *testing.T) {
	settings := config.Defaults()
	engine := NewEngine()
	now := time.Now()
	base := model.GamepadState{Buttons: map[string]bool{"south": true}}
	if got := engine.Step(base, settings, true, now); !slices.Contains(got.Pressed, "SPACE") {
		t.Fatalf("base binding missing: %+v", got)
	}
	layered := model.GamepadState{Buttons: map[string]bool{"rb": true, "south": true}}
	got := engine.Step(layered, settings, true, now.Add(4*time.Millisecond))
	if got.Layer != "rb" || len(got.Pressed) != 0 || !slices.Contains(got.Released, "SPACE") {
		t.Fatalf("RB layer transition failed: %+v", got)
	}
	got = engine.Step(layered, settings, false, now.Add(8*time.Millisecond))
	if len(got.Released) != 0 {
		t.Fatalf("inactive state did not release keys: %+v", got)
	}
}

func TestQuickMenuConsumesButtonDuringRBHold(t *testing.T) {
	settings := config.Defaults()
	engine := NewEngine()
	start := time.Unix(100, 0)
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start)
	got := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true, "south": true}}, settings, true, start.Add(4*time.Millisecond))
	if got.Layer != "rb" || slices.Contains(got.Pressed, "N") || slices.Contains(got.Pressed, "SPACE") {
		t.Fatalf("button leaked through while RB was captured: %+v", got)
	}
}

func TestCursorToggleIsEdgeTriggered(t *testing.T) {
	engine := NewEngine()
	settings := config.Defaults()
	settings.QuickMenu.Enabled = false
	start := time.Unix(200, 0)
	chord := model.GamepadState{Buttons: map[string]bool{"r3": true}}
	first := engine.Step(chord, settings, true, start)
	if !first.ToggleCursor || !first.CursorMode {
		t.Fatalf("first RB+R3 edge should enable cursor mode: %+v", first)
	}
	for i := 1; i <= 10; i++ {
		got := engine.Step(chord, settings, true, start.Add(time.Duration(i*4)*time.Millisecond))
		if got.ToggleCursor || !got.CursorMode {
			t.Fatalf("held RB+R3 toggled again on frame %d: %+v", i, got)
		}
	}
	engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, start.Add(50*time.Millisecond))
	second := engine.Step(chord, settings, true, start.Add(54*time.Millisecond))
	if !second.ToggleCursor || second.CursorMode {
		t.Fatalf("released and re-pressed RB+R3 should toggle off: %+v", second)
	}
}

func TestZeroTriggerThresholdDoesNotActivateIdleTriggers(t *testing.T) {
	settings := config.Defaults()
	settings.TriggerThreshold = 0
	engine := NewEngine()
	got := engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, time.Unix(300, 0))
	if len(got.Events) != 0 {
		t.Fatalf("zero trigger values produced actions at zero threshold: %+v", got)
	}
}

func TestKeyboardChordAndCursorHoldAlt(t *testing.T) {
	settings := config.Defaults()
	settings.Layers["base"]["south"] = model.Action{Key: "CTRL+LSHIFT+A", Mode: "hold"}
	settings.Layers["base"]["r3"] = model.Action{Key: config.ActionHoldAltCursor, Mode: "hold"}
	engine := NewEngine()
	got := engine.Step(model.GamepadState{Buttons: map[string]bool{"south": true, "r3": true}}, settings, true, time.Unix(350, 0))
	for _, action := range []string{"A", "CTRL", "LSHIFT", "LALT"} {
		if !slices.Contains(got.Pressed, action) {
			t.Errorf("expected held action %s; output=%+v", action, got)
		}
	}
	if got.CursorMode {
		t.Fatal("holding R3 for cursor Alt should not latch menu cursor mode")
	}
	released := engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, time.Unix(350, 0).Add(4*time.Millisecond))
	for _, action := range []string{"A", "CTRL", "LSHIFT", "LALT"} {
		if !slices.Contains(released.Released, action) {
			t.Errorf("expected release of %s; output=%+v", action, released)
		}
	}
}

func TestToolRingHoldsTabAndIgnoresAutomaticCursorSlowdown(t *testing.T) {
	settings := config.Defaults()
	settings.AutoCursor = true
	start := time.Unix(900, 0)
	pad := model.GamepadState{CursorVisible: true, Axes: [4]float64{0, 0, 1, 0}, Buttons: map[string]bool{"lb": true}}
	engine := NewEngine()
	first := engine.Step(pad, settings, true, start)
	if !slices.Contains(first.Pressed, "TAB") || first.CursorMode || first.Layer != "base" || !first.ToolRing {
		t.Fatalf("tool ring was taken over by cursor detection: %+v", first)
	}
	for frame := 1; frame <= 100; frame++ {
		got := engine.Step(pad, settings, true, start.Add(time.Duration(frame*4)*time.Millisecond))
		if slices.Contains(got.Pressed, "TAB") {
			t.Fatalf("Tab was pressed again while LB remained held at frame %d", frame)
		}
		if slices.Contains(got.Released, "TAB") {
			t.Fatalf("Tab released while LB remained held at frame %d: %+v", frame, got)
		}
		if got.CursorMode || got.Layer != "base" {
			t.Fatalf("cursor mode took over the tool ring: %+v", got)
		}
	}
	pad.Buttons = map[string]bool{}
	released := engine.Step(pad, settings, true, start.Add(404*time.Millisecond))
	if !slices.Contains(released.Released, "TAB") {
		t.Fatalf("Tab remained held after LB release: %+v", released)
	}

	baselinePad := pad
	baselinePad.Buttons = map[string]bool{"lb": true}
	baselinePad.CursorVisible = false
	visiblePad := baselinePad
	visiblePad.CursorVisible = true
	baselineEngine, visibleEngine := NewEngine(), NewEngine()
	var baselineX, visibleX int
	for frame := 0; frame < 100; frame++ {
		at := start.Add(time.Duration(frame*4) * time.Millisecond)
		baselineX += baselineEngine.Step(baselinePad, settings, true, at).MouseX
		visibleX += visibleEngine.Step(visiblePad, settings, true, at).MouseX
	}
	if visibleX != baselineX || visibleX < 100 {
		t.Fatalf("visible system cursor changed tool-ring speed: visible=%d baseline=%d", visibleX, baselineX)
	}
}

func TestRemappedToolRingOnTriggerWinsOverMenu(t *testing.T) {
	settings := config.Defaults()
	settings.Layers["base"]["lt"] = model.Action{Key: "TAB", Mode: "hold"}
	pad := model.GamepadState{CursorVisible: true, Triggers: [2]float64{1, 0}}
	engine := NewEngine()
	start := time.Unix(901, 0)
	got := engine.Step(pad, settings, true, start)
	if !got.ToolRing || got.CursorMode || !slices.Contains(got.Pressed, "TAB") {
		t.Fatalf("remapped tool ring did not suppress cursor detection: %+v", got)
	}
	pad.Buttons = map[string]bool{"south": true}
	got = engine.Step(pad, settings, true, start.Add(4*time.Millisecond))
	if !slices.Contains(got.Pressed, "SPACE") {
		t.Fatalf("A did not keep its base binding during the tool ring: %+v", got)
	}
}

func TestBaseAndCursorFaceButtonsFollowPresetBindings(t *testing.T) {
	for _, id := range []string{"standard", "nintendo", "playstation"} {
		settings := config.Preset(id)
		settings.QuickMenu.Enabled = false
		for _, layer := range []string{"base", "menu"} {
			for _, button := range []string{"south", "east", "west", "north", "l3", "lt", "rt"} {
				action := config.Binding(settings, layer, button)
				engine := NewEngine()
				pad := model.GamepadState{CursorVisible: layer == "menu", Buttons: map[string]bool{}}
				start := time.Unix(902, 0)
				if layer == "rb" {
					pad.Buttons["rb"] = true
				}
				engine.Step(pad, settings, true, start)
				pad.Buttons[button] = true
				got := engine.Step(pad, settings, true, start.Add(4*time.Millisecond))
				if got.Layer != layer {
					t.Fatalf("%s/%s/%s selected %s", id, layer, button, got.Layer)
				}
				event := input.ActionEvent{Action: action.Key, Down: true}
				if action.Key == "" && len(got.Events) != 0 || action.Key != "" && !slices.Contains(got.Events, event) {
					t.Errorf("%s/%s/%s displays %q for %q but emitted %+v", id, layer, button, config.BindingLabel(action, layer, button), action.Key, got.Events)
				}
			}
		}
	}
}

func TestRBTapAndCursorChordDoNotShareOutputs(t *testing.T) {
	settings := config.Defaults()
	settings.QuickMenu.Enabled = false
	start := time.Unix(903, 0)
	for _, chord := range []bool{false, true} {
		engine := NewEngine()
		pad := model.GamepadState{Buttons: map[string]bool{"rb": true, "r3": chord}}
		down := engine.Step(pad, settings, true, start)
		if down.ToggleCursor != chord || slices.Contains(down.Pressed, "Q") {
			t.Fatalf("unexpected RB press: %+v", down)
		}
		pad.Buttons = nil
		up := engine.Step(pad, settings, true, start.Add(100*time.Millisecond))
		if !slices.Contains(up.Pressed, "Q") {
			t.Fatalf("unexpected RB release for chord=%v: %+v", chord, up)
		}
	}
}

func TestQuickRadialConsumesButtonsAndReturnsHomeSlot(t *testing.T) {
	settings := config.Defaults()
	settings.QuickMenu.Style = "radial"
	engine := NewEngine()
	start := time.Unix(999, 0)
	movement := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}, Axes: [4]float64{.8, 0, 0, 0}}, settings, true, start)
	if !slices.Contains(movement.Pressed, "D") {
		t.Fatalf("left-stick movement stopped under RB: %+v", movement)
	}
	opened := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}, Axes: [4]float64{.8, 0, -.8, .8}}, settings, true, start.Add(160*time.Millisecond))
	if !opened.QuickMenu.Visible || opened.MouseX != 0 || opened.MouseY != 0 || slices.Contains(opened.Pressed, "D") {
		t.Fatalf("quick menu did not capture right stick while preserving left-stick movement: %+v", opened)
	}
	closed := engine.Step(model.GamepadState{Axes: [4]float64{.8, 0, -.8, .8}}, settings, true, start.Add(164*time.Millisecond))
	if closed.QuickMenu.Visible || closed.ScreenClick == nil || closed.ScreenClick.ID != "home" || slices.Contains(closed.Pressed, "Q") {
		t.Fatalf("home sector did not invoke its calibrated-click action: %+v", closed)
	}
}

func TestQuickMenuActionKeyIsConsumedAndDisabledFallbackRemainsQ(t *testing.T) {
	// Default direct mode: RB + west triggers camera (C) without leaking F.
	settings := config.Defaults()
	engine := NewEngine()
	start := time.Unix(1000, 0)
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start)
	direct := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true, "west": true}}, settings, true, start.Add(164*time.Millisecond))
	if !slices.Contains(direct.Pressed, "C") || slices.Contains(direct.Pressed, "F") || direct.QuickMenu.Visible {
		t.Fatalf("default direct shortcut action or key suppression failed: %+v", direct)
	}
	// Radial mode: RB + west triggers plant (T) without leaking F.
	settings.QuickMenu.Style = "radial"
	engine = NewEngine()
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start)
	shortcut := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true, "west": true}}, settings, true, start.Add(164*time.Millisecond))
	if !slices.Contains(shortcut.Pressed, "T") || slices.Contains(shortcut.Pressed, "F") || shortcut.QuickMenu.Visible {
		t.Fatalf("radial shortcut action or key suppression failed: %+v", shortcut)
	}
	settings.QuickMenu.Enabled = false
	engine = NewEngine()
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start)
	short := engine.Step(model.GamepadState{}, settings, true, start.Add(200*time.Millisecond))
	if !slices.Contains(short.Pressed, "Q") {
		t.Fatalf("disabled quick menu did not preserve the ordinary RB action: %+v", short)
	}
}

func TestPadCursorShortcutTogglesCursorOnceAndConsumesR3(t *testing.T) {
	settings := config.Defaults()
	settings.QuickMenu.Style = "direct"
	engine := NewEngine()
	start := time.Unix(1001, 0)
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start)
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start.Add(160*time.Millisecond))
	shortcut := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true, "r3": true}}, settings, true, start.Add(164*time.Millisecond))
	if !shortcut.ToggleCursor || slices.Contains(shortcut.Pressed, "Q") || shortcut.QuickMenu.Visible {
		t.Fatalf("R3 cursor shortcut was not consumed exactly once: %+v", shortcut)
	}
	released := engine.Step(model.GamepadState{}, settings, true, start.Add(168*time.Millisecond))
	if !released.CursorMode || slices.Contains(released.Pressed, "Q") {
		t.Fatalf("cursor mode did not persist after the menu closed: %+v", released)
	}
}

func TestCursorModeKeepsAxesEqualAndUsesLightCurve(t *testing.T) {
	settings := config.Defaults()
	settings.CursorSpeed = 6000
	settings.ResponseCurve = 2.5
	settings.VerticalScale = .5
	start := time.Unix(950, 0)
	var sumX, sumY int
	xEngine, yEngine := NewEngine(), NewEngine()
	for frame := 0; frame < 100; frame++ {
		at := start.Add(time.Duration(frame*4) * time.Millisecond)
		dx, _ := xEngine.mouseDelta(.5, 0, settings, true, at)
		_, dy := yEngine.mouseDelta(0, .5, settings, true, at)
		sumX += dx
		sumY += dy
	}
	if sumX != -sumY || sumX < 100 {
		t.Fatalf("2D cursor axes were unequal or too slow: X=%d Y=%d", sumX, sumY)
	}
}

func TestMouseButtonsAndWheelActions(t *testing.T) {
	settings := config.Defaults()
	settings.Layers["base"]["south"] = model.Action{Key: "MOUSE_X2", Mode: "hold"}
	settings.Layers["base"]["east"] = model.Action{Key: "WHEEL_UP", Mode: "hold"}
	engine := NewEngine()
	got := engine.Step(model.GamepadState{Buttons: map[string]bool{"south": true, "east": true}}, settings, true, time.Unix(360, 0))
	if !slices.Contains(got.Events, input.ActionEvent{Action: "MOUSE_X2", Down: true}) {
		t.Fatalf("mouse button binding missing: %+v", got)
	}
	if len(got.Wheels) != 1 || got.Wheels[0] != 120 {
		t.Fatalf("wheel pulse missing: %+v", got)
	}
}

func TestCustomCursorActionsAndTapWheel(t *testing.T) {
	settings := config.Defaults()
	settings.Layers["base"]["south"] = model.Action{Key: config.ActionCursorSlowToggle, Mode: "tap"}
	settings.Layers["base"]["north"] = model.Action{Key: config.ActionCursorHoldSlow, Mode: "hold"}
	settings.Layers["base"]["east"] = model.Action{Key: "WHEEL_DOWN", Mode: "tap"}
	engine := NewEngine()
	start := time.Unix(10, 0)
	pad := model.GamepadState{Axes: [4]float64{0, 0, 1, 0}}
	for i := 0; i < 50; i++ {
		engine.Step(pad, settings, true, start.Add(time.Duration(i)*4*time.Millisecond))
	}
	pad.Buttons = map[string]bool{"south": true, "east": true}
	first := engine.Step(pad, settings, true, start.Add(200*time.Millisecond))
	if !slices.Equal(first.Wheels, []int{-120}) || len(first.Events) != 0 {
		t.Fatalf("custom actions emitted unexpected input: %+v", first)
	}
	var settled Output
	for i := 1; i <= 100; i++ {
		settled = engine.Step(pad, settings, true, start.Add(200*time.Millisecond+time.Duration(i)*4*time.Millisecond))
		if len(settled.Wheels) != 0 {
			t.Fatalf("tap wheel repeated: %+v", settled)
		}
	}
	if settled.MouseX <= 0 || settled.MouseX >= first.MouseX {
		t.Errorf("slow toggle did not lower pointer speed: before %d, after %d", first.MouseX, settled.MouseX)
	}
	pad.Buttons = map[string]bool{"north": true}
	hold := engine.Step(pad, settings, true, start.Add(604*time.Millisecond))
	if !slices.Contains(hold.Events, input.ActionEvent{Action: "LALT", Down: true}) {
		t.Fatalf("cursor hold did not send the reveal key: %+v", hold)
	}
	inactive := engine.Step(pad, settings, false, start.Add(608*time.Millisecond))
	if !slices.Contains(inactive.Events, input.ActionEvent{Action: "LALT", Down: false}) {
		t.Fatalf("cursor reveal key was not released on focus loss: %+v", inactive)
	}
}

func TestSharedActionWaitsForAllBindingsToRelease(t *testing.T) {
	settings := config.Defaults()
	settings.Layers["base"]["south"] = model.Action{Key: "F", Mode: "hold"}
	settings.Layers["base"]["east"] = model.Action{Key: "F", Mode: "hold"}
	engine := NewEngine()
	start := time.Unix(370, 0)
	first := engine.Step(model.GamepadState{Buttons: map[string]bool{"south": true, "east": true}}, settings, true, start)
	if len(first.Events) != 1 || first.Events[0] != (input.ActionEvent{Action: "F", Down: true}) {
		t.Fatalf("shared binding should generate one key-down: %+v", first)
	}
	partial := engine.Step(model.GamepadState{Buttons: map[string]bool{"east": true}}, settings, true, start.Add(4*time.Millisecond))
	if len(partial.Events) != 0 {
		t.Fatalf("releasing one of two bindings released shared action: %+v", partial)
	}
	final := engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, start.Add(8*time.Millisecond))
	if len(final.Events) != 1 || final.Events[0] != (input.ActionEvent{Action: "F", Down: false}) {
		t.Fatalf("last binding release did not release shared action: %+v", final)
	}
}

func TestGlobalChordsConsumeBackAndMenuActions(t *testing.T) {
	settings := config.Defaults()
	engine := NewEngine()
	start := time.Unix(380, 0)
	pause := engine.Step(model.GamepadState{Buttons: map[string]bool{"back": true, "start": true}}, settings, true, start)
	if !pause.TogglePause || len(pause.Events) != 0 {
		t.Fatalf("Back+Start should toggle pause without mapped Back/Esc events: %+v", pause)
	}
	engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, start.Add(4*time.Millisecond))
	overlay := engine.Step(model.GamepadState{Buttons: map[string]bool{"back": true, "lb": true}}, settings, true, start.Add(8*time.Millisecond))
	if !overlay.ToggleOverlay || len(overlay.Events) != 0 {
		t.Fatalf("Back+LB should toggle overlay without Back/menu events: %+v", overlay)
	}
}

func TestLongPressAction(t *testing.T) {
	settings := config.Defaults()
	settings.Layers["base"]["west"] = model.Action{Key: "F", Mode: "long"}
	engine := NewEngine()
	pad := model.GamepadState{Buttons: map[string]bool{"west": true}}
	start := time.Now()
	if got := engine.Step(pad, settings, true, start); slices.Contains(got.Pressed, "F") {
		t.Fatal("long action activated before threshold")
	}
	if got := engine.Step(pad, settings, true, start.Add(400*time.Millisecond)); !slices.Contains(got.Pressed, "F") {
		t.Fatalf("long action did not activate: %+v", got)
	}
}

type recordedEvent struct {
	action string
	down   bool
}

type recordingSink struct {
	events []recordedEvent
}

func (s *recordingSink) SendAction(action string, down bool) error {
	s.events = append(s.events, recordedEvent{action: action, down: down})
	return nil
}

func (s *recordingSink) MoveMouse(_, _ int) error { return nil }
func (s *recordingSink) SendWheel(_ int) error    { return nil }

func TestL3SlowWalkTapPulse(t *testing.T) {
	settings := config.Defaults()
	if got := settings.Layers["base"]["l3"]; got.Key != "LCTRL" || got.Mode != "tap" {
		t.Fatalf("default base.l3 = %+v, want LCTRL tap", got)
	}
	engine := NewEngine()
	sink := &recordingSink{}
	dispatcher := input.NewDispatcher(sink)
	now := time.Unix(2000, 0)

	// Press L3 -> immediate LCTRL down, auto-released after tapDuration (~45ms) even while L3 stays held.
	down := engine.Step(model.GamepadState{Buttons: map[string]bool{"l3": true}}, settings, true, now)
	if err := dispatcher.Apply(input.Frame{Actions: down.Events}); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(down.Pressed, "LCTRL") {
		t.Fatalf("L3 press did not trigger LCTRL down: %+v", down)
	}
	mid := engine.Step(model.GamepadState{Buttons: map[string]bool{"l3": true}}, settings, true, now.Add(20*time.Millisecond))
	if err := dispatcher.Apply(input.Frame{Actions: mid.Events}); err != nil {
		t.Fatal(err)
	}
	if len(mid.Events) != 0 {
		t.Fatalf("LCTRL released too early at 20ms: %+v", mid)
	}
	up := engine.Step(model.GamepadState{Buttons: map[string]bool{"l3": true}}, settings, true, now.Add(50*time.Millisecond))
	if err := dispatcher.Apply(input.Frame{Actions: up.Events}); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(up.Released, "LCTRL") {
		t.Fatalf("LCTRL tap did not auto-release after ~45ms: %+v", up)
	}
	// Release L3, then press L3 again to toggle back.
	engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, now.Add(80*time.Millisecond))
	second := engine.Step(model.GamepadState{Buttons: map[string]bool{"l3": true}}, settings, true, now.Add(100*time.Millisecond))
	if err := dispatcher.Apply(input.Frame{Actions: second.Events}); err != nil {
		t.Fatal(err)
	}
	secondUp := engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, now.Add(150*time.Millisecond))
	if err := dispatcher.Apply(input.Frame{Actions: secondUp.Events}); err != nil {
		t.Fatal(err)
	}
	want := []recordedEvent{
		{action: "LCTRL", down: true},
		{action: "LCTRL", down: false},
		{action: "LCTRL", down: true},
		{action: "LCTRL", down: false},
	}
	if !slices.Equal(sink.events, want) {
		t.Fatalf("L3 slow-walk events = %+v, want %+v", sink.events, want)
	}
}

func TestL3RapidDoubleTapWithin45msProducesTwoDistinctPulses(t *testing.T) {
	settings := config.Defaults()
	engine := NewEngine()
	sink := &recordingSink{}
	dispatcher := input.NewDispatcher(sink)
	now := time.Unix(2050, 0)

	// Two taps only 20ms apart (< 45ms tapDuration) must emit two distinct down/up cycles
	// separated by a clean release gap rather than merging into one continuous hold.
	steps := []struct {
		at time.Duration
		l3 bool
	}{
		{0 * time.Millisecond, true},   // tap #1 press -> LCTRL down
		{10 * time.Millisecond, false}, // tap #1 release
		{20 * time.Millisecond, true},  // tap #2 press (20ms after tap #1, still inside 45ms)
		{30 * time.Millisecond, false}, // tap #2 release
		{45 * time.Millisecond, false}, // tap #1 ends -> LCTRL up, enters 15ms gap
		{52 * time.Millisecond, false}, // mid-gap -> must remain up
		{60 * time.Millisecond, false}, // gap ends -> tap #2 starts -> LCTRL down
		{85 * time.Millisecond, false}, // mid tap #2 -> remains down
		{105 * time.Millisecond, false}, // tap #2 ends -> LCTRL up
	}
	for _, step := range steps {
		out := engine.Step(model.GamepadState{Buttons: map[string]bool{"l3": step.l3}}, settings, true, now.Add(step.at))
		if err := dispatcher.Apply(input.Frame{Actions: out.Events}); err != nil {
			t.Fatal(err)
		}
		if step.at == 45*time.Millisecond && !slices.Contains(out.Released, "LCTRL") {
			t.Fatalf("expected LCTRL release edge at 45ms between queued taps, got %+v", out)
		}
		if step.at == 52*time.Millisecond && len(out.Events) != 0 {
			t.Fatalf("expected silent release gap at 52ms, got %+v", out.Events)
		}
		if step.at == 60*time.Millisecond && !slices.Contains(out.Pressed, "LCTRL") {
			t.Fatalf("expected second LCTRL press edge after 15ms gap at 60ms, got %+v", out)
		}
		if step.at == 105*time.Millisecond && !slices.Contains(out.Released, "LCTRL") {
			t.Fatalf("expected second LCTRL release edge at 105ms, got %+v", out)
		}
	}

	want := []recordedEvent{
		{action: "LCTRL", down: true},
		{action: "LCTRL", down: false},
		{action: "LCTRL", down: true},
		{action: "LCTRL", down: false},
	}
	if !slices.Equal(sink.events, want) {
		t.Fatalf("rapid double-tap L3 events = %+v, want %+v", sink.events, want)
	}
}

func TestLTAnalogTriggerEndToEndMouseRight(t *testing.T) {
	settings := config.Defaults()
	engine := NewEngine()
	sink := &recordingSink{}
	dispatcher := input.NewDispatcher(sink)
	now := time.Unix(2100, 0)

	// Sweep LT analog trigger 0.0 -> 0.1 (below threshold) -> 0.8 (active) -> 0.8 (held) -> 0.0 (released).
	samples := []float64{0.0, 0.1, 0.8, 0.8, 0.0}
	for index, trigger := range samples {
		out := engine.Step(model.GamepadState{Triggers: [2]float64{trigger, 0}}, settings, true, now.Add(time.Duration(index*4)*time.Millisecond))
		if err := dispatcher.Apply(input.Frame{Actions: out.Events}); err != nil {
			t.Fatal(err)
		}
	}
	want := []recordedEvent{
		{action: "MOUSE_RIGHT", down: true},
		{action: "MOUSE_RIGHT", down: false},
	}
	if !slices.Equal(sink.events, want) {
		t.Fatalf("LT analog trigger events = %+v, want %+v", sink.events, want)
	}

	// Digital ZL fallback (Switch 2 controllers) must also trigger LT -> MOUSE_RIGHT.
	sink.events = nil
	downZL := engine.Step(model.GamepadState{Buttons: map[string]bool{"zl": true}}, settings, true, now.Add(40*time.Millisecond))
	if err := dispatcher.Apply(input.Frame{Actions: downZL.Events}); err != nil {
		t.Fatal(err)
	}
	upZL := engine.Step(model.GamepadState{Buttons: map[string]bool{}}, settings, true, now.Add(60*time.Millisecond))
	if err := dispatcher.Apply(input.Frame{Actions: upZL.Events}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sink.events, want) {
		t.Fatalf("ZL digital trigger events = %+v, want %+v", sink.events, want)
	}
}
