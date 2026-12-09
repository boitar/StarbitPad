package uinav

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	getWindowPID        = user32.NewProc("GetWindowThreadProcessId")
	getClientRect       = user32.NewProc("GetClientRect")
	clientToScreen      = user32.NewProc("ClientToScreen")
	setThreadDPI        = user32.NewProc("SetThreadDpiAwarenessContext")
	getDPI              = user32.NewProc("GetDpiForWindow")
	isIconic            = user32.NewProc("IsIconic")
	isVisible           = user32.NewProc("IsWindowVisible")
	windowFromPoint     = user32.NewProc("WindowFromPoint")
	getAncestor         = user32.NewProc("GetAncestor")
	getDC               = user32.NewProc("GetDC")
	releaseDC           = user32.NewProc("ReleaseDC")
	createCompatibleDC  = gdi32.NewProc("CreateCompatibleDC")
	deleteDC            = gdi32.NewProc("DeleteDC")
	createBitmap        = gdi32.NewProc("CreateCompatibleBitmap")
	selectObject        = gdi32.NewProc("SelectObject")
	deleteObject        = gdi32.NewProc("DeleteObject")
	bitBlt              = gdi32.NewProc("BitBlt")
	getPixel            = gdi32.NewProc("GetPixel")
	getCursorInfo       = user32.NewProc("GetCursorInfo")
	getAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	setCursorPos        = user32.NewProc("SetCursorPos")
)

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }

type nativeDesktop struct {
	hwnd   uintptr
	pid    uint32
	isGame bool
}

func NewDesktop() Desktop { return &nativeDesktop{} }

func (d *nativeDesktop) Window() Window {
	hwnd := foregroundWindow()
	if hwnd == 0 {
		d.hwnd, d.pid, d.isGame = 0, 0, false
		return Window{}
	}
	pid := windowPID(hwnd)
	if d.hwnd != hwnd || d.pid != pid {
		pids, _ := gameProcessIDs()
		d.hwnd, d.pid, d.isGame = hwnd, pid, pids[pid]
	}
	if !d.isGame {
		return Window{}
	}
	restore, ok := physicalPixels()
	if !ok {
		return Window{}
	}
	defer restore()
	cursor, visible := cursorPosition()
	if !visible {
		return Window{}
	}
	client, ok := windowClient(hwnd)
	if !ok {
		return Window{}
	}
	button, _, _ := getAsyncKeyState.Call(1)
	return Window{ID: hwnd, Client: client, Cursor: cursor, CursorVisible: visible, MouseDown: button&0x8000 != 0}
}

func (*nativeDesktop) OwnsCursor(window Window) bool {
	restore, ok := physicalPixels()
	if !ok {
		return false
	}
	defer restore()
	cursor, visible := cursorPosition()
	return visible && stillForeground(window) && window.Client.contains(cursor) && windowAt(cursor) == window.ID
}

func cursorPosition() (Point, bool) {
	info := struct {
		Size, Flags uint32
		Cursor      uintptr
		Position    winPoint
	}{}
	info.Size = uint32(unsafe.Sizeof(info))
	result, _, _ := getCursorInfo.Call(uintptr(unsafe.Pointer(&info)))
	return Point{int(info.Position.X), int(info.Position.Y)}, result != 0 && info.Flags&3 == 1
}

func stillForeground(window Window) bool {
	if window.ID == 0 || foregroundWindow() != window.ID {
		return false
	}
	minimized, _, _ := isIconic.Call(window.ID)
	visible, _, _ := isVisible.Call(window.ID)
	client, ok := windowClient(window.ID)
	return minimized == 0 && visible != 0 && ok && client == window.Client
}

func (d *nativeDesktop) Sample(window Window, points []Point) ([]RGB, bool) {
	restore, ok := physicalPixels()
	if !ok {
		return nil, false
	}
	defer restore()
	if !stillForeground(window) || !ownsPoints(window, points) {
		return nil, false
	}
	pixels, err := samplePixels(0, points, sourceCopy|captureLayers)
	_, visible := cursorPosition()
	return pixels, err == nil && visible && stillForeground(window) && ownsPoints(window, points)
}

func ownsPoints(window Window, points []Point) bool {
	for _, point := range points {
		if !window.Client.contains(point) || windowAt(point) != window.ID {
			return false
		}
	}
	return true
}

