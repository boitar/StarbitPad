package config

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"example.com/petit-planet-suite/internal/model"
)

const CurrentSchema = 8

const (
	ActionCursorSlowToggle = "CURSOR_SLOW_TOGGLE"
	ActionCursorHoldSlow   = "CURSOR_HOLD_SLOW"
	ActionToggleAltCursor  = "toggle_alt_cursor"
	ActionHoldAltCursor    = "hold_alt_cursor"
)

var ErrInvalidSetting = errors.New("invalid settings")

var supportedButtons = map[string]bool{
	"south": true, "east": true, "west": true, "north": true,
	"lb": true, "rb": true, "back": true, "start": true, "l3": true, "r3": true,
	"dpadUp": true, "dpadDown": true, "dpadLeft": true, "dpadRight": true,
	"lt": true, "rt": true, "guide": true, "touchpad": true, "misc1": true, "backLong": true,
	"c":           true,
	"paddleLeft1": true, "paddleRight1": true, "paddleLeft2": true, "paddleRight2": true,
	"paddleLeft3": true, "paddleRight3": true, "paddleLeft4": true, "paddleRight4": true,
}

func Defaults() model.Settings {
	settings := model.Settings{
		SchemaVersion:    CurrentSchema,
		Profile:          "标准映射",
		Layers:           defaultLayers(),
		VerticalScale:    0.8,
		CameraMode:       "classic",
		CameraLevel:      5,
		CursorLevel:      5,
		AutoCursor:       true,
		ClickReleaseAlt:  true,
		LeftDeadzone:     0.22,
		RightDeadzone:    0.14,
		TriggerThreshold: 45.0 / 255.0,
		MappingEnabled:   true,
		SoundEnabled:     true,
		ToggleOverlayKey: "F9",
		OverlayPosition:  "top-right",
		OverlayOpacity:   0.76,
		OverlayCompact:   true,
		QuickMenu:        DefaultQuickMenu(),
	}
	deriveControls(&settings)
	return settings
}

func defaultLayers() map[string]map[string]model.Action {
	layers := make(map[string]map[string]model.Action)
	for name, bindings := range Catalog.Layers {
		layers[name] = make(map[string]model.Action)
		for button, action := range bindings {
			layers[name][button] = action
		}
	}
	return layers
}

// Normalize copies settings, fills structural defaults and preserves intentional zero values.
// Use Validate before saving untrusted or edited settings.
func Normalize(in model.Settings) model.Settings {
	d := Defaults()
	d.SchemaVersion = CurrentSchema
	if in.Profile != "" {
		d.Profile = in.Profile
	}
	d.SelectedDevice = in.SelectedDevice
	d.SelectedEcosystem = in.SelectedEcosystem
	d.Layers = cloneLayers(in.Layers)
	for name, actions := range d.Layers {
		if actions == nil {
			d.Layers[name] = make(map[string]model.Action)
		}
	}
	d.CameraSensitivity = in.CameraSensitivity
	d.VerticalScale = in.VerticalScale
	d.ResponseCurve = in.ResponseCurve
	d.CursorSpeed = in.CursorSpeed
	d.CameraMode, d.CameraLevel, d.CursorLevel = in.CameraMode, in.CameraLevel, in.CursorLevel
	d.AutoCursor, d.ClickReleaseAlt = in.AutoCursor, in.ClickReleaseAlt
	d.LeftDeadzone = in.LeftDeadzone
	d.RightDeadzone = in.RightDeadzone
	d.TriggerThreshold = in.TriggerThreshold
	d.InvertY = in.InvertY
	d.Vibration = in.Vibration
	d.GlobalTest = in.GlobalTest
	d.MappingEnabled = in.MappingEnabled
	d.SoundEnabled = in.SoundEnabled
	d.ToggleOverlayKey = in.ToggleOverlayKey
	d.OverlayEnabled = in.OverlayEnabled
	d.OverlayPosition = in.OverlayPosition
	d.OverlayOpacity = in.OverlayOpacity
	d.OverlayCompact = in.OverlayCompact
	quickMenu := in.QuickMenu
	if !quickMenu.Enabled && quickMenu.Style == "" && quickMenu.HoldMs == 0 && len(quickMenu.Sectors) == 0 && !quickMenu.Home.Calibrated {
		quickMenu.Enabled = true
	}
	d.QuickMenu = NormalizeQuickMenu(quickMenu)
	if d.ToggleOverlayKey == "" {
		d.ToggleOverlayKey = Defaults().ToggleOverlayKey
	}
	if d.OverlayPosition == "" {
		d.OverlayPosition = Defaults().OverlayPosition
	}
	return d
}

