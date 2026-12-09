//go:build windows

package input

import (
	"syscall"
	"unsafe"
)

type WorkArea struct{ Left, Top, Right, Bottom int32 }

func ReadWorkArea(area *WorkArea) error {
	result, _, callErr := syscall.NewLazyDLL("user32.dll").NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(area)), 0)
	if result == 0 {
		return callErr
	}
	return nil
}
