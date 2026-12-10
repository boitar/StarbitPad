package mapper

import (
	"math"
	"sort"
	"strings"
	"time"

	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/input"
	"example.com/petit-planet-suite/internal/model"
	"example.com/petit-planet-suite/internal/quickmenu"
	"example.com/petit-planet-suite/internal/uinav"
)

const (
	tapDuration    = 45 * time.Millisecond
	tapGap         = 15 * time.Millisecond
	maxQueuedTaps  = 4
	longDelay      = 380 * time.Millisecond
	shortLimit     = 380 * time.Millisecond
	firstStepDelta = 4 * time.Millisecond
	maxStepDelta   = 100 * time.Millisecond
)

type keyPulse struct {
	until  time.Time
	gapEnd time.Time
	queued int
}

var physicalButtons = []string{
	"south", "east", "west", "north", "lb", "rb", "back", "start", "l3", "r3",
	"dpadUp", "dpadDown", "dpadLeft", "dpadRight", "lt", "rt", "guide", "touchpad", "misc1", "c",
	"paddleLeft1", "paddleRight1", "paddleLeft2", "paddleRight2", "paddleLeft3", "paddleRight3", "paddleLeft4", "paddleRight4", "backLong",
}

type Output struct {
	Events        []input.ActionEvent  `json:"events"`
	Pressed       []string             `json:"pressed"`
	Released      []string             `json:"released"`
	MouseX        int                  `json:"mouseX"`
	MouseY        int                  `json:"mouseY"`
	Wheels        []int                `json:"wheels"`
	Layer         string               `json:"layer"`
	CursorMode    bool                 `json:"cursorMode"`
	Navigation    uinav.Intent         `json:"-"`
	ActionPrompts []uinav.ActionPrompt `json:"-"`
	ToolRing      bool                 `json:"toolRing"`
	ToggleCursor  bool                 `json:"toggleCursor"`
	TogglePause   bool                 `json:"togglePause"`
	ToggleOverlay bool                 `json:"toggleOverlay"`
	QuickMenu     model.QuickMenuState `json:"quickMenu"`
	ScreenClick   *model.MenuSector    `json:"screenClick,omitempty"`
}

type Engine struct {
	nav                *uinav.Navigator
	syntheticMouseDown func() bool
	previousButtons    map[string]bool
	previousLayer      string
	pressedAt          map[string]time.Time
	heldActions        map[string]bool
	pulses             map[string]keyPulse
	consumedButtons    map[string]bool
	wheelDue           map[string]time.Time
	lastStep           time.Time
	lastPauseChord     bool
	lastOverlayChord   bool
	lastCursorChord    bool
	menuMode           bool
	slowMode           bool
	altReleased        bool
	specialPressed     map[string]bool
	fractionX          float64
	fractionY          float64
	smoothX            float64
	smoothY            float64
	quick              *quickmenu.Machine
	rbUsed             bool
}

func NewEngine() *Engine {
	return &Engine{
		previousButtons: make(map[string]bool),
		pressedAt:       make(map[string]time.Time),
		heldActions:     make(map[string]bool),
		pulses:          make(map[string]keyPulse),
		consumedButtons: make(map[string]bool),
		wheelDue:        make(map[string]time.Time),
		specialPressed:  make(map[string]bool),
		quick:           quickmenu.New(),
	}
}

