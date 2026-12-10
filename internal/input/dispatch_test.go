package input

import (
	"errors"
	"reflect"
	"testing"
)

type actionAttempt struct {
	action string
	down   bool
}

type fakeSink struct {
	actions   []actionAttempt
	moves     [][2]int
	wheels    []int
	fail      map[actionAttempt]int
	failMoves int
	failWheel int
	onAction  func(action string, down bool)
}

func (s *fakeSink) SendAction(action string, down bool) error {
	if s.onAction != nil {
		s.onAction(action, down)
	}
	attempt := actionAttempt{action: action, down: down}
	s.actions = append(s.actions, attempt)
	if s.fail[attempt] > 0 {
		s.fail[attempt]--
		return errors.New("synthetic action failure")
	}
	return nil
}

func (s *fakeSink) MoveMouse(dx, dy int) error {
	s.moves = append(s.moves, [2]int{dx, dy})
	if s.failMoves > 0 {
		s.failMoves--
		return errors.New("synthetic motion failure")
	}
	return nil
}

func (s *fakeSink) SendWheel(delta int) error {
	s.wheels = append(s.wheels, delta)
	if s.failWheel > 0 {
		s.failWheel--
		return errors.New("synthetic wheel failure")
	}
	return nil
}

func TestTapRetriesReleaseWithoutReplayingPress(t *testing.T) {
	press := actionAttempt{action: "MOUSE_LEFT", down: true}
	release := actionAttempt{action: "MOUSE_LEFT", down: false}
	sink := &fakeSink{fail: map[actionAttempt]int{release: 1}}
	dispatcher := NewDispatcher(sink)
	if err := dispatcher.Tap("MOUSE_LEFT"); err == nil {
		t.Fatal("expected release failure")
	}
	if err := dispatcher.Flush(); err != nil {
		t.Fatalf("flush failed to release tap: %v", err)
	}
	if !reflect.DeepEqual(sink.actions, []actionAttempt{press, release, release}) || len(dispatcher.Held()) != 0 {
		t.Fatalf("unexpected attempts or held action: %v, %v", sink.actions, dispatcher.Held())
	}
}

func TestFailedMotionAndWheelAreDropped(t *testing.T) {
	sink := &fakeSink{failMoves: 1, failWheel: 1}
	dispatcher := NewDispatcher(sink)
	if err := dispatcher.Apply(Frame{MouseX: 4, MouseY: -2, Wheels: []int{120}}); err == nil {
		t.Fatal("expected transient input failure")
	}
	if err := dispatcher.Retry(); err != nil {
		t.Fatalf("retrying with no held releases failed: %v", err)
	}
	if len(sink.moves) != 1 || !reflect.DeepEqual(sink.wheels, []int{120}) {
		t.Fatalf("transient input was replayed: moves=%v wheels=%v", sink.moves, sink.wheels)
	}
}

func TestFlushDropsPendingPressAndRetriesOnlyRelease(t *testing.T) {
	sink := &fakeSink{fail: map[actionAttempt]int{{action: "A", down: true}: 1, {action: "B", down: false}: 1}}
	dispatcher := NewDispatcher(sink)
	if err := dispatcher.Send([]ActionEvent{{Action: "A", Down: true}}); err == nil {
		t.Fatal("expected synthetic press failure")
	}
	if err := dispatcher.Flush(); err != nil {
		t.Fatalf("flush of a never-held key should be clean: %v", err)
	}
	if err := dispatcher.Retry(); err != nil {
		t.Fatalf("retry after discarded press should be clean: %v", err)
	}
	if got := sink.actions; !reflect.DeepEqual(got, []actionAttempt{{action: "A", down: true}}) {
		t.Fatalf("flush replayed pending press: %v", got)
	}

	if err := dispatcher.Send([]ActionEvent{{Action: "B", Down: true}}); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Flush(); err == nil {
		t.Fatal("expected first release failure")
	}
	if got := dispatcher.Held(); !reflect.DeepEqual(got, []string{"B"}) {
		t.Fatalf("failed release was removed from held ledger: %v", got)
	}
	if err := dispatcher.Retry(); err != nil {
		t.Fatalf("release retry failed: %v", err)
	}
	if got := dispatcher.Held(); len(got) != 0 {
		t.Fatalf("successful release left held actions: %v", got)
	}
	want := []actionAttempt{
		{action: "A", down: true},
		{action: "B", down: true},
		{action: "B", down: false},
		{action: "B", down: false},
	}
	if !reflect.DeepEqual(sink.actions, want) {
		t.Fatalf("unexpected action attempts: got %v, want %v", sink.actions, want)
	}
}

