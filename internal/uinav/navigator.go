package uinav

import (
	"math"
	"slices"
	"time"
)

type Direction string

const (
	Up    Direction = "up"
	Down  Direction = "down"
	Left  Direction = "left"
	Right Direction = "right"
)

func (d Direction) valid() bool { return d == Up || d == Down || d == Left || d == Right }

type Buttons uint16

const (
	View Buttons = 1 << iota
	Accept
	Back
	LB
	RB
	DPadUp
	DPadDown
	DPadLeft
	DPadRight
	Action0
	Action1
	Action2
)

const (
	directionButtons  = DPadUp | DPadDown | DPadLeft | DPadRight
	samplingButtons   = LB | RB | directionButtons
	actionButtons     = Action0 | Action1 | Action2
	focusTolerancePx  = 6
	popupPollInterval = 120 * time.Millisecond
	popupProbeDelay   = 180 * time.Millisecond
	popupProbeExpiry  = 2 * time.Second
)

type Window struct {
	ID                 uintptr
	Client             Client
	Cursor             Point
	CursorVisible      bool
	MouseDown          bool
	SyntheticMouseDown bool
}

type Desktop interface {
	Window() Window
	Sample(Window, []Point) ([]RGB, bool)
	OwnsCursor(Window) bool
}

type Controls struct {
	Buttons            Buttons
	Chord              bool
	LeftY, RightY      float64
	SyntheticMouseDown bool
}

type Intent struct {
	Window Window
	Move   *Point
	Click  bool
	Escape bool
	Wheel  int
}

type ActionPrompt struct {
	Slot   int
	Anchor Point
	Scale  float64
}

type Decision struct {
	Intent
	Cursor    bool
	Grid      bool
	Consumed  Buttons
	UseRightY bool
	Prompts   []ActionPrompt
}

type Navigator struct {
	desktop          Desktop
	detector         detector
	manual           *Profile
	previous         Buttons
	consumed         Buttons
	window           Window
	viewAt           time.Time
	realMouseDown    bool
	grid             bool
	manualGrid       bool
	manualArmed      bool
	page             *Profile
	focus            *Point
	node             int
	tab              int
	wheel            WheelAccumulator
	rightWheel       bool
	popupPage        *Profile
	popupSlots       [3]bool
	popupNextAt      time.Time
	popupProbePage   *Profile
	popupProbeAt     time.Time
	popupProbeExpire time.Time
}

func NewNavigator(profiles Profiles, desktop Desktop) *Navigator {
	return &Navigator{
		desktop:  desktop,
		detector: detector{profiles: profiles},
		manual:   profiles.manual(),
		node:     -1,
		tab:      -1,
	}
}

// ProbePageOnce schedules at most one delayed check for a calibrated popup page
// (for example after an explicit quick-menu backpack action). If that single
// probe does not confirm the page, it clears immediately and never polls again.
func (n *Navigator) ProbePageOnce(id string, now time.Time) {
	for index := range n.detector.profiles.Pages {
		page := &n.detector.profiles.Pages[index]
		if page.Calibrated && page.ID == id && page.Popup != nil {
			n.popupProbePage = page
			n.popupProbeAt = now.Add(popupProbeDelay)
			n.popupProbeExpire = now.Add(popupProbeExpiry)
			return
		}
	}
}

func (n *Navigator) clearPopupProbe() {
	n.popupProbePage = nil
	n.popupProbeAt = time.Time{}
	n.popupProbeExpire = time.Time{}
}

func (n *Navigator) Reset() {
	n.resetRuntime(true)
}

func (n *Navigator) resetRuntime(clearProbe bool) {
	n.window = Window{}
	n.viewAt = time.Time{}
	n.realMouseDown = false
	n.grid, n.manualGrid, n.manualArmed = false, false, false
	n.page, n.focus = nil, nil
	n.node, n.tab = -1, -1
	n.wheel, n.rightWheel = WheelAccumulator{}, false
	n.popupPage = nil
	n.popupSlots = [3]bool{}
	n.popupNextAt = time.Time{}
	if clearProbe {
		n.clearPopupProbe()
	}
	n.detector.Invalidate()
}