func cloneLayers(layers map[string]map[string]model.Action) map[string]map[string]model.Action {
	if layers == nil {
		return defaultLayers()
	}
	clone := defaultLayers()
	for name, actions := range layers {
		if actions == nil {
			clone[name] = nil
			continue
		}
		if clone[name] == nil {
			clone[name] = make(map[string]model.Action)
		}
		for button, action := range actions {
			action.Key = CanonicalAction(action.Key)
			action.Label = ""
			clone[name][button] = action
		}
	}
	return clone
}

func Validate(settings model.Settings) error {
	settings = Normalize(settings)
	if err := ValidateQuickMenu(settings.QuickMenu); err != nil {
		return err
	}
	checks := []struct {
		name            string
		value, min, max float64
	}{
		{"cameraSensitivity", settings.CameraSensitivity, 500, 12000},
		{"verticalScale", settings.VerticalScale, 0.50, 1.20},
		{"responseCurve", settings.ResponseCurve, 1.00, 2.50},
		{"cursorSpeed", settings.CursorSpeed, 400, 6000},
		{"leftDeadzone", settings.LeftDeadzone, 0, 0.8},
		{"rightDeadzone", settings.RightDeadzone, 0, 0.8},
		{"triggerThreshold", settings.TriggerThreshold, 0, 1},
		{"overlayOpacity", settings.OverlayOpacity, 0.40, 0.95},
	}
	if _, ok := Catalog.CameraModes[settings.CameraMode]; !ok {
		return fmt.Errorf("%w: unsupported cameraMode", ErrInvalidSetting)
	}
	if settings.CameraLevel < 1 || settings.CameraLevel > 10 || settings.CursorLevel < 1 || settings.CursorLevel > 10 {
		return fmt.Errorf("%w: levels must be between 1 and 10", ErrInvalidSetting)
	}
	for _, check := range checks {
		if math.IsNaN(check.value) || math.IsInf(check.value, 0) || check.value < check.min || check.value > check.max {
			return fmt.Errorf("%w: %s must be finite and between %g and %g (got %v)", ErrInvalidSetting, check.name, check.min, check.max, check.value)
		}
	}
	if settings.SelectedEcosystem != "" && !validEcosystem(settings.SelectedEcosystem) {
		return fmt.Errorf("%w: unsupported selectedEcosystem %q", ErrInvalidSetting, settings.SelectedEcosystem)
	}
	if !validHotkey(settings.ToggleOverlayKey) {
		return fmt.Errorf("%w: unsupported toggleOverlayKey %q", ErrInvalidSetting, settings.ToggleOverlayKey)
	}
	if !validPosition(settings.OverlayPosition) {
		return fmt.Errorf("%w: unsupported overlayPosition %q", ErrInvalidSetting, settings.OverlayPosition)
	}
	for layer, actions := range settings.Layers {
		if layer != "base" && layer != "rb" && layer != "menu" {
			return fmt.Errorf("%w: unsupported layer %q", ErrInvalidSetting, layer)
		}
		for button, action := range actions {
			if !supportedButtons[button] {
				return fmt.Errorf("%w: unsupported button %q in layer %q", ErrInvalidSetting, button, layer)
			}
			if !validMode(action.Mode) {
				return fmt.Errorf("%w: unsupported action mode %q for %s.%s", ErrInvalidSetting, action.Mode, layer, button)
			}
			if (action.Key == ActionCursorHoldSlow || action.Key == ActionHoldAltCursor) && action.Mode != "hold" {
				return fmt.Errorf("%w: %s requires hold mode for %s.%s", ErrInvalidSetting, action.Key, layer, button)
			}
			if action.Key == ActionToggleAltCursor && action.Mode != "tap" {
				return fmt.Errorf("%w: %s requires tap mode for %s.%s", ErrInvalidSetting, ActionToggleAltCursor, layer, button)
			}
			if !validKey(action.Key) {
				return fmt.Errorf("%w: unsupported action key %q for %s.%s", ErrInvalidSetting, action.Key, layer, button)
			}
		}
	}
	return nil
}

