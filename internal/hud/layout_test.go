package hud

import (
	"math"
	"testing"
)

func TestDockDPIAndNegativeOrigin(t *testing.T) {
	x, y, w, h := Dock(-1920, 0, 0, 1040, 640, 280, 144, "bottom-right")
	if x != -1002 || y != 578 || w != 960 || h != 420 {
		t.Fatalf("bounds: %d %d %d %d", x, y, w, h)
	}
	x, y, w, h = Dock(0, 0, 400, 300, 640, 280, 96, "bottom-center")
	if x != 0 || y != 0 || w != 400 || h != 280 {
		t.Fatalf("clamped bounds: %d %d %d %d", x, y, w, h)
	}
}

func TestOpacityAlphaByteClampsSafely(t *testing.T) {
	if got := OpacityAlphaByte(0.76); got != 194 {
		t.Fatalf("OpacityAlphaByte(0.76) = %d, want 194", got)
	}
	if got := OpacityAlphaByte(0); got != 194 {
		t.Fatalf("OpacityAlphaByte(0) = %d, want default 194", got)
	}
	if got := OpacityAlphaByte(math.NaN()); got != 194 {
		t.Fatalf("OpacityAlphaByte(NaN) = %d, want default 194", got)
	}
	if got := OpacityAlphaByte(0.1); got != 89 {
		t.Fatalf("OpacityAlphaByte(0.1) = %d, want 89 (0.35)", got)
	}
	if got := OpacityAlphaByte(1.5); got != 255 {
		t.Fatalf("OpacityAlphaByte(1.5) = %d, want 255", got)
	}
}
