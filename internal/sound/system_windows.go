//go:build windows

package sound

import (
	"runtime"
	"syscall"
	"unsafe"
)

const (
	sndMemory    = 0x0004
	sndAsync     = 0x0001
	sndNoDefault = 0x0002
)

var playSoundW = syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW")

type systemSink struct{}

func (systemSink) Play(data []byte) {
	if len(data) == 0 {
		return
	}
	playSoundW.Call(uintptr(unsafe.Pointer(&data[0])), 0, sndMemory|sndAsync|sndNoDefault)
	runtime.KeepAlive(data)
}
