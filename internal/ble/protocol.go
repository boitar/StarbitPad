package ble

import (
	"errors"
	"math"
	"time"
)

var ErrUnsupportedReport = errors.New("unsupported controller report")

const (
	minimumReport09Length = 15
	maximumReportAge      = 2 * time.Second
)

type State struct {
	Name       string          `json:"name"`
	Buttons    uint32          `json:"buttons"`
	ButtonMap  map[string]bool `json:"buttonMap"`
	Axes       [4]float64      `json:"axes"`
	Triggers   [2]float64      `json:"triggers"`
	LeftX      float64         `json:"leftX"`
	LeftY      float64         `json:"leftY"`
	RightX     float64         `json:"rightX"`
	RightY     float64         `json:"rightY"`
	Connected  bool            `json:"connected"`
	Valid      bool            `json:"valid"`
	LastReport time.Time       `json:"lastReport"`
}

// ParseReport09 parses the Pro Controller 2 BLE input characteristic. BLE
// omits the report ID, so byte zero is the counter and byte two starts buttons.
func ParseReport09(report []byte) (State, error) {
	if len(report) < minimumReport09Length {
		return State{}, ErrUnsupportedReport
	}
	motionLength := int(report[14])
	if len(report) < minimumReport09Length+motionLength {
		return State{}, ErrUnsupportedReport
	}

	buttonsLeft := report[3]
	buttonsRight := report[2]
	buttonsExtra := report[4]
	pressed := func(value byte, mask byte) bool { return value&mask != 0 }
	buttonMap := map[string]bool{
		"south": pressed(buttonsRight, 0x01), "east": pressed(buttonsRight, 0x02),
		"west": pressed(buttonsRight, 0x04), "north": pressed(buttonsRight, 0x08),
		"rb": pressed(buttonsRight, 0x10), "zr": pressed(buttonsRight, 0x20),
		"start": pressed(buttonsRight, 0x40), "back": pressed(buttonsLeft, 0x40),
		"r3": pressed(buttonsRight, 0x80), "l3": pressed(buttonsLeft, 0x80),
		"lb": pressed(buttonsLeft, 0x10), "zl": pressed(buttonsLeft, 0x20),
		"dpadUp": pressed(buttonsLeft, 0x08), "dpadDown": pressed(buttonsLeft, 0x01),
		"dpadLeft": pressed(buttonsLeft, 0x04), "dpadRight": pressed(buttonsLeft, 0x02),
		"home": pressed(buttonsExtra, 0x01), "capture": pressed(buttonsExtra, 0x02),
		"gr": pressed(buttonsExtra, 0x04), "gl": pressed(buttonsExtra, 0x08),
		"c": pressed(buttonsExtra, 0x10),
	}
	leftX := unpack12(report[5], report[6])
	leftY := unpack12Y(report[6], report[7])
	rightX := unpack12(report[8], report[9])
	rightY := unpack12Y(report[9], report[10])
	return makeState(buttonMap, leftX, leftY, rightX, rightY), nil
}

// ParseReport05 decodes the distinct common input characteristic, which starts
// with a four-byte counter and omits the USB report ID.
func ParseReport05(report []byte) (State, error) {
	if len(report) < 16 {
		return State{}, ErrUnsupportedReport
	}
	right, center, left, rear := report[4], report[5], report[6], report[7]
	buttonMap := map[string]bool{
		"south": right&0x04 != 0, "east": right&0x08 != 0,
		"west": right&0x01 != 0, "north": right&0x02 != 0,
		"rb": right&0x40 != 0, "zr": right&0x80 != 0,
		"start": center&0x02 != 0, "back": center&0x01 != 0,
		"r3": center&0x04 != 0, "l3": center&0x08 != 0,
		"lb": left&0x40 != 0, "zl": left&0x80 != 0,
		"dpadUp": left&0x02 != 0, "dpadDown": left&0x01 != 0,
		"dpadLeft": left&0x08 != 0, "dpadRight": left&0x04 != 0,
		"home": center&0x10 != 0, "capture": center&0x20 != 0,
		"gr": rear&0x01 != 0, "gl": rear&0x02 != 0, "c": center&0x40 != 0,
	}
	return makeState(buttonMap,
		unpack12(report[10], report[11]), unpack12Y(report[11], report[12]),
		unpack12(report[13], report[14]), unpack12Y(report[14], report[15])), nil
}

func makeState(buttonMap map[string]bool, leftX, leftY, rightX, rightY uint16) State {
	axes := [4]float64{normalize12(leftX), normalize12(leftY), normalize12(rightX), normalize12(rightY)}
	triggers := [2]float64{boolFloat(buttonMap["zl"]), boolFloat(buttonMap["zr"])}
	buttonMap["guide"] = buttonMap["home"]
	buttonMap["misc1"] = buttonMap["capture"]
	buttonMap["paddleLeft1"], buttonMap["paddleRight1"] = buttonMap["gl"], buttonMap["gr"]
	var buttons uint32
	for index, name := range []string{"south", "east", "west", "north"} {
		if buttonMap[name] {
			buttons |= 1 << index
		}
	}
	return State{
		Buttons: buttons, ButtonMap: buttonMap, Axes: axes, Triggers: triggers,
		LeftX: axes[0], LeftY: axes[1], RightX: axes[2], RightY: axes[3],
		Valid: true, LastReport: time.Now(),
	}
}

func unpack12(low, high byte) uint16 {
	return uint16(low) | uint16(high&0x0f)<<8
}

func unpack12Y(middle, last byte) uint16 {
	return uint16(middle>>4) | uint16(last)<<4
}

func normalize12(value uint16) float64 {
	if value < 2048 {
		return float64(int(value)-2048) / 2048
	}
	return math.Min(1, float64(int(value)-2048)/2047)
}

func boolFloat(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
