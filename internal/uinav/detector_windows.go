package uinav

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"unsafe"

	"example.com/petit-planet-suite/internal/input"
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
	createDIBSection    = gdi32.NewProc("CreateDIBSection")
	selectObject        = gdi32.NewProc("SelectObject")
	deleteObject        = gdi32.NewProc("DeleteObject")
	bitBlt              = gdi32.NewProc("BitBlt")
	gdiFlush            = gdi32.NewProc("GdiFlush")
	getCursorInfo       = user32.NewProc("GetCursorInfo")
	getAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	setCursorPos        = user32.NewProc("SetCursorPos")

	getDCCall = func(hwnd uintptr) (uintptr, error) {
		r, _, err := getDC.Call(hwnd)
		return r, err
	}
	releaseDCCall = func(hwnd, dc uintptr) (uintptr, error) {
		r, _, err := releaseDC.Call(hwnd, dc)
		return r, err
	}
	gdiFlushCall = func() (uintptr, error) {
		r, _, err := gdiFlush.Call()
		return r, err
	}
	activeSyntheticClicks atomic.Int32
)

func syntheticMouseDownActive() bool {
	return activeSyntheticClicks.Load() > 0 || input.SyntheticMouseDown()
}

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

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
	synthBefore := syntheticMouseDownActive()
	button, _, _ := getAsyncKeyState.Call(1)
	synthAfter := syntheticMouseDownActive()
	return Window{
		ID:                 hwnd,
		Client:             client,
		Cursor:             cursor,
		CursorVisible:      visible,
		MouseDown:          button&0x8000 != 0,
		SyntheticMouseDown: synthBefore || synthAfter,
	}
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
	if !stillForeground(window) || !clientContainsAll(window.Client, points) {
		return nil, false
	}
	anchors := ownershipAnchors(points)
	if !ownsAnchors(window.ID, anchors) {
		return nil, false
	}
	pixels, err := samplePixels(0, points, sourceCopy|captureLayers)
	_, visible := cursorPosition()
	return pixels, err == nil && visible && stillForeground(window) && ownsAnchors(window.ID, anchors)
}

func ownsPoints(window Window, points []Point) bool {
	return clientContainsAll(window.Client, points) && ownsAnchors(window.ID, ownershipAnchors(points))
}

func clientContainsAll(client Client, points []Point) bool {
	for _, point := range points {
		if !client.contains(point) {
			return false
		}
	}
	return true
}

func ownsAnchors(hwnd uintptr, anchors []Point) bool {
	for _, point := range anchors {
		if windowAt(point) != hwnd {
			return false
		}
	}
	return true
}

