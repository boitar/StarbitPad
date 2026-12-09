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