func (e *Engine) Step(pad model.GamepadState, settings model.Settings, active bool, now time.Time) Output {
	buttons := completeButtons(pad.Buttons, e.previousButtons)
	backStarted := e.pressedAt["back"]
	buttons["backLong"] = buttons["back"] && !backStarted.IsZero() && now.Sub(backStarted) >= longDelay
	threshold := settings.TriggerThreshold
	if buttons["zl"] {
		buttons["lt"] = true
	}
	if buttons["zr"] {
		buttons["rt"] = true
	}
	if value := triggerValue(pad.Triggers[0]); value > 0 && value >= threshold {
		buttons["lt"] = true
	}
	if value := triggerValue(pad.Triggers[1]); value > 0 && value >= threshold {
		buttons["rt"] = true
	}
	var output Output
	pauseChord := buttons["back"] && buttons["start"]
	overlayChord := buttons["back"] && buttons["lb"]
	cursorChord := buttons["rb"] && buttons["r3"]
	canMap := active && settings.MappingEnabled && !pauseChord
	if buttons["rb"] && !e.previousButtons["rb"] {
		e.rbUsed = false
	}
	nav := e.stepNavigation(pad, buttons, canMap && !settings.GlobalTest && settings.AutoCursor, pauseChord || overlayChord || cursorChord, now)
	output.Navigation = nav.Intent
	output.ActionPrompts = nav.Prompts
	output.ToggleCursor = cursorChord && !e.lastCursorChord
	if output.ToggleCursor {
		e.menuMode = !e.menuMode
	}
	e.lastCursorChord = cursorChord
	quickActive := canMap && nav.Consumed&uinav.RB == 0 && !nav.Grid
	quick := e.quick.Step(buttons, finiteAxis(pad.Axes[2]), finiteAxis(pad.Axes[3]), settings.QuickMenu, quickActive, now)
	output.QuickMenu = quick.State
	output.TogglePause = pauseChord && !e.lastPauseChord
	output.ToggleOverlay = overlayChord && !e.lastOverlayChord
	e.lastPauseChord, e.lastOverlayChord = pauseChord, overlayChord
	for _, button := range physicalButtons {
		down := buttons[button]
		wasDown := e.previousButtons[button]
		if down && !wasDown {
			if active && settings.MappingEnabled {
				e.pressedAt[button] = now
			} else {
				e.consumedButtons[button] = true
			}
		}
	}
	baseLayer := "base"
	if buttons["rb"] && settings.QuickMenu.Enabled {
		baseLayer = "rb"
	}
	toolRing := false
	if canMap {
		for _, button := range physicalButtons {
			if !buttons[button] || quick.Blocked[button] || e.consumedButtons[button] || (button == "lb" && (overlayChord || nav.Consumed&uinav.LB != 0)) {
				continue
			}
			action := config.Binding(settings, baseLayer, button)
			if action.Key == "TAB" && action.Mode == "hold" {
				toolRing = true
				break
			}
		}
	}
	if buttons["rb"] {
		for _, button := range physicalButtons {
			if button != "rb" && button != "r3" && buttons[button] {
				e.rbUsed = true
			}
		}
	}
	cursorDetected := settings.AutoCursor && pad.CursorVisible
	lookupLayer := baseLayer
	if !toolRing && (nav.Cursor || !buttons["rb"] && (e.menuMode || cursorDetected)) {
		lookupLayer = "menu"
	}
	if canMap {
		for _, button := range physicalButtons {
			action := config.Binding(settings, lookupLayer, button)
			if action.Key == config.ActionToggleAltCursor && buttons[button] && !quick.Blocked[button] && !e.previousButtons[button] && !e.consumedButtons[button] {
				e.menuMode = !e.menuMode
				e.altReleased = false
				output.ToggleCursor = true
			}
		}
	}
	effectiveCursorMode := !toolRing && (nav.Cursor || (!buttons["rb"] || !settings.QuickMenu.Enabled && e.menuMode) && (e.menuMode || cursorDetected))
	layer := baseLayer
	if effectiveCursorMode {
		layer = "menu"
	}
	layerChanged := layer != e.previousLayer
	if layerChanged {
		e.pulses = make(map[string]keyPulse)
		clear(e.wheelDue)
		clear(e.specialPressed)
		for _, button := range physicalButtons {
			if buttons[button] && e.previousButtons[button] {
				e.consumedButtons[button] = true
			}
		}
	}

	if pauseChord {
		e.consumedButtons["back"], e.consumedButtons["start"] = true, true
	}
	if overlayChord {
		e.consumedButtons["back"], e.consumedButtons["lb"] = true, true
	}

	desired := make(map[string]bool)
	if !canMap {
		e.pulses = make(map[string]keyPulse)
		e.fractionX, e.fractionY, e.smoothX, e.smoothY = 0, 0, 0, 0
		for _, button := range physicalButtons {
			if buttons[button] {
				e.consumedButtons[button] = true
			}
		}
		e.wheelDue = make(map[string]time.Time)
		clear(e.specialPressed)
	} else {
		if quick.Tap && !e.rbUsed {
			action := settings.Layers["base"]["rb"]
			if action.Mode == "tap" {
				switch action.Key {
				case config.ActionCursorSlowToggle:
					e.slowMode = !e.slowMode
				case config.ActionToggleAltCursor:
					e.menuMode = !e.menuMode
					e.altReleased = false
					output.ToggleCursor = true
				case "WHEEL_UP":
					output.Wheels = append(output.Wheels, 120)
				case "WHEEL_DOWN":
					output.Wheels = append(output.Wheels, -120)
				default:
					e.addPulse(action.Key, now)
				}
			}
		}
		if quick.Action != nil {
			if quick.Action.Kind == "screen_click" {
				output.ScreenClick = quick.Action
			} else if quick.Action.Key == config.ActionToggleAltCursor {
				if !output.ToggleCursor {
					e.menuMode = !e.menuMode
					e.altReleased = false
					output.ToggleCursor = true
				}
			} else {
				e.addPulse(quick.Action.Key, now)
				if e.nav != nil && quick.Action.ID == "bag" && !settings.GlobalTest && settings.AutoCursor {
					e.nav.ProbePageOnce("backpack", now)
				}
			}
		}
		if !nav.Cursor {
			x, y := finiteAxis(pad.Axes[0]), finiteAxis(pad.Axes[1])
			for _, key := range OctantKeys(x, y, settings.LeftDeadzone) {
				desired[key] = true
			}
		}

		holdCursor := false
		for _, button := range physicalButtons {
			if button == "rb" || quick.Blocked[button] || (button == "back" && (pauseChord || overlayChord)) || (button == "start" && pauseChord) || (button == "lb" && overlayChord) || e.consumedButtons[button] {
				continue
			}
			action := config.Binding(settings, layer, button)
			if action.Key == "" {
				continue
			}
			down, wasDown, pressed := buttons[button], e.previousButtons[button], e.pressedAt[button]
			switch action.Key {
			case config.ActionToggleAltCursor:
				continue
			case config.ActionCursorHoldSlow, config.ActionHoldAltCursor:
				if down {
					holdCursor = true
				}
			case config.ActionCursorSlowToggle:
				fired := actionFires(action.Mode, down, wasDown, pressed, now)
				if fired && !e.specialPressed[button] {
					e.slowMode = !e.slowMode
				}
				e.specialPressed[button] = fired
			case "WHEEL_UP", "WHEEL_DOWN":
				if delta := e.wheel(button, action, down, wasDown, pressed, now); delta != 0 {
					output.Wheels = append(output.Wheels, delta)
				}
			default:
				e.applyAction(button, action, down, wasDown, pressed, now, desired)
			}
		}
		e.stepPulses(now, desired)
		if e.menuMode && settings.ClickReleaseAlt && e.heldActions["MOUSE_LEFT"] && !desired["MOUSE_LEFT"] {
			e.altReleased = true
		}
		if !toolRing && ((e.menuMode && !e.altReleased) || holdCursor) {
			desired["LALT"] = true
		}
		if quick.Captured {
			e.fractionX, e.fractionY, e.smoothX, e.smoothY = 0, 0, 0, 0
			e.lastStep = now
		} else {
			mouseX, mouseY := pad.Axes[2], pad.Axes[3]
			if nav.UseRightY {
				mouseY = 0
				e.fractionY, e.smoothY = 0, 0
			}
			if nav.Move != nil || nav.Click {
				mouseX, mouseY = 0, 0
			}
			output.MouseX, output.MouseY = e.mouseDelta(mouseX, mouseY, settings, !toolRing && (effectiveCursorMode || e.slowMode || holdCursor), now)
		}
	}

	output.Events, output.Pressed, output.Released = e.diff(desired)
	output.Layer, output.CursorMode, output.ToolRing = layer, effectiveCursorMode, toolRing
	e.previousLayer = layer
	e.previousButtons = buttons
	for _, button := range physicalButtons {
		if !buttons[button] {
			delete(e.pressedAt, button)
			delete(e.consumedButtons, button)
			delete(e.specialPressed, button)
		}
	}
	if !buttons["rb"] {
		e.rbUsed = false
	}
	for button := range e.wheelDue {
		if !buttons[button] {
			delete(e.wheelDue, button)
		}
	}
	if buttons["backLong"] {
		e.pressedAt["backLong"] = backStarted
	} else {
		delete(e.pressedAt, "backLong")
	}
	return output
}

