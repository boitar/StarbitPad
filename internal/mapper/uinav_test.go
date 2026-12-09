package mapper

import (
	"path/filepath"
	"testing"
	"time"

	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/model"
	"example.com/petit-planet-suite/internal/uinav"
)

type navigationFixture struct{ captures int }

func (*navigationFixture) Window() uinav.Window {
	return uinav.Window{ID: 17, Client: uinav.Client{Width: 1920, Height: 1080}, CursorVisible: true}
}

func (*navigationFixture) OwnsCursor(uinav.Window) bool { return true }

func (fixture *navigationFixture) Sample(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
	fixture.captures++
	settings := map[uinav.Point]uinav.RGB{
		{X: 77, Y: 216}:   {238, 236, 213},
		{X: 1843, Y: 216}: {238, 236, 213},
		{X: 755, Y: 67}:   {62, 61, 57},
		{X: 1165, Y: 67}:  {59, 58, 54},
		{X: 960, Y: 32}:   {43, 42, 38},
		{X: 960, Y: 102}:  {61, 60, 56},
		{X: 960, Y: 67}:   {250, 215, 99},
	}
	pixels := make([]uinav.RGB, len(points))
	for index, point := range points {
		pixels[index] = settings[point]
	}
	return pixels, true
}

func TestNavigationConsumesTabAndScrollInputs(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	desktop := &navigationFixture{}
	engine := NewEngine()
	engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
	settings := config.Defaults()
	settings.Layers["menu"]["rb"] = model.Action{Key: "E", Mode: "hold"}
	now := time.Unix(1, 0)
	buttons := map[string]bool{"rb": true}
	pad := model.GamepadState{Buttons: buttons, Axes: [4]float64{0, 1, 0, 0}}
	out := engine.Step(pad, settings, true, now)
	if !out.Navigation.Click || out.Navigation.Move == nil || *out.Navigation.Move != (uinav.Point{X: 1043, Y: 67}) ||
		len(out.Events) != 0 || desktop.captures != 1 || out.Layer != "menu" {
		t.Fatalf("RB action was duplicated or not routed: %+v (captures %d)", out, desktop.captures)
	}
	buttons["rb"] = false
	for range 50 {
		now = now.Add(4 * time.Millisecond)
		out = engine.Step(pad, settings, true, now)
		if len(out.Events) != 0 || len(out.Wheels) != 0 || desktop.captures != 1 {
			t.Fatalf("menu stick or RB release fell through: %+v (captures %d)", out, desktop.captures)
		}
		if out.Navigation.Wheel != 0 {
			if out.Navigation.Wheel != 120 {
				t.Fatalf("wheel = %d", out.Navigation.Wheel)
			}
			return
		}
	}
	t.Fatal("menu left stick did not produce a wheel event")
}

type customPixelsFixture struct {
	pixels   map[uinav.Point]uinav.RGB
	captures int
}

func (*customPixelsFixture) Window() uinav.Window {
	return uinav.Window{ID: 19, Client: uinav.Client{Width: 1920, Height: 1080}, CursorVisible: true}
}

func (*customPixelsFixture) OwnsCursor(uinav.Window) bool { return true }

func (f *customPixelsFixture) Sample(_ uinav.Window, points []uinav.Point) ([]uinav.RGB, bool) {
	f.captures++
	out := make([]uinav.RGB, len(points))
	for index, point := range points {
		out[index] = f.pixels[point]
	}
	return out, true
}

func TestNavigationLBPrevTabWinsOverToolRingAcrossPages(t *testing.T) {
	profiles, err := uinav.LoadProfiles(filepath.Join(t.TempDir(), "mapper.exe"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		pixels    map[uinav.Point]uinav.RGB
		wantMove  *uinav.Point
		wantClick bool
	}{
		{
			name: "settings",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 77, Y: 216}: {238, 236, 213}, {X: 1843, Y: 216}: {238, 236, 213},
				{X: 755, Y: 67}: {62, 61, 57}, {X: 1165, Y: 67}: {59, 58, 54},
				{X: 960, Y: 32}: {43, 42, 38}, {X: 960, Y: 102}: {61, 60, 56},
				{X: 960, Y: 67}: {250, 215, 99},
			},
			wantMove: &uinav.Point{X: 876, Y: 67}, wantClick: true,
		},
		{
			name: "events",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 60, Y: 56}: {253, 219, 86}, {X: 72, Y: 156}: {65, 64, 59}, {X: 256, Y: 156}: {255, 216, 85},
				{X: 80, Y: 247}: {255, 216, 85}, {X: 80, Y: 343}: {54, 46, 43}, {X: 80, Y: 443}: {54, 46, 43}, {X: 80, Y: 535}: {54, 46, 43},
			},
			wantMove: &uinav.Point{X: 104, Y: 156}, wantClick: true,
		},
		{
			name: "shop-wrap-left",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 340, Y: 55}: {229, 226, 211}, {X: 1250, Y: 55}: {230, 228, 207}, {X: 200, Y: 1045}: {237, 235, 214},
				{X: 797, Y: 60}: {65, 64, 59}, {X: 1122, Y: 60}: {65, 64, 59}, {X: 834, Y: 60}: {250, 215, 99},
			},
			wantMove: &uinav.Point{X: 1086, Y: 60}, wantClick: true,
		},
		{
			name: "footprints-daily-back-to-permanent",
			pixels: map[uinav.Point]uinav.RGB{
				{X: 1500, Y: 300}: {132, 178, 175}, {X: 1500, Y: 700}: {132, 178, 175}, {X: 20, Y: 450}: {68, 92, 92},
				{X: 110, Y: 62}: {52, 72, 74}, {X: 410, Y: 62}: {250, 212, 96},
			},
			wantMove: &uinav.Point{X: 200, Y: 62}, wantClick: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desktop := &customPixelsFixture{pixels: tc.pixels}
			engine := NewEngine()
			engine.SetNavigator(uinav.NewNavigator(profiles, desktop))
			settings := config.Defaults()
			now := time.Unix(10, 0)
			pad := model.GamepadState{CursorVisible: true, Buttons: map[string]bool{"lb": true}}
			out := engine.Step(pad, settings, true, now)
			if out.ToolRing || out.Layer != "menu" || !out.CursorMode || len(out.Events) != 0 {
				t.Fatalf("LB triggered toolRing or leaked TAB on %s: %+v", tc.name, out)
			}
			if out.Navigation.Click != tc.wantClick || out.Navigation.Move == nil || *out.Navigation.Move != *tc.wantMove {
				t.Fatalf("LB navigation on %s = (%v, click=%v), want (%v, click=%v)", tc.name, out.Navigation.Move, out.Navigation.Click, tc.wantMove, tc.wantClick)
			}
			// Holding LB on subsequent frames must remain suppressed without activating toolRing.
			held := engine.Step(pad, settings, true, now.Add(4*time.Millisecond))
			if held.ToolRing || len(held.Events) != 0 || held.Layer != "menu" {
				t.Fatalf("held LB leaked toolRing on %s: %+v", tc.name, held)
			}
		})
	}
}
