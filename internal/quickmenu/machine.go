package quickmenu

import (
	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/model"
	"maps"
	"math"
	"time"
)

type Result struct {
	State    model.QuickMenuState
	Action   *model.MenuSector
	Tap      bool
	Captured bool
	Blocked  map[string]bool
}

type Machine struct {
	previous map[string]bool
	muted    map[string]bool
	started  time.Time
	used     bool
	state    model.QuickMenuState
}

var padSectorForButton = map[string]int{"dpadUp": 0, "dpadLeft": 5, "dpadRight": 1, "dpadDown": 2, "north": 3, "west": 6, "east": 4, "south": 7}

func New() *Machine {
	return &Machine{previous: map[string]bool{}, muted: map[string]bool{}, state: model.QuickMenuState{Selected: -1}}
}

func Sector(x, y float64, previous int) int {
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
		return -1
	}
	magnitude := math.Hypot(x, y)
	if magnitude < .25 || (previous < 0 && magnitude < .35) {
		return -1
	}
	return (int(math.Floor(math.Atan2(x, y)/(math.Pi/4)+.5)) + 8) % 8
}

func (m *Machine) Cancel() {
	m.state = model.QuickMenuState{Selected: -1}
	m.started = time.Time{}
	m.used = true
	for button, down := range m.previous {
		if down {
			m.muted[button] = true
		}
	}
}

func (m *Machine) Step(buttons map[string]bool, x, y float64, menu model.QuickMenu, active bool, now time.Time) Result {
	result := Result{Blocked: map[string]bool{}}
	rb, wasRB := buttons["rb"], m.previous["rb"]
	if !active {
		m.Cancel()
		for button, down := range buttons {
			if down {
				m.muted[button] = true
			}
		}
	} else if !menu.Enabled {
		if rb && !wasRB && !m.muted["rb"] {
			m.started, m.used = now, false
		}
		if !rb && wasRB {
			if !m.started.IsZero() && !m.used && !m.muted["rb"] {
				result.Tap = true
			}
			m.state = model.QuickMenuState{Selected: -1}
			m.started = time.Time{}
		}
	} else {
		if rb && !wasRB && !m.muted["rb"] {
			m.started = now
			m.used = false
			m.state.Selected = -1
		}
		result.Captured = menu.Enabled && (rb || wasRB)
		if menu.Enabled && (rb || wasRB) {
			for button := range buttons {
				result.Blocked[button] = true
				if buttons[button] && button != "rb" {
					m.muted[button] = true
				}
			}
			result.Blocked["rb"] = true
		}
		long := !m.started.IsZero() && now.Sub(m.started) >= time.Duration(menu.HoldMs)*time.Millisecond
		if menu.Enabled && !m.used && !m.muted["rb"] && long && (rb || wasRB) {
			m.state.Visible = rb
			isDirect := menu.Style == "direct" || menu.Style == "pad"
			if menu.Style == "radial" {
				m.state.Selected = Sector(x, y, m.state.Selected)
			}
			shortcuts := config.MenuCatalog.Radial
			if isDirect {
				shortcuts = config.MenuCatalog.Pad
			}
			for _, button := range []string{"dpadUp", "dpadLeft", "dpadRight", "dpadDown", "north", "west", "east", "south", "lb", "r3"} {
				id := shortcuts[button]
				if isDirect {
					sectorIndex, isSector := padSectorForButton[button]
					if isSector && sectorIndex < len(menu.Sectors) {
						id = menu.Sectors[sectorIndex].ID
					}
				}
				if rb && id != "" && buttons[button] && !m.previous[button] {
					action := config.MenuSlot(id, menu.Home)
					result.Action = &action
					m.used = true
					m.state.Visible = false
					break
				}
			}
		}
		if !rb && wasRB {
			if !m.used && !m.muted["rb"] && !m.started.IsZero() {
				if !long {
					result.Tap = true
				} else if menu.Enabled && menu.Style == "radial" && m.state.Selected >= 0 && m.state.Selected < len(menu.Sectors) {
					action := menu.Sectors[m.state.Selected]
					result.Action = &action
				}
			}
			m.state = model.QuickMenuState{Selected: -1}
			m.started = time.Time{}
		}
	}
	for button := range m.muted {
		result.Blocked[button] = true
		if !buttons[button] {
			delete(m.muted, button)
		}
	}
	result.State = m.state
	m.previous = maps.Clone(buttons)
	return result
}