func actionFires(mode string, down, wasDown bool, pressed, now time.Time) bool {
	switch mode {
	case "tap":
		return down && !wasDown
	case "short":
		return !down && wasDown && !pressed.IsZero() && now.Sub(pressed) <= shortLimit
	case "long":
		return down && !pressed.IsZero() && now.Sub(pressed) >= longDelay
	default:
		return down
	}
}

func (e *Engine) wheel(button string, action model.Action, down, wasDown bool, pressed, now time.Time) int {
	if !actionFires(action.Mode, down, wasDown, pressed, now) {
		return 0
	}
	if action.Mode == "hold" || action.Mode == "long" {
		until := e.wheelDue[button]
		if !until.IsZero() && now.Before(until) {
			return 0
		}
		delay := 160 * time.Millisecond
		if until.IsZero() {
			delay = 300 * time.Millisecond
		}
		e.wheelDue[button] = now.Add(delay)
	}
	if action.Key == "WHEEL_DOWN" {
		return -120
	}
	return 120
}

func (e *Engine) applyAction(button string, action model.Action, down, wasDown bool, pressed time.Time, now time.Time, desired map[string]bool) {
	if action.Key == "" {
		return
	}
	switch action.Mode {
	case "tap":
		if down && !wasDown && !e.consumedButtons[button] {
			e.addPulse(action.Key, now)
		}
	case "short":
		if !down && wasDown && !pressed.IsZero() && now.Sub(pressed) <= shortLimit && !e.consumedButtons[button] {
			e.addPulse(action.Key, now)
		}
	case "long":
		if down && !pressed.IsZero() && now.Sub(pressed) >= longDelay {
			e.addDesired(desired, action.Key)
		}
	default:
		if down {
			e.addDesired(desired, action.Key)
		}
	}
}

