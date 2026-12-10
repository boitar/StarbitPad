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

	// 2. Explicit SyntheticMouseDown preserves page/node/focus during synthetic LEFTDOWN..LEFTUP;
	// any real user click (SyntheticMouseDown=false), even 10ms later at the exact same pixel,
	// immediately resets navigation state and invalidates detection cache.
	h2 := newHarness(t, footprintsPixels())
	h2.desktop.window.Cursor = Point{99, 262}
	assertMove(t, h2.press(DPadDown), Point{100, 349}, true) // 02 (index 2)
	h2.desktop.window.MouseDown = true
	h2.desktop.window.SyntheticMouseDown = true
	h2.step(Controls{}, 10*time.Millisecond)
	if h2.nav.page == nil || h2.nav.node != 2 || h2.nav.focus == nil {
		t.Fatalf("synthetic Window.MouseDown reset state: page=%v node=%d focus=%v", h2.nav.page, h2.nav.node, h2.nav.focus)
	}
	h2.desktop.window.MouseDown = false
	h2.desktop.window.SyntheticMouseDown = false
	h2.step(Controls{}, 10*time.Millisecond)
	if h2.nav.page == nil || h2.nav.node != 2 || h2.nav.focus == nil {
		t.Fatalf("synthetic MouseUp reset state: page=%v node=%d focus=%v", h2.nav.page, h2.nav.node, h2.nav.focus)
	}
	// Controls.SyntheticMouseDown also marks an active synthetic click without resetting focus.
	h2.desktop.window.MouseDown = true
	h2.step(Controls{SyntheticMouseDown: true}, 5*time.Millisecond)
	if h2.nav.page == nil || h2.nav.node != 2 || h2.nav.focus == nil {
		t.Fatalf("Controls.SyntheticMouseDown reset state: page=%v node=%d focus=%v", h2.nav.page, h2.nav.node, h2.nav.focus)
	}
	h2.desktop.window.MouseDown = false
	h2.step(Controls{}, 5*time.Millisecond)

	// Real user click 10ms later at the exact same pixel (SyntheticMouseDown=false) must immediately reset.
	h2.desktop.window.MouseDown = true
	h2.step(Controls{}, 10*time.Millisecond)
	h2.desktop.window.MouseDown = false
	if h2.nav.page != nil || h2.nav.node != -1 || h2.nav.tab != -1 || h2.nav.focus != nil {
		t.Fatalf("real user click after synthetic release did not reset state: page=%v node=%d tab=%d focus=%v", h2.nav.page, h2.nav.node, h2.nav.tab, h2.nav.focus)
	}
}

