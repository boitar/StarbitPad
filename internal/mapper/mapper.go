package mapper

import (
	"math"
	"sort"
	"strings"
	"time"

	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/input"
	"example.com/petit-planet-suite/internal/model"
	"example.com/petit-planet-suite/internal/uinav"
)

const (
	tapDuration    = 55 * time.Millisecond
	longDelay      = 380 * time.Millisecond
	shortLimit     = 380 * time.Millisecond
	rbTapLimit     = 320 * time.Millisecond
	firstStepDelta = 4 * time.Millisecond
	maxStepDelta   = 100 * time.Millisecond
)

var physicalButtons = []string{
	"south", "east", "west", "north", "lb", "rb", "back", "start", "l3", "r3",
	"dpadUp", "dpadDown", "dpadLeft", "dpadRight", "lt", "rt", "guide", "touchpad", "misc1", "c",
	"paddleLeft1", "paddleRight1", "paddleLeft2", "paddleRight2", "paddleLeft3", "paddleRight3", "paddleLeft4", "paddleRight4", "backLong",
}

type Output struct {
	Navigation    uinav.Intent        `json:"-"`
	Events        []input.ActionEvent `json:"events"`
	Pressed       []string            `json:"pressed"`
	Released      []string            `json:"released"`
	MouseX        int                 `json:"mouseX"`
	MouseY        int                 `json:"mouseY"`
	Wheels        []int               `json:"wheels"`
	Layer         string              `json:"layer"`
	CursorMode    bool                `json:"cursorMode"`
	ToggleCursor  bool                `json:"toggleCursor"`
	TogglePause   bool                `json:"togglePause"`
	ToggleOverlay bool                `json:"toggleOverlay"`
}

type Engine struct {
	nav              *uinav.Navigator
	previousButtons  map[string]bool
	previousLayer    string
	pressedAt        map[string]time.Time
	heldActions      map[string]bool
	pulses           map[string]time.Time
	consumedButtons  map[string]bool
	wheelDue         map[string]time.Time
	lastStep         time.Time
	lastPauseChord   bool
	lastOverlayChord bool
	lastCursorChord  bool
	menuMode         bool
	slowMode         bool
	specialPressed   map[string]bool
	rbPressedAt      time.Time
	rbUsed           bool
	fractionX        float64
	fractionY        float64
	smoothX          float64
	smoothY          float64
}

func NewEngine() *Engine {
	return &Engine{
		previousButtons: make(map[string]bool),
		pressedAt:       make(map[string]time.Time),
		heldActions:     make(map[string]bool),
		pulses:          make(map[string]time.Time),
		consumedButtons: make(map[string]bool),
		wheelDue:        make(map[string]time.Time),
		specialPressed:  make(map[string]bool),
	}
}

