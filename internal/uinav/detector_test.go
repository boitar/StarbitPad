package uinav

import (
	"bytes"
	"testing"
	"time"
)

type testDesktop struct {
	window Window
	pixels map[Point]RGB
	calls  int
	fail   bool
}

func (d *testDesktop) Window() Window { return d.window }
func (d *testDesktop) OwnsCursor(window Window) bool {
	return window.Client.contains(window.Cursor)
}

func (d *testDesktop) Sample(_ Window, points []Point) ([]RGB, bool) {
	d.calls++
	pixels := make([]RGB, len(points))
	for index, point := range points {
		pixels[index] = d.pixels[Point{point.X - d.window.Client.Origin.X, point.Y - d.window.Client.Origin.Y}]
	}
	return pixels, !d.fail
}

func fixture(pixels map[Point]RGB) *testDesktop {
	return &testDesktop{
		window: Window{ID: 17, Client: Client{Point{}, 1920, 1080}, Cursor: Point{960, 540}, CursorVisible: true},
		pixels: pixels,
	}
}

func defaults(t *testing.T) Profiles {
	t.Helper()
	profiles, err := parseProfiles(bytes.NewReader(defaultJSON))
	if err != nil {
		t.Fatal(err)
	}
	return profiles
}

func settingsPixels() map[Point]RGB {
	return map[Point]RGB{
		{77, 216}: {238, 236, 213}, {1843, 216}: {238, 236, 213},
		{755, 67}: {62, 61, 57}, {1165, 67}: {59, 58, 54},
		{960, 32}: {43, 42, 38}, {960, 102}: {61, 60, 56},
		{960, 67}: {250, 215, 99},
	}
}

func phonePixels() map[Point]RGB {
	return map[Point]RGB{
		{450, 140}: {236, 234, 213}, {200, 922}: {65, 64, 60}, {700, 922}: {65, 64, 60}, {450, 956}: {65, 64, 60},
	}
}

func eventsPixels() map[Point]RGB {
	return map[Point]RGB{
		{60, 56}: {253, 219, 86}, {72, 156}: {255, 216, 85}, {256, 156}: {65, 64, 59},
		{80, 247}: {54, 46, 43}, {80, 343}: {255, 216, 85}, {80, 443}: {54, 46, 43}, {80, 535}: {54, 46, 43},
	}
}

func shopPixels() map[Point]RGB {
	return map[Point]RGB{
		{340, 55}: {229, 226, 211}, {1250, 55}: {230, 228, 207}, {200, 1045}: {237, 235, 214},
		{797, 60}: {65, 64, 59}, {1122, 60}: {65, 64, 59}, {1002, 60}: {238, 200, 95},
	}
}

func footprintsPixels() map[Point]RGB {
	return map[Point]RGB{
		{960, 55}: {132, 178, 175}, {1220, 55}: {132, 178, 175},
		{345, 22}: {72, 92, 93}, {345, 95}: {68, 92, 92}, {1890, 450}: {132, 178, 175},
		// Card area covered by yellow cards (e.g. category 03 with 3+ cards) must not break detection.
		{1500, 300}: {248, 224, 132}, {1500, 700}: {248, 224, 132},
		{110, 62}: {244, 200, 93}, {420, 62}: {68, 92, 92},
	}
}

func footprintsDailyPixels() map[Point]RGB {
	return map[Point]RGB{
		{960, 55}: {132, 178, 175}, {1220, 55}: {132, 178, 175},
		{345, 22}: {72, 92, 93}, {345, 95}: {68, 92, 92}, {1890, 450}: {132, 178, 175},
		// Daily page has yellow cards covering x=1500 and no dark left sidebar at (20, 450).
		{1500, 300}: {248, 224, 132}, {1500, 700}: {248, 224, 132}, {20, 450}: {132, 178, 175},
		{110, 62}: {52, 72, 74}, {420, 62}: {250, 212, 96},
	}
}

func starVoyagePixels(activeBanner int) map[Point]RGB {
	pixels := map[Point]RGB{
		{1280, 988}: {244, 200, 93},
		{1605, 988}: {244, 200, 93},
		{1742, 888}: {55, 50, 48},
		{1834, 62}:  {255, 250, 218},
	}
	bannerY := []int{267, 437, 600, 850, 1005}
	for idx, y := range bannerY {
		if idx == activeBanner {
			pixels[Point{56, y}] = RGB{255, 250, 218}
		} else {
			pixels[Point{56, y}] = RGB{55, 46, 43}
		}
	}
	return pixels
}

func TestDefaultFingerprints(t *testing.T) {
	profiles := defaults(t)
	phoneRelaxedDock := phonePixels()
	phoneRelaxedDock[Point{200, 922}] = RGB{90, 89, 85}
	phoneRelaxedDock[Point{700, 922}] = RGB{40, 39, 35}
	phoneRelaxedDock[Point{450, 956}] = RGB{88, 88, 84}

	tests := []struct {
		name   string
		page   string
		pixels map[Point]RGB
		tab    int
		node   int
	}{
		{"settings", "settings", settingsPixels(), 2, -1},
		{"phone", "phone", phonePixels(), -1, -1},
		{"phone-relaxed-dock", "phone", phoneRelaxedDock, -1, -1},
		{"events", "events", eventsPixels(), 0, 1},
		{"shop", "shop", shopPixels(), 2, -1},
		{"footprints-permanent", "footprints", footprintsPixels(), 0, -1},
		{"footprints-daily", "footprints", footprintsDailyPixels(), 1, -1},
		{"star-voyage-banner-1", "star_voyage", starVoyagePixels(0), 0, 0},
		{"star-voyage-banner-2", "star_voyage", starVoyagePixels(1), 1, 1},
		{"star-voyage-banner-3", "star_voyage", starVoyagePixels(2), 2, 2},
		{"star-voyage-banner-4", "star_voyage", starVoyagePixels(3), 3, 3},
		{"star-voyage-banner-5", "star_voyage", starVoyagePixels(4), 4, 4},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			desktop := fixture(test.pixels)
			match, available := identify(profiles, desktop, desktop.window)
			if !available || match.Profile == nil || match.Profile.ID != test.page ||
				match.ActiveTab != test.tab || match.ActiveNode != test.node {
				t.Fatalf("match = %+v, available = %v", match, available)
			}
			if desktop.calls != 1 {
				t.Fatalf("capture calls = %d", desktop.calls)
			}
		})
	}
	manual := profiles.manual()
	if manual == nil || manual.ID != "top_right_bar" || len(manual.Nodes) != 6 {
		t.Fatalf("manual configuration = %+v", manual)
	}
}

