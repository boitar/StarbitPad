package switchusb

import (
	"math"
	"testing"
)

func TestDecodeStickUsesDistinctXAndYBitPacking(t *testing.T) {
	x, y := decodeStick(0xbc, 0xea, 0x5a)
	if x != 0xabc {
		t.Fatalf("x = %#x, want 0xabc", x)
	}
	if y != 0x5ae {
		t.Fatalf("y = %#x, want 0x5ae", y)
	}
}

func TestDecodeReportStickCenterAndMaximum(t *testing.T) {
	center := make([]byte, inputReportBytes)
	center[12], center[13] = 0x08, 0x80
	center[15], center[16] = 0x08, 0x80
	state, err := decodeReport("switch2-usb:center", "device", productPro, center)
	if err != nil {
		t.Fatal(err)
	}
	for axis, value := range state.Axes {
		if value != 0 {
			t.Errorf("center axis %d = %v, want 0", axis, value)
		}
	}

	maximum := make([]byte, inputReportBytes)
	maximum[11], maximum[12], maximum[13] = 0xff, 0xff, 0xff
	maximum[14], maximum[15], maximum[16] = 0xff, 0xff, 0xff
	state, err = decodeReport("switch2-usb:max", "device", productPro, maximum)
	if err != nil {
		t.Fatal(err)
	}
	for _, axis := range []int{0, 2} {
		if math.Abs(state.Axes[axis]-normalizeStick(4095)) > 1e-12 {
			t.Errorf("maximum X axis %d = %v, want %v", axis, state.Axes[axis], normalizeStick(4095))
		}
	}
	for _, axis := range []int{1, 3} {
		if math.Abs(state.Axes[axis]-normalizeStick(4095)) > 1e-12 {
			t.Errorf("maximum Y axis %d = %v, want %v", axis, state.Axes[axis], normalizeStick(4095))
		}
	}
}

func TestDecodeReportAsymmetricAxes(t *testing.T) {
	report := make([]byte, inputReportBytes)
	report[11], report[12], report[13] = 0xbc, 0xea, 0x5a
	report[14], report[15], report[16] = 0x21, 0x43, 0x65
	state, err := decodeReport("switch2-usb:fixture", "device", productPro, report)
	if err != nil {
		t.Fatal(err)
	}
	want := [4]float64{
		normalizeStick(0xabc), normalizeStick(0x5ae),
		normalizeStick(0x321), normalizeStick(0x654),
	}
	for index := range want {
		if math.Abs(state.Axes[index]-want[index]) > 1e-12 {
			t.Errorf("axis %d = %v, want %v", index, state.Axes[index], want[index])
		}
	}
}

func TestDecodeReportRejectsShortAndUnknownReports(t *testing.T) {
	if _, err := decodeReport("switch2-usb:short", "device", productPro, make([]byte, inputReportBytes-1)); err == nil {
		t.Fatal("short report unexpectedly decoded")
	}
	if _, err := decodeReport("switch2-usb:unknown", "device", 0xffff, make([]byte, inputReportBytes)); err == nil {
		t.Fatal("unknown product unexpectedly decoded")
	}
}

func TestSupportedUSBProducts(t *testing.T) {
	for _, product := range []uint16{productPro, productLeft, productRight, productGamepad} {
		if !supportsProduct(product) {
			t.Errorf("product %#04x not supported", product)
		}
	}
	if supportsProduct(0x2068) {
		t.Fatal("unlisted product unexpectedly supported")
	}
}

func TestDecodeReportMapsButtonsTriggersAndProducts(t *testing.T) {
	report := make([]byte, inputReportBytes)
	report[5], report[6], report[7], report[8] = 0xcf, 0x7f, 0xcf, 0x03
	state, err := decodeReport("switch2-usb:pro", "device", productPro, report)
	if err != nil {
		t.Fatal(err)
	}
	for _, button := range []string{"south", "east", "west", "north", "lb", "rb", "back", "start", "l3", "r3", "dpadDown", "dpadUp", "dpadRight", "dpadLeft", "zl", "zr", "home", "capture", "c", "paddleL", "paddleR"} {
		if !state.Buttons[button] {
			t.Errorf("button %q = false, want true", button)
		}
	}
	if state.Triggers != [2]float64{1, 1} {
		t.Errorf("triggers = %v, want [1 1]", state.Triggers)
	}

	left, err := decodeReport("switch2-usb:left", "left", productLeft, report)
	if err != nil {
		t.Fatal(err)
	}
	if left.Axes[2] != 0 || left.Axes[3] != 0 {
		t.Errorf("left controller unexpectedly reports right axes: %v", left.Axes)
	}
	right, err := decodeReport("switch2-usb:right", "right", productRight, report)
	if err != nil {
		t.Fatal(err)
	}
	if right.Axes[0] != 0 || right.Axes[1] != 0 {
		t.Errorf("right controller unexpectedly reports left axes: %v", right.Axes)
	}
}
