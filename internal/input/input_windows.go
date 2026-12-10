//go:build windows

package input

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"example.com/petit-planet-suite/internal/config"
)

const (
	inputMouse       = 0
	inputKeyboard    = 1
	keyUp            = 0x0002
	keyScanCode      = 0x0008
	keyExtended      = 0x0001
	mouseMove        = 0x0001
	mouseLeftDown    = 0x0002
	mouseLeftUp      = 0x0004
	mouseRightDown   = 0x0008
	mouseRightUp     = 0x0010
	mouseMiddleDown  = 0x0020
	mouseMiddleUp    = 0x0040
	mouseWheel       = 0x0800
	mouseXDown       = 0x0080
	mouseXUp         = 0x0100
	mouseX1          = 0x0001
	mouseX2          = 0x0002
	mouseDataOffset  = 8
	processQueryInfo = 0x1000
)

type nativeInput struct {
	typ   uint32
	pad   uint32
	union [32]byte
}

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	winmm            = syscall.NewLazyDLL("winmm.dll")
	kernel           = syscall.NewLazyDLL("kernel32.dll")
	admin            = syscall.NewLazyDLL("shell32.dll")
	failedInputCount atomic.Uint64
	nativeDispatcher = NewDispatcher(systemSink{})
)

type systemSink struct{}

func (systemSink) SendAction(action string, down bool) error { return sendNativeAction(action, down) }
func (systemSink) MoveMouse(dx, dy int) error                { return moveMouseNative(dx, dy) }
func (systemSink) SendWheel(delta int) error                 { return sendWheelNative(delta) }

func BeginPeriod() error {
	result, _, _ := winmm.NewProc("timeBeginPeriod").Call(1)
	if result != 0 {
		return fmt.Errorf("timeBeginPeriod returned %d", result)
	}
	return nil
}

func EndPeriod() { winmm.NewProc("timeEndPeriod").Call(1) }

func CursorVisible() bool {
	type cursorInfo struct {
		Size   uint32
		Flags  uint32
		Handle uintptr
		X      int32
		Y      int32
	}
	info := cursorInfo{}
	info.Size = uint32(unsafe.Sizeof(info))
	result, _, _ := user32.NewProc("GetCursorInfo").Call(uintptr(unsafe.Pointer(&info)))
	return result != 0 && info.Flags&1 != 0
}

func DefaultDispatcher() *Dispatcher { return nativeDispatcher }
func Apply(frame Frame) error        { return nativeDispatcher.Apply(frame) }
func SendAction(name string, down bool) error {
	return Apply(Frame{Actions: []ActionEvent{{Action: name, Down: down}}})
}

func SendKey(name string, down bool) error { return SendAction(name, down) }

func SendMouseButton(name string, down bool) error {
	if !strings.HasPrefix(name, "MOUSE_") {
		name = "MOUSE_" + strings.ToUpper(name)
	}
	return SendAction(name, down)
}

func Retry() error                       { return nativeDispatcher.Retry() }
func Flush() error                       { return nativeDispatcher.Flush() }
func FlushWithRetries(retries int) error { return nativeDispatcher.FlushWithRetries(retries) }
func HeldActions() []string              { return nativeDispatcher.Held() }
func SyntheticMouseDown() bool           { return nativeDispatcher.SyntheticMouseDown() }
func InputFailureCount() uint64          { return failedInputCount.Load() }

func MoveMouse(dx, dy int) error {
	return Apply(Frame{MouseX: dx, MouseY: dy})
}

func moveMouseNative(dx, dy int) error {
	if dx == 0 && dy == 0 {
		return nil
	}
	var event nativeInput
	event.typ = inputMouse
	putInt32(event.union[:], 0, int32(dx))
	putInt32(event.union[:], 4, int32(dy))
	putUint32(event.union[:], 12, mouseMove)
	return send(event)
}

func SendWheel(delta int) error {
	return Apply(Frame{Wheels: []int{delta}})
}

func buildWheelInput(delta int) nativeInput {
	var event nativeInput
	event.typ = inputMouse
	putUint32(event.union[:], mouseDataOffset, uint32(int32(delta)))
	putUint32(event.union[:], 12, mouseWheel)
	return event
}