func TestRejectedFingerprints(t *testing.T) {
	profiles := defaults(t)
	t.Run("black", func(t *testing.T) {
		desktop := fixture(nil)
		if match, available := identify(profiles, desktop, desktop.window); available || match.Profile != nil {
			t.Fatalf("black frame accepted: %+v", match)
		}
	})
	t.Run("capture failure", func(t *testing.T) {
		desktop := fixture(settingsPixels())
		desktop.fail = true
		if match, available := identify(profiles, desktop, desktop.window); available || match.Profile != nil {
			t.Fatalf("invalid capture accepted: %+v", match)
		}
	})
	t.Run("invalid window", func(t *testing.T) {
		desktop := fixture(settingsPixels())
		desktop.window.ID = 0
		if match, available := identify(profiles, desktop, desktop.window); available || match.Profile != nil || desktop.calls != 0 {
			t.Fatalf("invalid window captured: %+v, calls=%d", match, desktop.calls)
		}
	})
	t.Run("color shifted", func(t *testing.T) {
		desktop := fixture(settingsPixels())
		desktop.pixels[Point{77, 216}] = RGB{124, 236, 213}
		if match, available := identify(profiles, desktop, desktop.window); !available || match.Profile != nil {
			t.Fatalf("color shifted frame matched: %+v", match)
		}
	})
	t.Run("events requires dark inactive tab", func(t *testing.T) {
		desktop := fixture(eventsPixels())
		desktop.pixels[Point{256, 156}] = RGB{255, 216, 85}
		if match, _ := identify(profiles, desktop, desktop.window); match.Profile != nil {
			t.Fatalf("ambiguous event tabs matched: %+v", match)
		}
	})
	t.Run("uncalibrated and manual ignored", func(t *testing.T) {
		profiles.Pages[0].Calibrated = false
		desktop := fixture(settingsPixels())
		desktop.pixels[Point{450, 140}] = RGB{7, 8, 9}
		if match, available := identify(profiles, desktop, desktop.window); !available || match.Profile != nil {
			t.Fatalf("uncalibrated or manual frame matched: %+v", match)
		}
	})
}

func TestColorHueAndContrast(t *testing.T) {
	point, against := Anchor{"center", 0, 0}, Anchor{"center", 0, 10}
	profiles := Profiles{Pages: []Profile{{
		ID: "contrast", Calibrated: true,
		Fingerprint: []Sample{{
			Point: point, Color: ColorRule{Hue: &Range{35, 65}}, Contrast: &Contrast{Against: against, Min: 100},
		}},
	}}}
	desktop := fixture(map[Point]RGB{{960, 540}: {243, 210, 94}, {960, 550}: {55, 54, 50}})
	if match, _ := identify(profiles, desktop, desktop.window); match.Profile == nil {
		t.Fatal("warm foreground and high contrast rejected")
	}
	desktop.pixels[Point{960, 550}] = RGB{200, 200, 200}
	if match, _ := identify(profiles, desktop, desktop.window); match.Profile != nil {
		t.Fatal("low contrast accepted")
	}
	desktop.pixels[Point{960, 540}], desktop.pixels[Point{960, 550}] = RGB{90, 210, 245}, RGB{40, 40, 40}
	if match, _ := identify(profiles, desktop, desktop.window); match.Profile != nil {
		t.Fatal("wrong hue accepted")
	}
}

func TestDetectorDebouncesOnlyRepeatedGesture(t *testing.T) {
	desktop := fixture(settingsPixels())
	detector := detector{profiles: defaults(t)}
	now := time.Unix(1, 0)
	if first, available, repeated := detector.detect(desktop, desktop.window, LB, now); !available || repeated || first.ActiveTab != 2 {
		t.Fatalf("first match: %+v, available=%v, repeated=%v", first, available, repeated)
	}
	delete(desktop.pixels, Point{960, 67})
	desktop.pixels[Point{1043, 67}] = RGB{250, 215, 99}
	if _, _, repeated := detector.detect(desktop, desktop.window, LB, now.Add(70*time.Millisecond)); !repeated || desktop.calls != 1 {
		t.Fatalf("repeated gesture resampled: calls=%d", desktop.calls)
	}
	if fresh, available, repeated := detector.detect(desktop, desktop.window, RB, now.Add(75*time.Millisecond)); !available || repeated || fresh.ActiveTab != 3 {
		t.Fatalf("distinct gesture did not reflect new highlight: %+v", fresh)
	}
	if _, _, repeated := detector.detect(desktop, desktop.window, RB, now.Add(200*time.Millisecond)); repeated || desktop.calls != 3 {
		t.Fatalf("expired cache was reused: calls=%d", desktop.calls)
	}
}
