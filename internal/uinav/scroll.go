package uinav

import (
	"math"
	"time"
)

const (
	wheelDeadzone  = 0.24
	wheelMinSpeed  = 120.0
	wheelMaxSpeed  = 660.0
	wheelSubDetent = 24
)

type WheelAccumulator struct {
	at    time.Time
	dir   int
	units float64
}

func wheelAxis(axis float64) bool {
	return !math.IsNaN(axis) && !math.IsInf(axis, 0) && math.Abs(axis) > wheelDeadzone
}

func (w *WheelAccumulator) Step(axis float64, now time.Time) int {
	if !wheelAxis(axis) {
		*w = WheelAccumulator{}
		return 0
	}
	dir := 1
	if axis < 0 {
		dir = -1
	}
	if w.at.IsZero() || now.Before(w.at) || w.dir != dir {
		*w = WheelAccumulator{at: now, dir: dir}
		return 0
	}
	dt := min(now.Sub(w.at), 50*time.Millisecond).Seconds()
	w.at = now
	mag := (min(math.Abs(axis), 1) - wheelDeadzone) / (1 - wheelDeadzone)
	speed := wheelMinSpeed + (wheelMaxSpeed-wheelMinSpeed)*(0.25*mag+0.75*mag*mag)
	w.units += speed * dt
	if w.units < wheelSubDetent {
		return 0
	}
	w.units -= wheelSubDetent
	if w.units >= wheelSubDetent {
		w.units = math.Mod(w.units, wheelSubDetent)
	}
	return dir * wheelSubDetent
}
