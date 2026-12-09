package uinav

import (
	"testing"
	"time"
)

type navHarness struct {
	nav     *Navigator
	desktop *testDesktop
	now     time.Time
}

func newHarness(t *testing.T, pixels map[Point]RGB) *navHarness {
	desktop := fixture(pixels)
	return &navHarness{NewNavigator(defaults(t), desktop), desktop, time.Unix(1, 0)}
}

func (h *navHarness) step(controls Controls, advance time.Duration) Decision {
	h.now = h.now.Add(advance)
	decision := h.nav.Step(controls, true, h.now)
	if decision.Move != nil {
		h.desktop.window.Cursor = *decision.Move
	}
	return decision
}

func (h *navHarness) press(button Buttons) Decision {
	h.step(Controls{}, 125*time.Millisecond)
	return h.step(Controls{Buttons: button}, time.Millisecond)
}

func (h *navHarness) toggleGrid() Decision {
	h.press(View)
	return h.step(Controls{}, 50*time.Millisecond)
}

func assertMove(t *testing.T, result Decision, want Point, click bool) {
	t.Helper()
	if result.Move == nil || *result.Move != want || result.Click != click {
		t.Fatalf("move = %v, click = %v, want %v, click = %v", result.Move, result.Click, want, click)
	}
}

func TestSettingsTabsUseActualHighlightAndWrap(t *testing.T) {
	h := newHarness(t, settingsPixels())
	assertMove(t, h.press(LB), Point{876, 67}, true)
	delete(h.desktop.pixels, Point{960, 67})
	h.desktop.pixels[Point{1126, 67}] = RGB{250, 215, 99}
	assertMove(t, h.press(RB), Point{793, 67}, true)
	h.desktop.pixels[Point{1043, 67}] = RGB{250, 215, 99}
	if result := h.press(RB); result.Click || result.Move != nil || result.Consumed&RB == 0 {
		t.Fatalf("ambiguous highlight produced navigation: %+v", result)
	}
}

func TestExternalClickInvalidatesDebouncedTab(t *testing.T) {
	h := newHarness(t, settingsPixels())
	assertMove(t, h.press(RB), Point{1043, 67}, true)
	delete(h.desktop.pixels, Point{960, 67})
	h.desktop.pixels[Point{793, 67}] = RGB{250, 215, 99}
	h.desktop.window.MouseDown = true
	h.step(Controls{}, 30*time.Millisecond)
	h.desktop.window.MouseDown = false
	assertMove(t, h.step(Controls{Buttons: RB}, 30*time.Millisecond), Point{876, 67}, true)
	if h.desktop.calls != 2 {
		t.Fatalf("mouse click did not invalidate capture: calls=%d", h.desktop.calls)
	}
}

func TestEventsListAndTabBoundary(t *testing.T) {
	h := newHarness(t, eventsPixels())
	assertMove(t, h.press(DPadDown), Point{215, 443}, true)
	if result := h.press(LB); result.Click || result.Move != nil || result.Consumed&LB == 0 {
		t.Fatalf("LB at first tab crossed boundary: %+v", result)
	}
	assertMove(t, h.press(RB), Point{220, 156}, true)
	h.desktop.pixels[Point{72, 156}], h.desktop.pixels[Point{256, 156}] = RGB{65, 64, 59}, RGB{255, 216, 85}
	if result := h.press(RB); result.Click || result.Move != nil || result.Consumed&RB == 0 {
		t.Fatalf("RB at last tab crossed boundary: %+v", result)
	}
	if result := h.press(DPadLeft); result.Click || result.Move != nil {
		t.Fatalf("horizontal event-list move produced navigation: %+v", result)
	}
}