func TestCurrentReleaseCancelsFailedPressBeforeRetry(t *testing.T) {
	sink := &fakeSink{fail: map[actionAttempt]int{{action: "A", down: true}: 1}}
	dispatcher := NewDispatcher(sink)
	if err := dispatcher.Send([]ActionEvent{{Action: "A", Down: true}}); err == nil {
		t.Fatal("expected synthetic press failure")
	}
	if err := dispatcher.Send([]ActionEvent{{Action: "A", Down: false}}); err != nil {
		t.Fatalf("release should cancel a never-sent press: %v", err)
	}
	if got := sink.actions; !reflect.DeepEqual(got, []actionAttempt{{action: "A", down: true}}) {
		t.Fatalf("stale press was retried before its release: %v", got)
	}
}

func TestReleaseFailureBlocksNewPressAndRetryDoesNotReplayMotion(t *testing.T) {
	sink := &fakeSink{fail: map[actionAttempt]int{{action: "A", down: false}: 1}}
	dispatcher := NewDispatcher(sink)
	if err := dispatcher.Send([]ActionEvent{{Action: "A", Down: true}}); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Apply(Frame{
		Actions: []ActionEvent{{Action: "A", Down: false}, {Action: "B", Down: true}},
		MouseX:  7,
		Wheels:  []int{120},
	}); err == nil {
		t.Fatal("expected synthetic release failure")
	}
	if len(sink.actions) != 2 || sink.actions[1] != (actionAttempt{action: "A", down: false}) {
		t.Fatalf("new press was sent before outstanding release: %v", sink.actions)
	}
	if err := dispatcher.Retry(); err != nil {
		t.Fatalf("release retry failed: %v", err)
	}
	if err := dispatcher.Apply(Frame{}); err != nil {
		t.Fatalf("pending active press failed: %v", err)
	}
	want := []actionAttempt{
		{action: "A", down: true},
		{action: "A", down: false},
		{action: "A", down: false},
		{action: "B", down: true},
	}
	if !reflect.DeepEqual(sink.actions, want) {
		t.Fatalf("unexpected ordered action attempts: got %v want %v", sink.actions, want)
	}
	if !reflect.DeepEqual(sink.moves, [][2]int{{7, 0}}) || !reflect.DeepEqual(sink.wheels, []int{120}) {
		t.Fatalf("transient input was replayed during action retry: moves=%v wheels=%v", sink.moves, sink.wheels)
	}
}

func TestSameProcessID(t *testing.T) {
	for _, tt := range []struct {
		foreground uint32
		current    uint32
		want       bool
	}{
		{10, 10, true},
		{10, 11, false},
		{0, 10, false},
		{10, 0, false},
	} {
		if got := sameProcessID(tt.foreground, tt.current); got != tt.want {
			t.Errorf("sameProcessID(%d, %d) = %t, want %t", tt.foreground, tt.current, got, tt.want)
		}
	}
}

func TestFlushWithRetriesIsBoundedAndReleasesOnly(t *testing.T) {
	sink := &fakeSink{fail: map[actionAttempt]int{{action: "A", down: false}: 2}}
	dispatcher := NewDispatcher(sink)
	if err := dispatcher.Send([]ActionEvent{{Action: "A", Down: true}}); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Apply(Frame{MouseX: 3, Wheels: []int{120}}); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.FlushWithRetries(1); err == nil {
		t.Fatal("expected error while release remains held after one retry")
	}
	if got := dispatcher.Held(); !reflect.DeepEqual(got, []string{"A"}) {
		t.Fatalf("failed bounded release should remain tracked: %v", got)
	}
	if err := dispatcher.FlushWithRetries(100); err != nil {
		t.Fatalf("bounded release retry did not finish: %v", err)
	}
	if got := dispatcher.Held(); len(got) != 0 {
		t.Fatalf("successful bounded flush left held actions: %v", got)
	}
	if len(sink.moves) != 1 || !reflect.DeepEqual(sink.wheels, []int{120}) {
		t.Fatalf("flush retries replayed transient motion: moves=%v wheels=%v", sink.moves, sink.wheels)
	}
	want := []actionAttempt{
		{action: "A", down: true},
		{action: "A", down: false},
		{action: "A", down: false},
		{action: "A", down: false},
	}
	if !reflect.DeepEqual(sink.actions, want) {
		t.Fatalf("unexpected release retry sequence: got %v want %v", sink.actions, want)
	}
}

