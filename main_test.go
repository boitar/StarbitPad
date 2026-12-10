package main

import (
	"os"
	"path/filepath"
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

func TestPreviewSettingsAppliesDerivedCameraValuesWithoutSaving(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := &Controller{settings: config.Defaults(), configPath: path}
	next := config.Defaults()
	next.CameraLevel = 10
	next.CursorLevel = 10
	next.CameraMode = "linear"
	next.QuickMenu.Opacity = 0.58
	if err := c.PreviewSettings(next); err != nil {
		t.Fatal(err)
	}
	got := c.Snapshot().Settings
	if got.CameraSensitivity != 11000 || got.CursorSpeed != 5500 || got.ResponseCurve != 1 || got.QuickMenu.Opacity != 0.58 {
		t.Fatalf("preview settings did not reach the engine immediately: %+v", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("preview unexpectedly wrote persistent settings: %v", err)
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
