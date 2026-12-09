package ble

import (
	"math"
	"testing"
)

func TestParseReport09MatchesBLECharacteristicLayout(t *testing.T) {
	report := make([]byte, 63)
	report[0] = 7 // report counter; BLE omits the report ID
	report[1] = 0x24
	report[2] = 0xe7 // right stick, plus, ZR, Y, A, B
	report[3] = 0xfe // left stick, minus, ZL, L, up, left, right
	report[4] = 0x1d // C, GL, GR, home
	report[5] = 0x00
	report[6] = 0xf0
	report[7] = 0xff // left X=0, Y=4095
	report[8] = 0x00
	report[9] = 0x08
	report[10] = 0x80 // right X=2048, Y=2048
	report[11] = 0x30
	report[12] = 0x00
	report[13] = 0x00
	report[14] = 0 // no optional motion payload

	got, err := ParseReport09(report)
	if err != nil {
		t.Fatal(err)
	}
	if got.Buttons != 0x07 {
		t.Fatalf("button compatibility bits = %#x, want %#x", got.Buttons, 0x07)
	}
	for _, name := range []string{"south", "east", "west", "lb", "back", "start", "l3", "zl", "zr", "dpadUp", "dpadLeft", "dpadRight", "home", "gl", "gr", "c"} {
		if !got.ButtonMap[name] {
			t.Errorf("button %q was not mapped", name)
		}
	}
	if got.ButtonMap["capture"] || got.ButtonMap["dpadDown"] || got.ButtonMap["north"] || got.ButtonMap["rb"] {
		t.Errorf("unset buttons were reported pressed: %+v", got.ButtonMap)
	}
	if got.Triggers != [2]float64{1, 1} {
		t.Errorf("digital triggers = %v, want both pressed", got.Triggers)
	}
	if got.Axes[0] != -1 || got.Axes[1] != 1 || math.Abs(got.Axes[2]) > 1e-9 || math.Abs(got.Axes[3]) > 1e-9 {
		t.Errorf("normalized X-right/Y-up axes = %v, want [-1 1 0 0]", got.Axes)
	}
	if !got.Valid || got.Connected || got.LastReport.IsZero() {
		t.Errorf("parsed report validity metadata = %+v", got)
	}
}

func TestParseReport05CommonCharacteristic(t *testing.T) {
	report := make([]byte, 63)
	report[4], report[5], report[6], report[7] = 0xc8, 0x53, 0x42, 0x01
	copy(report[10:16], []byte{0, 0xf0, 0xff, 0, 8, 0x80})
	got, err := ParseReport05(report)
	if err != nil {
		t.Fatal(err)
	}
	if got.Axes != [4]float64{-1, 1, 0, 0} || got.Triggers != [2]float64{0, 1} {
		t.Fatalf("axes %v, triggers %v", got.Axes, got.Triggers)
	}
	for _, button := range []string{"east", "rb", "start", "back", "guide", "lb", "dpadUp", "c", "paddleRight1"} {
		if !got.ButtonMap[button] {
			t.Errorf("missing %s", button)
		}
	}
	if _, err := ParseReport05(report[:15]); err == nil {
		t.Error("truncated common report accepted")
	}
}

func TestParseReport09RejectsTruncatedReports(t *testing.T) {
	for _, report := range [][]byte{
		nil,
		make([]byte, 14),
		append([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x28}, make([]byte, 39)...),
	} {
		if _, err := ParseReport09(report); err == nil {
			t.Errorf("ParseReport09(%d bytes) succeeded", len(report))
		}
	}
}