func ownershipAnchors(points []Point) []Point {
	const maxDirectChecks = 6
	if len(points) <= maxDirectChecks {
		return points
	}
	minX, maxX := points[0].X, points[0].X
	minY, maxY := points[0].Y, points[0].Y
	tl, tr, bl, br := points[0], points[0], points[0], points[0]
	for _, p := range points[1:] {
		minX, maxX = min(minX, p.X), max(maxX, p.X)
		minY, maxY = min(minY, p.Y), max(maxY, p.Y)
		if p.X+p.Y < tl.X+tl.Y {
			tl = p
		}
		if p.X-p.Y > tr.X-tr.Y {
			tr = p
		}
		if p.X-p.Y < bl.X-bl.Y {
			bl = p
		}
		if p.X+p.Y > br.X+br.Y {
			br = p
		}
	}
	midX := minX + (maxX-minX)/2
	midY := minY + (maxY-minY)/2
	topCenter, center := points[0], points[0]
	bestTop, bestCenter := int64(math.MaxInt64), int64(math.MaxInt64)
	for _, p := range points {
		dx, dyTop, dyMid := int64(p.X-midX), int64(p.Y-minY), int64(p.Y-midY)
		if dist := dx*dx + dyTop*dyTop; dist < bestTop {
			bestTop, topCenter = dist, p
		}
		if dist := dx*dx + dyMid*dyMid; dist < bestCenter {
			bestCenter, center = dist, p
		}
	}
	candidates := [6]Point{tl, topCenter, tr, bl, br, center}
	anchors := make([]Point, 0, len(candidates))
	for _, c := range candidates {
		if !slices.Contains(anchors, c) {
			anchors = append(anchors, c)
		}
	}
	return anchors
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
		activeSyntheticClicks.Add(1)
		defer activeSyntheticClicks.Add(-1)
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

func samplePixels(hwnd uintptr, points []Point, rasterOp uintptr) (pixels []RGB, retErr error) {
	if len(points) == 0 {
		return nil, nil
	}
	source, err := getDCCall(hwnd)
	if source == 0 {
		return nil, fmt.Errorf("GetDC: %w", err)
	}
	defer func() {
		if released, relErr := releaseDCCall(hwnd, source); released == 0 && retErr == nil {
			pixels = nil
			retErr = fmt.Errorf("ReleaseDC: %w", relErr)
		}
	}()
	return samplePixelsFromDC(source, points, rasterOp)
}

func samplePixelsFromDC(source uintptr, points []Point, rasterOp uintptr) ([]RGB, error) {
	if len(points) == 0 {
		return nil, nil
	}
	origin, width, height, ok := pixelBounds(points)
	if !ok {
		return nil, fmt.Errorf("invalid sample bounds for %d points", len(points))
	}
	dest, _, err := createCompatibleDC.Call(source)
	if dest == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	defer deleteDC.Call(dest)

	info := bitmapInfo{
		Header: bitmapInfoHeader{
			Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			Width:       int32(width),
			Height:      -int32(height),
			Planes:      1,
			BitCount:    32,
			Compression: biRGB,
		},
	}
	var bits unsafe.Pointer
	bitmap, _, err := createDIBSection.Call(
		dest,
		uintptr(unsafe.Pointer(&info)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if bitmap == 0 {
		return nil, fmt.Errorf("CreateDIBSection: %w", err)
	}
	defer deleteObject.Call(bitmap)
	if bits == nil {
		return nil, fmt.Errorf("CreateDIBSection returned nil buffer")
	}

	previous, _, err := selectObject.Call(dest, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		return nil, fmt.Errorf("SelectObject: %w", err)
	}
	defer selectObject.Call(dest, previous)

	result, _, err := bitBlt.Call(
		dest,
		0, 0,
		uintptr(width), uintptr(height),
		source,
		uintptr(origin.X), uintptr(origin.Y),
		rasterOp,
	)
	if result == 0 {
		return nil, fmt.Errorf("BitBlt (%v %dx%d): %w", origin, width, height, err)
	}
	if flushed, err := gdiFlushCall(); flushed == 0 {
		return nil, fmt.Errorf("GdiFlush: %w", err)
	}

	buf := unsafe.Slice((*byte)(bits), width*height*4)
	return decodeDIBPixels(buf, origin, width, height, points)
}

func pixelBounds(points []Point) (Point, int, int, bool) {
	if len(points) == 0 {
		return Point{}, 0, 0, false
	}
	minX, maxX := points[0].X, points[0].X
	minY, maxY := points[0].Y, points[0].Y
	for _, p := range points[1:] {
		minX, maxX = min(minX, p.X), max(maxX, p.X)
		minY, maxY = min(minY, p.Y), max(maxY, p.Y)
	}
	w := int64(maxX) - int64(minX) + 1
	h := int64(maxY) - int64(minY) + 1
	if w <= 0 || h <= 0 || w > math.MaxInt32 || h > math.MaxInt32 || w*h > maxDIBPixels {
		return Point{}, 0, 0, false
	}
	return Point{X: minX, Y: minY}, int(w), int(h), true
}

func decodeDIBPixels(buf []byte, origin Point, width, height int, points []Point) ([]RGB, error) {
	if width <= 0 || height <= 0 || int64(width)*int64(height)*4 > int64(len(buf)) {
		return nil, fmt.Errorf("invalid DIB buffer: %dx%d len=%d", width, height, len(buf))
	}
	stride := width * 4
	pixels := make([]RGB, len(points))
	for index, point := range points {
		x, y := point.X-origin.X, point.Y-origin.Y
		if x < 0 || x >= width || y < 0 || y >= height {
			return nil, fmt.Errorf("point %v outside DIB bounds (%v %dx%d)", point, origin, width, height)
		}
		off := y*stride + x*4
		pixels[index] = RGB{buf[off+2], buf[off+1], buf[off]}
	}
	return pixels, nil
}

const (
	sourceCopy    = 0x00cc0020
	captureLayers = 0x40000000
	biRGB         = 0
	dibRGBColors  = 0
	maxDIBPixels  = 64 * 1024 * 1024
)