func ApplyIntent(intent Intent, tap func(string) error, wheel func(int) error) error {
	if intent.Move == nil && !intent.Click && !intent.Escape && intent.Wheel == 0 {
		return nil
	}
	restore, ok := physicalPixels()
	if !ok {
		return nil
	}
	defer restore()
	window := intent.Window
	cursor, visible := cursorPosition()
	if !visible || !stillForeground(window) {
		return nil
	}
	if intent.Move != nil {
		if !ownsPoints(window, []Point{*intent.Move}) {
			return nil
		}
		point := *intent.Move
		if result, _, err := setCursorPos.Call(uintptr(point.X), uintptr(point.Y)); result == 0 {
			return fmt.Errorf("SetCursorPos: %w", err)
		}
		cursor, visible = cursorPosition()
		if cursor != point || !visible {
			return nil
		}
	} else if intent.Click && cursor != window.Cursor {
		return nil
	}
	if !stillForeground(window) {
		return nil
	}
	if intent.Escape {
		return tap("ESC")
	}
	if (intent.Click || intent.Wheel != 0) && !ownsPoints(window, []Point{cursor}) {
		return nil
	}
	if intent.Click {
		return tap("MOUSE_LEFT")
	}
	if intent.Wheel != 0 {
		return wheel(intent.Wheel)
	}
	return nil
}

func physicalPixels() (func(), bool) {
	runtime.LockOSThread()
	previous, _, _ := setThreadDPI.Call(^uintptr(3))
	if previous == 0 {
		runtime.UnlockOSThread()
		return nil, false
	}
	return func() {
		setThreadDPI.Call(previous)
		runtime.UnlockOSThread()
	}, true
}

func foregroundWindow() uintptr {
	hwnd, _, _ := getForegroundWindow.Call()
	return hwnd
}

func windowPID(hwnd uintptr) uint32 {
	var pid uint32
	getWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func windowClient(hwnd uintptr) (Client, bool) {
	var rect winRect
	var origin winPoint
	result, _, _ := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if result == 0 {
		return Client{}, false
	}
	result, _, _ = clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	client := Client{Point{int(origin.X), int(origin.Y)}, int(rect.Right - rect.Left), int(rect.Bottom - rect.Top)}
	return client, result != 0 && client.valid()
}

func windowAt(point Point) uintptr {
	var hwnd uintptr
	if unsafe.Sizeof(uintptr(0)) == 8 {
		packed := uint64(uint32(point.X)) | uint64(uint32(point.Y))<<32
		hwnd, _, _ = windowFromPoint.Call(uintptr(packed))
	} else {
		hwnd, _, _ = windowFromPoint.Call(uintptr(point.X), uintptr(point.Y))
	}
	root, _, _ := getAncestor.Call(hwnd, 2)
	return root
}

func samplePixels(hwnd uintptr, points []Point, rasterOp uintptr) ([]RGB, error) {
	if len(points) == 0 {
		return nil, nil
	}
	source, _, err := getDC.Call(hwnd)
	if source == 0 {
		return nil, fmt.Errorf("GetDC: %w", err)
	}
	defer releaseDC.Call(hwnd, source)
	dest, _, err := createCompatibleDC.Call(source)
	if dest == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	defer deleteDC.Call(dest)
	bitmap, _, err := createBitmap.Call(source, uintptr(len(points)), 1)
	if bitmap == 0 {
		return nil, fmt.Errorf("CreateCompatibleBitmap: %w", err)
	}
	defer deleteObject.Call(bitmap)
	previous, _, err := selectObject.Call(dest, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		return nil, fmt.Errorf("SelectObject: %w", err)
	}
	defer selectObject.Call(dest, previous)

	for index, point := range points {
		result, _, err := bitBlt.Call(dest, uintptr(index), 0, 1, 1, source, uintptr(point.X), uintptr(point.Y), rasterOp)
		if result == 0 {
			return nil, fmt.Errorf("BitBlt at %v: %w", point, err)
		}
	}
	pixels := make([]RGB, len(points))
	for index := range pixels {
		color, _, _ := getPixel.Call(dest, uintptr(index), 0)
		if uint32(color) == 0xffffffff {
			return nil, fmt.Errorf("GetPixel failed at %v", points[index])
		}
		pixels[index] = RGB{uint8(color), uint8(color >> 8), uint8(color >> 16)}
	}
	return pixels, nil
}

const (
	sourceCopy    = 0x00cc0020
	captureLayers = 0x40000000
)