func TestPhoneGridToDockAndScrollTarget(t *testing.T) {
	h := newHarness(t, phonePixels())
	h.desktop.window.Cursor = Point{381, 322}
	if state := h.toggleGrid(); !state.Grid || h.desktop.calls != 0 {
		t.Fatalf("View did not enter grid without capture: %+v", state)
	}
	assertMove(t, h.press(DPadRight), Point{520, 322}, false)
	assertMove(t, h.press(DPadDown), Point{520, 486}, false)
	assertMove(t, h.press(DPadDown), Point{520, 650}, false)
	assertMove(t, h.press(DPadDown), Point{554, 922}, false)
	assertMove(t, h.press(DPadUp), Point{520, 650}, false)
	count := h.desktop.calls
	for range 50 {
		result := h.step(Controls{RightY: -1}, 4*time.Millisecond)
		if result.Wheel != 0 {
			assertMove(t, result, Point{450, 520}, false)
			if result.Wheel != -120 || h.desktop.calls != count {
				t.Fatalf("wheel = %d, captures = %d, want -120 and %d", result.Wheel, h.desktop.calls, count)
			}
			return
		}
	}
	t.Fatal("phone grid did not scroll")
}

func TestFootprintsTabsCategoriesAndSidebarScroll(t *testing.T) {
	h := newHarness(t, footprintsPixels())
	h.desktop.window.Client.Origin = Point{-100, 200}
	// Permanent (0) -> RB -> Daily (1), then LB returns to Permanent (0), and LB/RB wrap both ways.
	assertMove(t, h.press(RB), Point{395, 262}, true)
	h.desktop.pixels[Point{110, 62}], h.desktop.pixels[Point{410, 62}] = RGB{52, 72, 74}, RGB{250, 212, 96}
	assertMove(t, h.press(LB), Point{100, 262}, true)
	h.desktop.pixels[Point{110, 62}], h.desktop.pixels[Point{410, 62}] = RGB{244, 200, 93}, RGB{52, 72, 74}
	assertMove(t, h.press(LB), Point{395, 262}, true)
	h.desktop.pixels[Point{110, 62}], h.desktop.pixels[Point{410, 62}] = RGB{52, 72, 74}, RGB{250, 212, 96}
	assertMove(t, h.press(RB), Point{100, 262}, true)
	h.desktop.pixels[Point{110, 62}], h.desktop.pixels[Point{410, 62}] = RGB{244, 200, 93}, RGB{52, 72, 74}

	// Start near 01 (99, 262) in client space -> (-1, 462) in screen space; walk 02 -> 03 -> 04 -> cat_2..cat_6 linearly without stalling at 03.
	h.desktop.window.Cursor = Point{-1, 462}
	assertMove(t, h.press(DPadDown), Point{0, 549}, true) // 02 (100, 349)
	captures, wheels := h.desktop.calls, 0
	for range 100 {
		result := h.step(Controls{RightY: 1}, 4*time.Millisecond)
		if result.Wheel == 0 {
			continue
		}
		if wheels == 0 {
			assertMove(t, result, Point{960, 740}, false)
		} else if result.Move != nil {
			t.Fatalf("wheel inside main region forced a second snap: %+v", result)
		}
		if result.Wheel != 120 || !result.UseRightY {
			t.Fatalf("wrong wheel intent: %+v", result)
		}
		wheels++
	}
	if wheels < 2 || captures != h.desktop.calls {
		t.Fatalf("wheels = %d, captures = %d (was %d)", wheels, h.desktop.calls, captures)
	}
	// Continuing down from 02 after scrolling must step cleanly through 03, 04, cat_2..cat_6 even on repeated page detections.
	wantDown := []Point{
		{0, 627},   // 03 (100, 427)
		{1, 711},   // 04 (101, 511)
		{16, 804},  // cat_2 (116, 604)
		{18, 907},  // cat_3 (118, 707)
		{18, 1012}, // cat_4 (118, 812)
		{16, 1118}, // cat_5 (116, 918)
		{18, 1222}, // cat_6 (118, 1022)
	}
	for _, want := range wantDown {
		assertMove(t, h.press(DPadDown), want, true)
	}
	// Stepping up returns to cat_5 cleanly.
	assertMove(t, h.press(DPadUp), Point{16, 1118}, true)
}

