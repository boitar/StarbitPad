//go:build windows

package hud

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	wmSetIcon = 0x0080
	iconSmall = 0
	iconBig   = 1
	smCxIcon  = 11
	smCxSmIco = 49
)

var (
	iconUser32                 = syscall.NewLazyDLL("user32.dll")
	procGetSystemMetrics       = iconUser32.NewProc("GetSystemMetrics")
	procCreateIconFromResEx    = iconUser32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon            = iconUser32.NewProc("DestroyIcon")
	procSendMessageW           = iconUser32.NewProc("SendMessageW")
)

// SmallIconSize returns the system small icon width (typically 16 at 100% DPI,
// 24 at 150%, 32 at 200%).
func SmallIconSize() int {
	v, _, _ := procGetSystemMetrics.Call(smCxSmIco)
	if v == 0 {
		return 16
	}
	return int(v)
}

// LargeIconSize returns the system large icon width (typically 32 at 100% DPI).
func LargeIconSize() int {
	v, _, _ := procGetSystemMetrics.Call(smCxIcon)
	if v == 0 {
		return 32
	}
	return int(v)
}

// SetWindowIconFromICO applies both small (titlebar) and large (taskbar/Alt-Tab)
// HICON handles extracted from embedded .ico bytes onto hwnd.
func SetWindowIconFromICO(hwnd uintptr, ico []byte) (func(), error) {
	if hwnd == 0 {
		return func() {}, fmt.Errorf("主窗口句柄尚未就绪")
	}
	entries, err := ParseICO(ico)
	if err != nil {
		return func() {}, err
	}
	smallSize := SmallIconSize()
	largeSize := LargeIconSize()
	smallEntry, okSmall := SelectICOEntry(entries, smallSize)
	largeEntry, okLarge := SelectICOEntry(entries, largeSize)
	if !okSmall || !okLarge {
		return func() {}, fmt.Errorf("图标资源缺少可用尺寸")
	}
	hSmall, err := createIconHandle(smallEntry, smallSize)
	if err != nil {
		return func() {}, err
	}
	hLarge, err := createIconHandle(largeEntry, largeSize)
	if err != nil {
		procDestroyIcon.Call(hSmall)
		return func() {}, err
	}
	procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, hSmall)
	procSendMessageW.Call(hwnd, wmSetIcon, iconBig, hLarge)
	return func() {
		procDestroyIcon.Call(hSmall)
		procDestroyIcon.Call(hLarge)
	}, nil
}

func createIconHandle(entry ICOEntry, desiredSize int) (uintptr, error) {
	if len(entry.Data) == 0 {
		return 0, fmt.Errorf("empty ico entry")
	}
	size := desiredSize
	if size <= 0 {
		size = entry.Width
	}
	h, _, err := procCreateIconFromResEx.Call(
		uintptr(unsafe.Pointer(&entry.Data[0])),
		uintptr(len(entry.Data)),
		1,          // fIcon = TRUE
		0x00030000, // dwVer
		uintptr(size),
		uintptr(size),
		0,
	)
	if h == 0 {
		return 0, fmt.Errorf("CreateIconFromResourceEx(%dpx): %w", size, err)
	}
	return h, nil
}
