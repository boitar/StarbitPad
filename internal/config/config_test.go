package config

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"example.com/petit-planet-suite/internal/model"
)

func TestDefaultsAndPreservedZeroValues(t *testing.T) {
	defaults := Defaults()
	if defaults.CameraSensitivity != 3500 || defaults.VerticalScale != 0.8 || defaults.ResponseCurve != 1.4 || defaults.CursorSpeed != 900 || defaults.LeftDeadzone != 0.22 || defaults.RightDeadzone != 0.14 || math.Abs(defaults.TriggerThreshold-45.0/255.0) > 1e-12 || defaults.Vibration {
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
	settings.CursorSpeed = 200
	settings.OverlayOpacity = 0.4
	if err := Validate(settings); err != nil {
		t.Fatalf("lower inclusive bounds rejected: %v", err)
	}
	settings.CameraSensitivity = 12000
	settings.VerticalScale = 1.2
	settings.ResponseCurve = 2.5
	settings.CursorSpeed = 3000
	settings.OverlayOpacity = 0.95
	if err := Validate(settings); err != nil {
		t.Fatalf("upper inclusive bounds rejected: %v", err)
	}
}

func TestValidateRejectsInvalidValuesAndActions(t *testing.T) {
	for name, edit := range map[string]func(*model.Settings){
		"infinity":         func(s *model.Settings) { s.CameraSensitivity = math.Inf(1) },
		"nan":              func(s *model.Settings) { s.VerticalScale = math.NaN() },
		"range":            func(s *model.Settings) { s.CursorSpeed = 4001 },
		"camera minimum":   func(s *model.Settings) { s.CameraSensitivity = 499.99 },
		"vertical maximum": func(s *model.Settings) { s.VerticalScale = 1.21 },
		"curve minimum":    func(s *model.Settings) { s.ResponseCurve = 0.99 },
		"cursor minimum":   func(s *model.Settings) { s.CursorSpeed = 199.99 },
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
	if settings.CameraSensitivity != 3500 || settings.CursorSpeed != 900 {
		t.Fatalf("local legacy config was not imported: %+v", settings)
	}
}

func TestDecodeLegacyINIImportsKnownFields(t *testing.T) {
	got, err := DecodeLegacyINI([]byte("[General]\nCameraSpeed=3000\nCursorSpeed=680\nLeftDeadzone=0.22\nRightDeadzone=0.14\nRightCurve=1.90\nTriggerThreshold=45\nInvertY=false\nOnlyInGame=true\nEnableFeedbackVibration=false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.CameraSensitivity != 3500 || got.CursorSpeed != 900 || got.LeftDeadzone != 0.22 || got.RightDeadzone != 0.14 || got.ResponseCurve != 1.9 || math.Abs(got.TriggerThreshold-45.0/255) > 1e-9 || got.GlobalTest || got.Vibration {
		t.Fatalf("legacy values were not migrated: %+v", got)
	}
}
