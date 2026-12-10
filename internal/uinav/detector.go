package uinav

import (
	"encoding/json"
	"fmt"
	"math"
	"time"
)

type RGB [3]uint8

func (rgb *RGB) UnmarshalJSON(data []byte) error {
	var components []uint8
	if err := json.Unmarshal(data, &components); err != nil {
		return err
	}
	if len(components) != len(rgb) {
		return fmt.Errorf("RGB requires three channels")
	}
	copy(rgb[:], components)
	return nil
}

type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

func (r *Range) valid(limit float64) bool {
	return r == nil || (r.Min >= 0 && r.Max >= r.Min && r.Max <= limit)
}

func (r *Range) contains(value float64) bool {
	return r == nil || (value >= r.Min && value <= r.Max)
}

type ColorRule struct {
	RGB        *RGB   `json:"rgb,omitempty"`
	Tolerance  uint8  `json:"tolerance,omitempty"`
	Brightness *Range `json:"brightness,omitempty"`
	Hue        *Range `json:"hue,omitempty"`
}

func (r ColorRule) valid() bool {
	return (r.RGB != nil || r.Brightness != nil || r.Hue != nil) && r.Brightness.valid(255) && r.Hue.valid(360)
}

func (r ColorRule) matches(color RGB) bool {
	if r.RGB != nil {
		for channel, actual := range color {
			if math.Abs(float64(actual)-float64(r.RGB[channel])) > float64(r.Tolerance) {
				return false
			}
		}
	}
	return r.Brightness.contains(luminance(color)) && r.Hue.contains(hue(color))
}

func luminance(color RGB) float64 {
	return 0.2126*float64(color[0]) + 0.7152*float64(color[1]) + 0.0722*float64(color[2])
}

func hue(color RGB) float64 {
	red, green, blue := float64(color[0]), float64(color[1]), float64(color[2])
	high, low := max(red, green, blue), min(red, green, blue)
	delta := high - low
	if delta == 0 {
		return -1
	}
	var sector float64
	switch high {
	case red:
		sector = (green - blue) / delta
	case green:
		sector = (blue-red)/delta + 2
	default:
		sector = (red-green)/delta + 4
	}
	return math.Mod(60*sector+360, 360)
}

type Contrast struct {
	Against Anchor  `json:"against"`
	Min     float64 `json:"min"`
}

type Sample struct {
	Point    Anchor    `json:"point"`
	Color    ColorRule `json:"color,omitempty"`
	Contrast *Contrast `json:"contrast,omitempty"`
}

func (s Sample) valid() bool {
	if !s.Point.valid() || (!s.Color.valid() && (s.Contrast == nil || s.Color != (ColorRule{}))) {
		return false
	}
	return s.Contrast == nil || (s.Contrast.Against.valid() && s.Contrast.Min > 0 && s.Contrast.Min <= 255)
}

type Match struct {
	Profile    *Profile
	ActiveTab  int
	ActiveNode int
	PopupSlots [3]bool
}

type framePixels map[Point]RGB

func (pixels framePixels) matches(sample Sample, client Client) bool {
	color := pixels[sample.Point.Resolve(client)]
	if !sample.Color.matches(color) {
		return false
	}
	if sample.Contrast == nil {
		return true
	}
	against := pixels[sample.Contrast.Against.Resolve(client)]
	return math.Abs(luminance(color)-luminance(against)) >= sample.Contrast.Min
}

func (pixels framePixels) active(targets []Target, client Client) int {
	active := -1
	for index, target := range targets {
		if target.Highlight == nil {
			continue
		}
		if pixels.matches(*target.Highlight, client) {
			if active >= 0 {
				return -1
			}
			active = index
		} else if target.Inactive != nil && !target.Inactive.matches(pixels[target.Highlight.Point.Resolve(client)]) {
			return -1
		}
	}
	return active
}

func (pixels framePixels) popupSlots(spec *PopupSpec, client Client) [3]bool {
	var slots [3]bool
	if spec == nil {
		return slots
	}
	for _, sample := range spec.Fingerprint {
		if !pixels.matches(sample, client) {
			return slots
		}
	}
	for _, action := range spec.Actions {
		if action.Slot < 0 || action.Slot >= len(slots) {
			continue
		}
		matched := true
		for _, sample := range action.Samples {
			if !pixels.matches(sample, client) {
				matched = false
				break
			}
		}
		slots[action.Slot] = matched
	}
	return slots
}

const (
	debounce     = 120 * time.Millisecond
	directionTTL = 500 * time.Millisecond
)

func isDirectionOnly(button Buttons) bool {
	return button&directionButtons != 0 && button&^directionButtons == 0
}

type detector struct {
	profiles  Profiles
	window    Window
	button    Buttons
	at        time.Time
	result    Match
	available bool
}

func (d *detector) Invalidate() {
	d.window = Window{}
	d.button = 0
	d.at = time.Time{}
	d.result = Match{}
	d.available = false
}

