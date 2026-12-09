package sound

import (
	"testing"
	"time"
)

func TestConnectionTransitionsDebounceAndPlayOnce(t *testing.T) {
	tracker := &ConnectionTracker{}
	start := time.Unix(1, 0)
	if event := tracker.Update(false, start); event != "" {
		t.Fatalf("initial disconnect played %q", event)
	}
	if event := tracker.Update(true, start.Add(time.Millisecond)); event != "" {
		t.Fatalf("unsettled connection played %q", event)
	}
	if event := tracker.Update(false, start.Add(30*time.Millisecond)); event != "" {
		t.Fatalf("connection jitter played %q", event)
	}
	if event := tracker.Update(true, start.Add(60*time.Millisecond)); event != "" {
		t.Fatalf("reconnecting pad played %q before settling", event)
	}
	if event := tracker.Update(true, start.Add(179*time.Millisecond)); event != "" {
		t.Fatalf("early connection played %q", event)
	}
	if event := tracker.Update(true, start.Add(180*time.Millisecond)); event != Connect {
		t.Fatalf("settled connection played %q", event)
	}
	if event := tracker.Update(true, start.Add(time.Second)); event != "" {
		t.Fatalf("steady connection replayed %q", event)
	}
	if event := tracker.Update(false, start.Add(2*time.Second)); event != "" {
		t.Fatalf("unsettled disconnect played %q", event)
	}
	if event := tracker.Update(false, start.Add(2*time.Second+ConnectionDebounce)); event != Disconnect {
		t.Fatalf("settled disconnect played %q", event)
	}
}

func TestMappingTransitionsAndMute(t *testing.T) {
	if MappingChange(true, true) != "" || MappingChange(false, false) != "" {
		t.Fatal("same-state mapping update produced audio")
	}
	if MappingChange(false, true) != MappingOn || MappingChange(true, false) != MappingOff {
		t.Fatal("mapping transition audio did not match direction")
	}
}
