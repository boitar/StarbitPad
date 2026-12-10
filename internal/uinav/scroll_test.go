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
	cases := []struct {
		name      string
		axis      float64
		minUnits  int
		maxUnits  int
	}{
		{"gentle-edge", 0.28, 110, 160},
		{"light-push", 0.5, 190, 240},
		{"full-up", 1.0, 620, 720},
		{"full-down", -1.0, 620, 720},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var wheel WheelAccumulator
			now := time.Unix(1, 0)
			totalAbs := 0
			pulses := 0
			for range 251 { // 1.0s at 4ms ticks
				if delta := wheel.Step(tc.axis, now); delta != 0 {
					absDelta := delta
					if absDelta < 0 {
						absDelta = -absDelta
					}
					if absDelta != wheelSubDetent || absDelta > 30 || absDelta == 120 || float64(delta)*tc.axis <= 0 {
						t.Fatalf("axis=%v emitted invalid delta=%d (want smooth sub-detent ±%d)", tc.axis, delta, wheelSubDetent)
					}
					totalAbs += absDelta
					pulses++
				}
				now = now.Add(4 * time.Millisecond)
			}
			if pulses == 0 || totalAbs < tc.minUnits || totalAbs > tc.maxUnits {
				t.Fatalf("axis=%v: 1s total=%d units (%d pulses), want [%d..%d]", tc.axis, totalAbs, pulses, tc.minUnits, tc.maxUnits)
			}
			// Reversal immediately zeroes accumulator (zero overshoot / zero stale momentum).
			if delta := wheel.Step(-tc.axis, now); delta != 0 {
				t.Fatalf("direction reversal emitted prior momentum %d", delta)
			}
			if wheel.units != 0 {
				t.Fatalf("direction reversal kept residual units=%v", wheel.units)
			}
			// Centering immediately zeroes accumulator.
			if delta := wheel.Step(0, now.Add(4*time.Millisecond)); delta != 0 || wheel.units != 0 || wheel.dir != 0 {
				t.Fatalf("centered stick kept state: delta=%d state=%+v", delta, wheel)
			}
			// Idle gap starts cleanly without emitting a burst.
			if delta := wheel.Step(tc.axis, now.Add(time.Hour)); delta != 0 {
				t.Fatalf("idle gap emitted delta %d", delta)
			}
			// Even a 50ms frame hitch at full tilt emits at most one smooth sub-detent (<= 30).
			if delta := wheel.Step(tc.axis, now.Add(time.Hour+50*time.Millisecond)); delta != 0 {
				absDelta := delta
				if absDelta < 0 {
					absDelta = -absDelta
				}
				if absDelta > 30 {
					t.Fatalf("frame hitch emitted oversized delta=%d", delta)
				}
			}
		})
	}
}
