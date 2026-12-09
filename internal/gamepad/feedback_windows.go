//go:build windows

package gamepad

import (
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var setXInputFeedback = windows.NewLazySystemDLL("xinput1_4.dll").NewProc("XInputSetState")

// Feedback sends an optional, bounded haptic pulse. XInput doesn't accept a
// duration, so the controller loop explicitly turns it off when the pulse ends.
func (b *Backend) Feedback(id string, duration time.Duration) bool {
	r, ok := b.call(func(s *sdlRuntime) any {
		var low, high uint16
		if duration > 0 {
			low, high = 0x2600, 0x1300
		}
		switch {
		case strings.HasPrefix(id, "sdl:"):
			deviceID, err := parseDeviceID(strings.TrimPrefix(id, "sdl:"))
			if err != nil || s.dll == nil || s.gamepads[deviceID] == 0 {
				return false
			}
			procedure := s.dll.NewProc("SDL_RumbleGamepad")
			if procedure.Find() != nil {
				return false
			}
			result, _, _ := procedure.Call(s.gamepads[deviceID], uintptr(low), uintptr(high), uintptr(duration/time.Millisecond))
			return result != 0
		case strings.HasPrefix(id, "xinput:"):
			slot, err := parseDeviceID(strings.TrimPrefix(id, "xinput:"))
			if err != nil || slot > 3 {
				return false
			}
			if setXInputFeedback.Find() != nil {
				return false
			}
			motors := [2]uint16{low, high}
			result, _, _ := setXInputFeedback.Call(uintptr(slot), uintptr(unsafe.Pointer(&motors)))
			runtime.KeepAlive(&motors)
			return result == 0
		}
		return false
	})
	return ok && r.(bool)
}
