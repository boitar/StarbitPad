package hud

import "testing"

func TestBadgeLabelMatchesControllerFamilies(t *testing.T) {
	cases := []struct {
		ecosystem string
		want      [3]string
	}{
		{"xbox", [3]string{"X", "Y", "LT"}},
		{"", [3]string{"X", "Y", "LT"}},
		{"ps5", [3]string{"□", "△", "L2"}},
		{"switch1", [3]string{"Y", "X", "ZL"}},
		{"switch2", [3]string{"Y", "X", "ZL"}},
	}
	for _, tc := range cases {
		for slot, want := range tc.want {
			if got := BadgeLabel(tc.ecosystem, slot); got != want {
				t.Errorf("BadgeLabel(%q, %d) = %q, want %q", tc.ecosystem, slot, got, want)
			}
		}
		if got := BadgeLabel(tc.ecosystem, 3); got != "" {
			t.Errorf("BadgeLabel(%q, 3) = %q, want empty", tc.ecosystem, got)
		}
	}
}

func TestRenderBadgesProducesCrispPremultipliedSurface(t *testing.T) {
	if _, ok := RenderBadges(nil); ok {
		t.Fatal("empty items rendered a surface")
	}
	items := []BadgeItem{
		{Slot: 0, Label: "X", X: 1244, Y: 712, Scale: 1.0},
		{Slot: 1, Label: "Y", X: 1250, Y: 798, Scale: 1.0},
		{Slot: 2, Label: "LT", X: 1267, Y: 881, Scale: 1.0},
	}
	surface, ok := RenderBadges(items)
	if !ok {
		t.Fatal("RenderBadges returned false for 3 valid items")
	}
	if surface.X != 1244 || surface.Width <= 0 || surface.Height <= 0 || len(surface.Pixels) != surface.Width*surface.Height*4 {
		t.Fatalf("invalid surface geometry: x=%d y=%d %dx%d len=%d", surface.X, surface.Y, surface.Width, surface.Height, len(surface.Pixels))
	}
	// Ensure badge right edge stays strictly left of backpack grid (1384 - 50 = 1334 at 1080p).
	if surface.X+surface.Width >= 1334 {
		t.Fatalf("badge right edge %d intrudes on backpack item grid (>=1334)", surface.X+surface.Width)
	}
	// Verify notched top-left corner of first badge is transparent while interior has opaque pixels.
	if surface.Pixels[3] != 0 {
		t.Fatalf("notched corner alpha = %d, want 0", surface.Pixels[3])
	}
	opaqueCount := 0
	for i := 3; i < len(surface.Pixels); i += 4 {
		if surface.Pixels[i] == 255 {
			opaqueCount++
		}
	}
	if opaqueCount < 100 {
		t.Fatalf("opaque pixel count = %d, expected crisp filled keycaps", opaqueCount)
	}
	// Verify PS5 & Switch glyphs render cleanly too.
	for _, eco := range []string{"ps5", "switch2"} {
		s, ok := RenderBadges([]BadgeItem{
			{Slot: 0, Label: BadgeLabel(eco, 0), X: 1244, Y: 712, Scale: 1.0},
			{Slot: 1, Label: BadgeLabel(eco, 1), X: 1250, Y: 798, Scale: 1.0},
			{Slot: 2, Label: BadgeLabel(eco, 2), X: 1267, Y: 881, Scale: 1.0},
		})
		if !ok || s.Width <= 0 || s.Height <= 0 {
			t.Fatalf("RenderBadges(%s) failed: ok=%v %dx%d", eco, ok, s.Width, s.Height)
		}
	}
}