func (e *Engine) addPulse(action string, now time.Time) {
	for _, key := range strings.Split(config.CanonicalAction(action), "+") {
		if key == "" || isWheel(key) {
			continue
		}
		if pulse, exists := e.pulses[key]; exists {
			if pulse.queued < maxQueuedTaps {
				pulse.queued++
				e.pulses[key] = pulse
			}
			continue
		}
		if e.heldActions[key] {
			e.pulses[key] = keyPulse{gapEnd: now.Add(tapGap), queued: 1}
			continue
		}
		e.pulses[key] = keyPulse{until: now.Add(tapDuration)}
	}
}

func (e *Engine) stepPulses(now time.Time, desired map[string]bool) {
	for key, pulse := range e.pulses {
		if !pulse.until.IsZero() {
			if now.Before(pulse.until) {
				desired[key] = true
				continue
			}
			if pulse.queued > 0 {
				e.pulses[key] = keyPulse{gapEnd: now.Add(tapGap), queued: pulse.queued}
				continue
			}
			delete(e.pulses, key)
			continue
		}
		if !pulse.gapEnd.IsZero() {
			if now.Before(pulse.gapEnd) {
				continue
			}
			if pulse.queued > 0 {
				e.pulses[key] = keyPulse{until: now.Add(tapDuration), queued: pulse.queued - 1}
				desired[key] = true
				continue
			}
			delete(e.pulses, key)
			continue
		}
		delete(e.pulses, key)
	}
}

func (e *Engine) addDesired(desired map[string]bool, action string) {
	for _, key := range strings.Split(config.CanonicalAction(action), "+") {
		if key == "" || isWheel(key) {
			continue
		}
		if key == "MOUSE_LEFT" || key == "MOUSE_RIGHT" || key == "MOUSE_MIDDLE" || key == "MOUSE_X1" || key == "MOUSE_X2" || config.ScanCodes[key] != 0 {
			desired[key] = true
		}
	}
}

func (e *Engine) mouseDelta(x, y float64, settings model.Settings, slow bool, now time.Time) (int, int) {
	delta := firstStepDelta
	if !e.lastStep.IsZero() {
		delta = now.Sub(e.lastStep)
		if delta < 0 {
			delta = 0
		}
		if delta > maxStepDelta {
			delta = maxStepDelta
		}
	}
	e.lastStep = now
	x, y = ApplyDeadzone(finiteAxis(x), finiteAxis(y), settings.RightDeadzone)
	magnitude := math.Hypot(x, y)
	if magnitude == 0 {
		e.fractionX, e.fractionY, e.smoothX, e.smoothY = 0, 0, 0, 0
		return 0, 0
	}
	curve := settings.ResponseCurve
	verticalScale := settings.VerticalScale
	if slow {
		curve = math.Min(curve, 1.20)
		verticalScale = 1
	}
	strength := math.Pow(magnitude, curve)
	if strength > 1 {
		strength = 1
	}
	velocityScale := settings.CameraSensitivity
	if slow {
		velocityScale = settings.CursorSpeed
	}
	targetX := x / magnitude * strength * velocityScale
	verticalDirection := -1.0
	if settings.InvertY && !slow {
		verticalDirection = 1
	}
	targetY := y / magnitude * strength * velocityScale * verticalScale * verticalDirection
	blend := 1 - math.Exp(-delta.Seconds()/0.025)
	e.smoothX += (targetX - e.smoothX) * blend
	e.smoothY += (targetY - e.smoothY) * blend
	e.fractionX += e.smoothX * delta.Seconds()
	e.fractionY += e.smoothY * delta.Seconds()
	dx, dy := int(math.Trunc(e.fractionX)), int(math.Trunc(e.fractionY))
	e.fractionX -= float64(dx)
	e.fractionY -= float64(dy)
	return dx, dy
}

