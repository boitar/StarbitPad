package hud

import "testing"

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