func sendWheelNative(delta int) error {
	if delta == 0 {
		return nil
	}
	return send(buildWheelInput(delta))
}

func buildMouseInput(action string, down bool) (nativeInput, bool) {
	flags, data, ok := mouseActionFlags(config.CanonicalAction(action), down)
	if !ok {
		return nativeInput{}, false
	}
	var event nativeInput
	event.typ = inputMouse
	putUint32(event.union[:], mouseDataOffset, data)
	putUint32(event.union[:], 12, flags)
	return event, true
}

func buildKeyboardInput(action string, down bool) (nativeInput, error) {
	canonical := config.CanonicalAction(action)
	scan, ok := config.ScanCodes[canonical]
	if !ok {
		return nativeInput{}, fmt.Errorf("unknown input action %q", action)
	}
	var event nativeInput
	event.typ = inputKeyboard
	// Windows KEYBDINPUT requires wVk == 0 when KEYEVENTF_SCANCODE is set;
	// hardware scan code + optional KEYEVENTF_EXTENDEDKEY uniquely selects LCTRL vs RCTRL.
	putUint16(event.union[:], 0, 0)
	putUint16(event.union[:], 2, scan)
	flags := uint32(keyScanCode)
	if config.ExtendedScanCodes[canonical] {
		flags |= keyExtended
	}
	if !down {
		flags |= keyUp
	}
	putUint32(event.union[:], 4, flags)
	return event, nil
}

func sendNativeAction(action string, down bool) error {
	if event, ok := buildMouseInput(action, down); ok {
		return send(event)
	}
	event, err := buildKeyboardInput(action, down)
	if err != nil {
		return err
	}
	return send(event)
}

func mouseActionFlags(action string, down bool) (uint32, uint32, bool) {
	switch action {
	case "MOUSE_LEFT":
		if down {
			return mouseLeftDown, 0, true
		}
		return mouseLeftUp, 0, true
	case "MOUSE_RIGHT":
		if down {
			return mouseRightDown, 0, true
		}
		return mouseRightUp, 0, true
	case "MOUSE_MIDDLE":
		if down {
			return mouseMiddleDown, 0, true
		}
		return mouseMiddleUp, 0, true
	case "MOUSE_X1":
		if down {
			return mouseXDown, mouseX1, true
		}
		return mouseXUp, mouseX1, true
	case "MOUSE_X2":
		if down {
			return mouseXDown, mouseX2, true
		}
		return mouseXUp, mouseX2, true
	default:
		return 0, 0, false
	}
}

func send(event nativeInput) error {
	if unsafe.Sizeof(event) != 40 {
		return fmt.Errorf("unexpected 64-bit INPUT size: %d", unsafe.Sizeof(event))
	}
	result, _, callErr := user32.NewProc("SendInput").Call(1, uintptr(unsafe.Pointer(&event)), unsafe.Sizeof(event))
	if result == 1 {
		return nil
	}
	failedInputCount.Add(1)
	if callErr != syscall.Errno(0) {
		return fmt.Errorf("SendInput inserted no input events: %w", callErr)
	}
	return fmt.Errorf("SendInput inserted no input events (UIPI or secure desktop may block injection)")
}

func putUint16(dst []byte, offset int, value uint16) {
	*(*uint16)(unsafe.Pointer(&dst[offset])) = value
}
func putUint32(dst []byte, offset int, value uint32) {
	*(*uint32)(unsafe.Pointer(&dst[offset])) = value
}
func putInt32(dst []byte, offset int, value int32) { *(*int32)(unsafe.Pointer(&dst[offset])) = value }

func IsDown(virtualKey int) bool {
	value, _, _ := user32.NewProc("GetAsyncKeyState").Call(uintptr(virtualKey))
	return value&0x8000 != 0
}

func ForegroundWindow() uintptr {
	hwnd, _, _ := user32.NewProc("GetForegroundWindow").Call()
	return hwnd
}