func (d *detector) detect(desktop Desktop, window Window, button Buttons, now time.Time) (Match, bool, bool) {
	if d.window.ID == window.ID && d.window.Client == window.Client && !now.Before(d.at) {
		elapsed := now.Sub(d.at)
		sameGesture := d.button == button && elapsed < debounce
		samePageDirections := d.available && d.result.Profile != nil &&
			isDirectionOnly(d.button) && isDirectionOnly(button) && elapsed < directionTTL
		if sameGesture || samePageDirections {
			return d.result, d.available, true
		}
	}
	d.window, d.button, d.at = window, button, now
	d.result, d.available = identify(d.profiles, desktop, window)
	return d.result, d.available, false
}

func identify(profiles Profiles, desktop Desktop, window Window) (Match, bool) {
	if window.ID == 0 || !window.Client.valid() || !window.CursorVisible {
		return Match{}, false
	}
	points := make(map[Point]int)
	var ordered []Point
	add := func(anchor Anchor) {
		point := anchor.Resolve(window.Client)
		if _, exists := points[point]; !exists {
			points[point] = len(ordered)
			ordered = append(ordered, point)
		}
	}
	addSample := func(sample Sample) {
		add(sample.Point)
		if sample.Contrast != nil {
			add(sample.Contrast.Against)
		}
	}
	for _, page := range profiles.Pages {
		if !page.Calibrated || page.Manual {
			continue
		}
		for _, sample := range page.Fingerprint {
			addSample(sample)
		}
		for _, targets := range [][]Target{page.Tabs, page.Nodes} {
			for _, target := range targets {
				if target.Highlight != nil {
					addSample(*target.Highlight)
				}
			}
		}
		if page.Popup != nil {
			for _, sample := range page.Popup.Fingerprint {
				addSample(sample)
			}
			for _, action := range page.Popup.Actions {
				for _, sample := range action.Samples {
					addSample(sample)
				}
			}
		}
	}
	if len(ordered) == 0 {
		if profiles.manual() == nil {
			return Match{}, false
		}
		add(Anchor{At: "center"})
	}
	colors, ok := desktop.Sample(window, ordered)
	if !ok || len(colors) != len(ordered) {
		return Match{}, false
	}
	pixels := make(framePixels, len(ordered))
	nonBlack := false
	for index, point := range ordered {
		pixels[point] = colors[index]
		nonBlack = nonBlack || colors[index] != (RGB{})
	}
	if !nonBlack {
		return Match{}, false
	}
	match := Match{ActiveTab: -1, ActiveNode: -1}
	for index := range profiles.Pages {
		page := &profiles.Pages[index]
		if !page.Calibrated || page.Manual {
			continue
		}
		matched := true
		for _, sample := range page.Fingerprint {
			if !pixels.matches(sample, window.Client) {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}
		tab := pixels.active(page.Tabs, window.Client)
		if page.RequireActiveTab && tab < 0 {
			continue
		}
		if match.Profile != nil {
			return Match{}, false
		}
		match = Match{
			Profile:    page,
			ActiveTab:  tab,
			ActiveNode: pixels.active(page.Nodes, window.Client),
			PopupSlots: pixels.popupSlots(page.Popup, window.Client),
		}
	}
	return match, true
}

func probePopupPage(page *Profile, desktop Desktop, window Window) (bool, [3]bool, bool) {
	var slots [3]bool
	if page == nil || page.Popup == nil || window.ID == 0 || !window.Client.valid() || !window.CursorVisible {
		return false, slots, false
	}
	points := make(map[Point]int)
	var ordered []Point
	add := func(anchor Anchor) {
		point := anchor.Resolve(window.Client)
		if _, exists := points[point]; !exists {
			points[point] = len(ordered)
			ordered = append(ordered, point)
		}
	}
	addSample := func(sample Sample) {
		add(sample.Point)
		if sample.Contrast != nil {
			add(sample.Contrast.Against)
		}
	}
	for _, sample := range page.Fingerprint {
		addSample(sample)
	}
	for _, sample := range page.Popup.Fingerprint {
		addSample(sample)
	}
	for _, action := range page.Popup.Actions {
		for _, sample := range action.Samples {
			addSample(sample)
		}
	}
	colors, ok := desktop.Sample(window, ordered)
	if !ok || len(colors) != len(ordered) {
		return false, slots, false
	}
	pixels := make(framePixels, len(ordered))
	nonBlack := false
	for index, point := range ordered {
		pixels[point] = colors[index]
		nonBlack = nonBlack || colors[index] != (RGB{})
	}
	if !nonBlack {
		return false, slots, false
	}
	for _, sample := range page.Fingerprint {
		if !pixels.matches(sample, window.Client) {
			return false, slots, true
		}
	}
	return true, pixels.popupSlots(page.Popup, window.Client), true
}

func (profiles Profiles) manual() *Profile {
	for index := range profiles.Pages {
		page := &profiles.Pages[index]
		if page.Calibrated && page.Manual {
			return page
		}
	}
	return nil
}
