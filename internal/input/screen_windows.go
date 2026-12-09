//go:build windows

package input

import (
	"fmt"
	"syscall"
	"unsafe"
)

type NativeScreenIO struct{}

func (NativeScreenIO) ForegroundClient() (ClientArea, error) {
	hwnd, _, _ := user32.NewProc("GetForegroundWindow").Call()
	if hwnd == 0 || !ForegroundIsGame() {
		return ClientArea{}, fmt.Errorf("请切回游戏后重试")
	}
	var pid uint32
	user32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	process, _, _ := kernel.NewProc("OpenProcess").Call(processQueryInfo, 0, uintptr(pid))
	if process == 0 {
		return ClientArea{}, fmt.Errorf("无法验证游戏进程")
	}
	defer kernel.NewProc("CloseHandle").Call(process)
	var path [1024]uint16
	length := uint32(len(path))
	if ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(process, 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&length))); ok == 0 {
		return ClientArea{}, fmt.Errorf("无法验证游戏进程")
	}
	if !isTargetExecutable(syscall.UTF16ToString(path[:length])) {
		return ClientArea{}, fmt.Errorf("当前前台不是目标游戏")
	}
	var rect Rect
	var origin struct{ X, Y int32 }
	if ok, _, err := user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return ClientArea{}, win32Failure("读取游戏窗口客户区失败", err)
	}
	if ok, _, err := user32.NewProc("ClientToScreen").Call(hwnd, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		return ClientArea{}, win32Failure("读取游戏窗口位置失败", err)
	}
	current, _, _ := user32.NewProc("GetForegroundWindow").Call()
	if current != hwnd {
		return ClientArea{}, fmt.Errorf("游戏已失去焦点")
	}
	return ClientArea{Window: hwnd, X: int(origin.X), Y: int(origin.Y), Width: int(rect.Right - rect.Left), Height: int(rect.Bottom - rect.Top)}, nil
}

func (NativeScreenIO) CursorPosition() (int, int, error) {
	var point struct{ X, Y int32 }
	if ok, _, err := user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point))); ok == 0 {
		return 0, 0, win32Failure("读取光标位置失败", err)
	}
	return int(point.X), int(point.Y), nil
}

func (NativeScreenIO) CursorShown() (bool, error) {
	var info struct {
		Size, Flags uint32
		Handle      uintptr
		X, Y        int32
	}
	info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, err := user32.NewProc("GetCursorInfo").Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return false, win32Failure("读取光标状态失败", err)
	}
	return info.Flags&1 != 0, nil
}
func (NativeScreenIO) AltHeld() bool {
	if IsDown(0xa4) { return true }
	for _, action := range nativeDispatcher.Held() { if action == "LALT" { return true } }
	return false
}
func (NativeScreenIO) MoveTo(x, y int) error {
	if ok, _, err := user32.NewProc("SetCursorPos").Call(uintptr(x), uintptr(y)); ok == 0 {
		return win32Failure("移动光标失败", err)
	}
	return nil
}
func (NativeScreenIO) Action(action string, down bool) error { return sendNativeAction(action, down) }

func win32Failure(operation string, err error) error {
	if err == syscall.Errno(0) { return fmt.Errorf("%s", operation) }
	return fmt.Errorf("%s: %w", operation, err)
}