func (e *Engine) Release() Output {
	e.quick.Cancel()
	if e.nav != nil {
		e.nav.Reset()
	}
	output := Output{Layer: e.previousLayer, CursorMode: e.menuMode}
	for action := range e.heldActions {
		output.Events = append(output.Events, input.ActionEvent{Action: action, Down: false})
		if isKeyboardAction(action) {
			output.Released = append(output.Released, action)
		}
	}
	sort.Slice(output.Events, func(i, j int) bool { return output.Events[i].Action < output.Events[j].Action })
	sort.Strings(output.Released)
	e.heldActions = make(map[string]bool)
	e.pulses = make(map[string]keyPulse)
	e.wheelDue = make(map[string]time.Time)
	clear(e.specialPressed)
	e.fractionX, e.fractionY, e.smoothX, e.smoothY = 0, 0, 0, 0
	e.lastStep = time.Time{}
	for button, down := range e.previousButtons {
		if down {
			e.consumedButtons[button] = true
		}
	}
	return output
}

func (e *Engine) ReleaseAll() []string { return e.Release().Released }

func (e *Engine) diff(desired map[string]bool) ([]input.ActionEvent, []string, []string) {
	var events []input.ActionEvent
	var pressed, released []string
	for action := range e.heldActions {
		if !desired[action] {
			events = append(events, input.ActionEvent{Action: action, Down: false})
			if isKeyboardAction(action) {
				released = append(released, action)
			}
			delete(e.heldActions, action)
		}
	}
	for action := range desired {
		if !e.heldActions[action] {
			events = append(events, input.ActionEvent{Action: action, Down: true})
			if isKeyboardAction(action) {
				pressed = append(pressed, action)
			}
			e.heldActions[action] = true
		}
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].Down != events[j].Down {
			return !events[i].Down
		}
		return events[i].Action < events[j].Action
	})
	sort.Strings(pressed)
	sort.Strings(released)
	return events, pressed, released
}

func completeButtons(buttons, previous map[string]bool) map[string]bool {
	complete := make(map[string]bool, len(physicalButtons)+len(buttons)+len(previous))
	for _, button := range physicalButtons {
		complete[button] = buttons[button]
	}
	for button, down := range buttons {
		complete[button] = down
	}
	for button := range previous {
		if _, ok := complete[button]; !ok {
			complete[button] = buttons[button]
		}
	}
	return complete
}

func triggerValue(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func finiteAxis(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	if value < -1 {
		return -1
	}
	if value > 1 {
		return 1
	}
	return value
}

func isWheel(action string) bool { return action == "WHEEL_UP" || action == "WHEEL_DOWN" }

func isKeyboardAction(action string) bool { return !strings.HasPrefix(action, "MOUSE_") }

func ApplyDeadzone(x, y, deadzone float64) (float64, float64) {
	x, y = finiteAxis(x), finiteAxis(y)
	if math.IsNaN(deadzone) || math.IsInf(deadzone, 0) || deadzone < 0 {
		deadzone = 0
	}
	if deadzone >= 1 {
		return 0, 0
	}
	length := math.Hypot(x, y)
	if length <= deadzone || length == 0 {
		return 0, 0
	}
	if length > 1 {
		x, y, length = x/length, y/length, 1
	}
	scaled := (length - deadzone) / (1 - deadzone)
	return x / length * scaled, y / length * scaled
}

func OctantKeys(x, y, deadzone float64) []string {
	x, y = ApplyDeadzone(x, y, deadzone)
	if x == 0 && y == 0 {
		return nil
	}
	angle := math.Atan2(y, x) * 180 / math.Pi
	keys := make([]string, 0, 2)
	if angle >= -67.5 && angle <= 67.5 {
		keys = append(keys, "D")
	}
	if angle >= 22.5 && angle <= 157.5 {
		keys = append(keys, "W")
	}
	if angle >= 112.5 || angle <= -112.5 {
		keys = append(keys, "A")
	}
	if angle >= -157.5 && angle <= -22.5 {
		keys = append(keys, "S")
	}
	return keys
}
