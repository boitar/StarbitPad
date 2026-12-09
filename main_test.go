package main

import (
	"testing"

	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/model"
)

func TestSnapshotOwnsMutableData(t *testing.T) {
	c := &Controller{
		settings: config.Defaults(),
		state: model.Snapshot{
			Devices: []model.Device{{ID: "sdl:1"}},
			Gamepad: model.GamepadState{Buttons: map[string]bool{"south": true}},
		},
	}
	s := c.Snapshot()
	s.Settings.Layers["base"]["south"] = model.Action{Key: "Q", Mode: "hold"}
	s.Gamepad.Buttons["south"] = false
	s.Devices[0].ID = "other"
	now := c.Snapshot()
	if got := now.Settings.Layers["base"]["south"].Key; got != "SPACE" {
		t.Errorf("snapshot changed live mapping to %q", got)
	}
	if !now.Gamepad.Buttons["south"] || now.Devices[0].ID != "sdl:1" {
		t.Errorf("snapshot changed live device state: %+v", now)
	}
}

func TestDeviceSelectionFollowsHotplug(t *testing.T) {
	devices := []model.Device{{ID: "sdl:1"}, {ID: "switch2-ble"}}
	for _, tt := range []struct {
		selected string
		devices  []model.Device
		want     string
	}{
		{"switch2-ble", devices, "switch2-ble"},
		{"switch2-ble", devices[:1], "sdl:1"},
		{"", devices, "sdl:1"},
		{"sdl:1", nil, ""},
	} {
		if got := chooseDevice(tt.selected, tt.devices); got != tt.want {
			t.Errorf("chooseDevice(%q,%v) = %q, want %q", tt.selected, tt.devices, got, tt.want)
		}
	}
}
