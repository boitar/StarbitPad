package uinav

import (
	"math"
	"time"
)

const (
	wheelDeadzone = 0.24
	wheelRate     = 12
	wheelDelta    = 120
)

type WheelAccumulator struct {
	at       time.Time
	velocity float64
	fraction float64
}

func wheelAxis(axis float64) bool {
	return !math.IsNaN(axis) && !math.IsInf(axis, 0) && math.Abs(axis) > wheelDeadzone
}

func (w *WheelAccumulator) Step(axis float64, now time.Time) int {
	if !wheelAxis(axis) {
		*w = WheelAccumulator{}
		return 0
	}
	if w.at.IsZero() || now.Before(w.at) {
		*w = WheelAccumulator{at: now}
		return 0
	}
	dt := min(now.Sub(w.at), 50*time.Millisecond).Seconds()
	w.at = now
	target := math.Copysign((min(math.Abs(axis), 1)-wheelDeadzone)/(1-wheelDeadzone)*wheelRate, axis)
	if w.velocity*target < 0 {
		w.velocity, w.fraction = 0, 0
	}
	w.velocity += (target - w.velocity) * (1 - math.Exp(-dt/0.035))
	w.fraction += w.velocity * dt
	detents := math.Trunc(w.fraction)
	w.fraction -= detents
	return int(detents) * wheelDelta
}
