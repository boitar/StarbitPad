package mapper

import (
	"time"

	"example.com/petit-planet-suite/internal/input"
	"example.com/petit-planet-suite/internal/model"
	"example.com/petit-planet-suite/internal/uinav"
)

var navigationButtons = [...]struct {
	name string
	mask uinav.Buttons
}{
	{"back", uinav.View}, {"misc1", uinav.View},
	{"south", uinav.Accept}, {"east", uinav.Back}, {"lb", uinav.LB}, {"rb", uinav.RB},
	{"dpadUp", uinav.DPadUp}, {"dpadDown", uinav.DPadDown},
	{"dpadLeft", uinav.DPadLeft}, {"dpadRight", uinav.DPadRight},
	{"west", uinav.Action0}, {"north", uinav.Action1}, {"lt", uinav.Action2},
}

func (e *Engine) SetNavigator(nav *uinav.Navigator) { e.nav = nav }

func (e *Engine) SetSyntheticMouseDown(fn func() bool) { e.syntheticMouseDown = fn }

func (e *Engine) isSyntheticMouseDown() bool {
	if e.syntheticMouseDown != nil {
		return e.syntheticMouseDown()
	}
	return input.SyntheticMouseDown()
}

func (e *Engine) stepNavigation(pad model.GamepadState, buttons map[string]bool, enabled, chord bool, now time.Time) uinav.Decision {
	if e.nav == nil {
		return uinav.Decision{}
	}
	controls := uinav.Controls{
		LeftY:              pad.Axes[1],
		RightY:             pad.Axes[3],
		Chord:              chord,
		SyntheticMouseDown: e.isSyntheticMouseDown(),
	}
	for _, button := range navigationButtons {
		if buttons[button.name] {
			controls.Buttons |= button.mask
		}
	}
	decision := e.nav.Step(controls, enabled, now)
	for _, button := range navigationButtons {
		if buttons[button.name] && decision.Consumed&button.mask != 0 {
			e.consumedButtons[button.name] = true
			if button.name == "rb" {
				e.rbUsed = true
			}
		}
	}
	return decision
}