func (e *Engine) Step(pad model.GamepadState, settings model.Settings, active bool, now time.Time) Output {
	buttons := completeButtons(pad.Buttons, e.previousButtons)
	backStarted := e.pressedAt["back"]
	buttons["backLong"] = buttons["back"] && !backStarted.IsZero() && now.Sub(backStarted) >= longDelay
	threshold := settings.TriggerThreshold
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
	output.TogglePause = pauseChord && !e.lastPauseChord
	output.ToggleOverlay = overlayChord && !e.lastOverlayChord
	output.ToggleCursor = cursorChord && !e.lastCursorChord
	e.lastPauseChord, e.lastOverlayChord = pauseChord, overlayChord
	e.lastCursorChord = cursorChord
	if output.ToggleCursor {
		e.menuMode = !e.menuMode
		e.rbUsed = true
	}

	for _, button := range physicalButtons {
		down := buttons[button]
		wasDown := e.previousButtons[button]
		if down && !wasDown {
			if active && settings.MappingEnabled {
				e.pressedAt[button] = now
			} else {
				e.consumedButtons[button] = true
			}
			if button == "rb" {
				e.rbPressedAt = now
				e.rbUsed = false
			}
		}
	}

	canMap := active && settings.MappingEnabled && !pauseChord
	nav := e.stepNavigation(pad, buttons, canMap && !settings.GlobalTest, pauseChord || overlayChord || cursorChord, now)
	output.Navigation = nav.Intent
	cursorMode := e.menuMode || nav.Cursor
	layer := "base"
	if cursorMode {
		layer = "menu"
	} else if buttons["rb"] {
		layer = "rb"
	}
	layerChanged := layer != e.previousLayer
	if layerChanged {
		e.pulses = make(map[string]time.Time)
		clear(e.wheelDue)
		clear(e.specialPressed)
		for _, button := range physicalButtons {
			if buttons[button] && e.previousButtons[button] {
				e.consumedButtons[button] = true
			}
		}
		if cursorChord {
			e.consumedButtons["rb"], e.consumedButtons["r3"] = true, true
		}
	}

	if pauseChord {
		e.consumedButtons["back"], e.consumedButtons["start"] = true, true
	}
	if overlayChord {
		e.consumedButtons["back"], e.consumedButtons["lb"] = true, true
	}
	if cursorChord {
		e.consumedButtons["rb"], e.consumedButtons["r3"] = true, true
	}

	if buttons["rb"] {
		for _, button := range physicalButtons {
			if button != "rb" && button != "r3" && buttons[button] {
				e.rbUsed = true
			}
		}
	}
	desired := make(map[string]bool)
	if !canMap {
		e.pulses = make(map[string]time.Time)
		e.fractionX, e.fractionY, e.smoothX, e.smoothY = 0, 0, 0, 0
		for _, button := range physicalButtons {
			if buttons[button] {
				e.consumedButtons[button] = true
			}
		}
		e.wheelDue = make(map[string]time.Time)
		clear(e.specialPressed)
	} else {
		if !buttons["rb"] && e.previousButtons["rb"] && !e.rbUsed && !e.rbPressedAt.IsZero() && now.Sub(e.rbPressedAt) < rbTapLimit {
			action := settings.Layers["base"]["rb"]
			if action.Mode == "tap" {
				switch action.Key {
				case config.ActionCursorSlowToggle:
					e.slowMode = !e.slowMode
				case "WHEEL_UP":
					output.Wheels = append(output.Wheels, 120)
				case "WHEEL_DOWN":
					output.Wheels = append(output.Wheels, -120)
				default:
					e.addPulse(action.Key, now)
				}
			}
		}
		if !nav.Cursor {
			x, y := finiteAxis(pad.Axes[0]), finiteAxis(pad.Axes[1])
			for _, key := range OctantKeys(x, y, settings.LeftDeadzone) {
				desired[key] = true
			}
		}

		holdSlow := false
		for _, button := range physicalButtons {
			if (button == "back" && (pauseChord || overlayChord)) || (button == "start" && pauseChord) || (button == "lb" && overlayChord) || e.consumedButtons[button] {
				continue
			}
			if button == "r3" && cursorChord {
				continue
			}
			action, ok := settings.Layers[layer][button]
			if button == "rb" && layer == "rb" && !ok {
				action, ok = settings.Layers["base"][button]
				ok = ok && action.Mode != "tap"
			}
			if !ok {
				continue
			}
			down, wasDown, pressed := buttons[button], e.previousButtons[button], e.pressedAt[button]
			switch action.Key {
			case config.ActionCursorHoldSlow:
				if down {
					holdSlow = true
					desired["LALT"] = true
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
		mouseX, mouseY := pad.Axes[2], pad.Axes[3]
		if nav.UseRightY {
			mouseY = 0
			e.fractionY, e.smoothY = 0, 0
		}
		if nav.Move != nil || nav.Click {
			mouseX, mouseY = 0, 0
		}
		output.MouseX, output.MouseY = e.mouseDelta(mouseX, mouseY, settings, cursorMode || e.slowMode || holdSlow, now)
		for key, until := range e.pulses {
			if now.Before(until) {
				desired[key] = true
			} else {
				delete(e.pulses, key)
			}
		}
	}

	output.Events, output.Pressed, output.Released = e.diff(desired)
	output.Layer, output.CursorMode = layer, cursorMode
	e.previousLayer = layer
	e.previousButtons = buttons
	for _, button := range physicalButtons {
		if !buttons[button] {
			delete(e.pressedAt, button)
			delete(e.consumedButtons, button)
			delete(e.specialPressed, button)
		}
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
	for _, key := range strings.Split(action, "+") {
		if key != "" && !isWheel(key) {
			e.pulses[key] = now.Add(tapDuration)
		}
	}
}

func (e *Engine) addDesired(desired map[string]bool, action string) {
	for _, key := range strings.Split(action, "+") {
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
	strength := math.Pow(magnitude, settings.ResponseCurve)
	if strength > 1 {
		strength = 1
	}
	velocityScale := settings.CameraSensitivity
	if slow {
		velocityScale = settings.CursorSpeed
	}
	targetX := x / magnitude * strength * velocityScale
	verticalDirection := -1.0
	if settings.InvertY {
		verticalDirection = 1
	}
	targetY := y / magnitude * strength * velocityScale * settings.VerticalScale * verticalDirection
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
	e.pulses = make(map[string]time.Time)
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
