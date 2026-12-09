package config

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"example.com/petit-planet-suite/internal/model"
)

func TestDefaultsAndPreservedZeroValues(t *testing.T) {
	defaults := Defaults()
	if defaults.CameraSensitivity != 3800 || defaults.VerticalScale != 0.8 || defaults.ResponseCurve != 1.45 || defaults.CursorSpeed != 2000 || defaults.CameraMode != "classic" || defaults.CameraLevel != 5 || defaults.CursorLevel != 5 || !defaults.AutoCursor || defaults.LeftDeadzone != 0.22 || defaults.RightDeadzone != 0.14 || math.Abs(defaults.TriggerThreshold-45.0/255.0) > 1e-12 || defaults.Vibration {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}
	settings := defaults
	settings.LeftDeadzone = 0
	settings.RightDeadzone = 0
	settings.TriggerThreshold = 0
	got := Normalize(settings)
	if got.LeftDeadzone != 0 || got.RightDeadzone != 0 || got.TriggerThreshold != 0 {
		t.Fatalf("Normalize changed intentional zero values: %+v", got)
	}
	if err := Validate(got); err != nil {
		t.Fatalf("valid zero deadzone/trigger values rejected: %v", err)
	}
}

func TestValidateAcceptsExactConfiguredBounds(t *testing.T) {
	settings := Defaults()
	settings.CameraSensitivity = 500
	settings.VerticalScale = 0.5
	settings.ResponseCurve = 1
	settings.CursorSpeed = 400
	settings.OverlayOpacity = 0.4
	if err := Validate(settings); err != nil {
		t.Fatalf("lower inclusive bounds rejected: %v", err)
	}
	settings.CameraSensitivity = 12000
	settings.VerticalScale = 1.2
	settings.ResponseCurve = 2.5
	settings.CursorSpeed = 6000
	settings.OverlayOpacity = 0.95
	if err := Validate(settings); err != nil {
		t.Fatalf("upper inclusive bounds rejected: %v", err)
	}
}

func TestValidateRejectsInvalidValuesAndActions(t *testing.T) {
	for name, edit := range map[string]func(*model.Settings){
		"infinity":         func(s *model.Settings) { s.CameraSensitivity = math.Inf(1) },
		"nan":              func(s *model.Settings) { s.VerticalScale = math.NaN() },
		"range":            func(s *model.Settings) { s.CursorSpeed = 6001 },
		"camera minimum":   func(s *model.Settings) { s.CameraSensitivity = 499.99 },
		"vertical maximum": func(s *model.Settings) { s.VerticalScale = 1.21 },
		"curve minimum":    func(s *model.Settings) { s.ResponseCurve = 0.99 },
		"cursor minimum":   func(s *model.Settings) { s.CursorSpeed = 399.99 },
		"opacity minimum":  func(s *model.Settings) { s.OverlayOpacity = 0.39 },
		"action":           func(s *model.Settings) { s.Layers["base"]["south"] = model.Action{Key: "NOT_A_KEY", Mode: "hold"} },
		"mode":             func(s *model.Settings) { s.Layers["rb"]["west"] = model.Action{Key: "F", Mode: "sometimes"} },
	} {
		t.Run(name, func(t *testing.T) {
			settings := Defaults()
			edit(&settings)
			if err := Validate(settings); err == nil {
				t.Fatal("invalid settings unexpectedly validated")
			}
		})
	}
}

func TestValidateKeyboardChordsMouseAndWheelActions(t *testing.T) {
	settings := Defaults()
	settings.Layers["base"]["south"] = model.Action{Key: "CTRL+LSHIFT+A", Mode: "hold"}
	settings.Layers["base"]["east"] = model.Action{Key: "MOUSE_MIDDLE", Mode: "hold"}
	settings.Layers["rb"]["west"] = model.Action{Key: "MOUSE_X2", Mode: "hold"}
	settings.Layers["menu"]["east"] = model.Action{Key: "WHEEL_UP", Mode: "tap"}
	if err := Validate(settings); err != nil {
		t.Fatalf("supported chord or pointer actions rejected: %v", err)
	}
	for _, key := range []string{"CTRL++A", "CTRL+NO_SUCH_KEY"} {
		settings.Layers["base"]["south"] = model.Action{Key: key, Mode: "hold"}
		if err := Validate(settings); err == nil {
			t.Errorf("invalid custom action %q was accepted", key)
		}
	}
}