func (n *Navigator) Step(controls Controls, enabled bool, now time.Time) Decision {
	down := controls.Buttons
	edge := down &^ n.previous
	released := n.previous &^ down
	n.previous = down
	n.consumed &= down
	var window Window
	if enabled {
		window = n.desktop.Window()
	}
	if !enabled || window.ID == 0 || !window.Client.valid() {
		n.resetRuntime(true)
		return Decision{Consumed: n.consumed}
	}
	if !window.CursorVisible {
		n.resetRuntime(false)
		if n.popupProbePage != nil && now.After(n.popupProbeExpire) {
			n.clearPopupProbe()
		}
		return Decision{Consumed: n.consumed}
	}
	if n.window.ID != window.ID || n.window.Client != window.Client {
		n.resetRuntime(false)
		edge &^= n.consumed
	}
	syntheticMouseDown := window.SyntheticMouseDown || controls.SyntheticMouseDown
	realMouseDown := window.MouseDown && !syntheticMouseDown
	if realMouseDown {
		n.page, n.focus = nil, nil
		n.node, n.tab = -1, -1
		n.manualArmed = false
		n.wheel = WheelAccumulator{}
		if !n.manualGrid {
			n.grid = false
		}
		n.detector.Invalidate()
		if !n.realMouseDown && n.popupPage != nil {
			n.popupNextAt = time.Time{}
		}
	}
	n.realMouseDown = realMouseDown
	if n.focus != nil && !nearPoint(window.Cursor, *n.focus, focusTolerancePx) {
		n.focus = nil
	}
	n.window = window
	decision := Decision{Intent: Intent{Window: window}, Cursor: true}
	if controls.Chord {
		n.viewAt = time.Time{}
		n.wheel = WheelAccumulator{}
	} else {
		n.navigate(&decision, down, edge, released, now)
		if decision.Move == nil && !decision.Click && !decision.Escape && edge&(View|Back|Accept|actionButtons) == 0 {
			n.scroll(&decision, controls, now)
		} else {
			n.wheel = WheelAccumulator{}
		}
		if decision.Move == nil && !decision.Click && !decision.Escape {
			n.pollPopup(window, now)
		}
	}
	decision.Prompts = n.buildPrompts(window)
	decision.Grid, decision.Consumed = n.grid, n.consumed
	return decision
}

func (n *Navigator) navigate(decision *Decision, down, edge, released Buttons, now time.Time) {
	if edge&View != 0 {
		n.viewAt = now
		n.consumed |= View
	}
	if released&View != 0 && !n.viewAt.IsZero() {
		if elapsed := now.Sub(n.viewAt); elapsed >= 0 && elapsed < 380*time.Millisecond {
			n.grid = !n.grid
			n.manualGrid = n.grid
			n.manualArmed = n.grid && n.page == nil
			n.focus = nil
		}
		n.viewAt = time.Time{}
	}
	focused := n.grid && n.focus != nil && nearPoint(decision.Window.Cursor, *n.focus, focusTolerancePx)
	ownsCursor := true
	if down&Accept != 0 {
		ownsCursor = n.desktop.OwnsCursor(decision.Window)
		if !ownsCursor || focused {
			n.consumed |= Accept
		}
	}
	if edge&Back != 0 {
		n.consumed |= Back
		decision.Escape = !n.grid
		n.grid, n.manualGrid, n.manualArmed = false, false, false
		n.focus = nil
		if decision.Escape {
			n.page, n.node, n.tab = nil, -1, -1
			n.detector.Invalidate()
			n.popupSlots = [3]bool{}
			if n.popupPage != nil {
				n.popupNextAt = now.Add(popupPollInterval)
			}
		}
		return
	}
	if gesture := edge & samplingButtons; gesture != 0 {
		n.stepTargets(decision, gesture, now)
		return
	}
	if edge&actionButtons != 0 && n.triggerPopupAction(decision, edge, now) {
		return
	}
	if edge&Accept != 0 {
		decision.Click = focused && ownsCursor
		n.focus, n.page, n.node, n.tab = nil, nil, -1, -1
		n.manualArmed = false
		if !n.manualGrid {
			n.grid = false
		}
		n.detector.Invalidate()
		if n.popupPage != nil {
			n.popupNextAt = time.Time{}
		}
	}
}

