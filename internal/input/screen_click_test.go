package input

import (
	"errors"
	"example.com/petit-planet-suite/internal/model"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRelativeTargetScalesAndClipsToClient(t *testing.T) {
	for _, test := range []struct {
		name   string
		area   ClientArea
		rx, ry float64
		x, y   int
	}{
		{"1080p", ClientArea{X: 17, Y: 29, Width: 1920, Height: 1080}, .5, .5, 977, 569},
		{"2K", ClientArea{X: -2560, Y: 120, Width: 2560, Height: 1440}, .25, .75, -1920, 1200},
		{"4K", ClientArea{X: 40, Y: -1440, Width: 3840, Height: 2160}, .9, .1, 3496, -1224},
		{"right edge", ClientArea{X: 12, Y: 24, Width: 800, Height: 600}, 1, 1, 811, 623},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotX, gotY, err := RelativeTarget(test.area, model.ScreenPoint{RX: test.rx, RY: test.ry, Calibrated: true})
			if err != nil || gotX != test.x || gotY != test.y {
				t.Fatalf("got (%d,%d), %v, want (%d,%d)", gotX, gotY, err, test.x, test.y)
			}
		})
	}
	if _, _, err := RelativeTarget(ClientArea{Width: 100, Height: 100}, model.ScreenPoint{}); !errors.Is(err, ErrUncalibrated) {
		t.Fatalf("uncalibrated target was accepted: %v", err)
	}
}

func TestCalibrationRequiresCursorInsideClient(t *testing.T) {
	area := ClientArea{X: 100, Y: 200, Width: 800, Height: 600}
	point, err := Calibrate(area, 500, 500)
	if err != nil || !point.Calibrated || point.RX != .5 || point.RY != .5 {
		t.Fatalf("unexpected calibration: %+v %v", point, err)
	}
	for _, cursor := range [][2]int{{99, 300}, {900, 500}, {500, 199}, {500, 800}} {
		if _, err := Calibrate(area, cursor[0], cursor[1]); err == nil {
			t.Errorf("out-of-window cursor %v was accepted", cursor)
		}
	}
}

type fakeScreenIO struct {
	area          ClientArea
	cursorVisible bool
	alt           bool
	moved         [2]int
	actions       []string
	windows       []ClientArea
}

func (f *fakeScreenIO) ForegroundClient() (ClientArea, error) {
	if len(f.windows) > 0 {
		area := f.windows[0]
		f.windows = f.windows[1:]
		return area, nil
	}
	return f.area, nil
}
func (*fakeScreenIO) CursorPosition() (int, int, error) { return 0, 0, nil }
func (f *fakeScreenIO) CursorShown() (bool, error)      { return f.cursorVisible, nil }
func (f *fakeScreenIO) AltHeld() bool                   { return f.alt }
func (f *fakeScreenIO) MoveTo(x, y int) error           { f.moved = [2]int{x, y}; return nil }
func (f *fakeScreenIO) Action(action string, down bool) error {
	f.actions = append(f.actions, action+map[bool]string{true: "+", false: "-"}[down])
	return nil
}

func TestScreenClickUsesTimedClickAndAlwaysReleasesAlt(t *testing.T) {
	area := ClientArea{Window: 1, X: 20, Y: 30, Width: 200, Height: 100}
	io := &fakeScreenIO{area: area}
	var waits []time.Duration
	err := ExecuteScreenClick(model.ScreenPoint{RX: .5, RY: .25, Calibrated: true}, io, func(d time.Duration) { waits = append(waits, d) })
	if err != nil {
		t.Fatal(err)
	}
	if io.moved != [2]int{120, 55} || !reflect.DeepEqual(io.actions, []string{"LALT+", "MOUSE_LEFT+", "MOUSE_LEFT-", "LALT-"}) {
		t.Fatalf("unsafe click sequence: target=%v actions=%v", io.moved, io.actions)
	}
	if !reflect.DeepEqual(waits, []time.Duration{45 * time.Millisecond, 35 * time.Millisecond, 30 * time.Millisecond, 35 * time.Millisecond}) {
		t.Fatalf("unexpected waits: %v", waits)
	}
}

func TestScreenClickSkipsAltAndCancelsOnFocusChange(t *testing.T) {
	area := ClientArea{Window: 1, X: 0, Y: 0, Width: 200, Height: 100}
	io := &fakeScreenIO{area: area, cursorVisible: true, alt: true}
	if err := ExecuteScreenClick(model.ScreenPoint{RX: .5, RY: .5, Calibrated: true}, io, func(time.Duration) {}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(io.actions, []string{"MOUSE_LEFT+", "MOUSE_LEFT-"}) {
		t.Fatalf("visible cursor changed Alt: %v", io.actions)
	}
	changedWindow := &fakeScreenIO{area: area, cursorVisible: false, windows: []ClientArea{area, {Window: 2, X: 0, Y: 0, Width: 200, Height: 100}}}
	err := ExecuteScreenClick(model.ScreenPoint{RX: .5, RY: .5, Calibrated: true}, changedWindow, func(time.Duration) {})
	if err == nil || !strings.Contains(err.Error(), "窗口已切换") || !reflect.DeepEqual(changedWindow.actions, []string{"LALT+", "LALT-"}) {
		t.Fatalf("focus change did not cancel and release Alt: err=%v actions=%v", err, changedWindow.actions)
	}
}

func TestScreenClickRejectsTargetOutsideGameProcess(t *testing.T) {
	if isTargetExecutable(filepath.Join(`C:\games`, "PetitPlanet.exe")) == false || isTargetExecutable("notepad.exe") {
		t.Fatal("unexpected target process matching")
	}
}
