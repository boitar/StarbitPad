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

func shopTabPixels(activeTab int) map[Point]RGB {
	pixels := map[Point]RGB{
		{340, 55}: {229, 226, 211}, {1250, 55}: {230, 228, 207}, {200, 1045}: {237, 235, 214},
		{797, 60}: {65, 64, 59}, {1122, 60}: {65, 64, 59},
		// Center of tab 4 icon has a dark brown stroke that previously broke dy=60 highlight checks.
		{1086, 60}: {94, 65, 23},
	}
	if activeTab == 3 {
		// Real capture on Tab 4 shifts right pill edge blue channel by 22: (65,64,59) -> (71,66,37).
		pixels[Point{1122, 60}] = RGB{71, 66, 37}
	}
	tabX := []int{834, 918, 1002, 1086}
	for idx, x := range tabX {
		if idx == activeTab {
			pixels[Point{x, 88}] = RGB{248, 210, 101}
		} else {
			pixels[Point{x, 88}] = RGB{65, 64, 60}
		}
	}
	return pixels
}

func shopPixels() map[Point]RGB {
	return shopTabPixels(2)
}

func footprintsPixels() map[Point]RGB {
	return map[Point]RGB{
		// Permanent background is light teal, plus yellow/cream cards across the right area.
		{960, 55}: {132, 178, 175}, {1220, 55}: {132, 178, 175}, {1890, 450}: {132, 178, 175},
		{345, 22}: {72, 92, 93}, {345, 100}: {70, 91, 92},
		{180, 20}: {66, 95, 91}, {495, 20}: {69, 93, 95},
		{1834, 62}: {255, 250, 218}, {1805, 62}: {54, 46, 43},
		// Card area covered by yellow cards (e.g. category 03 with 3+ cards) must not break detection.
		{1500, 300}: {248, 224, 132}, {1500, 700}: {248, 224, 132},
		{110, 62}: {244, 200, 93}, {420, 62}: {68, 92, 92},
	}
}

func footprintsDailyPixels() map[Point]RGB {
	return map[Point]RGB{
		// Daily page uses a completely different deep-blue starry sky background at (960, 55).
		{960, 55}: {73, 129, 144}, {1220, 55}: {73, 129, 144}, {1890, 450}: {73, 129, 144},
		{345, 22}: {69, 91, 89}, {345, 100}: {68, 92, 92},
		{180, 20}: {66, 92, 93}, {495, 20}: {66, 92, 91},
		{1834, 62}: {255, 250, 218}, {1805, 62}: {54, 46, 43},
		// Daily page has bright cards and no dark left sidebar at (20, 450).
		{1500, 300}: {248, 224, 132}, {1500, 700}: {248, 224, 132}, {20, 450}: {73, 129, 144},
		{110, 62}: {68, 92, 92}, {420, 62}: {244, 200, 93},
	}
}

