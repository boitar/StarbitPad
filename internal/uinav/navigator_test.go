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
	// 1. After a non-click debounced gesture (ambiguous highlight), an external click within 120ms invalidates capture immediately.
	h := newHarness(t, settingsPixels())
	h.desktop.pixels[Point{1043, 67}] = RGB{250, 215, 99}
	if result := h.press(RB); result.Click || result.Move != nil || result.Consumed&RB == 0 {
		t.Fatalf("ambiguous RB should not click: %+v", result)
	}
	delete(h.desktop.pixels, Point{960, 67})
	delete(h.desktop.pixels, Point{1043, 67})
	h.desktop.pixels[Point{793, 67}] = RGB{250, 215, 99}
	h.desktop.window.MouseDown = true
	h.step(Controls{}, 30*time.Millisecond)
	h.desktop.window.MouseDown = false
	assertMove(t, h.step(Controls{Buttons: RB}, 30*time.Millisecond), Point{876, 67}, true)
	if h.desktop.calls != 2 {
		t.Fatalf("external mouse click did not invalidate capture: calls=%d", h.desktop.calls)
	}

	// 2. Within 180ms after a synthetic click, MouseDown does not reset page/node; outside 180ms it resets normally.
	h2 := newHarness(t, footprintsPixels())
	h2.desktop.window.Cursor = Point{99, 262}
	assertMove(t, h2.press(DPadDown), Point{100, 349}, true) // 02 (index 2)
	h2.desktop.window.MouseDown = true
	h2.step(Controls{}, 20*time.Millisecond)
	h2.desktop.window.MouseDown = false
	h2.step(Controls{}, 20*time.Millisecond)
	if h2.nav.page == nil || h2.nav.node != 2 {
		t.Fatalf("synthetic MouseDown inside 180ms reset state: page=%v node=%d", h2.nav.page, h2.nav.node)
	}
	// Real user click after selfClickUntil (>180ms) must reset page and node.
	h2.step(Controls{}, 150*time.Millisecond)
	h2.desktop.window.MouseDown = true
	h2.step(Controls{}, time.Millisecond)
	h2.desktop.window.MouseDown = false
	if h2.nav.page != nil || h2.nav.node != -1 {
		t.Fatalf("real user click outside selfClickUntil did not reset state: page=%v node=%d", h2.nav.page, h2.nav.node)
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

func TestPhoneDirectDPadWithoutViewAndAcceptTolerance(t *testing.T) {
	h := newHarness(t, phonePixels())
	// Start cursor at screen center without pressing View first.
	h.desktop.window.Cursor = Point{960, 540}
	first := h.press(DPadDown)
	if !first.Grid {
		t.Fatalf("phone D-pad did not auto-activate grid: %+v", first)
	}
	assertMove(t, first, Point{659, 486}, false) // snaps to nearest node star-bay
	// Walk down into Dock and across Dock icons.
	assertMove(t, h.press(DPadDown), Point{659, 650}, false)  // street
	assertMove(t, h.press(DPadDown), Point{658, 922}, false)  // exit (Dock)
	assertMove(t, h.press(DPadLeft), Point{554, 922}, false)  // mail (Dock)
	assertMove(t, h.press(DPadUp), Point{520, 650}, false)    // notes

	// Cursor drifted within 6px (5px hypotenuse: dx=3, dy=4) must still confirm click via Accept.
	h.desktop.window.Cursor = Point{523, 654}
	confirm := h.press(Accept)
	if !confirm.Click || confirm.Move != nil || confirm.Consumed&Accept == 0 {
		t.Fatalf("Accept within 6px tolerance did not click: %+v", confirm)
	}
	if confirm.Grid {
		t.Fatalf("auto-activated phone grid should exit after Accept confirm: %+v", confirm)
	}

	// Re-enter via D-pad without View, test exact 6px boundary.
	h.desktop.window.Cursor = Point{242, 322}
	assertMove(t, h.press(DPadRight), Point{381, 322}, false) // star-voyage
	h.desktop.window.Cursor = Point{387, 322}                 // exactly 6px away
	confirmBoundary := h.press(Accept)
	if !confirmBoundary.Click || confirmBoundary.Consumed&Accept == 0 {
		t.Fatalf("Accept at exact 6px boundary did not click: %+v", confirmBoundary)
	}

	// Re-enter via D-pad, then move cursor >6px away with right stick: Accept must NOT be swallowed.
	h.desktop.window.Cursor = Point{242, 322}
	assertMove(t, h.press(DPadRight), Point{381, 322}, false)
	h.desktop.window.Cursor = Point{388, 322} // 7px away (>6px), still inside game client
	drifted := h.press(Accept)
	if drifted.Click || drifted.Consumed&Accept != 0 {
		t.Fatalf("Accept after moving cursor >6px away was swallowed or forced synthetic click: %+v", drifted)
	}
}

func TestFootprintsTabsCategoriesAndSidebarScroll(t *testing.T) {
	h := newHarness(t, footprintsPixels())
	h.desktop.window.Client.Origin = Point{-100, 200}
	simSelfClick := func() {
		h.desktop.window.MouseDown = true
		h.step(Controls{}, 16*time.Millisecond)
		h.desktop.window.MouseDown = false
		h.step(Controls{}, 32*time.Millisecond)
	}

	// Permanent (0) -> RB -> Daily (1), then LB returns to Permanent (0), and LB/RB wrap both ways.
	// Even with yellow cards covering (1500,300)/(1500,700) and no left sidebar on Daily.
	assertMove(t, h.press(RB), Point{395, 262}, true)
	simSelfClick()
	h.desktop.pixels = footprintsDailyPixels()
	// On Daily tab (activeTab == 1), D-pad up/down must NOT blindly click left sidebar.
	if result := h.press(DPadDown); result.Move != nil || result.Click || result.Consumed&DPadDown == 0 {
		t.Fatalf("Daily tab blindly moved or clicked on DPadDown: %+v", result)
	}
	if result := h.press(DPadUp); result.Move != nil || result.Click || result.Consumed&DPadUp == 0 {
		t.Fatalf("Daily tab blindly moved or clicked on DPadUp: %+v", result)
	}
	// Daily tab preserves scrollTarget with left stick.
	dailyScrolled := false
	for range 60 {
		result := h.step(Controls{LeftY: 1}, 4*time.Millisecond)
		if result.Wheel == 120 {
			dailyScrolled = true
			break
		}
	}
	if !dailyScrolled {
		t.Fatal("Daily tab lost left-stick scrolling")
	}

	// Bidirectional LB/RB return and wrap between Daily and Permanent.
	assertMove(t, h.press(LB), Point{100, 262}, true)
	simSelfClick()
	h.desktop.pixels = footprintsPixels()
	assertMove(t, h.press(LB), Point{395, 262}, true)
	simSelfClick()
	h.desktop.pixels = footprintsDailyPixels()
	assertMove(t, h.press(RB), Point{100, 262}, true)
	simSelfClick()
	h.desktop.pixels = footprintsPixels()

	// Start near 01 (99, 262) in client space -> (-1, 462) in screen space; walk 02 -> 03 -> 04 -> cat_2..cat_6 linearly without stalling at 03, even with synthetic MouseDown after every click.
	h.desktop.window.Cursor = Point{-1, 462}
	assertMove(t, h.press(DPadDown), Point{0, 549}, true) // 02 (100, 349)
	simSelfClick()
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
	// Continuing down from 02 after scrolling & synthetic clicks must step cleanly through 03, 04, cat_2..cat_6.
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
		simSelfClick()
	}
	// Stepping up returns to cat_5 cleanly.
	assertMove(t, h.press(DPadUp), Point{16, 1118}, true)
}