func TestRealUserClickWithin30msOfSyntheticClickInvalidates500msCache(t *testing.T) {
	t.Run("same position real single click within 10ms of synthetic click invalidates cache", func(t *testing.T) {
		h := newHarness(t, footprintsPixels())
		h.desktop.window.Cursor = Point{99, 262}
		assertMove(t, h.press(DPadDown), Point{100, 349}, true)
		calls := h.desktop.calls

		// Synthetic click completed synchronously (no synthetic MouseDown ever observed);
		// 10ms later, real user clicks the exact same pixel (100, 349) with SyntheticMouseDown=false.
		h.desktop.pixels = phonePixels()
		h.desktop.window.Cursor = Point{100, 349}
		h.desktop.window.MouseDown = true
		h.desktop.window.SyntheticMouseDown = false
		h.step(Controls{}, 10*time.Millisecond)
		if h.nav.page != nil || h.nav.node != -1 || h.nav.tab != -1 || h.nav.focus != nil {
			t.Fatalf("same-pixel real click within 10ms did not reset state: page=%v node=%d tab=%d focus=%v", h.nav.page, h.nav.node, h.nav.tab, h.nav.focus)
		}
		h.desktop.window.MouseDown = false
		h.desktop.window.Cursor = Point{242, 322}
		h.step(Controls{}, 10*time.Millisecond)

		// Next directional press well inside 500ms cache must re-sample and detect phone, never stale footprints.
		res := h.step(Controls{Buttons: DPadRight}, 10*time.Millisecond)
		if h.desktop.calls != calls+1 {
			t.Fatalf("500ms cache survived same-pixel real single click: calls=%d want %d", h.desktop.calls, calls+1)
		}
		assertMove(t, res, Point{381, 322}, false)
		if h.nav.page == nil || h.nav.page.ID != "phone" {
			t.Fatalf("new page not detected after same-pixel real click: page=%v", h.nav.page)
		}
	})

	t.Run("same position real hold within 10ms and after synthetic handoff invalidates cache", func(t *testing.T) {
		h := newHarness(t, footprintsPixels())
		h.desktop.window.Cursor = Point{99, 262}
		assertMove(t, h.press(DPadDown), Point{100, 349}, true)
		calls := h.desktop.calls

		// 10ms later at the exact same pixel (100, 349), real user presses AND holds across multiple frames.
		h.desktop.pixels = phonePixels()
		h.desktop.window.Cursor = Point{100, 349}
		h.desktop.window.MouseDown = true
		h.desktop.window.SyntheticMouseDown = false
		for range 5 {
			h.step(Controls{}, 10*time.Millisecond)
			if h.nav.page != nil || h.nav.node != -1 || h.nav.tab != -1 || h.nav.focus != nil {
				t.Fatalf("same-pixel real hold kept stale navigation state: page=%v node=%d tab=%d focus=%v", h.nav.page, h.nav.node, h.nav.tab, h.nav.focus)
			}
		}
		h.desktop.window.MouseDown = false
		h.desktop.window.Cursor = Point{242, 322}
		h.step(Controls{}, 10*time.Millisecond)

		res := h.step(Controls{Buttons: DPadRight}, 10*time.Millisecond)
		if h.desktop.calls != calls+1 {
			t.Fatalf("500ms cache survived same-pixel real hold: calls=%d want %d", h.desktop.calls, calls+1)
		}
		assertMove(t, res, Point{381, 322}, false)
		if h.nav.page == nil || h.nav.page.ID != "phone" {
			t.Fatalf("new page not detected after same-pixel real hold: page=%v", h.nav.page)
		}

		// Also verify direct transition from synthetic MouseDown=true -> real user hold (SyntheticMouseDown=false)
		// without an intervening MouseDown=false frame still triggers reset + Invalidate().
		h2 := newHarness(t, footprintsPixels())
		h2.desktop.window.Cursor = Point{99, 262}
		assertMove(t, h2.press(DPadDown), Point{100, 349}, true)
		calls2 := h2.desktop.calls
		h2.desktop.window.MouseDown = true
		h2.desktop.window.SyntheticMouseDown = true
		h2.step(Controls{}, 10*time.Millisecond)
		if h2.nav.page == nil || h2.nav.node != 2 {
			t.Fatalf("pure synthetic click reset state: page=%v node=%d", h2.nav.page, h2.nav.node)
		}
		// Synthetic injection ends while real user holds down at the exact same pixel.
		h2.desktop.pixels = phonePixels()
		h2.desktop.window.SyntheticMouseDown = false
		h2.step(Controls{}, 10*time.Millisecond)
		if h2.nav.page != nil || h2.nav.node != -1 || h2.nav.tab != -1 || h2.nav.focus != nil {
			t.Fatalf("real hold after synthetic handoff did not reset state: page=%v node=%d tab=%d focus=%v", h2.nav.page, h2.nav.node, h2.nav.tab, h2.nav.focus)
		}
		h2.desktop.window.MouseDown = false
		h2.desktop.window.Cursor = Point{242, 322}
		h2.step(Controls{}, 10*time.Millisecond)
		res2 := h2.step(Controls{Buttons: DPadRight}, 10*time.Millisecond)
		if h2.desktop.calls != calls2+1 {
			t.Fatalf("500ms cache survived synthetic-to-real hold handoff: calls=%d want %d", h2.desktop.calls, calls2+1)
		}
		assertMove(t, res2, Point{381, 322}, false)
	})

	t.Run("different position within 30ms invalidates cache and detects new page", func(t *testing.T) {
		h := newHarness(t, footprintsPixels())
		h.desktop.window.Cursor = Point{99, 262}
		assertMove(t, h.press(DPadDown), Point{100, 349}, true)
		calls := h.desktop.calls

		h.desktop.window.Cursor = Point{520, 486}
		h.desktop.pixels = phonePixels()
		h.desktop.window.MouseDown = true
		h.step(Controls{}, 30*time.Millisecond)
		if h.nav.page != nil || h.nav.node != -1 || h.nav.tab != -1 {
			t.Fatalf("displaced user click did not reset state: page=%v node=%d tab=%d", h.nav.page, h.nav.node, h.nav.tab)
		}
		h.desktop.window.MouseDown = false
		h.step(Controls{}, 10*time.Millisecond)

		res := h.step(Controls{Buttons: DPadRight}, 10*time.Millisecond)
		if h.desktop.calls != calls+1 {
			t.Fatalf("500ms cache survived displaced user click: calls=%d want %d", h.desktop.calls, calls+1)
		}
		assertMove(t, res, Point{659, 486}, false) // phone star-bay node
		if h.nav.page == nil || h.nav.page.ID != "phone" {
			t.Fatalf("new page not detected after displaced click: page=%v", h.nav.page)
		}
	})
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
	for range 40 {
		result := h.step(Controls{RightY: -1}, 4*time.Millisecond)
		if result.Wheel != 0 || result.UseRightY {
			t.Fatalf("phone grid hijacked right stick: %+v", result)
		}
	}
	for range 50 {
		result := h.step(Controls{LeftY: -1}, 4*time.Millisecond)
		if result.UseRightY {
			t.Fatalf("phone grid set UseRightY during left-stick scroll: %+v", result)
		}
		if result.Wheel != 0 {
			assertMove(t, result, Point{450, 520}, false)
			if result.Wheel != -wheelSubDetent || h.desktop.calls != count {
				t.Fatalf("wheel = %d, captures = %d, want %d and %d", result.Wheel, h.desktop.calls, -wheelSubDetent, count)
			}
			return
		}
	}
	t.Fatal("phone grid did not scroll with left stick")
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
	assertMove(t, h.press(DPadDown), Point{659, 650}, false) // street
	assertMove(t, h.press(DPadDown), Point{658, 922}, false) // exit (Dock)
	assertMove(t, h.press(DPadLeft), Point{554, 922}, false) // mail (Dock)
	assertMove(t, h.press(DPadUp), Point{520, 650}, false)   // notes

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
		h.desktop.window.SyntheticMouseDown = true
		h.step(Controls{}, 16*time.Millisecond)
		h.desktop.window.MouseDown = false
		h.desktop.window.SyntheticMouseDown = false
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
		if result.Wheel == wheelSubDetent {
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
	for range 40 {
		result := h.step(Controls{RightY: 1}, 4*time.Millisecond)
		if result.Wheel != 0 || result.UseRightY {
			t.Fatalf("footprints hijacked right stick: %+v", result)
		}
	}
	for range 100 {
		result := h.step(Controls{LeftY: 1}, 4*time.Millisecond)
		if result.UseRightY {
			t.Fatalf("footprints set UseRightY during left-stick scroll: %+v", result)
		}
		if result.Wheel == 0 {
			continue
		}
		if wheels == 0 {
			assertMove(t, result, Point{960, 740}, false)
		} else if result.Move != nil {
			t.Fatalf("wheel inside main region forced a second snap: %+v", result)
		}
		if result.Wheel != wheelSubDetent {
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
		h.desktop.window.SyntheticMouseDown = true
		h.step(Controls{}, 16*time.Millisecond)
		h.desktop.window.MouseDown = false
		h.desktop.window.SyntheticMouseDown = false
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
			if result.Wheel != wheelSubDetent || result.UseRightY || h.desktop.calls != captures {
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
	h := newHarness(t, shopTabPixels(2))
	// shop starts on shop-3 (index 2): RB -> shop-4 (3), RB wraps -> shop-1 (0), LB wraps -> shop-4 (3), LB -> shop-3 (2).
	// Tab 4 includes the real dark brown center stroke at (1086,60), gold bottom ring at (1086,88), and shifted pill edge at (1122,60).
	assertMove(t, h.press(RB), Point{1086, 60}, true)
	h.desktop.pixels = shopTabPixels(3)
	assertMove(t, h.press(RB), Point{834, 60}, true)
	h.desktop.pixels = shopTabPixels(0)
	assertMove(t, h.press(LB), Point{1086, 60}, true)
	h.desktop.pixels = shopTabPixels(3)
	assertMove(t, h.press(LB), Point{1002, 60}, true)
	h.desktop.pixels = shopTabPixels(2)
	assertMove(t, h.press(LB), Point{918, 60}, true)
	h.desktop.pixels = shopTabPixels(1)
	assertMove(t, h.press(LB), Point{834, 60}, true)
	captures := h.desktop.calls
	for range 40 {
		result := h.step(Controls{RightY: 1}, 4*time.Millisecond)
		if result.Wheel != 0 || result.UseRightY {
			t.Fatalf("shop hijacked right stick: %+v", result)
		}
	}
	for range 45 {
		result := h.step(Controls{LeftY: 1}, 4*time.Millisecond)
		if result.UseRightY {
			t.Fatalf("shop set UseRightY during left-stick scroll: %+v", result)
		}
		if result.Wheel == wheelSubDetent {
			assertMove(t, result, Point{960, 600}, false)
			if h.desktop.calls != captures {
				t.Fatal("wheel sampled pixels")
			}
			return
		}
	}
	t.Fatal("shop did not scroll with left stick")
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

func TestAutoGridPhoneAndSettingsPreserveLeftWheelAndRightStick(t *testing.T) {
	t.Run("phone auto grid", func(t *testing.T) {
		h := newHarness(t, phonePixels())
		h.desktop.window.Cursor = Point{960, 540}
		first := h.press(DPadDown)
		if !first.Grid {
			t.Fatalf("phone D-pad did not auto-activate grid: %+v", first)
		}
		assertMove(t, first, Point{659, 486}, false)
		h.step(Controls{}, 4*time.Millisecond)
		for range 40 {
			res := h.step(Controls{RightY: 1}, 4*time.Millisecond)
			if res.UseRightY || res.Wheel != 0 {
				t.Fatalf("phone auto-grid hijacked RightY: %+v", res)
			}
		}
		scrolled := false
		for range 50 {
			res := h.step(Controls{LeftY: -1}, 4*time.Millisecond)
			if res.UseRightY {
				t.Fatalf("phone auto-grid set UseRightY on LeftY scroll: %+v", res)
			}
			if res.Wheel != 0 {
				assertMove(t, res, Point{450, 520}, false)
				if res.Wheel != -wheelSubDetent {
					t.Fatalf("phone wheel = %d, want %d", res.Wheel, -wheelSubDetent)
				}
				scrolled = true
				break
			}
		}
		if !scrolled {
			t.Fatal("phone auto-grid failed to scroll with LeftY")
		}
	})

	t.Run("settings auto grid without scrollTarget", func(t *testing.T) {
		h := newHarness(t, settingsPixels())
		h.desktop.window.Cursor = Point{960, 67}
		first := h.press(DPadRight)
		if !first.Grid {
			t.Fatalf("settings D-pad did not auto-activate grid: %+v", first)
		}
		assertMove(t, first, Point{1043, 67}, false)
		h.step(Controls{}, 4*time.Millisecond)
		// Move cursor freely over the settings list and confirm RightY is never hijacked.
		h.desktop.window.Cursor = Point{960, 540}
		for range 40 {
			res := h.step(Controls{RightY: -1}, 4*time.Millisecond)
			if res.UseRightY || res.Wheel != 0 {
				t.Fatalf("settings auto-grid hijacked RightY: %+v", res)
			}
		}
		// LeftY scrolls directly at the current cursor position without moving cursor.
		scrolled := false
		for range 50 {
			res := h.step(Controls{LeftY: -1}, 4*time.Millisecond)
			if res.UseRightY {
				t.Fatalf("settings auto-grid set UseRightY on LeftY scroll: %+v", res)
			}
			if res.Wheel != 0 {
				if res.Move != nil || res.Wheel != -wheelSubDetent {
					t.Fatalf("settings scroll moved cursor or wrong wheel: %+v", res)
				}
				scrolled = true
				break
			}
		}
		if !scrolled {
			t.Fatal("settings auto-grid failed to scroll with LeftY at current cursor position")
		}
	})
}

func TestRapidRepeatedGesturesWithinDebounceWindow(t *testing.T) {
	pressGap := func(h *navHarness, button Buttons, gap time.Duration) Decision {
		releaseStep := 10 * time.Millisecond
		if gap <= releaseStep {
			releaseStep = gap / 2
		}
		h.step(Controls{}, releaseStep)
		return h.step(Controls{Buttons: button}, gap-releaseStep)
	}

	t.Run("phone rapid 60ms and 50ms dpad", func(t *testing.T) {
		h := newHarness(t, phonePixels())
		h.desktop.window.Cursor = Point{242, 322} // shop
		assertMove(t, h.press(DPadRight), Point{381, 322}, false)
		calls := h.desktop.calls
		// 60ms later (<120ms debounce): must advance using cached page, not swallow input.
		assertMove(t, pressGap(h, DPadRight, 60*time.Millisecond), Point{520, 322}, false)
		if h.desktop.calls != calls {
			t.Fatalf("60ms repeated DPadRight resampled unnecessarily: calls=%d want %d", h.desktop.calls, calls)
		}
		// 60ms later again (120ms total): advances smoothly to footprints.
		assertMove(t, pressGap(h, DPadRight, 60*time.Millisecond), Point{659, 322}, false)

		// Three rapid DPadDown presses 50ms apart (all within one 120ms cache window).
		assertMove(t, pressGap(h, DPadDown, 50*time.Millisecond), Point{659, 486}, false)
		downCalls := h.desktop.calls
		assertMove(t, pressGap(h, DPadDown, 50*time.Millisecond), Point{659, 650}, false)
		assertMove(t, pressGap(h, DPadDown, 50*time.Millisecond), Point{658, 922}, false)
		if h.desktop.calls != downCalls {
			t.Fatalf("50ms repeated DPadDown resampled unnecessarily: calls=%d want %d", h.desktop.calls, downCalls)
		}
	})

	t.Run("settings rapid dpad and rapid RB tab wrap", func(t *testing.T) {
		h := newHarness(t, settingsPixels())
		h.desktop.window.Cursor = Point{960, 67} // audio
		assertMove(t, h.press(DPadRight), Point{1043, 67}, false)
		calls := h.desktop.calls
		assertMove(t, pressGap(h, DPadRight, 50*time.Millisecond), Point{1126, 67}, false)
		assertMove(t, pressGap(h, DPadRight, 50*time.Millisecond), Point{1834, 67}, false)
		if h.desktop.calls != calls {
			t.Fatalf("50ms repeated settings DPadRight resampled: calls=%d want %d", h.desktop.calls, calls)
		}

		// Rapid RB presses within 120ms advance through tabs and wrap using tracked tab index.
		hTabs := newHarness(t, settingsPixels())
		assertMove(t, hTabs.press(RB), Point{1043, 67}, true) // audio(2) -> chat(3)
		tabCalls := hTabs.desktop.calls
		assertMove(t, pressGap(hTabs, RB, 50*time.Millisecond), Point{1126, 67}, true) // chat(3) -> account(4)
		assertMove(t, pressGap(hTabs, RB, 50*time.Millisecond), Point{793, 67}, true)  // account(4) -> controls(0)
		if hTabs.desktop.calls != tabCalls {
			t.Fatalf("50ms repeated RB resampled: calls=%d want %d", hTabs.desktop.calls, tabCalls)
		}
	})

	t.Run("footprints rapid 60ms dpad with synthetic click releases", func(t *testing.T) {
		h := newHarness(t, footprintsPixels())
		h.desktop.window.Cursor = Point{99, 262} // 01
		simSelfClickGap := func(button Buttons) Decision {
			h.desktop.window.MouseDown = true
			h.desktop.window.SyntheticMouseDown = true
			h.step(Controls{}, 15*time.Millisecond)
			h.desktop.window.MouseDown = false
			h.desktop.window.SyntheticMouseDown = false
			h.step(Controls{}, 15*time.Millisecond)
			return h.step(Controls{Buttons: button}, 30*time.Millisecond) // total 60ms since last press
		}
		assertMove(t, h.press(DPadDown), Point{100, 349}, true) // 02
		assertMove(t, simSelfClickGap(DPadDown), Point{100, 427}, true)
		assertMove(t, simSelfClickGap(DPadDown), Point{101, 511}, true)
		assertMove(t, simSelfClickGap(DPadDown), Point{116, 604}, true)
	})

	t.Run("star_voyage rapid 50ms dpad advances without redundant boundary click", func(t *testing.T) {
		h := newHarness(t, starVoyagePixels(0))
		assertMove(t, h.press(DPadDown), Point{220, 437}, true) // banner-2
		calls := h.desktop.calls
		assertMove(t, pressGap(h, DPadDown, 50*time.Millisecond), Point{220, 600}, true) // banner-3
		assertMove(t, pressGap(h, DPadDown, 50*time.Millisecond), Point{220, 850}, true) // banner-4
		if h.desktop.calls != calls {
			t.Fatalf("50ms repeated star_voyage DPadDown resampled: calls=%d want %d", h.desktop.calls, calls)
		}
		// Advance to last banner-5 and verify an immediate repeat at boundary emits no redundant click.
		h2 := newHarness(t, starVoyagePixels(3))
		assertMove(t, h2.press(DPadDown), Point{220, 1005}, true) // banner-5
		if boundary := pressGap(h2, DPadDown, 50*time.Millisecond); boundary.Click || boundary.Move != nil || boundary.Consumed&DPadDown == 0 {
			t.Fatalf("rapid DPadDown at last banner emitted redundant click: %+v", boundary)
		}
	})
}

func TestCrossDirectionCacheZeroRecaptureOnPhone(t *testing.T) {
	h := newHarness(t, phonePixels())
	h.desktop.window.Cursor = Point{242, 322} // shop
	pressAfter := func(button Buttons, gap time.Duration) Decision {
		h.step(Controls{}, 10*time.Millisecond)
		return h.step(Controls{Buttons: button}, gap-10*time.Millisecond)
	}

	// First press captures once, then 4 cross-direction presses over 400ms must incur 0 extra captures.
	assertMove(t, h.press(DPadRight), Point{381, 322}, false)
	if h.desktop.calls != 1 {
		t.Fatalf("initial capture count = %d, want 1", h.desktop.calls)
	}
	assertMove(t, pressAfter(DPadDown, 100*time.Millisecond), Point{381, 486}, false)
	assertMove(t, pressAfter(DPadRight, 100*time.Millisecond), Point{520, 486}, false)
	assertMove(t, pressAfter(DPadDown, 100*time.Millisecond), Point{520, 650}, false)
	assertMove(t, pressAfter(DPadLeft, 100*time.Millisecond), Point{381, 650}, false)
	if h.desktop.calls != 1 {
		t.Fatalf("cross-direction phone navigation resampled: calls=%d want 1", h.desktop.calls)
	}

	// Accept clicks current focused cell and invalidates page cache.
	confirm := pressAfter(Accept, 40*time.Millisecond)
	if !confirm.Click || confirm.Consumed&Accept == 0 {
		t.Fatalf("Accept on focused phone cell failed: %+v", confirm)
	}
	assertMove(t, pressAfter(DPadUp, 40*time.Millisecond), Point{381, 486}, false)
	if h.desktop.calls != 2 {
		t.Fatalf("Accept did not invalidate directional cache: calls=%d want 2", h.desktop.calls)
	}
}

func TestEmotesGridNavigationAcceptAndLeftStickScroll(t *testing.T) {
	h := newHarness(t, emotesPixels(true))
	pressAfter := func(button Buttons, gap time.Duration) Decision {
		h.step(Controls{}, 10*time.Millisecond)
		return h.step(Controls{Buttons: button}, gap-10*time.Millisecond)
	}

	// Cursor at r1c1 (1920-607=1313, 205): auto-activates grid without View and moves cleanly across 4x5 grid with 0 extra captures.
	h.desktop.window.Cursor = Point{1313, 205}
	first := h.press(DPadRight)
	if !first.Grid {
		t.Fatalf("emotes D-pad did not auto-activate grid: %+v", first)
	}
	assertMove(t, first, Point{1478, 205}, false)                                      // r1c2 (1920-442, 205)
	assertMove(t, pressAfter(DPadRight, 60*time.Millisecond), Point{1644, 205}, false) // r1c3 (1920-276, 205)
	assertMove(t, pressAfter(DPadRight, 60*time.Millisecond), Point{1809, 205}, false) // r1c4 (1920-111, 205)
	// Right boundary stops cleanly without clicking.
	if edge := pressAfter(DPadRight, 60*time.Millisecond); edge.Move != nil || edge.Click || edge.Consumed&DPadRight == 0 {
		t.Fatalf("emotes right boundary moved or clicked: %+v", edge)
	}
	// Walk down column 4 to r5c4, then left to r5c3 and up to r4c3 — all inside one 500ms cache window (1 capture total).
	assertMove(t, pressAfter(DPadDown, 50*time.Millisecond), Point{1809, 379}, false) // r2c4
	assertMove(t, pressAfter(DPadDown, 50*time.Millisecond), Point{1809, 554}, false) // r3c4
	assertMove(t, pressAfter(DPadDown, 50*time.Millisecond), Point{1809, 730}, false) // r4c4
	assertMove(t, pressAfter(DPadDown, 50*time.Millisecond), Point{1809, 905}, false) // r5c4
	assertMove(t, pressAfter(DPadLeft, 50*time.Millisecond), Point{1644, 905}, false) // r5c3
	assertMove(t, pressAfter(DPadUp, 50*time.Millisecond), Point{1644, 730}, false)   // r4c3
	if h.desktop.calls != 1 {
		t.Fatalf("emotes cross-direction navigation resampled: calls=%d want 1", h.desktop.calls)
	}

	// Left stick scrolls emote drawer at scrollTarget (1920-360=1560, 554) while Right stick stays free.
	h.step(Controls{}, 4*time.Millisecond)
	for range 40 {
		res := h.step(Controls{RightY: -1}, 4*time.Millisecond)
		if res.Wheel != 0 || res.UseRightY {
			t.Fatalf("emotes hijacked right stick: %+v", res)
		}
	}
	scrolled := false
	for range 50 {
		res := h.step(Controls{LeftY: -1}, 4*time.Millisecond)
		if res.UseRightY {
			t.Fatalf("emotes set UseRightY during LeftY scroll: %+v", res)
		}
		if res.Wheel != 0 {
			assertMove(t, res, Point{1560, 554}, false)
			if res.Wheel != -wheelSubDetent || h.desktop.calls != 1 {
				t.Fatalf("emotes wheel=%d calls=%d, want %d and 1", res.Wheel, h.desktop.calls, -wheelSubDetent)
			}
			scrolled = true
			break
		}
	}
	if !scrolled {
		t.Fatal("emotes did not scroll with left stick")
	}

	// Re-snap with D-pad and press A (Accept) to click & play focused emote.
	h.desktop.window.Cursor = Point{1313, 205}
	assertMove(t, h.press(DPadDown), Point{1313, 379}, false) // r2c1
	play := pressAfter(Accept, 40*time.Millisecond)
	if !play.Click || play.Move != nil || play.Consumed&Accept == 0 || play.Grid {
		t.Fatalf("Accept on focused emote did not click cleanly: %+v", play)
	}
}

func TestBackpackNavigationTabsScrollAndPopupActionButtons(t *testing.T) {
	// 1. Grid 4x8 navigation, 6 vertical tabs wrap, and left-stick smooth scroll with free right stick.
	h := newHarness(t, backpackPixels(0, false))
	h.desktop.window.Cursor = Point{1384, 153} // r1c1: 1920-536, 153
	first := h.press(DPadRight)
	if !first.Grid || len(first.Prompts) != 0 {
		t.Fatalf("backpack DPadRight = %+v, want Grid=true and 0 prompts", first)
	}
	assertMove(t, first, Point{1486, 153}, false)              // r1c2 (1920-434, 153)
	assertMove(t, h.press(DPadRight), Point{1592, 153}, false) // r1c3 (1920-328, 153)
	assertMove(t, h.press(DPadRight), Point{1697, 153}, false) // r1c4 (1920-223, 153)
	assertMove(t, h.press(DPadDown), Point{1697, 255}, false)  // r2c4

	// LB wraps tab 0 -> tab 5 (misc at 1833, 757); RB wraps tab 5 -> tab 0 (consumables at 1833, 325).
	assertMove(t, h.press(LB), Point{1833, 757}, true)
	h.desktop.pixels = backpackPixels(5, false)
	assertMove(t, h.press(RB), Point{1833, 325}, true)
	h.desktop.pixels = backpackPixels(0, false)
	assertMove(t, h.press(RB), Point{1833, 411}, true) // tab 1 (plants)
	h.desktop.pixels = backpackPixels(1, false)

	// Right stick stays free; left stick scrolls smoothly at scrollTarget (1540, 512).
	for range 40 {
		res := h.step(Controls{RightY: -1}, 4*time.Millisecond)
		if res.Wheel != 0 || res.UseRightY {
			t.Fatalf("backpack hijacked right stick: %+v", res)
		}
	}
	scrolled := false
	for range 50 {
		res := h.step(Controls{LeftY: -1}, 4*time.Millisecond)
		if res.Wheel != 0 {
			assertMove(t, res, Point{1540, 512}, false)
			if res.Wheel != -wheelSubDetent {
				t.Fatalf("backpack wheel = %d, want %d", res.Wheel, -wheelSubDetent)
			}
			scrolled = true
			break
		}
	}
	if !scrolled {
		t.Fatal("backpack left stick did not scroll")
	}

	// 2. Detail popup 0 / 1 / 2 / 3 button detection & direct action execution.
	popupCases := []struct {
		name         string
		detailOpen   bool
		visibleSlots []int
		wantSlots    []int
	}{
		{"0-buttons-closed", false, nil, nil},
		{"0-buttons-dark-grass-without-card", false, []int{0, 1, 2}, nil},
		{"0-buttons-card-only", true, nil, nil},
		{"1-button-slot0", true, []int{0}, []int{0}},
		{"2-buttons-slot0-slot1", true, []int{0, 1}, []int{0, 1}},
		{"3-buttons-all", true, []int{0, 1, 2}, []int{0, 1, 2}},
	}
	for _, tc := range popupCases {
		t.Run(tc.name, func(t *testing.T) {
			ph := newHarness(t, backpackPixels(0, tc.detailOpen, tc.visibleSlots...))
			ph.desktop.window.Cursor = Point{1384, 153}
			dec := ph.press(DPadRight)
			if len(dec.Prompts) != len(tc.wantSlots) {
				t.Fatalf("prompts = %+v, want slots %v", dec.Prompts, tc.wantSlots)
			}
			for i, slot := range tc.wantSlots {
				if dec.Prompts[i].Slot != slot {
					t.Fatalf("prompt[%d].Slot = %d, want %d", i, dec.Prompts[i].Slot, slot)
				}
			}
		})
	}

	// 3. Pressing X (Action0), Y (Action1), LT (Action2) clicks exact pill centers,
	//    invalidates cache, and invisible slots never consume buttons.
	t.Run("trigger visible slots and ignore invisible slots", func(t *testing.T) {
		ph := newHarness(t, backpackPixels(0, true, 0, 1))
		ph.desktop.window.Cursor = Point{1384, 153}
		initDec := ph.press(DPadRight)
		if len(initDec.Prompts) != 2 {
			t.Fatalf("initial prompts = %+v, want 2", initDec.Prompts)
		}
		if initDec.Prompts[0].Anchor != (Point{1244, 712}) || initDec.Prompts[1].Anchor != (Point{1250, 798}) {
			t.Fatalf("unexpected badge anchors: %+v", initDec.Prompts)
		}
		// Slot 2 (LT) is NOT visible -> must NOT consume Action2 or click.
		noSlot2 := ph.step(Controls{Buttons: Action2}, 20*time.Millisecond)
		if noSlot2.Click || noSlot2.Move != nil || noSlot2.Consumed&Action2 != 0 {
			t.Fatalf("invisible slot 2 consumed Action2 or clicked: %+v", noSlot2)
		}
		ph.step(Controls{}, 10*time.Millisecond)

		// Slot 0 (X) IS visible -> consumes Action0 and clicks top-right (-787, 712) = (1133, 712).
		click0 := ph.step(Controls{Buttons: Action0}, 10*time.Millisecond)
		assertMove(t, click0, Point{1133, 712}, true)
		if click0.Consumed&Action0 == 0 {
			t.Fatalf("Action0 was not consumed: %+v", click0)
		}
		// Simulate popup now showing all 3 buttons; next step immediately re-polls and exposes slot 2.
		ph.desktop.pixels = backpackPixels(0, true, 0, 1, 2)
		refreshed := ph.step(Controls{}, 20*time.Millisecond)
		if len(refreshed.Prompts) != 3 || refreshed.Prompts[2].Anchor != (Point{1267, 881}) {
			t.Fatalf("post-click refresh prompts = %+v, want 3 with slot 2 at (1267,881)", refreshed.Prompts)
		}
		// Slot 1 (Y) clicks top-right (-781, 798) = (1139, 798).
		click1 := ph.step(Controls{Buttons: Action1}, 10*time.Millisecond)
		assertMove(t, click1, Point{1139, 798}, true)
		if click1.Consumed&Action1 == 0 {
			t.Fatalf("Action1 was not consumed: %+v", click1)
		}
		// Refresh again, then test Slot 2 (LT) clicks top-right (-764, 881) = (1156, 881).
		ph.step(Controls{}, 20*time.Millisecond)
		click2 := ph.step(Controls{Buttons: Action2}, 10*time.Millisecond)
		assertMove(t, click2, Point{1156, 881}, true)
		if click2.Consumed&Action2 == 0 {
			t.Fatalf("Action2 was not consumed: %+v", click2)
		}
	})

	// 4. Same-frame multi-slot rising edges consume all visible pressed slots and fire only the highest priority slot (0 > 1 > 2).
	t.Run("same frame multiple visible popup slots consume all and click highest priority", func(t *testing.T) {
		cases := []struct {
			name         string
			visibleSlots []int
			press        Buttons
			wantConsumed Buttons
			wantClick    Point
		}{
			{"X+Y both visible clicks slot 0", []int{0, 1}, Action0 | Action1, Action0 | Action1, Point{1133, 712}},
			{"X+LT both visible clicks slot 0", []int{0, 1, 2}, Action0 | Action2, Action0 | Action2, Point{1133, 712}},
			{"Y+LT both visible clicks slot 1", []int{0, 1, 2}, Action1 | Action2, Action1 | Action2, Point{1139, 798}},
			{"X+Y+LT all visible clicks slot 0", []int{0, 1, 2}, Action0 | Action1 | Action2, Action0 | Action1 | Action2, Point{1133, 712}},
			{"X visible + LT invisible consumes only X", []int{0, 1}, Action0 | Action2, Action0, Point{1133, 712}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				ph := newHarness(t, backpackPixels(0, true, tc.visibleSlots...))
				ph.desktop.window.Cursor = Point{1384, 153}
				if dec := ph.press(DPadRight); len(dec.Prompts) != len(tc.visibleSlots) {
					t.Fatalf("initial prompts = %+v, want %d", dec.Prompts, len(tc.visibleSlots))
				}
				ph.step(Controls{}, 10*time.Millisecond)
				got := ph.step(Controls{Buttons: tc.press}, 10*time.Millisecond)
				assertMove(t, got, tc.wantClick, true)
				if got.Consumed&actionButtons != tc.wantConsumed {
					t.Fatalf("Consumed action bits = %#x, want %#x (full=%#x)", got.Consumed&actionButtons, tc.wantConsumed, got.Consumed)
				}
				// Holding the same multi-button chord on the next frame must keep every consumed bit suppressed.
				held := ph.step(Controls{Buttons: tc.press}, 10*time.Millisecond)
				if held.Consumed&actionButtons != tc.wantConsumed {
					t.Fatalf("held Consumed action bits = %#x, want %#x", held.Consumed&actionButtons, tc.wantConsumed)
				}
			})
		}

		// Verify priority (slot 0 > slot 1 > slot 2) even if Popup.Actions is stored out of slot order.
		profiles := defaults(t)
		for i := range profiles.Pages {
			if profiles.Pages[i].ID == "backpack" && profiles.Pages[i].Popup != nil {
				actions := profiles.Pages[i].Popup.Actions
				profiles.Pages[i].Popup.Actions = []PopupAction{actions[2], actions[1], actions[0]}
			}
		}
		desktop := fixture(backpackPixels(0, true, 0, 1, 2))
		desktop.window.Cursor = Point{1384, 153}
		ph := &navHarness{NewNavigator(profiles, desktop), desktop, time.Unix(1, 0)}
		ph.press(DPadRight)
		ph.step(Controls{}, 10*time.Millisecond)
		got := ph.step(Controls{Buttons: Action0 | Action1 | Action2}, 10*time.Millisecond)
		assertMove(t, got, Point{1133, 712}, true)
		if got.Consumed&(Action0|Action1|Action2) != (Action0 | Action1 | Action2) {
			t.Fatalf("out-of-order actions failed to consume all slots: %#x", got.Consumed)
		}
	})

	// 5. Focus loss, mapping disabled, or leaving backpack immediately clears prompts with 0 further captures.
	t.Run("hide immediately on close, focus loss, or mapping disabled", func(t *testing.T) {
		ph := newHarness(t, backpackPixels(0, true, 0, 1, 2))
		ph.desktop.window.Cursor = Point{1384, 153}
		if dec := ph.press(DPadRight); len(dec.Prompts) != 3 {
			t.Fatalf("expected 3 prompts, got %+v", dec.Prompts)
		}
		// Mapping disabled -> immediately empty prompts and 0 captures.
		callsBefore := ph.desktop.calls
		disabled := ph.nav.Step(Controls{}, false, ph.now.Add(150*time.Millisecond))
		if len(disabled.Prompts) != 0 || ph.desktop.calls != callsBefore {
			t.Fatalf("disabled mapping kept prompts or sampled: %+v calls=%d (was %d)", disabled.Prompts, ph.desktop.calls, callsBefore)
		}
		// Re-enter backpack, then leave backpack to non-black overworld -> next 120ms poll clears prompts and stops polling.
		if dec := ph.press(DPadRight); len(dec.Prompts) != 3 {
			t.Fatalf("re-enter expected 3 prompts, got %+v", dec.Prompts)
		}
		ph.desktop.pixels = map[Point]RGB{{1498, 38}: {80, 140, 90}}
		left := ph.step(Controls{}, 125*time.Millisecond)
		if len(left.Prompts) != 0 {
			t.Fatalf("leaving backpack kept stale prompts: %+v", left.Prompts)
		}
		callsAfterLeave := ph.desktop.calls
		for range 5 {
			if again := ph.step(Controls{}, 150*time.Millisecond); len(again.Prompts) != 0 {
				t.Fatalf("left backpack re-emitted prompts: %+v", again.Prompts)
			}
		}
		if ph.desktop.calls != callsAfterLeave {
			t.Fatalf("continued polling outside backpack: calls=%d want %d", ph.desktop.calls, callsAfterLeave)
		}
	})

	// 6. ProbePageOnce performs at most 1 delayed probe on non-backpack screens (zero continuous polling),
	//    and activates normal tracking only when backpack is actually confirmed.
	t.Run("one-shot probe never loops outside backpack", func(t *testing.T) {
		overworld := map[Point]RGB{{1498, 38}: {80, 140, 90}}
		ph := newHarness(t, overworld)
		ph.nav.ProbePageOnce("backpack", ph.now)
		// Before delay expires: 0 captures.
		ph.step(Controls{}, 100*time.Millisecond)
		if ph.desktop.calls != 0 {
			t.Fatalf("ProbePageOnce sampled early: calls=%d want 0", ph.desktop.calls)
		}
		// At delay: exactly 1 probe, misses backpack, clears immediately.
		ph.step(Controls{}, 100*time.Millisecond)
		if ph.desktop.calls != 1 {
			t.Fatalf("ProbePageOnce expected 1 probe, got %d", ph.desktop.calls)
		}
		// Over the next 2.5 seconds: 0 additional captures.
		for range 25 {
			if dec := ph.step(Controls{}, 100*time.Millisecond); len(dec.Prompts) != 0 {
				t.Fatalf("missed one-shot probe emitted prompts: %+v", dec.Prompts)
			}
		}
		if ph.desktop.calls != 1 {
			t.Fatalf("missed one-shot probe continued polling: calls=%d want 1", ph.desktop.calls)
		}

		// When backpack actually opens, the single delayed probe confirms it and exposes prompts.
		ph2 := newHarness(t, backpackPixels(0, true, 0, 1))
		ph2.desktop.window.CursorVisible = false
		ph2.nav.ProbePageOnce("backpack", ph2.now)
		ph2.step(Controls{}, 100*time.Millisecond)
		if ph2.desktop.calls != 0 {
			t.Fatalf("ProbePageOnce sampled while cursor hidden: calls=%d", ph2.desktop.calls)
		}
		ph2.desktop.window.CursorVisible = true
		dec := ph2.step(Controls{}, 100*time.Millisecond)
		if ph2.desktop.calls != 1 || len(dec.Prompts) != 2 {
			t.Fatalf("ProbePageOnce on backpack = (calls=%d prompts=%+v), want (1, 2 prompts)", ph2.desktop.calls, dec.Prompts)
		}
	})
}
