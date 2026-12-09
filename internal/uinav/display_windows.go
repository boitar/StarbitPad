package uinav

import (
	"fmt"
	"syscall"
	"unsafe"
)

type displayHDR struct {
	Monitor        string
	TargetID       uint32
	GameMonitor    bool
	State          string
	Supported      *bool `json:",omitempty"`
	UserEnabled    *bool `json:",omitempty"`
	BitsPerChannel uint32
	Query          string
}

type displayAdapter struct {
	Low  uint32
	High int32
}

type displayPath struct {
	Source struct {
		Adapter               displayAdapter
		ID, ModeIndex, Status uint32
	}
	Target struct {
		Adapter                   displayAdapter
		ID, ModeIndex, Technology uint32
		Rotation, Scaling         uint32
		Numerator, Denominator    uint32
		Scanline, Available       uint32
		Status                    uint32
	}
	Flags uint32
}

type displayHeader struct {
	Type, Size uint32
	Adapter    displayAdapter
	ID         uint32
}

var displayDeviceInfo = user32.NewProc("DisplayConfigGetDeviceInfo")

func queryHDR(hwnd uintptr) ([]displayHDR, error) {
	gameMonitor := ""
	if hwnd != 0 {
		monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(hwnd, 2)
		info := struct {
			Size       uint32
			Rect, Work winRect
			Flags      uint32
			Name       [32]uint16
		}{}
		info.Size = uint32(unsafe.Sizeof(info))
		if result, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); result != 0 {
			gameMonitor = syscall.UTF16ToString(info.Name[:])
		}
	}
	getSizes := user32.NewProc("GetDisplayConfigBufferSizes")
	query := user32.NewProc("QueryDisplayConfig")
	const onlyActivePaths = 2
	for attempt := 0; attempt < 3; attempt++ {
		var pathCount, modeCount uint32
		result, _, _ := getSizes.Call(onlyActivePaths, uintptr(unsafe.Pointer(&pathCount)), uintptr(unsafe.Pointer(&modeCount)))
		if result != 0 {
			return nil, fmt.Errorf("GetDisplayConfigBufferSizes: %w", syscall.Errno(result))
		}
		if pathCount == 0 {
			return nil, nil
		}
		paths := make([]displayPath, pathCount)
		modes := make([][8]uint64, max(1, modeCount))
		result, _, _ = query.Call(onlyActivePaths, uintptr(unsafe.Pointer(&pathCount)), uintptr(unsafe.Pointer(&paths[0])),
			uintptr(unsafe.Pointer(&modeCount)), uintptr(unsafe.Pointer(&modes[0])), 0)
		if result == uintptr(syscall.ERROR_INSUFFICIENT_BUFFER) {
			continue
		}
		if result != 0 {
			return nil, fmt.Errorf("QueryDisplayConfig: %w", syscall.Errno(result))
		}
		displays := make([]displayHDR, 0, pathCount)
		for _, path := range paths[:pathCount] {
			displays = append(displays, readDisplayHDR(path, gameMonitor))
		}
		return displays, nil
	}
	return nil, fmt.Errorf("display topology kept changing")
}

func readDisplayHDR(path displayPath, gameMonitor string) displayHDR {
	source := struct {
		Header displayHeader
		Name   [32]uint16
	}{}
	source.Header = displayHeader{1, uint32(unsafe.Sizeof(source)), path.Source.Adapter, path.Source.ID}
	displayDeviceInfo.Call(uintptr(unsafe.Pointer(&source)))
	name := syscall.UTF16ToString(source.Name[:])
	report := displayHDR{
		Monitor: name, TargetID: path.Target.ID, GameMonitor: name != "" && name == gameMonitor,
		State: "unknown",
	}
	color := struct {
		Header                displayHeader
		Flags, Encoding, Bits uint32
		ActiveMode            uint32
	}{}
	color.Header = displayHeader{15, uint32(unsafe.Sizeof(color)), path.Target.Adapter, path.Target.ID}
	result, _, _ := displayDeviceInfo.Call(uintptr(unsafe.Pointer(&color)))
	if result == 0 {
		report.Query, report.BitsPerChannel = "advanced color info 2", color.Bits
		supported, enabled := color.Flags&(1<<4) != 0, color.Flags&(1<<5) != 0
		report.Supported, report.UserEnabled = &supported, &enabled
		switch color.ActiveMode {
		case 0, 1:
			report.State = "off"
		case 2:
			report.State = "on"
		}
		return report
	}
	color.Header.Type, color.Header.Size = 9, uint32(unsafe.Offsetof(color.ActiveMode))
	legacyResult, _, _ := displayDeviceInfo.Call(uintptr(unsafe.Pointer(&color)))
	if legacyResult == 0 {
		report.Query, report.BitsPerChannel = "advanced color info", color.Bits
		if color.Flags&(1<<1) == 0 {
			report.State = "off"
		}
	} else {
		report.Query = fmt.Sprintf("DisplayConfigGetDeviceInfo returned %d / %d", result, legacyResult)
	}
	return report
}
