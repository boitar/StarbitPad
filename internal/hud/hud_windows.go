//go:build windows

package hud

import (
	"fmt"
	"syscall"
	"unsafe"
)

func Place(hwnd uintptr, position string, width, height int) error {
	if hwnd == 0 {
		return fmt.Errorf("悬浮窗句柄尚未就绪")
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	var area struct{ Left, Top, Right, Bottom int32 }
	ok, _, err := user32.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&area)), 0)
	if ok == 0 {
		return fmt.Errorf("读取主屏幕工作区失败：%w", err)
	}
	windowDPI, _, _ := user32.NewProc("GetDpiForWindow").Call(hwnd)
	dpi := uint32(windowDPI)
	primary, _, _ := user32.NewProc("MonitorFromPoint").Call(0, 1)
	var dpiX, dpiY uint32
	if primary != 0 {
		getMonitorDPI := syscall.NewLazyDLL("shcore.dll").NewProc("GetDpiForMonitor")
		if getMonitorDPI.Find() == nil {
			hr, _, _ := getMonitorDPI.Call(primary, 0, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY)))
			if hr == 0 && dpiX != 0 {
				dpi = dpiX
			}
		}
	}
	x, y, w, h := Dock(int(area.Left), int(area.Top), int(area.Right), int(area.Bottom), width, height, int(dpi), position)
	const noActivateToolWindow = 0x08000000 | 0x00000080
	exStyleIndex := ^uintptr(19)
	style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(hwnd, exStyleIndex)
	if style&noActivateToolWindow != noActivateToolWindow {
		user32.NewProc("SetWindowLongPtrW").Call(hwnd, exStyleIndex, style|noActivateToolWindow)
	}
	ok, _, err = user32.NewProc("SetWindowPos").Call(hwnd, ^uintptr(0), uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x10|0x20)
	if ok == 0 {
		return fmt.Errorf("定位悬浮窗失败：%w", err)
	}
	return nil
}