func (n *Navigator) triggerPopupAction(decision *Decision, edge Buttons, now time.Time) bool {
	if n.popupPage == nil || n.popupPage.Popup == nil {
		return false
	}
	slotButtons := [3]Buttons{Action0, Action1, Action2}
	var matched [3]*PopupAction
	for index := range n.popupPage.Popup.Actions {
		action := &n.popupPage.Popup.Actions[index]
		if action.Slot < 0 || action.Slot >= len(slotButtons) {
			continue
		}
		btn := slotButtons[action.Slot]
		if edge&btn != 0 && n.popupSlots[action.Slot] {
			n.consumed |= btn
			matched[action.Slot] = action
		}
	}
	for slot := range matched {
		action := matched[slot]
		if action == nil {
			continue
		}
		point := action.Click.Resolve(decision.Window.Client)
		decision.Move = &point
		decision.Click = true
		n.focus = nil
		n.detector.Invalidate()
		n.popupSlots = [3]bool{}
		n.popupNextAt = time.Time{}
		return true
	}
	return false
}

func (n *Navigator) pollPopup(window Window, now time.Time) {
	if n.popupProbePage != nil && now.After(n.popupProbeExpire) {
		n.clearPopupProbe()
	}
	if n.popupPage != nil {
		if !n.popupNextAt.IsZero() && now.Before(n.popupNextAt) {
			return
		}
		onPage, slots, ok := probePopupPage(n.popupPage, n.desktop, window)
		n.popupNextAt = now.Add(popupPollInterval)
		if !ok || !onPage {
			n.popupPage = nil
			n.popupSlots = [3]bool{}
			n.popupNextAt = time.Time{}
			return
		}
		n.popupSlots = slots
		return
	}
	if n.popupProbePage == nil || now.Before(n.popupProbeAt) {
		return
	}
	target := n.popupProbePage
	n.clearPopupProbe()
	onPage, slots, ok := probePopupPage(target, n.desktop, window)
	if ok && onPage {
		n.popupPage = target
		n.popupSlots = slots
		n.popupNextAt = now.Add(popupPollInterval)
	}
}

func (n *Navigator) buildPrompts(window Window) []ActionPrompt {
	if n.popupPage == nil || n.popupPage.Popup == nil || !window.Client.valid() {
		return nil
	}
	scale := float64(window.Client.Height) / 1080
	var prompts []ActionPrompt
	for _, action := range n.popupPage.Popup.Actions {
		if action.Slot >= 0 && action.Slot < len(n.popupSlots) && n.popupSlots[action.Slot] {
			prompts = append(prompts, ActionPrompt{
				Slot:   action.Slot,
				Anchor: action.Badge.Resolve(window.Client),
				Scale:  scale,
			})
		}
	}
	return prompts
}