func TestStarVoyageBannersTabsNodesScrollAndSafeGacha(t *testing.T) {
	h := newHarness(t, starVoyagePixels(0))
	gacha1 := Point{1280, 988}
	gacha10 := Point{1605, 988}
	assertSafeBannerMove := func(result Decision, want Point) {
		t.Helper()
		assertMove(t, result, want, true)
		if *result.Move == gacha1 || *result.Move == gacha10 {
			t.Fatalf("star_voyage navigation targeted gacha button: %v", *result.Move)
		}
	}
	simSelfClick := func() {
		h.desktop.window.MouseDown = true
		h.step(Controls{}, 16*time.Millisecond)
		h.desktop.window.MouseDown = false
		h.step(Controls{}, 32*time.Millisecond)
	}

	// LB wraps banner-1 -> banner-5, RB wraps banner-5 -> banner-1.
	assertSafeBannerMove(h.press(LB), Point{220, 1005})
	simSelfClick()
	h.desktop.pixels = starVoyagePixels(4)
	assertSafeBannerMove(h.press(RB), Point{220, 267})
	simSelfClick()
	h.desktop.pixels = starVoyagePixels(0)

	// Boundary clamp on D-pad: Up at banner-1 and Down at banner-5 do not emit redundant clicks.
	if result := h.press(DPadUp); result.Click || result.Move != nil || result.Consumed&DPadUp == 0 {
		t.Fatalf("DPadUp at first banner should not click: %+v", result)
	}

	// D-pad down walks banner-1 -> banner-2 -> banner-3 -> banner-4 -> banner-5 linearly.
	wantBanners := []struct {
		point Point
		idx   int
	}{
		{Point{220, 437}, 1},
		{Point{220, 600}, 2},
		{Point{220, 850}, 3},
		{Point{220, 1005}, 4},
	}
	for _, want := range wantBanners {
		assertSafeBannerMove(h.press(DPadDown), want.point)
		simSelfClick()
		h.desktop.pixels = starVoyagePixels(want.idx)
	}
	if result := h.press(DPadDown); result.Click || result.Move != nil || result.Consumed&DPadDown == 0 {
		t.Fatalf("DPadDown at last banner should not click: %+v", result)
	}
	// D-pad up walks back banner-5 -> banner-4; horizontal D-pad is consumed without clicking.
	assertSafeBannerMove(h.press(DPadUp), Point{220, 850})
	simSelfClick()
	h.desktop.pixels = starVoyagePixels(3)
	if result := h.press(DPadRight); result.Click || result.Move != nil || result.Consumed&DPadRight == 0 {
		t.Fatalf("horizontal D-pad on star_voyage moved or clicked: %+v", result)
	}

	// Left stick scrolls left banner column at scrollTarget (220, 560) without hijacking right stick.
	captures := h.desktop.calls
	scrolled := false
	for range 50 {
		result := h.step(Controls{LeftY: 1}, 4*time.Millisecond)
		if result.Wheel != 0 {
			assertMove(t, result, Point{220, 560}, false)
			if result.Wheel != 120 || result.UseRightY || h.desktop.calls != captures {
				t.Fatalf("star_voyage scroll = %+v, calls=%d (want %d)", result, h.desktop.calls, captures)
			}
			scrolled = true
			break
		}
	}
	if !scrolled {
		t.Fatal("star_voyage left stick did not scroll banner list")
	}

	// Right stick moves cursor over 「唤舟10次」 + A: Navigator does NOT auto-click or swallow A.
	h.desktop.window.Cursor = gacha10
	if result := h.press(Accept); result.Click || result.Consumed&Accept != 0 {
		t.Fatalf("Accept on gacha button should fall back to explicit cursor click: %+v", result)
	}

	// If no banner highlight is active, neither LB/RB nor D-pad blindly clicks.
	h.desktop.pixels = starVoyagePixels(-1)
	if result := h.press(RB); result.Click || result.Move != nil || result.Consumed&RB == 0 {
		t.Fatalf("RB with no active banner clicked: %+v", result)
	}
	if result := h.press(DPadDown); result.Click || result.Move != nil || result.Consumed&DPadDown == 0 {
		t.Fatalf("DPadDown with no active banner clicked: %+v", result)
	}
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
	if result := h.press(Accept); result.Click || result.Consumed&Accept != 0 {
		t.Fatalf("drifted cursor should not synthetic-click or swallow Accept: %+v", result)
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
