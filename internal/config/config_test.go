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
	if !defaults.QuickMenu.Enabled || defaults.QuickMenu.Style != "direct" || defaults.QuickMenu.HoldMs != 160 || defaults.QuickMenu.Opacity != DefaultQuickMenuOpacity || len(defaults.QuickMenu.Sectors) != 8 || defaults.QuickMenu.Sectors[7].ID != "home" || defaults.QuickMenu.Home != DefaultHomePoint || defaults.QuickMenu.Sectors[7].ScreenPoint != DefaultHomePoint {
		t.Fatalf("quick-menu defaults are incomplete: %+v", defaults.QuickMenu)
	}
	zeroNormalized := Normalize(model.Settings{})
	if !zeroNormalized.QuickMenu.Enabled || zeroNormalized.QuickMenu.Style != "direct" || zeroNormalized.QuickMenu.Opacity != DefaultQuickMenuOpacity {
		t.Fatalf("zero-value settings lost the default quick menu: %+v", zeroNormalized.QuickMenu)
	}
	if !defaults.SoundEnabled {
		t.Fatal("sound should be enabled by default")
	}
}

func TestSoundSettingMigrationAndPersistence(t *testing.T) {
	legacy, err := Decode([]byte(`{"schemaVersion":6,"profile":"标准映射"}`))
	if err != nil || !legacy.SoundEnabled {
		t.Fatalf("legacy settings did not enable sounds by default: %+v %v", legacy, err)
	}
	legacy, err = Decode([]byte(`{"schemaVersion":6,"soundEnabled":false}`))
	if err != nil || legacy.SoundEnabled {
		t.Fatalf("explicit mute was not preserved: %+v %v", legacy, err)
	}
	settings := Defaults()
	settings.SoundEnabled = false
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, settings); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || loaded.SoundEnabled {
		t.Fatalf("mute did not survive config persistence: %+v %v", loaded, err)
	}
}

func TestQuickMenuUpgradeValidationAndPersistence(t *testing.T) {
	legacy, err := Decode([]byte(`{"schemaVersion":5,"profile":"标准映射"}`))
	if err != nil || !legacy.QuickMenu.Enabled || legacy.QuickMenu.Style != "direct" || legacy.QuickMenu.Opacity != DefaultQuickMenuOpacity || len(legacy.QuickMenu.Sectors) != 8 {
		t.Fatalf("legacy settings were not upgraded: %+v %v", legacy.QuickMenu, err)
	}
	// Schema < 9 with old default radial and no new opacity field migrates gently to direct.
	legacyRadial, err := Decode([]byte(`{"schemaVersion":8,"quickMenu":{"enabled":true,"style":"radial","holdMs":160}}`))
	if err != nil || legacyRadial.QuickMenu.Style != "direct" || legacyRadial.QuickMenu.Opacity != DefaultQuickMenuOpacity || legacyRadial.SchemaVersion != CurrentSchema {
		t.Fatalf("schema 8 default radial was not migrated to direct: %+v %v", legacyRadial.QuickMenu, err)
	}
	// Legacy pad style normalizes cleanly to direct.
	legacyPad, err := Decode([]byte(`{"schemaVersion":8,"quickMenu":{"enabled":true,"style":"pad","holdMs":160}}`))
	if err != nil || legacyPad.QuickMenu.Style != "direct" {
		t.Fatalf("legacy pad style was not normalized to direct: %+v %v", legacyPad.QuickMenu, err)
	}
	// Once on current schema (v9), explicitly choosing radial MUST be preserved across Decode/Save.
	explicitRadial, err := Decode([]byte(`{"schemaVersion":9,"quickMenu":{"enabled":true,"style":"radial","holdMs":160,"opacity":0.82}}`))
	if err != nil || explicitRadial.QuickMenu.Style != "radial" || math.Abs(explicitRadial.QuickMenu.Opacity-0.82) > 1e-9 {
		t.Fatalf("v9 explicit radial choice was overwritten: %+v %v", explicitRadial.QuickMenu, err)
	}
	// Legacy schema with new v9 field already customized preserves radial as well.
	customizedLegacy, err := Decode([]byte(`{"schemaVersion":8,"quickMenu":{"enabled":true,"style":"radial","holdMs":160,"opacity":0.9}}`))
	if err != nil || customizedLegacy.QuickMenu.Style != "radial" || math.Abs(customizedLegacy.QuickMenu.Opacity-0.9) > 1e-9 {
		t.Fatalf("customized quickMenu opacity+radial was overwritten: %+v %v", customizedLegacy.QuickMenu, err)
	}
	// Opacity normalization safely clamps zero/underflow/overflow without making the menu invisible.
	for _, tc := range []struct{ in, want float64 }{
		{0, DefaultQuickMenuOpacity},
		{math.NaN(), DefaultQuickMenuOpacity},
		{0.1, MinQuickMenuOpacity},
		{0.35, 0.35},
		{0.76, 0.76},
		{1.0, 1.0},
		{1.8, MaxQuickMenuOpacity},
	} {
		got := NormalizeQuickMenu(model.QuickMenu{Enabled: true, Style: "direct", HoldMs: 160, Opacity: tc.in})
		if math.Abs(got.Opacity-tc.want) > 1e-9 {
			t.Fatalf("NormalizeQuickMenu(opacity=%v) = %v, want %v", tc.in, got.Opacity, tc.want)
		}
	}
	// Direct ValidateQuickMenu rejects out-of-range opacity.
	for _, bad := range []float64{0, 0.34, 1.01, math.NaN(), math.Inf(1)} {
		m := DefaultQuickMenu()
		m.Opacity = bad
		if err := ValidateQuickMenu(m); err == nil {
			t.Fatalf("ValidateQuickMenu accepted invalid opacity %v", bad)
		}
	}

	settings := Defaults()
	settings.QuickMenu.Style = "radial"
	settings.QuickMenu.Opacity = 0.62
	settings.QuickMenu.Home = model.ScreenPoint{RX: .42, RY: .73, Calibrated: true}
	settings.QuickMenu.Sectors[7].ScreenPoint = settings.QuickMenu.Home
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, settings); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.QuickMenu.Style != "radial" || math.Abs(got.QuickMenu.Opacity-0.62) > 1e-9 || got.QuickMenu.Home != settings.QuickMenu.Home || got.QuickMenu.Sectors[7].ScreenPoint != settings.QuickMenu.Home {
		t.Fatalf("quick-menu settings did not survive persistence: %+v", got.QuickMenu)
	}
	for name, mutate := range map[string]func(*model.Settings){"style": func(s *model.Settings) { s.QuickMenu.Style = "other" }, "hold": func(s *model.Settings) { s.QuickMenu.HoldMs = 20 }, "slot": func(s *model.Settings) { s.QuickMenu.Sectors[0].Key = "NOT_A_KEY" }, "coordinates": func(s *model.Settings) {
		s.QuickMenu.Home.RX = 2
		s.QuickMenu.Sectors[7].ScreenPoint = s.QuickMenu.Home
	}} {
		t.Run(name, func(t *testing.T) {
			invalid := Defaults()
			mutate(&invalid)
			if err := Validate(invalid); err == nil {
				t.Fatal("invalid quick-menu setting accepted")
			}
		})
	}
}