func Load(path string) (model.Settings, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		return Decode(data)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return model.Settings{}, err
	}
	legacyPath := filepath.Join(filepath.Dir(path), "config.ini")
	legacyData, legacyErr := os.ReadFile(legacyPath)
	if legacyErr == nil {
		return DecodeLegacyINI(legacyData)
	}
	if !errors.Is(legacyErr, os.ErrNotExist) {
		return model.Settings{}, legacyErr
	}
	return Defaults(), nil
}

func Decode(data []byte) (model.Settings, error) {
	settings := Defaults()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&settings); err != nil {
		return model.Settings{}, fmt.Errorf("%w: %v", ErrInvalidSetting, err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return model.Settings{}, fmt.Errorf("%w: trailing data", ErrInvalidSetting)
	}
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		return model.Settings{}, fmt.Errorf("%w: %v", ErrInvalidSetting, err)
	}
	if path := firstNullPath(document, "settings"); path != "" {
		return model.Settings{}, fmt.Errorf("%w: %s cannot be null", ErrInvalidSetting, path)
	}
	fields, ok := document.(map[string]any)
	if !ok {
		return model.Settings{}, fmt.Errorf("%w: root must be an object", ErrInvalidSetting)
	}
	if _, ok := fields["schemaVersion"]; !ok {
		settings.SchemaVersion = 0
	}
	if _, ok := fields["cameraMode"]; !ok {
		settings.CameraMode = nearestCameraMode(settings.ResponseCurve)
	}
	if _, ok := fields["cameraLevel"]; !ok {
		settings.CameraLevel = nearestLevel(settings.CameraSensitivity, Catalog.CameraSpeeds)
	}
	if _, ok := fields["cursorLevel"]; !ok {
		settings.CursorLevel = nearestLevel(settings.CursorSpeed, Catalog.CursorSpeeds)
		if settings.CursorSpeed == 900 || settings.CursorSpeed == 680 {
			settings.CursorLevel = 5
		}
		if settings.SchemaVersion < CurrentSchema && settings.CursorSpeed >= 200 && settings.CursorSpeed < 400 {
			settings.CursorSpeed = 400
		}
	}
	if settings.SchemaVersion < CurrentSchema {
		if !settings.QuickMenu.Home.Calibrated {
			settings.QuickMenu = SetHomePoint(settings.QuickMenu, DefaultHomePoint)
		}
		if action := settings.Layers["base"]["l3"]; isBuiltinProfile(settings.Profile) && action.Key == "LSHIFT" && action.Mode == "hold" {
			settings.Layers["base"]["l3"] = model.Action{Key: "LCTRL", Mode: "tap"}
		} else if CanonicalAction(action.Key) == "LCTRL" && action.Mode == "hold" {
			settings.Layers["base"]["l3"] = model.Action{Key: "LCTRL", Mode: "tap"}
		}
		if action := settings.Layers["base"]["lb"]; action.Key == "TAB" {
			action.Mode = "hold"
			settings.Layers["base"]["lb"] = action
		}
		if action := settings.Layers["rb"]["dpadLeft"]; action.Key == "F2" {
			settings.Layers["rb"]["dpadLeft"] = model.Action{Key: "G", Mode: action.Mode}
		}
		if action := settings.Layers["base"]["r3"]; action.Key == ActionCursorHoldSlow && action.Mode == "hold" {
			settings.Layers["base"]["r3"] = model.Action{Key: ActionToggleAltCursor, Mode: "tap"}
		}
		if action := settings.Layers["base"]["east"]; action.Key == "Q" && (settings.Profile == Defaults().Profile || action.Label == "表情") {
			settings.Layers["base"]["east"] = model.Action{Key: "ESC", Mode: "tap"}
		}
	}
	return SyncControls(settings)
}

