package uinav

import (
	"math"
	"testing"
	"time"
)

func TestWheelDeadzoneAndInputSanitizing(t *testing.T) {
	var wheel WheelAccumulator
	now := time.Unix(1, 0)
	for _, axis := range []float64{0, 0.24, -0.24, math.NaN(), math.Inf(1)} {
		for range 100 {
			now = now.Add(4 * time.Millisecond)
			if delta := wheel.Step(axis, now); delta != 0 {
				t.Fatalf("axis=%v emitted delta=%d", axis, delta)
			}
		}
	}
}

func TestWheelIntegrationAndFrequency(t *testing.T) {
	for _, axis := range []float64{1, -1, 0.5} {
		var wheel WheelAccumulator
		now := time.Unix(1, 0)
		var last time.Time
		detents := 0
		for range 251 {
			if delta := wheel.Step(axis, now); delta != 0 {
				if (delta != 120 && delta != -120) || float64(delta)*axis <= 0 {
					t.Fatalf("axis=%v emitted invalid delta=%d", axis, delta)
				}
				if !last.IsZero() && now.Sub(last) < 80*time.Millisecond {
					t.Fatalf("wheel interval %v exceeds speed limit", now.Sub(last))
				}
				last = now
				detents++
			}
			now = now.Add(4 * time.Millisecond)
		}
		want := 11
		if axis == 0.5 {
			want = 3
		}
		if detents != want {
			t.Fatalf("axis=%v: got %d detents, want %d", axis, detents, want)
		}
		if delta := wheel.Step(-axis, now); delta != 0 {
			t.Fatalf("direction reversal emitted prior momentum %d", delta)
		}
		if delta := wheel.Step(0, now.Add(4*time.Millisecond)); delta != 0 {
			t.Fatalf("centered stick emitted delta %d", delta)
		}
		if delta := wheel.Step(axis, now.Add(time.Hour)); delta != 0 {
			t.Fatalf("idle gap emitted delta %d", delta)
		}
	}
}