// ForegroundIsOwnProcess reports whether the foreground window belongs to
// this process. Global-test callers should always exclude this condition so
// the mapper cannot type into its own controls.
func ForegroundIsOwnProcess() bool {
	foregroundID := foregroundProcessID()
	currentID, _, _ := kernel.NewProc("GetCurrentProcessId").Call()
	return sameProcessID(foregroundID, uint32(currentID))
}

func ForegroundIsGame() bool {
	hwnd, _, _ := user32.NewProc("GetForegroundWindow").Call()
	if hwnd == 0 {
		return false
	}
	var processID uint32
	user32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&processID)))
	currentID, _, _ := kernel.NewProc("GetCurrentProcessId").Call()
	if sameProcessID(processID, uint32(currentID)) {
		return false
	}
	var title [512]uint16
	user32.NewProc("GetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	windowTitle := strings.ToLower(syscall.UTF16ToString(title[:]))
	process, _, _ := kernel.NewProc("OpenProcess").Call(processQueryInfo, 0, uintptr(processID))
	processName := ""
	if process != 0 {
		var length uint32 = 1024
		var path [1024]uint16
		if result, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(process, 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&length))); result != 0 {
			processName = strings.ToLower(filepath.Base(syscall.UTF16ToString(path[:length])))
		}
		kernel.NewProc("CloseHandle").Call(process)
	}
	return processName == "petitplanet.exe" || strings.Contains(windowTitle, "星布谷地") || strings.Contains(windowTitle, "petit planet")
}

func foregroundProcessID() uint32 {
	hwnd, _, _ := user32.NewProc("GetForegroundWindow").Call()
	if hwnd == 0 {
		return 0
	}
	var processID uint32
	user32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&processID)))
	return processID
}

func IsAdmin() bool {
	result, _, _ := admin.NewProc("IsUserAnAdmin").Call()
	return result != 0
}

func Elevate(arguments []string) (bool, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return false, err
	}
	executable, err := syscall.UTF16PtrFromString(executablePath)
	if err != nil {
		return false, err
	}
	quoted := make([]string, len(arguments))
	for index, argument := range arguments {
		quoted[index] = syscall.EscapeArg(argument)
	}
	parameters, err := syscall.UTF16PtrFromString(strings.Join(quoted, " "))
	if err != nil {
		return false, err
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	result, _, callErr := admin.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(executable)), uintptr(unsafe.Pointer(parameters)), 0, 1)
	if result <= 32 {
		if callErr == syscall.Errno(0) {
			return false, fmt.Errorf("ShellExecuteW returned %d", result)
		}
		return false, callErr
	}
	return true, nil
}

func WorkAreaForWindow(hwnd uintptr) (WorkArea, uint32, error) {
	var area WorkArea
	monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(hwnd, 2)
	if monitor == 0 {
		return area, 0, fmt.Errorf("MonitorFromWindow failed")
	}
	var info struct {
		Size    uint32
		Monitor Rect
		Work    Rect
		Flags   uint32
	}
	info.Size = uint32(unsafe.Sizeof(info))
	if result, _, callErr := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); result == 0 {
		return area, 0, callErr
	}
	area = WorkArea{Left: info.Work.Left, Top: info.Work.Top, Right: info.Work.Right, Bottom: info.Work.Bottom}
	dpi, _, _ := user32.NewProc("GetDpiForWindow").Call(hwnd)
	return area, uint32(dpi), nil
}

type Rect struct{ Left, Top, Right, Bottom int32 }

func SetWindowNoActivate(hwnd uintptr) error {
	const (
		indexExStyle = ^uintptr(19)
		noActivate   = uintptr(0x08000000)
		toolWindow   = uintptr(0x00000080)
	)
	style, _, callErr := user32.NewProc("GetWindowLongPtrW").Call(hwnd, indexExStyle)
	if hwnd == 0 {
		return fmt.Errorf("window handle is zero")
	}
	_, _, _ = user32.NewProc("SetWindowLongPtrW").Call(hwnd, indexExStyle, style|noActivate|toolWindow)
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return nil
}

func osExecutable() string {
	path, _ := os.Executable()
	return path
}