func firstNullPath(value any, path string) string {
	switch typed := value.(type) {
	case nil:
		return path
	case map[string]any:
		for key, child := range typed {
			if found := firstNullPath(child, path+"."+key); found != "" {
				return found
			}
		}
	case []any:
		for index, child := range typed {
			if found := firstNullPath(child, fmt.Sprintf("%s[%d]", path, index)); found != "" {
				return found
			}
		}
	}
	return ""
}

func DecodeLegacyINI(data []byte) (model.Settings, error) {
	settings := Defaults()
	scanner := bufio.NewScanner(bytes.NewReader(data))
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") || strings.HasPrefix(text, "[") {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return model.Settings{}, fmt.Errorf("%w: config.ini line %d must contain key=value", ErrInvalidSetting, line)
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		parseFloat := func() (float64, error) {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
				return 0, fmt.Errorf("%w: config.ini line %d has invalid %s value %q", ErrInvalidSetting, line, key, value)
			}
			return parsed, nil
		}
		switch key {
		case "cameraspeed":
			parsed, err := parseFloat()
			if err != nil {
				return model.Settings{}, err
			}
			settings.CameraSensitivity = parsed * 3500 / 3000
		case "cursorspeed":
			parsed, err := parseFloat()
			if err != nil {
				return model.Settings{}, err
			}
			settings.CursorSpeed = parsed
			if parsed == 680 || parsed == 900 {
				settings.CursorSpeed = 2000
			}
		case "leftdeadzone":
			parsed, err := parseFloat()
			if err != nil {
				return model.Settings{}, err
			}
			settings.LeftDeadzone = parsed
		case "rightdeadzone":
			parsed, err := parseFloat()
			if err != nil {
				return model.Settings{}, err
			}
			settings.RightDeadzone = parsed
		case "rightcurve":
			parsed, err := parseFloat()
			if err != nil {
				return model.Settings{}, err
			}
			settings.ResponseCurve = parsed
		case "triggerthreshold":
			parsed, err := parseFloat()
			if err != nil {
				return model.Settings{}, err
			}
			settings.TriggerThreshold = parsed / 255
		case "inverty":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return model.Settings{}, fmt.Errorf("%w: config.ini line %d has invalid InvertY value %q", ErrInvalidSetting, line, value)
			}
			settings.InvertY = parsed
		case "onlyingame":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return model.Settings{}, fmt.Errorf("%w: config.ini line %d has invalid OnlyInGame value %q", ErrInvalidSetting, line, value)
			}
			settings.GlobalTest = !parsed
		case "enablefeedbackvibration":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return model.Settings{}, fmt.Errorf("%w: config.ini line %d has invalid EnableFeedbackVibration value %q", ErrInvalidSetting, line, value)
			}
			settings.Vibration = parsed
		case "targetprocesses", "targettitles":
			if value == "" {
				return model.Settings{}, fmt.Errorf("%w: config.ini line %d has empty %s", ErrInvalidSetting, line, key)
			}
		default:
			return model.Settings{}, fmt.Errorf("%w: config.ini line %d has unknown field %q", ErrInvalidSetting, line, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return model.Settings{}, fmt.Errorf("%w: reading config.ini: %v", ErrInvalidSetting, err)
	}
	settings.CameraLevel = nearestLevel(settings.CameraSensitivity, Catalog.CameraSpeeds)
	settings.CursorLevel = nearestLevel(settings.CursorSpeed, Catalog.CursorSpeeds)
	settings.CameraMode = nearestCameraMode(settings.ResponseCurve)
	return SyncControls(settings)
}