func TestDecodeMigratesLegacyPreset(t *testing.T) {
	got, err := Decode([]byte(`{"schemaVersion":1,"profile":"legacy","cameraSensitivity":4000,"layers":{"base":{"south":{"key":"SPACE","mode":"hold"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != CurrentSchema || got.Profile != "legacy" || got.OverlayPosition != "top-right" || !got.MappingEnabled {
		t.Fatalf("legacy settings were not migrated: %+v", got)
	}
}

func TestDecodeRejectsInvalidAndTrailingJSON(t *testing.T) {
	for _, data := range []string{`{"unknown":true}`, `{} {}`, `{"cameraSensitivity":null}`, `null`} {
		if _, err := Decode([]byte(data)); err == nil {
			t.Fatalf("Decode(%q) succeeded", data)
		}
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	want := Defaults()
	want.LeftDeadzone = 0.23
	want.Layers["rb"]["south"] = model.Action{Key: "K", Mode: "tap"}
	data, err := Encode(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.LeftDeadzone-want.LeftDeadzone) > 1e-9 || got.CameraSensitivity != want.CameraSensitivity || got.Layers["rb"]["south"].Key != "K" {
		t.Fatalf("round trip lost settings: %+v", got)
	}
}

func TestDecodeLegacyINIRangeViolationIsReported(t *testing.T) {
	if _, err := DecodeLegacyINI([]byte("CameraSpeed=200\n")); err == nil {
		t.Fatal("legacy values that cannot fit the new supported range were silently accepted")
	}
}

func TestLoadOptionalLegacyINIFromNewConfigDirectory(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "config.ini")
	if err := os.WriteFile(legacy, []byte("CameraSpeed=3000\nCursorSpeed=680\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := Load(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if settings.CameraSensitivity != 3800 || settings.CursorSpeed != 2000 {
		t.Fatalf("local legacy config was not imported: %+v", settings)
	}
}

func TestDecodeLegacyINIImportsKnownFields(t *testing.T) {
	got, err := DecodeLegacyINI([]byte("[General]\nCameraSpeed=3000\nCursorSpeed=680\nLeftDeadzone=0.22\nRightDeadzone=0.14\nRightCurve=1.90\nTriggerThreshold=45\nInvertY=false\nOnlyInGame=true\nEnableFeedbackVibration=false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.CameraSensitivity != 3800 || got.CursorSpeed != 2000 || got.LeftDeadzone != 0.22 || got.RightDeadzone != 0.14 || got.ResponseCurve != 1.85 || math.Abs(got.TriggerThreshold-45.0/255) > 1e-9 || got.GlobalTest || got.Vibration {
		t.Fatalf("legacy values were not migrated: %+v", got)
	}
}

func TestCatalogBindingsAndLabelsMatchAcrossPresetsAndLayers(t *testing.T) {
	if len(Catalog.Buttons) != 18 || len(Catalog.Presets) != 3 || len(Catalog.Layers) != 3 {
		t.Fatalf("catalog no longer covers all controller buttons, presets, and layers: buttons=%d presets=%d layers=%d", len(Catalog.Buttons), len(Catalog.Presets), len(Catalog.Layers))
	}
	for _, presetID := range []string{"standard", "nintendo", "playstation"} {
		settings := Preset(presetID)
		if presetID == "nintendo" && settings.Layers["base"]["south"].Key != "ESC" {
			t.Errorf("%s face-button swap did not swap behavior with labels: %+v", presetID, settings.Layers["base"])
		}
		for layer := range settings.Layers {
			for _, button := range Catalog.Buttons {
				action := Binding(settings, layer, button)
				if action.Label != "" {
					t.Fatalf("presentation metadata leaked into action binding: %s.%s=%+v", layer, button, action)
				}
				label := BindingLabel(action, layer, button)
				if action.Key == "" && label != "未设置" {
					t.Errorf("%s.%s empty binding label=%q", layer, button, label)
				}
				if action.Key != "" && (label == "" || label == action.Key) {
					t.Errorf("%s.%s has no semantic label: %+v", layer, button, action)
				}
			}
		}
	}
	defaults := Defaults()
	for _, tt := range []struct{ button, key, label string }{{"east", "ESC", "返回"}, {"rb", "Q", "表情/更多"}, {"l3", "LCTRL", "慢走"}, {"r3", ActionToggleAltCursor, "光标"}, {"lb", "TAB", "工具环"}, {"south", "SPACE", "翻越"}, {"dpadDown", "Z", "餐食"}, {"start", "ESC", "手机"}, {"back", "J", "备忘录"}} {
		action := Binding(defaults, "base", tt.button)
		if action.Key != tt.key || BindingLabel(action, "base", tt.button) != tt.label {
			t.Errorf("base.%s=%+v label=%q; want %s %q", tt.button, action, BindingLabel(action, "base", tt.button), tt.key, tt.label)
		}
	}
	if got := Binding(Preset("standard"), "rb", "dpadLeft").Key; got != "G" {
		t.Fatalf("RB+left=%q, want G", got)
	}
	if got := BindingLabel(Binding(defaults, "base", "backLong"), "base", "backLong"); got != "切追踪" {
		t.Fatalf("long Back label=%q, want 切追踪", got)
	}
}

func TestCameraLevelsAndModesDeriveStableValues(t *testing.T) {
	wantCamera := []float64{1200, 1800, 2400, 3000, 3800, 4800, 6000, 7400, 9000, 11000}
	wantCursor := []float64{600, 950, 1300, 1650, 2000, 2500, 3100, 3800, 4600, 5500}
	if !reflect.DeepEqual(Catalog.CameraSpeeds, wantCamera) || !reflect.DeepEqual(Catalog.CursorSpeeds, wantCursor) {
		t.Fatalf("camera level tables changed: %+v %+v", Catalog.CameraSpeeds, Catalog.CursorSpeeds)
	}
	for id, mode := range Catalog.CameraModes {
		settings := Defaults()
		settings.CameraMode = id
		settings.CameraLevel = 5
		settings.CursorLevel = 5
		got, err := SyncControls(settings)
		if err != nil {
			t.Fatal(err)
		}
		if got.ResponseCurve != mode.Curve || got.CameraSensitivity != 3800 || got.CursorSpeed != 2000 {
			t.Errorf("mode %s derived incorrect controls: %+v", id, got)
		}
	}
}

func TestDecodeMigratesOldLabelsAndCursorDefaults(t *testing.T) {
	for _, speed := range []float64{900, 680} {
		payload, err := json.Marshal(map[string]any{"schemaVersion": 3, "cursorSpeed": speed, "cameraSensitivity": 3800, "responseCurve": 1.45, "layers": map[string]any{"base": map[string]any{"east": map[string]any{"key": "ESC", "mode": "tap", "label": "表情"}, "l3": map[string]any{"key": "LSHIFT", "mode": "hold", "label": "慢走"}, "lb": map[string]any{"key": "TAB", "mode": "tap"}, "rb": map[string]any{"key": "Q", "mode": "tap"}}}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(payload)
		if err != nil {
			t.Fatal(err)
		}
		if got.CursorSpeed != 2000 || got.CursorLevel != 5 || got.Layers["base"]["east"].Key != "ESC" || got.Layers["base"]["east"].Label != "" || got.Layers["base"]["l3"].Key != "LCTRL" || got.Layers["base"]["lb"].Mode != "hold" {
			t.Errorf("old default profile was not repaired: %+v", got)
		}
	}
	for _, action := range []string{`{"key":"Q","mode":"tap"}`, `{"key":"Q","mode":"tap","label":"表情"}`, `{"key":"ESC","mode":"tap","label":"表情"}`} {
		payload := []byte(`{"schemaVersion":3,"profile":"标准映射","layers":{"base":{"east":` + action + `}}}`)
		got, err := Decode(payload)
		if err != nil {
			t.Fatal(err)
		}
		if east := got.Layers["base"]["east"]; east.Key != "ESC" || east.Label != "" {
			t.Errorf("legacy east button mismatch was not repaired: %+v", east)
		}
	}
}

func TestDecodeKeepsCustomCursorAndMapsOldCameraLevels(t *testing.T) {
	payload := []byte(`{"schemaVersion":3,"cameraSensitivity":7500,"cursorSpeed":3200,"responseCurve":1.85}`)
	got, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	if got.CameraLevel != 8 || got.CursorLevel != 7 || got.CameraSensitivity != 7400 || got.CursorSpeed != 3100 || got.CameraMode != "precise" {
		t.Fatalf("custom settings were not mapped to nearby controls: %+v", got)
	}
}

func TestCursorSpeedLimitsIncludeHighDPIRange(t *testing.T) {
	settings := Defaults()
	settings.CursorSpeed = 6000
	if err := Validate(settings); err != nil {
		t.Fatal(err)
	}
	settings.CursorSpeed = 6000.01
	if err := Validate(settings); err == nil {
		t.Fatal("cursor speed over 6000 was accepted")
	}
}