func emotesPixels(day bool) map[Point]RGB {
	card := RGB{45, 48, 52} // night translucent dark card
	if day {
		card = RGB{108, 114, 106} // day translucent dark card over bright world
	}
	return map[Point]RGB{
		{1834, 62}:  {255, 251, 216},
		{1805, 62}:  {54, 46, 43},
		{1265, 148}: card,
		{1760, 148}: card,
		{1430, 495}: card,
		{1265, 865}: card,
		{1760, 865}: card,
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

func backpackPixels(activeTab int, detailOpen bool, visibleSlots ...int) map[Point]RGB {
	pixels := map[Point]RGB{
		{1498, 38}:   {229, 225, 202}, // top-right (-422, 38)
		{1368, 43}:   {229, 225, 202}, // top-right (-552, 43)
		{1886, 192}:  {229, 225, 202}, // top-right (-34, 192)
		{1886, 883}:  {229, 225, 202}, // top-right (-34, 883)
		{1728, 42}:   {53, 46, 42},    // top-right (-192, 42)
		{1830, 42}:   {68, 53, 34},    // top-right (-90, 42)
		{1574, 1018}: {218, 211, 188}, // top-right (-346, 1018)
	}
	tabHighlightY := []int{350, 436, 522, 609, 695, 782}
	for idx, y := range tabHighlightY {
		if idx == activeTab {
			pixels[Point{1833, y}] = RGB{89, 71, 49}
		} else {
			pixels[Point{1833, y}] = RGB{213, 206, 184}
		}
	}
	if detailOpen {
		pixels[Point{1133, 595}] = RGB{229, 225, 202} // top-right (-787, 595)
		pixels[Point{922, 365}] = RGB{229, 225, 202}  // top-right (-998, 365)
	}
	slotSamples := [3]struct {
		bodyPt, ringPt Point
		ringColor      RGB
	}{
		{Point{1110, 712}, Point{1027, 705}, RGB{253, 233, 108}},
		{Point{1116, 798}, Point{1033, 790}, RGB{255, 233, 118}},
		{Point{1133, 881}, Point{1050, 874}, RGB{253, 236, 110}},
	}
	for _, slot := range visibleSlots {
		if slot >= 0 && slot < len(slotSamples) {
			s := slotSamples[slot]
			pixels[s.bodyPt] = RGB{53, 46, 42}
			pixels[s.ringPt] = s.ringColor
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
		{"shop-tab-1", "shop", shopTabPixels(0), 0, -1},
		{"shop-tab-2", "shop", shopTabPixels(1), 1, -1},
		{"shop-tab-3", "shop", shopTabPixels(2), 2, -1},
		{"shop-tab-4-dark-center-and-shifted-edge", "shop", shopTabPixels(3), 3, -1},
		{"footprints-permanent", "footprints", footprintsPixels(), 0, -1},
		{"footprints-daily-deep-blue-sky", "footprints", footprintsDailyPixels(), 1, -1},
		{"star-voyage-banner-1", "star_voyage", starVoyagePixels(0), 0, 0},
		{"star-voyage-banner-2", "star_voyage", starVoyagePixels(1), 1, 1},
		{"star-voyage-banner-3", "star_voyage", starVoyagePixels(2), 2, 2},
		{"star-voyage-banner-4", "star_voyage", starVoyagePixels(3), 3, 3},
		{"star-voyage-banner-5", "star_voyage", starVoyagePixels(4), 4, 4},
		{"emotes-day", "emotes", emotesPixels(true), -1, -1},
		{"emotes-night", "emotes", emotesPixels(false), -1, -1},
		{"backpack-tab-1-closed", "backpack", backpackPixels(0, false), 0, -1},
		{"backpack-tab-4-detail-3-actions", "backpack", backpackPixels(3, true, 0, 1, 2), 3, -1},
		{"backpack-tab-6-closed", "backpack", backpackPixels(5, false), 5, -1},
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

func TestEmotesNegativeBackgroundSamples(t *testing.T) {
	profiles := defaults(t)
	window := Window{ID: 41, Client: Client{Point{}, 1920, 1080}, Cursor: Point{960, 540}, CursorVisible: true}
	cases := []struct {
		name       string
		background RGB
		overrides  map[Point]RGB
	}{
		{
			name:       "dark-night-overworld",
			background: RGB{28, 34, 48},
		},
		{
			name:       "indoor-dark-grey-floor",
			background: RGB{68, 66, 64},
		},
		{
			name:       "deep-blue-night-sky",
			background: RGB{22, 38, 72},
		},
		{
			name:       "dusk-grassland",
			background: RGB{84, 72, 48},
		},
		{
			name:       "dark-world-with-bright-top-right-hud-only",
			background: RGB{42, 46, 54},
			overrides: map[Point]RGB{
				{1834, 62}: {255, 251, 216},
				{1805, 62}: {148, 152, 160}, // missing dark close-X ring
			},
		},
		{
			name:       "dark-world-with-dark-ring-no-white-close-x",
			background: RGB{45, 48, 52},
			overrides: map[Point]RGB{
				{1834, 62}: {120, 130, 145},
				{1805, 62}: {54, 46, 43},
			},
		},
		{
			name:       "dusk-grass-with-bright-right-panel",
			background: RGB{88, 76, 52},
			overrides: map[Point]RGB{
				{1834, 62}:  {255, 251, 216},
				{1805, 62}:  {54, 46, 43},
				{1430, 495}: {212, 206, 184}, // bright interior breaks dark drawer check
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desktop := &filledDesktop{window: window, background: tc.background, overrides: tc.overrides}
			match, available := identify(profiles, desktop, window)
			if !available {
				t.Fatalf("identify(%s) unexpectedly unavailable", tc.name)
			}
			if match.Profile != nil {
				t.Fatalf("negative scene %s falsely matched page %q", tc.name, match.Profile.ID)
			}
		})
	}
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

func TestDetectorReusesCrossDirectionCacheWithin500ms(t *testing.T) {
	desktop := fixture(phonePixels())
	det := detector{profiles: defaults(t)}
	now := time.Unix(10, 0)

	// First directional press captures once.
	first, available, repeated := det.detect(desktop, desktop.window, DPadRight, now)
	if !available || repeated || first.Profile == nil || first.Profile.ID != "phone" || desktop.calls != 1 {
		t.Fatalf("initial DPadRight = (%+v, available=%v, repeated=%v, calls=%d)", first, available, repeated, desktop.calls)
	}

	// Distinct directions within 500ms reuse cached match with zero extra captures.
	for _, step := range []struct {
		btn   Buttons
		delta time.Duration
	}{
		{DPadDown, 100 * time.Millisecond},
		{DPadLeft, 250 * time.Millisecond},
		{DPadUp, 450 * time.Millisecond},
		{DPadRight, 499 * time.Millisecond},
	} {
		match, ok, cached := det.detect(desktop, desktop.window, step.btn, now.Add(step.delta))
		if !ok || !cached || match.Profile == nil || match.Profile.ID != "phone" || desktop.calls != 1 {
			t.Fatalf("btn=%v at +%v resampled or missed: match=%+v ok=%v cached=%v calls=%d", step.btn, step.delta, match, ok, cached, desktop.calls)
		}
	}

	// Non-directional gesture (LB) must NOT reuse directional cache.
	if _, ok, cached := det.detect(desktop, desktop.window, LB, now.Add(460*time.Millisecond)); !ok || cached || desktop.calls != 2 {
		t.Fatalf("LB should refresh capture: ok=%v cached=%v calls=%d", ok, cached, desktop.calls)
	}

	// Direction immediately after LB refreshes and starts a new 500ms window.
	tDir := now.Add(470 * time.Millisecond)
	if _, ok, cached := det.detect(desktop, desktop.window, DPadDown, tDir); !ok || cached || desktop.calls != 3 {
		t.Fatalf("DPadDown after LB should refresh capture: ok=%v cached=%v calls=%d", ok, cached, desktop.calls)
	}
	if _, ok, cached := det.detect(desktop, desktop.window, DPadUp, tDir.Add(499*time.Millisecond)); !ok || !cached || desktop.calls != 3 {
		t.Fatalf("DPadUp within new 500ms window should hit cache: ok=%v cached=%v calls=%d", ok, cached, desktop.calls)
	}
	// At exactly 500ms, directional cache expires.
	if _, ok, cached := det.detect(desktop, desktop.window, DPadLeft, tDir.Add(500*time.Millisecond)); !ok || cached || desktop.calls != 4 {
		t.Fatalf("expired 500ms directional cache was reused: ok=%v cached=%v calls=%d", ok, cached, desktop.calls)
	}

	// Unmatched pages (Profile == nil) must NOT cross-direction cache for 500ms.
	unmatched := fixture(map[Point]RGB{{77, 216}: {80, 120, 160}})
	det2 := detector{profiles: defaults(t)}
	if m, ok, cached := det2.detect(unmatched, unmatched.window, DPadRight, now); !ok || cached || m.Profile != nil || unmatched.calls != 1 {
		t.Fatalf("initial unmatched = (%+v, ok=%v, cached=%v, calls=%d)", m, ok, cached, unmatched.calls)
	}
	if _, ok, cached := det2.detect(unmatched, unmatched.window, DPadDown, now.Add(50*time.Millisecond)); !ok || cached || unmatched.calls != 2 {
		t.Fatalf("unmatched page should not reuse cross-direction cache: ok=%v cached=%v calls=%d", ok, cached, unmatched.calls)
	}
}

type filledDesktop struct {
	window     Window
	background RGB
	overrides  map[Point]RGB
}

func (d *filledDesktop) Window() Window                 { return d.window }
func (d *filledDesktop) OwnsCursor(window Window) bool  { return window.Client.contains(window.Cursor) }
func (d *filledDesktop) Sample(_ Window, points []Point) ([]RGB, bool) {
	out := make([]RGB, len(points))
	for i, p := range points {
		rel := Point{p.X - d.window.Client.Origin.X, p.Y - d.window.Client.Origin.Y}
		if c, ok := d.overrides[rel]; ok {
			out[i] = c
		} else {
			out[i] = d.background
		}
	}
	return out, true
}

func TestAllEightAutoPagesMutuallyExclusive(t *testing.T) {
	profiles := defaults(t)

	// Confirm there are exactly 8 auto-recognized calibrated pages.
	var autoPages []Profile
	for _, page := range profiles.Pages {
		if page.Calibrated && !page.Manual {
			autoPages = append(autoPages, page)
		}
	}
	if len(autoPages) != 8 {
		t.Fatalf("auto-recognized pages = %d, want 8", len(autoPages))
	}

	withExtra := func(base map[Point]RGB, extra map[Point]RGB) map[Point]RGB {
		merged := make(map[Point]RGB, len(base)+len(extra))
		for k, v := range base {
			merged[k] = v
		}
		for k, v := range extra {
			merged[k] = v
		}
		return merged
	}

	// Realistic full-screen frames with non-black page backgrounds to verify zero cross-page collisions.
	frames := []struct {
		name       string
		wantPage   string
		background RGB
		overrides  map[Point]RGB
	}{
		{
			name:       "settings",
			wantPage:   "settings",
			background: RGB{238, 236, 213}, // cream settings panel
			overrides:  settingsPixels(),
		},
		{
			name:       "phone-over-day-world",
			wantPage:   "phone",
			background: RGB{145, 192, 130}, // bright daytime grass/world
			overrides:  phonePixels(),
		},
		{
			name:       "phone-over-night-world",
			wantPage:   "phone",
			background: RGB{32, 42, 58}, // dark nighttime world (no close X at 1834,62)
			overrides:  phonePixels(),
		},
		{
			name:       "events",
			wantPage:   "events",
			background: RGB{240, 232, 205}, // bright event poster
			overrides:  eventsPixels(),
		},
		{
			name:       "shop-tab-1",
			wantPage:   "shop",
			background: RGB{232, 229, 212}, // cream shop backdrop
			overrides:  shopTabPixels(0),
		},
		{
			name:       "shop-tab-4",
			wantPage:   "shop",
			background: RGB{232, 229, 212},
			overrides:  shopTabPixels(3),
		},
		{
			name:       "footprints-permanent",
			wantPage:   "footprints",
			background: RGB{132, 178, 175}, // teal permanent backdrop
			overrides: withExtra(footprintsPixels(), map[Point]RGB{
				{1265, 148}: {132, 178, 175}, {1760, 148}: {132, 178, 175},
				{1430, 495}: {245, 240, 215}, {1265, 865}: {248, 224, 132}, {1760, 865}: {245, 240, 215},
			}),
		},
		{
			name:       "footprints-daily",
			wantPage:   "footprints",
			background: RGB{73, 129, 144}, // deep-blue starry sky backdrop with bright daily task cards
			overrides: withExtra(footprintsDailyPixels(), map[Point]RGB{
				{1265, 148}: {245, 240, 215}, {1760, 148}: {245, 240, 215},
				{1430, 495}: {248, 224, 132}, {1265, 865}: {245, 240, 215}, {1760, 865}: {248, 224, 132},
			}),
		},
		{
			name:       "star-voyage",
			wantPage:   "star_voyage",
			background: RGB{236, 222, 198}, // bright banner artwork
			overrides: withExtra(starVoyagePixels(0), map[Point]RGB{
				{1805, 62}: {54, 46, 43},
			}),
		},
		{
			name:       "emotes-day",
			wantPage:   "emotes",
			background: RGB{158, 196, 138}, // daytime world behind right-hand emote drawer
			overrides:  emotesPixels(true),
		},
		{
			name:       "emotes-night",
			wantPage:   "emotes",
			background: RGB{28, 36, 52}, // nighttime world behind right-hand emote drawer
			overrides:  emotesPixels(false),
		},
		{
			name:       "backpack-closed-over-day-world",
			wantPage:   "backpack",
			background: RGB{142, 186, 128}, // daytime grassland on left half
			overrides:  backpackPixels(0, false),
		},
		{
			name:       "backpack-detail-open-over-night-world",
			wantPage:   "backpack",
			background: RGB{26, 36, 54}, // dark night world behind detail card
			overrides:  backpackPixels(2, true, 0, 1, 2),
		},
	}

	window := Window{ID: 31, Client: Client{Point{}, 1920, 1080}, Cursor: Point{960, 540}, CursorVisible: true}
	for _, tc := range frames {
		t.Run(tc.name, func(t *testing.T) {
			desktop := &filledDesktop{window: window, background: tc.background, overrides: tc.overrides}
			// 1. Full identify() must unambiguously match wantPage.
			match, available := identify(profiles, desktop, window)
			if !available || match.Profile == nil || match.Profile.ID != tc.wantPage {
				t.Fatalf("identify(%s) = (%+v, available=%v), want %q", tc.name, match, available, tc.wantPage)
			}
			// 2. Test each of the 7 auto pages independently to prove zero double-hits.
			var matched []string
			for _, page := range autoPages {
				single := Profiles{Pages: []Profile{page}}
				m, ok := identify(single, desktop, window)
				if ok && m.Profile != nil {
					matched = append(matched, m.Profile.ID)
				}
			}
			if len(matched) != 1 || matched[0] != tc.wantPage {
				t.Fatalf("frame %s matched pages %v, want exactly [%s]", tc.name, matched, tc.wantPage)
			}
		})
	}
}
