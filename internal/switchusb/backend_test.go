package switchusb

import (
	"context"
	"testing"
	"time"

	"example.com/petit-planet-suite/internal/model"
)

func TestBackendClearsStaleRemovedAndClosedState(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	backend := newBackend(cancel)
	close(backend.done)
	id := "switch2-usb:test"
	backend.publishDevice(model.Device{ID: id, Name: "controller"})
	backend.publishState(model.GamepadState{ID: id, Buttons: map[string]bool{"south": true}})
	if state, ok := backend.Read(id); !ok || !state.Buttons["south"] {
		t.Fatal("fresh state was not returned")
	}

	backend.mu.Lock()
	entry := backend.states[id]
	entry.received = time.Now().Add(-inputStateMaxAge - time.Millisecond)
	backend.states[id] = entry
	backend.mu.Unlock()
	if _, ok := backend.Read(id); ok {
		t.Fatal("stale state was returned")
	}
	if _, ok := backend.states[id]; ok {
		t.Fatal("stale state was not cleared")
	}

	backend.publishState(model.GamepadState{ID: id, Buttons: map[string]bool{"south": true}})
	backend.removeDevice(id)
	if _, ok := backend.Read(id); ok {
		t.Fatal("removed device state was returned")
	}

	backend.publishDevice(model.Device{ID: id, Name: "controller"})
	backend.publishState(model.GamepadState{ID: id, Buttons: map[string]bool{"south": true}})
	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
	if devices := backend.Devices(); len(devices) != 0 {
		t.Fatalf("devices after close = %v, want empty", devices)
	}
	if _, ok := backend.Read(id); ok {
		t.Fatal("state was returned after close")
	}
}
