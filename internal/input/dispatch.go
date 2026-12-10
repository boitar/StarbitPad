package input

import (
	"errors"
	"sort"
	"sync"
	"sync/atomic"

	"example.com/petit-planet-suite/internal/config"
)

type ActionEvent struct {
	Action string
	Down   bool
}

type Sink interface {
	SendAction(action string, down bool) error
	MoveMouse(dx, dy int) error
	SendWheel(delta int) error
}

type Frame struct {
	Actions []ActionEvent
	MouseX  int
	MouseY  int
	Wheels  []int
}

func sameProcessID(foreground, current uint32) bool {
	return foreground != 0 && current != 0 && foreground == current
}

type Dispatcher struct {
	mu                sync.Mutex
	sink              Sink
	held              map[string]bool
	pending           map[string]bool
	syntheticLeftHeld bool
	syntheticLeftDown atomic.Int32
}

func isLeftMouseAction(action string) bool {
	return config.CanonicalAction(action) == "MOUSE_LEFT"
}

// SyntheticMouseDown reports whether this dispatcher currently has a synthetic
// Tap("MOUSE_LEFT") injection in flight between LEFTDOWN and LEFTUP.
func (d *Dispatcher) SyntheticMouseDown() bool {
	return d.syntheticLeftDown.Load() > 0
}

const maxFlushRetries = 8

func NewDispatcher(sink Sink) *Dispatcher {
	return &Dispatcher{sink: sink, held: make(map[string]bool), pending: make(map[string]bool)}
}

func (d *Dispatcher) Send(events []ActionEvent) error { return d.Apply(Frame{Actions: events}) }

func (d *Dispatcher) Tap(action string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.held[action] {
		return nil
	}
	if d.sink == nil {
		return errors.New("input action sender is unavailable")
	}
	isLeft := isLeftMouseAction(action)
	if isLeft {
		d.syntheticLeftDown.Add(1)
	}
	if err := d.sink.SendAction(action, true); err != nil {
		if isLeft {
			d.syntheticLeftDown.Add(-1)
		}
		return err
	}
	d.held[action] = true
	if isLeft {
		d.syntheticLeftHeld = true
	}
	return d.apply(action, false)
}

func (d *Dispatcher) Apply(frame Frame) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var failures []error
	// Process this frame's transitions before retrying actions so a release in
	// the current frame cancels a failed press before it can be retried. Flush
	// is the focus-loss boundary that drops any remaining pending presses.
	// Motion and wheel input is best effort and is never queued.
	for _, event := range frame.Actions {
		if event.Action == "" {
			failures = append(failures, errors.New("empty input action"))
			continue
		}
		if d.held[event.Action] == event.Down {
			delete(d.pending, event.Action)
			if event.Down && d.syntheticLeftHeld && isLeftMouseAction(event.Action) {
				d.syntheticLeftHeld = false
				d.syntheticLeftDown.Add(-1)
			}
		} else {
			d.pending[event.Action] = event.Down
		}
	}
	failures = append(failures, d.applyActions()...)
	if frame.MouseX != 0 || frame.MouseY != 0 {
		if d.sink == nil {
			failures = append(failures, errors.New("mouse input sink is unavailable"))
		} else if err := d.sink.MoveMouse(frame.MouseX, frame.MouseY); err != nil {
			// A motion delta has no safe retry semantics.  Drop it on error.
			failures = append(failures, err)
		}
	}
	for _, delta := range frame.Wheels {
		if delta == 0 {
			continue
		}
		if d.sink == nil {
			failures = append(failures, errors.New("mouse input sink is unavailable"))
		} else if err := d.sink.SendWheel(delta); err != nil {
			// Wheel pulses are also transient; do not grow an unbounded retry queue.
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (d *Dispatcher) Retry() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return errors.Join(d.retryReleases()...)
}

func (d *Dispatcher) Flush() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	// A flush is the focus-loss/disconnect boundary.  Discard every pending
	// press and every transient mouse event.  Only actions that were actually
	// pressed successfully may need a release retry.
	for action, down := range d.pending {
		if down || !d.held[action] {
			delete(d.pending, action)
		}
	}
	for action := range d.held {
		d.pending[action] = false
	}
	return errors.Join(d.retryReleases()...)
}

// FlushWithRetries drops pending presses and transient pointer input, then
// retries held-action releases up to retries additional times. The retry
// count is capped so shutdown can never loop indefinitely.
func (d *Dispatcher) FlushWithRetries(retries int) error {
	if retries < 0 {
		retries = 0
	}
	if retries > maxFlushRetries {
		retries = maxFlushRetries
	}
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		lastErr = d.Flush()
		if len(d.Held()) == 0 {
			return nil
		}
	}
	if lastErr == nil {
		return errors.New("one or more input releases remain pending after bounded retries")
	}
	return lastErr
}

func (d *Dispatcher) applyActions() []error {
	var failures []error
	releaseFailed := false
	for _, action := range d.sortedPending() {
		if d.pending[action] && releaseFailed {
			// Do not add more held inputs while a release is still outstanding.
			continue
		}
		if err := d.apply(action, d.pending[action]); err != nil {
			failures = append(failures, err)
			if !d.pending[action] {
				releaseFailed = true
			}
		}
	}
	return failures
}

func (d *Dispatcher) retryReleases() []error {
	var failures []error
	for _, action := range d.sortedReleases() {
		if err := d.apply(action, false); err != nil {
			failures = append(failures, err)
		}
	}
	return failures
}

func (d *Dispatcher) Held() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	keys := make([]string, 0, len(d.held))
	for action := range d.held {
		keys = append(keys, action)
	}
	sort.Strings(keys)
	return keys
}

func (d *Dispatcher) apply(action string, down bool) error {
	if d.held[action] == down {
		delete(d.pending, action)
		return nil
	}
	if !down && !d.held[action] {
		delete(d.pending, action)
		return nil
	}
	if d.sink == nil {
		return errors.New("input action sender is unavailable")
	}
	if err := d.sink.SendAction(action, down); err != nil {
		// Active Apply retries failed transitions. Flush drops failed presses
		// and keeps only failed releases, so focus loss cannot replay a press.
		d.pending[action] = down
		return err
	}
	if down {
		d.held[action] = true
	} else {
		delete(d.held, action)
		if d.syntheticLeftHeld && isLeftMouseAction(action) {
			d.syntheticLeftHeld = false
			d.syntheticLeftDown.Add(-1)
		}
	}
	delete(d.pending, action)
	return nil
}

func (d *Dispatcher) sortedPending() []string {
	actions := make([]string, 0, len(d.pending))
	for action := range d.pending {
		actions = append(actions, action)
	}
	sort.Strings(actions)
	sort.SliceStable(actions, func(i, j int) bool {
		if d.pending[actions[i]] != d.pending[actions[j]] {
			return !d.pending[actions[i]]
		}
		return actions[i] < actions[j]
	})
	return actions
}

func (d *Dispatcher) sortedReleases() []string {
	actions := make([]string, 0, len(d.pending))
	for action, down := range d.pending {
		if !down && d.held[action] {
			actions = append(actions, action)
		}
	}
	sort.Strings(actions)
	return actions
}
