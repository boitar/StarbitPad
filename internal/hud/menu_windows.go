//go:build windows

package hud

import (
	"fmt"
	"syscall"
	"unsafe"
)

func PlaceOverClient(hwnd, target uintptr) error {
	if hwnd == 0 || target == 0 {
		return fmt.Errorf("菜单覆盖窗句柄尚未就绪")
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	bounds, err := ClientBounds(target)
	if err != nil {
		return err
	}
	const exStyleIndex = ^uintptr(19)
	const required = uintptr(0x08000000 | 0x00000080 | 0x00000020 | 0x00080000 | 0x00000008)
	style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(hwnd, exStyleIndex)
	previous, _, err := user32.NewProc("SetWindowLongPtrW").Call(hwnd, exStyleIndex, style|required)
	if previous == 0 && err != syscall.Errno(0) {
		return err
	}
	if ok, _, err := user32.NewProc("SetWindowPos").Call(hwnd, ^uintptr(0), uintptr(bounds.Left), uintptr(bounds.Top), uintptr(bounds.Width), uintptr(bounds.Height), 0x10|0x20); ok == 0 {
		return err
	}
	user32.NewProc("ShowWindow").Call(hwnd, 4)
	return nil
}

func SetWindowOpacity(hwnd uintptr, opacity float64) error {
	if hwnd == 0 {
		return fmt.Errorf("覆盖窗句柄尚未就绪")
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	const (
		exStyleIndex = ^uintptr(19)
		wsExLayered  = uintptr(0x00080000)
		lwaAlpha     = uintptr(0x00000002)
	)
	style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(hwnd, exStyleIndex)
	if style&wsExLayered == 0 {
		previous, _, err := user32.NewProc("SetWindowLongPtrW").Call(hwnd, exStyleIndex, style|wsExLayered)
		if previous == 0 && err != syscall.Errno(0) {
			return err
		}
	}
	alpha := OpacityAlphaByte(opacity)
	if ok, _, err := user32.NewProc("SetLayeredWindowAttributes").Call(hwnd, 0, uintptr(alpha), lwaAlpha); ok == 0 {
		return fmt.Errorf("设置覆盖窗不透明度失败：%w", err)
	}
	return nil
}

type ClientBoundsValue struct{ Left, Top, Width, Height int }

func ClientBounds(target uintptr) (ClientBoundsValue, error) {
	if target == 0 {
		return ClientBoundsValue{}, fmt.Errorf("游戏窗口句柄尚未就绪")
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	var rect struct{ Left, Top, Right, Bottom int32 }
	if ok, _, err := user32.NewProc("GetClientRect").Call(target, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return ClientBoundsValue{}, err
	}
	var origin struct{ X, Y int32 }
	if ok, _, err := user32.NewProc("ClientToScreen").Call(target, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		return ClientBoundsValue{}, err
	}
	return ClientBoundsValue{Left: int(origin.X), Top: int(origin.Y), Width: int(rect.Right - rect.Left), Height: int(rect.Bottom - rect.Top)}, nil
}
