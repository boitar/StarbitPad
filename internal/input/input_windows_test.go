//go:build windows

package input

import (
	"encoding/binary"
	"testing"
)

func TestBuildKeyboardInputLeftCtrlResolvesScanCodeWithZeroVK(t *testing.T) {
	for _, name := range []string{"LCTRL", "LeftCtrl"} {
		down, err := buildKeyboardInput(name, true)
		if err != nil {
			t.Fatalf("buildKeyboardInput(%q, true): %v", name, err)
		}
		if down.typ != inputKeyboard {
			t.Fatalf("%q down type = %d, want %d", name, down.typ, inputKeyboard)
		}
		vk := binary.LittleEndian.Uint16(down.union[0:2])
		scan := binary.LittleEndian.Uint16(down.union[2:4])
		flags := binary.LittleEndian.Uint32(down.union[4:8])
		if vk != 0 || scan != 0x1d || flags != keyScanCode {
			t.Fatalf("%q down = (vk=%#x scan=%#x flags=%#x), want (0x0, 0x1d, %#x)", name, vk, scan, flags, keyScanCode)
		}

		up, err := buildKeyboardInput(name, false)
		if err != nil {
			t.Fatalf("buildKeyboardInput(%q, false): %v", name, err)
		}
		upVK := binary.LittleEndian.Uint16(up.union[0:2])
		upScan := binary.LittleEndian.Uint16(up.union[2:4])
		upFlags := binary.LittleEndian.Uint32(up.union[4:8])
		if upVK != 0 || upScan != 0x1d || upFlags != (keyScanCode|keyUp) {
			t.Fatalf("%q up = (vk=%#x scan=%#x flags=%#x), want (0x0, 0x1d, %#x)", name, upVK, upScan, upFlags, keyScanCode|keyUp)
		}
	}

	// Extended right-control must also keep wVk == 0 while setting KEYEVENTF_EXTENDEDKEY.
	rctrlDown, err := buildKeyboardInput("RCTRL", true)
	if err != nil {
		t.Fatalf("buildKeyboardInput(RCTRL, true): %v", err)
	}
	if vk := binary.LittleEndian.Uint16(rctrlDown.union[0:2]); vk != 0 {
		t.Fatalf("RCTRL wVk = %#x, want 0", vk)
	}
	if scan := binary.LittleEndian.Uint16(rctrlDown.union[2:4]); scan != 0x1d {
		t.Fatalf("RCTRL wScan = %#x, want 0x1d", scan)
	}
	if flags := binary.LittleEndian.Uint32(rctrlDown.union[4:8]); flags != (keyScanCode | keyExtended) {
		t.Fatalf("RCTRL flags = %#x, want %#x", flags, keyScanCode|keyExtended)
	}
}

func TestBuildMouseInputRightButtonResolvesDownAndUpFlags(t *testing.T) {
	for _, name := range []string{"MOUSE_RIGHT", "MouseRight"} {
		down, ok := buildMouseInput(name, true)
		if !ok {
			t.Fatalf("buildMouseInput(%q, true) returned false", name)
		}
		if down.typ != inputMouse {
			t.Fatalf("%q down type = %d, want %d", name, down.typ, inputMouse)
		}
		downData := binary.LittleEndian.Uint32(down.union[mouseDataOffset : mouseDataOffset+4])
		downFlags := binary.LittleEndian.Uint32(down.union[12:16])
		if downData != 0 || downFlags != mouseRightDown {
			t.Fatalf("%q down = (data=%#x flags=%#x), want (0, %#x)", name, downData, downFlags, mouseRightDown)
		}

		up, ok := buildMouseInput(name, false)
		if !ok {
			t.Fatalf("buildMouseInput(%q, false) returned false", name)
		}
		upData := binary.LittleEndian.Uint32(up.union[mouseDataOffset : mouseDataOffset+4])
		upFlags := binary.LittleEndian.Uint32(up.union[12:16])
		if upData != 0 || upFlags != mouseRightUp {
			t.Fatalf("%q up = (data=%#x flags=%#x), want (0, %#x)", name, upData, upFlags, mouseRightUp)
		}
	}
}

func TestBuildWheelInputPreservesSubDetentAndFullDetentDeltas(t *testing.T) {
	for _, delta := range []int{24, -24, 120, -120} {
		ev := buildWheelInput(delta)
		if ev.typ != inputMouse {
			t.Fatalf("delta=%d type=%d, want %d", delta, ev.typ, inputMouse)
		}
		gotData := int32(binary.LittleEndian.Uint32(ev.union[mouseDataOffset : mouseDataOffset+4]))
		gotFlags := binary.LittleEndian.Uint32(ev.union[12:16])
		if int(gotData) != delta || gotFlags != mouseWheel {
			t.Fatalf("delta=%d built (data=%d flags=%#x), want (%d, %#x)", delta, gotData, gotFlags, delta, mouseWheel)
		}
	}
}