func (n *Navigator) stepTargets(decision *Decision, gesture Buttons, now time.Time) {
	match, available, repeated := n.detector.detect(n.desktop, decision.Window, gesture, now)
	if !available {
		n.page, n.focus = nil, nil
		n.node, n.tab = -1, -1
		n.grid, n.manualGrid, n.manualArmed = false, false, false
		n.popupPage = nil
		n.popupSlots = [3]bool{}
		n.popupNextAt = time.Time{}
		n.clearPopupProbe()
		return
	}
	page := match.Profile
	if page != nil {
		n.manualArmed = false
		if page.ClickOnMove {
			n.grid, n.manualGrid = false, false
		}
		n.clearPopupProbe()
		if page.Popup != nil {
			n.popupPage = page
			if !repeated {
				n.popupSlots = match.PopupSlots
				n.popupNextAt = now.Add(popupPollInterval)
			}
		} else {
			n.popupPage = nil
			n.popupSlots = [3]bool{}
			n.popupNextAt = time.Time{}
		}
	} else {
		n.popupPage = nil
		n.popupSlots = [3]bool{}
		n.popupNextAt = time.Time{}
		n.clearPopupProbe()
		if n.grid && n.manualArmed {
			page = n.manual
		}
	}
	samePage := page != nil && n.page != nil && page.ID == n.page.ID
	if !samePage {
		n.focus = nil
		n.node, n.tab = -1, -1
		n.wheel = WheelAccumulator{}
	}
	n.page = page
	if page == nil {
		n.grid, n.manualGrid = false, false
		return
	}
	activeTab := match.ActiveTab
	if repeated && samePage && n.tab >= 0 && n.tab < len(page.Tabs) {
		activeTab = n.tab
	} else {
		n.tab = match.ActiveTab
	}
	if gesture&(LB|RB) != 0 && len(page.Tabs) != 0 {
		n.consumed |= gesture
		if activeTab >= 0 && gesture&(LB|RB) != LB|RB {
			step := 1
			if gesture&LB != 0 {
				step = -1
			}
			next := stepTab(activeTab, step, len(page.Tabs), page.WrapTabs)
			if next != activeTab {
				n.move(decision, page.Tabs[next], true)
				n.tab = next
				n.node = -1
				if page.Popup != nil {
					n.popupSlots = [3]bool{}
					n.popupNextAt = now.Add(popupPollInterval)
				}
			}
		}
		return
	}
	if gesture&directionButtons == 0 {
		return
	}
	direction := pressedDirection(gesture)
	if !n.grid && !page.ClickOnMove {
		if page.Manual || len(page.Nodes) == 0 || !direction.valid() || !axisAllows(page.NodeAxis, direction) {
			return
		}
		n.grid = true
	}
	n.consumed |= gesture & directionButtons
	if !direction.valid() || !axisAllows(page.NodeAxis, direction) {
		return
	}
	if page.NodesTab != "" && (activeTab < 0 || activeTab >= len(page.Tabs) || page.Tabs[activeTab].ID != page.NodesTab) {
		return
	}
	targets := page.Nodes
	detectedActive := match.ActiveNode
	if len(targets) == 0 {
		targets, detectedActive = page.Tabs, activeTab
	}
	if len(targets) == 0 {
		return
	}
	active := detectedActive
	if repeated && samePage && n.node >= 0 && n.node < len(targets) &&
		(page.ClickOnMove || n.focus != nil || (page.ScrollRedirectX > 0 && !inSidebar(decision.Window, page.ScrollRedirectX))) {
		active = n.node
	}
	if page.ClickOnMove && active < 0 && targets[0].Highlight != nil {
		return
	}
	client := decision.Window.Client
	if page.LinearNodes {
		alreadyActive := active >= 0
		if active < 0 {
			if n.node >= 0 && n.node < len(targets) {
				active = n.node
				alreadyActive = true
			} else if page.ScrollRedirectX == 0 || inSidebar(decision.Window, page.ScrollRedirectX) {
				active = nearest(targets, client, decision.Window.Cursor)
			}
		}
		next := 0
		if active >= 0 {
			step := 1
			if direction == Up || direction == Left {
				step = -1
			}
			next = min(max(active+step, 0), len(targets)-1)
			if next == active && alreadyActive {
				return
			}
		}
		n.node = next
		n.move(decision, targets[next], page.ClickOnMove)
		return
	}
	if active < 0 {
		if page.ScrollRedirectX > 0 && !inSidebar(decision.Window, page.ScrollRedirectX) {
			active = n.node
		} else {
			active = nearest(targets, client, decision.Window.Cursor)
		}
	}
	next := active
	if active < 0 {
		next = 0
	} else if n.focus != nil || page.ClickOnMove || active == detectedActive || nearPoint(targets[active].Point.Resolve(client), decision.Window.Cursor, focusTolerancePx) {
		next = nextNode(targets, client, active, direction)
	}
	if next >= 0 {
		n.node = next
		n.move(decision, targets[next], page.ClickOnMove)
	}
}