func TestLegacyHomePointReceivesDefaultCalibration(t *testing.T) {
	legacy, err := Decode([]byte(`{"schemaVersion":6,"quickMenu":{"enabled":true,"style":"radial","holdMs":160,"home":{"rx":0,"ry":0,"calibrated":false}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if legacy.QuickMenu.Home != DefaultHomePoint || legacy.QuickMenu.Sectors[7].ScreenPoint != DefaultHomePoint || legacy.SchemaVersion != CurrentSchema {
		t.Fatalf("legacy home point was not migrated: %+v", legacy.QuickMenu)
	}
	settings := Defaults()
	settings.QuickMenu = SetHomePoint(settings.QuickMenu, model.ScreenPoint{})
	data, err := Encode(settings)
	if err != nil {
		t.Fatal(err)
	}
	cleared, err := Decode(data)
	if err != nil || cleared.QuickMenu.Home.Calibrated {
		t.Fatalf("explicitly cleared home point was restored: %+v %v", cleared.QuickMenu.Home, err)
	}
}

func TestSetHomePointUpdatesCalibrationWithoutLosingSelectedSlots(t *testing.T) {
	menu := Defaults().QuickMenu
	menu.Sectors[0] = MenuSlot("map", menu.Home)
	point := model.ScreenPoint{RX: .42, RY: .73, Calibrated: true}
	updated := SetHomePoint(menu, point)
	if updated.Home != point || updated.Sectors[7].ScreenPoint != point || updated.Sectors[0].ID != "map" {
		t.Fatalf("home calibration changed slot configuration or was not applied: %+v", updated)
	}
	cleared := SetHomePoint(updated, model.ScreenPoint{})
	if cleared.Home.Calibrated || cleared.Sectors[7].Calibrated || cleared.Sectors[0].ID != "map" {
		t.Fatalf("clearing calibration changed slot configuration or left stale coordinates: %+v", cleared)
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
	expected := map[string]map[string]model.Action{
		"base": {
			"lt": {Key: "MOUSE_RIGHT", Mode: "hold"}, "rt": {Key: "MOUSE_LEFT", Mode: "hold"},
			"lb": {Key: "TAB", Mode: "hold"}, "rb": {Key: "Q", Mode: "tap"},
			"south": {Key: "SPACE", Mode: "hold"}, "east": {Key: "ESC", Mode: "tap"},
			"west": {Key: "F", Mode: "hold"}, "north": {Key: "E", Mode: "tap"},
			"ls": {Key: "WASD", Mode: "hold"}, "rs": {Key: "MOUSE_MOVE", Mode: "hold"},
			"l3": {Key: "LCTRL", Mode: "tap"}, "r3": {Key: ActionToggleAltCursor, Mode: "tap"},
			"dpadUp": {Key: "M", Mode: "hold"}, "dpadDown": {Key: "Z", Mode: "hold"},
			"dpadLeft": {Key: "WHEEL_UP", Mode: "tap"}, "dpadRight": {Key: "WHEEL_DOWN", Mode: "tap"},
			"back": {Key: "J", Mode: "short"}, "start": {Key: "ESC", Mode: "tap"},
		},
		"rb": {
			"south": {Key: "N", Mode: "hold"}, "east": {Key: "K", Mode: "hold"},
			"west": {Key: "T", Mode: "hold"}, "north": {Key: "R", Mode: "hold"},
			"lb": {Key: "C", Mode: "hold"}, "dpadUp": {Key: "L", Mode: "hold"},
			"dpadDown": {Key: "X", Mode: "hold"}, "dpadLeft": {Key: "G", Mode: "hold"},
			"dpadRight": {Key: "F3", Mode: "hold"}, "start": {Key: "P", Mode: "tap"},
			"back": {Key: "Y", Mode: "tap"}, "r3": {Key: ActionToggleAltCursor, Mode: "tap"},
		},
		"menu": {
			"dpadUp": {Key: "W", Mode: "hold"}, "dpadDown": {Key: "S", Mode: "hold"},
			"dpadLeft": {Key: "A", Mode: "hold"}, "dpadRight": {Key: "D", Mode: "hold"},
			"south": {Key: "MOUSE_LEFT", Mode: "hold"}, "east": {Key: "ESC", Mode: "tap"},
			"rt": {Key: "MOUSE_LEFT", Mode: "hold"}, "r3": {Key: ActionToggleAltCursor, Mode: "tap"},
		},
	}
	for _, presetID := range []string{"standard", "nintendo", "playstation"} {
		settings := Preset(presetID)
		wantLayers := map[string]map[string]model.Action{}
		for layer, actions := range expected {
			wantLayers[layer] = make(map[string]model.Action, len(actions))
			for button, action := range actions {
				wantLayers[layer][button] = action
			}
		}
		if presetID == "nintendo" {
			for _, actions := range wantLayers {
				for _, pair := range [][2]string{{"south", "east"}, {"west", "north"}} {
					first, firstOK := actions[pair[0]]
					second, secondOK := actions[pair[1]]
					delete(actions, pair[0])
					delete(actions, pair[1])
					if secondOK {
						actions[pair[0]] = second
					}
					if firstOK {
						actions[pair[1]] = first
					}
				}
			}
		}
		for _, layer := range []string{"base", "rb", "menu"} {
			for _, button := range Catalog.Buttons {
				action := Binding(settings, layer, button)
				want := wantLayers[layer][button]
				if button == "ls" {
					want = model.Action{Key: "WASD", Mode: "hold"}
				} else if button == "rs" {
					want = model.Action{Key: "MOUSE_MOVE", Mode: "hold"}
				} else if want.Mode == "" {
					want = model.Action{Mode: "hold"}
				}
				if action.Key != want.Key || action.Mode != want.Mode {
					t.Errorf("%s.%s.%s action=%+v, want %+v", presetID, layer, button, action, want)
				}
				if action.Label != "" {
					t.Fatalf("presentation metadata leaked into action binding: %s.%s=%+v", layer, button, action)
				}
				label := BindingLabel(action, layer, button)
				if action.Key == "" && label != "未设置" {
					t.Errorf("%s.%s empty binding label=%q", layer, button, label)
				}
				wantLabel := "未设置"
				if action.Key != "" {
					wantLabel = Catalog.ButtonLabels[button][action.Key]
					if wantLabel == "" {
						wantLabel = Catalog.LayerLabels[layer][action.Key]
					}
					if wantLabel == "" {
						wantLabel = Catalog.Semantics[action.Key]
					}
					if wantLabel == "" {
						wantLabel = action.Key
					}
					wantLabel += Catalog.ButtonSuffixes[layer][button]
				}
				if label != wantLabel {
					t.Errorf("%s.%s.%s label=%q, want %q for action %s", presetID, layer, button, label, wantLabel, action.Key)
				}
			}
		}
	}
	defaults := Defaults()
	for _, tt := range []struct{ button, key, label string }{{"east", "ESC", "返回"}, {"rb", "Q", "表情/菜单"}, {"l3", "LCTRL", "慢走"}, {"r3", ActionToggleAltCursor, "光标"}, {"lb", "TAB", "工具"}, {"south", "SPACE", "跳跃"}, {"dpadDown", "Z", "食物"}, {"start", "ESC", "手机"}, {"back", "J", "备忘"}} {
		action := Binding(defaults, "base", tt.button)
		if action.Key != tt.key || BindingLabel(action, "base", tt.button) != tt.label {
			t.Errorf("base.%s=%+v label=%q; want %s %q", tt.button, action, BindingLabel(action, "base", tt.button), tt.key, tt.label)
		}
	}
	if got := BindingLabel(Binding(defaults, "rb", "dpadLeft"), "rb", "dpadLeft"); got != "生活指南" {
		t.Fatalf("RB+left label=%q, want 生活指南", got)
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
		if got.CursorSpeed != 2000 || got.CursorLevel != 5 || got.Layers["base"]["east"].Key != "ESC" || got.Layers["base"]["east"].Label != "" || got.Layers["base"]["l3"].Key != "LCTRL" || got.Layers["base"]["l3"].Mode != "tap" || got.Layers["base"]["l3"].Label != "" || got.Layers["base"]["lb"].Mode != "hold" {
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

func TestDecodeUsesActualKeysForMigratedDefaultLabels(t *testing.T) {
	payload := []byte(`{"schemaVersion":3,"profile":"Xbox / XInput","layers":{"base":{"east":{"key":"ESC","mode":"tap","label":"表情"},"rb":{"key":"Q","mode":"tap","label":"更多"},"l3":{"key":"LSHIFT","mode":"hold","label":"慢走"}}}}`)
	got, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ button, layer, key, label string }{
		{"east", "base", "ESC", "返回"},
		{"rb", "base", "Q", "表情/菜单"},
		{"l3", "base", "LSHIFT", "奔跑"},
	} {
		action := Binding(got, tt.layer, tt.button)
		if action.Key != tt.key || BindingLabel(action, tt.layer, tt.button) != tt.label {
			t.Errorf("migrated %s.%s=%+v label=%q, want %s %q", tt.layer, tt.button, action, BindingLabel(action, tt.layer, tt.button), tt.key, tt.label)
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

func TestDecodeMigratesL3SlowWalkToTapAndNormalizesAliases(t *testing.T) {
	legacy7, err := Decode([]byte(`{"schemaVersion":7,"profile":"PlayStation 习惯","layers":{"base":{"l3":{"key":"LCTRL","mode":"hold"},"lt":{"key":"MouseRight","mode":"hold"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if l3 := legacy7.Layers["base"]["l3"]; l3.Key != "LCTRL" || l3.Mode != "tap" {
		t.Fatalf("schema 7 builtin profile l3 was not migrated to tap: %+v", l3)
	}
	if lt := legacy7.Layers["base"]["lt"]; lt.Key != "MOUSE_RIGHT" || lt.Mode != "hold" {
		t.Fatalf("MouseRight alias was not canonicalized: %+v", lt)
	}
	alias, err := Decode([]byte(`{"schemaVersion":7,"layers":{"base":{"l3":{"key":"LeftCtrl","mode":"hold"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if l3 := alias.Layers["base"]["l3"]; l3.Key != "LCTRL" || l3.Mode != "tap" {
		t.Fatalf("LeftCtrl alias on default builtin profile was not canonicalized and migrated: %+v", l3)
	}

	// Custom user profiles must keep explicit LCTRL hold untouched across schema v8 migration.
	custom, err := Decode([]byte(`{"schemaVersion":7,"profile":"我的慢走按住方案","layers":{"base":{"l3":{"key":"LCTRL","mode":"hold"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if l3 := custom.Layers["base"]["l3"]; l3.Key != "LCTRL" || l3.Mode != "hold" {
		t.Fatalf("custom profile l3 LCTRL hold was unexpectedly rewritten: %+v", l3)
	}
	customAlias, err := Decode([]byte(`{"schemaVersion":7,"profile":"Custom Hold","layers":{"base":{"l3":{"key":"LeftCtrl","mode":"hold"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if l3 := customAlias.Layers["base"]["l3"]; l3.Key != "LCTRL" || l3.Mode != "hold" {
		t.Fatalf("custom profile LeftCtrl hold should normalize key without changing mode: %+v", l3)
	}
}
