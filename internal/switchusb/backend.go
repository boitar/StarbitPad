package switchusb

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"example.com/petit-planet-suite/internal/model"
)

const inputStateMaxAge = 250 * time.Millisecond

type stateEntry struct {
	state    model.GamepadState
	received time.Time
}

type Backend struct {
	mu      sync.RWMutex
	devices map[string]model.Device
	states  map[string]stateEntry
	err     string
	closed  bool
	cancel  context.CancelFunc
	done    chan struct{}
	close   sync.Once
}

func newBackend(cancel context.CancelFunc) *Backend {
	return &Backend{
		devices: make(map[string]model.Device),
		states:  make(map[string]stateEntry),
		cancel:  cancel,
		done:    make(chan struct{}),
	}
}

func (b *Backend) Devices() []model.Device {
	b.mu.RLock()
	devices := make([]model.Device, 0, len(b.devices))
	for _, device := range b.devices {
		devices = append(devices, device)
	}
	b.mu.RUnlock()
	sort.Slice(devices, func(i, j int) bool { return devices[i].ID < devices[j].ID })
	return devices
}

func (b *Backend) Read(id string) (model.GamepadState, bool) {
	if !strings.HasPrefix(id, "switch2-usb:") {
		return model.GamepadState{}, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return model.GamepadState{}, false
	}
	entry, ok := b.states[id]
	if !ok {
		return model.GamepadState{}, false
	}
	if time.Since(entry.received) > inputStateMaxAge {
		delete(b.states, id)
		return model.GamepadState{}, false
	}
	return cloneState(entry.state), true
}

func (b *Backend) Close() error {
	b.close.Do(func() {
		b.mu.Lock()
		b.closed = true
		b.mu.Unlock()
		b.cancel()
		<-b.done
		b.mu.Lock()
		clear(b.devices)
		clear(b.states)
		b.mu.Unlock()
	})
	return nil
}

func (b *Backend) Error() string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.err
}

func (b *Backend) publishDevice(device model.Device) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.devices[device.ID] = device
	delete(b.states, device.ID)
}

func (b *Backend) publishState(state model.GamepadState) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	if _, exists := b.devices[state.ID]; !exists {
		return
	}
	b.states[state.ID] = stateEntry{state: cloneState(state), received: time.Now()}
}

func (b *Backend) removeDevice(id string) {
	b.mu.Lock()
	delete(b.devices, id)
	delete(b.states, id)
	b.mu.Unlock()
}

func (b *Backend) setError(err error) {
	if err == nil {
		return
	}
	b.mu.Lock()
	if !b.closed {
		b.err = err.Error()
	}
	b.mu.Unlock()
}

func (b *Backend) clearError() {
	b.mu.Lock()
	if !b.closed {
		b.err = ""
	}
	b.mu.Unlock()
}

func cloneState(state model.GamepadState) model.GamepadState {
	if state.Buttons != nil {
		buttons := make(map[string]bool, len(state.Buttons))
		for name, pressed := range state.Buttons {
			buttons[name] = pressed
		}
		state.Buttons = buttons
	}
	return state
}