func Encode(settings model.Settings) ([]byte, error) {
	if err := Validate(settings); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(Normalize(settings), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func Save(path string, settings model.Settings) error {
	data, err := Encode(settings)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func validEcosystem(value string) bool {
	switch value {
	case "xbox", "ps5", "switch1", "switch2":
		return true
	default:
		return false
	}
}

func validKey(value string) bool {
	if value == "" {
		return true
	}
	if value == ActionCursorSlowToggle || value == ActionCursorHoldSlow || value == ActionToggleAltCursor || value == ActionHoldAltCursor {
		return true
	}
	if isMouseAction(value) || value == "WHEEL_UP" || value == "WHEEL_DOWN" {
		return true
	}
	for _, key := range strings.Split(value, "+") {
		if key == "" {
			return false
		}
		if _, ok := ScanCodes[key]; !ok {
			return false
		}
	}
	return true
}

func isMouseAction(value string) bool {
	switch value {
	case "MOUSE_LEFT", "MOUSE_RIGHT", "MOUSE_MIDDLE", "MOUSE_X1", "MOUSE_X2":
		return true
	default:
		return false
	}
}

func validMode(value string) bool {
	return value == "hold" || value == "tap" || value == "long" || value == "short"
}

func validPosition(value string) bool {
	switch value {
	case "top-left", "top-right", "bottom-left", "bottom-right", "bottom-center":
		return true
	default:
		return false
	}
}

func validHotkey(value string) bool { return value == "F9" || value == "F8" || value == "F7" }

var ScanCodes = map[string]uint16{
	"A": 0x1e, "B": 0x30, "C": 0x2e, "D": 0x20, "E": 0x12, "F": 0x21,
	"G": 0x22, "H": 0x23, "I": 0x17, "J": 0x24, "K": 0x25, "L": 0x26,
	"M": 0x32, "N": 0x31, "O": 0x18, "P": 0x19, "Q": 0x10, "R": 0x13,
	"S": 0x1f, "T": 0x14, "U": 0x16, "V": 0x2f, "W": 0x11, "X": 0x2d,
	"Y": 0x15, "Z": 0x2c, "1": 0x02, "2": 0x03, "3": 0x04, "4": 0x05,
	"5": 0x06, "6": 0x07, "7": 0x08, "8": 0x09, "9": 0x0a, "0": 0x0b,
	"SPACE": 0x39, "ESC": 0x01, "TAB": 0x0f, "ENTER": 0x1c, "LSHIFT": 0x2a,
	"RSHIFT": 0x36, "LALT": 0x38, "RALT": 0x38, "CTRL": 0x1d, "LCTRL": 0x1d, "RCTRL": 0x1d,
	"F1": 0x3b, "F2": 0x3c, "F3": 0x3d, "F4": 0x3e, "F5": 0x3f, "F6": 0x40,
	"F7": 0x41, "F8": 0x42, "F9": 0x43, "F10": 0x44, "F11": 0x57, "F12": 0x58,
	"UP": 0x48, "DOWN": 0x50, "LEFT": 0x4b, "RIGHT": 0x4d,
	"HOME": 0x47, "END": 0x4f, "PAGEUP": 0x49, "PAGEDOWN": 0x51, "INSERT": 0x52, "DELETE": 0x53,
	"BACKSPACE": 0x0e, "CAPSLOCK": 0x3a, "NUMLOCK": 0x45, "PRINTSCREEN": 0x37,
}

var actionAliases = map[string]string{
	"LEFTCTRL":    "LCTRL",
	"LCONTROL":    "LCTRL",
	"LEFTCONTROL": "LCTRL",
	"RIGHTCTRL":   "RCTRL",
	"RCONTROL":    "RCTRL",
	"LEFTSHIFT":   "LSHIFT",
	"RIGHTSHIFT":  "RSHIFT",
	"LEFTALT":     "LALT",
	"RIGHTALT":    "RALT",
	"MOUSELEFT":   "MOUSE_LEFT",
	"MOUSERIGHT":  "MOUSE_RIGHT",
	"MOUSEMIDDLE": "MOUSE_MIDDLE",
	"MOUSEX1":     "MOUSE_X1",
	"MOUSEX2":     "MOUSE_X2",
	"WHEELUP":     "WHEEL_UP",
	"WHEELDOWN":   "WHEEL_DOWN",
}

func CanonicalAction(value string) string {
	if value == "" || value == ActionCursorSlowToggle || value == ActionCursorHoldSlow || value == ActionToggleAltCursor || value == ActionHoldAltCursor {
		return value
	}
	parts := strings.Split(value, "+")
	for index, part := range parts {
		if canonical, ok := actionAliases[strings.ToUpper(strings.TrimSpace(part))]; ok {
			parts[index] = canonical
		}
	}
	return strings.Join(parts, "+")
}

func isBuiltinProfile(name string) bool {
	if name == Defaults().Profile {
		return true
	}
	for _, preset := range Catalog.Presets {
		if preset.Name == name {
			return true
		}
	}
	return false
}

var VirtualKeys = map[string]uint16{
	"A": 0x41, "B": 0x42, "C": 0x43, "D": 0x44, "E": 0x45, "F": 0x46,
	"G": 0x47, "H": 0x48, "I": 0x49, "J": 0x4a, "K": 0x4b, "L": 0x4c,
	"M": 0x4d, "N": 0x4e, "O": 0x4f, "P": 0x50, "Q": 0x51, "R": 0x52,
	"S": 0x53, "T": 0x54, "U": 0x55, "V": 0x56, "W": 0x57, "X": 0x58,
	"Y": 0x59, "Z": 0x5a, "0": 0x30, "1": 0x31, "2": 0x32, "3": 0x33,
	"4": 0x34, "5": 0x35, "6": 0x36, "7": 0x37, "8": 0x38, "9": 0x39,
	"SPACE": 0x20, "ESC": 0x1b, "TAB": 0x09, "ENTER": 0x0d,
	"LSHIFT": 0xa0, "RSHIFT": 0xa1, "CTRL": 0xa2, "LCTRL": 0xa2, "RCTRL": 0xa3,
	"LALT": 0xa4, "RALT": 0xa5,
	"F1": 0x70, "F2": 0x71, "F3": 0x72, "F4": 0x73, "F5": 0x74, "F6": 0x75,
	"F7": 0x76, "F8": 0x77, "F9": 0x78, "F10": 0x79, "F11": 0x7a, "F12": 0x7b,
	"UP": 0x26, "DOWN": 0x28, "LEFT": 0x25, "RIGHT": 0x27,
	"HOME": 0x24, "END": 0x23, "PAGEUP": 0x21, "PAGEDOWN": 0x22, "INSERT": 0x2d, "DELETE": 0x2e,
	"BACKSPACE": 0x08, "CAPSLOCK": 0x14, "NUMLOCK": 0x90, "PRINTSCREEN": 0x2c,
}

var ExtendedScanCodes = map[string]bool{
	"RALT": true, "RCTRL": true, "UP": true, "DOWN": true, "LEFT": true, "RIGHT": true,
	"HOME": true, "END": true, "PAGEUP": true, "PAGEDOWN": true, "INSERT": true, "DELETE": true,
	"PRINTSCREEN": true,
}