func TestDispatcherSyntheticMouseDownLifecycle(t *testing.T) {
	t.Run("normal tap marks synthetic only during LEFTDOWN..LEFTUP", func(t *testing.T) {
		var observed []bool
		sink := &fakeSink{}
		dispatcher := NewDispatcher(sink)
		sink.onAction = func(action string, down bool) {
			observed = append(observed, dispatcher.SyntheticMouseDown())
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("SyntheticMouseDown should start false")
		}
		if err := dispatcher.Tap("MOUSE_LEFT"); err != nil {
			t.Fatalf("Tap(MOUSE_LEFT) failed: %v", err)
		}
		if !reflect.DeepEqual(observed, []bool{true, true}) {
			t.Fatalf("SyntheticMouseDown during Tap = %v, want [true true]", observed)
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("SyntheticMouseDown remained true after completed Tap")
		}
	})

	t.Run("failed press clears immediately and failed release holds until retry", func(t *testing.T) {
		press := actionAttempt{action: "MOUSE_LEFT", down: true}
		release := actionAttempt{action: "MOUSE_LEFT", down: false}
		sink := &fakeSink{fail: map[actionAttempt]int{press: 1, release: 1}}
		dispatcher := NewDispatcher(sink)

		if err := dispatcher.Tap("MOUSE_LEFT"); err == nil {
			t.Fatal("expected press failure")
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("SyntheticMouseDown leaked true after failed press")
		}

		if err := dispatcher.Tap("MOUSE_LEFT"); err == nil {
			t.Fatal("expected release failure")
		}
		if !dispatcher.SyntheticMouseDown() {
			t.Fatal("SyntheticMouseDown should stay true while synthetic LEFTDOWN awaits release")
		}
		if err := dispatcher.Retry(); err != nil {
			t.Fatalf("Retry failed: %v", err)
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("SyntheticMouseDown stayed true after release retry succeeded")
		}
	})

	t.Run("regular Apply MOUSE_LEFT is not synthetic and clears handed-off tap", func(t *testing.T) {
		release := actionAttempt{action: "MOUSE_LEFT", down: false}
		sink := &fakeSink{fail: map[actionAttempt]int{release: 1}}
		dispatcher := NewDispatcher(sink)

		var regularObserved []bool
		sink.onAction = func(action string, down bool) {
			got := dispatcher.SyntheticMouseDown()
			if got {
				t.Errorf("regular Apply(%q, down=%t) had SyntheticMouseDown=true during SendAction", action, down)
			}
			regularObserved = append(regularObserved, got)
		}

		if err := dispatcher.Send([]ActionEvent{{Action: "MOUSE_LEFT", Down: true}}); err != nil {
			t.Fatal(err)
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("regular Apply MOUSE_LEFT must not set SyntheticMouseDown")
		}
		if err := dispatcher.Send([]ActionEvent{{Action: "MOUSE_LEFT", Down: false}}); err == nil {
			t.Fatal("expected first release failure")
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("regular Apply MOUSE_LEFT failed release must not set SyntheticMouseDown")
		}
		if err := dispatcher.Retry(); err != nil {
			t.Fatal(err)
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("regular Apply MOUSE_LEFT retry release must not set SyntheticMouseDown")
		}
		if !reflect.DeepEqual(regularObserved, []bool{false, false, false}) {
			t.Fatalf("SyntheticMouseDown during regular Apply/Retry = %v, want [false false false]", regularObserved)
		}

		// Tap with failed release, then explicit Apply MOUSE_LEFT down hands ownership to user hold.
		sink.onAction = nil
		sink.fail[release] = 1
		if err := dispatcher.Tap("MOUSE_LEFT"); err == nil {
			t.Fatal("expected release failure")
		}
		if !dispatcher.SyntheticMouseDown() {
			t.Fatal("expected SyntheticMouseDown true while tap release pending")
		}
		if err := dispatcher.Send([]ActionEvent{{Action: "MOUSE_LEFT", Down: true}}); err != nil {
			t.Fatal(err)
		}
		if dispatcher.SyntheticMouseDown() {
			t.Fatal("explicit Apply MOUSE_LEFT down should clear SyntheticMouseDown")
		}
		var flushObserved []bool
		sink.onAction = func(action string, down bool) {
			got := dispatcher.SyntheticMouseDown()
			if got {
				t.Errorf("handed-off Flush(%q, down=%t) had SyntheticMouseDown=true during SendAction", action, down)
			}
			flushObserved = append(flushObserved, got)
		}
		if err := dispatcher.Flush(); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(flushObserved, []bool{false}) {
			t.Fatalf("SyntheticMouseDown during handed-off Flush = %v, want [false]", flushObserved)
		}
	})
}
