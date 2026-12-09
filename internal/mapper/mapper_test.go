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

func TestLayerButtonPressedAfterLayerChangeMapsNormally(t *testing.T) {
	settings := config.Defaults()
	engine := NewEngine()
	start := time.Unix(100, 0)
	engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true}}, settings, true, start)
	got := engine.Step(model.GamepadState{Buttons: map[string]bool{"rb": true, "south": true}}, settings, true, start.Add(4*time.Millisecond))
	if got.Layer != "rb" || !slices.Contains(got.Pressed, "N") {
		t.Fatalf("new press in active RB layer was lost: %+v", got)
	}
}

func TestCursorToggleIsEdgeTriggered(t *testing.T) {
	engine := NewEngine()
	settings := config.Defaults()
	start := time.Unix(200, 0)
	chord := model.GamepadState{Buttons: map[string]bool{"rb": true, "r3": true}}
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