func (n *Navigator) move(decision *Decision, target Target, click bool) {
	point := target.Point.Resolve(decision.Window.Client)
	decision.Move, decision.Click = &point, click
	n.focus = &point
}

func (n *Navigator) scroll(decision *Decision, controls Controls, now time.Time) {
	right := n.page != nil && n.page.ScrollWithRight && wheelAxis(controls.RightY)
	if right != n.rightWheel {
		n.wheel, n.rightWheel = WheelAccumulator{}, right
	}
	axis := controls.LeftY
	if right {
		axis = controls.RightY
	}
	decision.UseRightY = right
	decision.Wheel = n.wheel.Step(axis, now)
	if decision.Wheel == 0 || n.page == nil || n.page.ScrollTarget == nil {
		return
	}
	window := decision.Window
	if n.page.ScrollRedirectX == 0 || inSidebar(window, n.page.ScrollRedirectX) {
		point := n.page.ScrollTarget.Resolve(window.Client)
		n.focus = nil
		decision.Move = &point
	}
}

func nearPoint(a, b Point, maxDistance int) bool {
	dx, dy := int64(a.X-b.X), int64(a.Y-b.Y)
	limit := int64(maxDistance)
	return dx*dx+dy*dy <= limit*limit
}

func inSidebar(window Window, baselineX float64) bool {
	width := baselineX * float64(window.Client.Height) / 1080
	x := float64(window.Cursor.X - window.Client.Origin.X)
	return x >= 0 && x < width
}

func stepTab(active, step, count int, wrap bool) int {
	next := active + step
	if wrap {
		return (next + count) % count
	}
	return min(max(next, 0), count-1)
}

func axisAllows(axis, direction Direction) bool {
	return axis == "" || (axis == Up && (direction == Up || direction == Down)) ||
		(axis == Left && (direction == Left || direction == Right))
}

func pressedDirection(button Buttons) Direction {
	switch button & directionButtons {
	case DPadUp:
		return Up
	case DPadDown:
		return Down
	case DPadLeft:
		return Left
	case DPadRight:
		return Right
	}
	return ""
}

func nearest(targets []Target, client Client, cursor Point) int {
	if !client.contains(cursor) {
		return -1
	}
	result, best := -1, math.Inf(1)
	for index, target := range targets {
		point := target.Point.Resolve(client)
		distance := math.Hypot(float64(point.X-cursor.X), float64(point.Y-cursor.Y))
		if distance < best {
			result, best = index, distance
		}
	}
	return result
}

func nextNode(targets []Target, client Client, active int, direction Direction) int {
	from := targets[active]
	if id := from.Neighbors[direction]; id != "" {
		return slices.IndexFunc(targets, func(target Target) bool { return target.ID == id })
	}
	origin := from.Point.Resolve(client)
	result, best := -1, math.Inf(1)
	for index, target := range targets {
		point := target.Point.Resolve(client)
		dx, dy := float64(point.X-origin.X), float64(point.Y-origin.Y)
		forward, cross := dx, dy
		switch direction {
		case Up:
			forward, cross = -dy, dx
		case Down:
			forward, cross = dy, dx
		case Left:
			forward = -dx
		}
		if forward <= 0 || math.Abs(cross) > forward {
			continue
		}
		distance := math.Hypot(forward, cross) + math.Abs(cross)
		if distance < best {
			result, best = index, distance
		}
	}
	return result
}