func TestShopTabsAndScrollTarget(t *testing.T) {
	h := newHarness(t, shopPixels())
	// shop starts on shop-3 (index 2): RB -> shop-4 (3), RB wraps -> shop-1 (0), LB wraps -> shop-4 (3), LB -> shop-3 (2).
	assertMove(t, h.press(RB), Point{1086, 60}, true)
	delete(h.desktop.pixels, Point{1002, 60})
	h.desktop.pixels[Point{1086, 60}] = RGB{238, 200, 95}
	assertMove(t, h.press(RB), Point{834, 60}, true)
	delete(h.desktop.pixels, Point{1086, 60})
	h.desktop.pixels[Point{834, 60}] = RGB{238, 200, 95}
	assertMove(t, h.press(LB), Point{1086, 60}, true)
	delete(h.desktop.pixels, Point{834, 60})
	h.desktop.pixels[Point{1086, 60}] = RGB{238, 200, 95}
	assertMove(t, h.press(LB), Point{1002, 60}, true)
	captures := h.desktop.calls
	for range 45 {
		result := h.step(Controls{RightY: 1}, 4*time.Millisecond)
		if result.Wheel == 120 {
			assertMove(t, result, Point{960, 600}, false)
			if h.desktop.calls != captures {
				t.Fatal("wheel sampled pixels")
			}
			return
		}
	}
	t.Fatal("shop did not scroll with right stick")
}

func TestManualGridClickRequiresUnmovedSnapAndFocus(t *testing.T) {
	h := newHarness(t, map[Point]RGB{{77, 216}: {7, 8, 9}})
	h.desktop.window.Cursor = Point{1306, 56}
	if result := h.press(DPadRight); result.Move != nil || result.Click {
		t.Fatalf("manual navigation engaged without View: %+v", result)
	}
	h.toggleGrid()
	assertMove(t, h.press(DPadRight), Point{1415, 56}, false)
	h.desktop.window.Cursor = Point{1530, 120}
	if result := h.press(Accept); result.Click || result.Consumed&Accept == 0 {
		t.Fatalf("drifted cursor clicked or fell through: %+v", result)
	}
	h.toggleGrid()
	h.toggleGrid()
	h.desktop.window.Cursor = Point{1415, 56}
	assertMove(t, h.press(DPadRight), Point{1523, 56}, false)
	captures := h.desktop.calls
	if result := h.press(Accept); !result.Click || result.Move != nil || h.desktop.calls != captures {
		t.Fatalf("confirmed snap did not click at current position: %+v", result)
	}
	if result := h.press(Back); result.Grid || result.Escape || result.Consumed&Back == 0 {
		t.Fatalf("B did not exit grid: %+v", result)
	}
	if result := h.press(Back); !result.Escape || result.Grid {
		t.Fatalf("B outside grid did not send Escape: %+v", result)
	}
	h.toggleGrid()
	h.desktop.window.ID = 0
	if result := h.step(Controls{Buttons: DPadRight}, time.Millisecond); result.Grid || result.Cursor || result.Click {
		t.Fatalf("focus loss retained navigation: %+v", result)
	}
	h.desktop.window.ID = 17
	result := h.step(Controls{Buttons: DPadRight}, time.Millisecond)
	if result.Grid || result.Move != nil || h.desktop.calls != captures {
		t.Fatalf("held input replayed after focus return: %+v, calls=%d", result, h.desktop.calls)
	}
}

func TestOrdinaryAcceptBlockedOutsideGameClient(t *testing.T) {
	h := newHarness(t, nil)
	h.desktop.window.Cursor = Point{2500, 800}
	if result := h.press(Accept); result.Click || result.Consumed&Accept == 0 {
		t.Fatalf("ordinary click escaped game client: %+v", result)
	}
	h.desktop.window.Cursor = Point{960, 540}
	if result := h.press(Accept); result.Click || result.Consumed&Accept != 0 || h.desktop.calls != 0 {
		t.Fatalf("ordinary click inside game client did not fall back to mapper: %+v", result)
	}
}

func TestBlackCaptureAndHeldInputsCannotClick(t *testing.T) {
	h := newHarness(t, nil)
	h.toggleGrid()
	decision := h.press(DPadRight)
	if decision.Click || decision.Move != nil || decision.Grid || h.desktop.calls != 1 {
		t.Fatalf("black capture failed open: %+v", decision)
	}
	h.step(Controls{Buttons: DPadRight}, time.Second)
	h.step(Controls{Buttons: View}, time.Millisecond)
	h.step(Controls{}, 400*time.Millisecond)
	if h.nav.grid || h.desktop.calls != 1 {
		t.Fatalf("held d-pad resampled or long View toggled: grid=%v calls=%d", h.nav.grid, h.desktop.calls)
	}
}
