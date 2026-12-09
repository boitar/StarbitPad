package switchusb

import (
	"errors"
	"fmt"
	"hash/fnv"

	"example.com/petit-planet-suite/internal/model"
)

const (
	vendorID         = 0x057e
	productPro       = 0x2069
	productLeft      = 0x2067
	productRight     = 0x2066
	productGamepad   = 0x2073
	inputReportBytes = 64
)

var errUnsupportedReport = errors.New("unsupported Switch 2 USB report")

func supportsProduct(product uint16) bool {
	switch product {
	case productPro, productLeft, productRight, productGamepad:
		return true
	default:
		return false
	}
}

func decodeReport(id, name string, product uint16, report []byte) (model.GamepadState, error) {
	if !supportsProduct(product) || len(report) < inputReportBytes {
		return model.GamepadState{}, errUnsupportedReport
	}
	buttons := map[string]bool{
		"south": false, "east": false, "west": false, "north": false,
		"lb": false, "rb": false, "back": false, "start": false,
		"l3": false, "r3": false, "dpadDown": false, "dpadUp": false,
		"dpadRight": false, "dpadLeft": false, "zl": false, "zr": false,
		"home": false, "capture": false, "c": false,
		"paddleL": false, "paddleR": false,
	}
	var axes [4]float64
	var triggers [2]float64

	switch product {
	case productPro:
		decodeStandardButtons(buttons, report)
		buttons["back"] = report[6]&0x01 != 0
		buttons["l3"] = report[6]&0x08 != 0
		buttons["r3"] = report[6]&0x04 != 0
		buttons["home"] = report[6]&0x10 != 0
		buttons["capture"] = report[6]&0x20 != 0
		buttons["c"] = report[6]&0x40 != 0
		buttons["paddleR"] = report[8]&0x01 != 0
		buttons["paddleL"] = report[8]&0x02 != 0
		buttons["lb"] = report[7]&0x40 != 0
		buttons["rb"] = report[5]&0x40 != 0
		buttons["zl"] = report[7]&0x80 != 0
		buttons["zr"] = report[5]&0x80 != 0
		axes = decodeBothSticks(report)
		triggers = [2]float64{boolFloat(buttons["zl"]), boolFloat(buttons["zr"])}
	case productGamepad:
		decodeFaceButtons(buttons, report[5])
		buttons["start"] = report[6]&0x02 != 0
		buttons["home"] = report[6]&0x10 != 0
		buttons["capture"] = report[6]&0x20 != 0
		buttons["c"] = report[6]&0x40 != 0
		buttons["dpadDown"] = report[7]&0x01 != 0
		buttons["dpadUp"] = report[7]&0x02 != 0
		buttons["dpadRight"] = report[7]&0x04 != 0
		buttons["dpadLeft"] = report[7]&0x08 != 0
		buttons["zl"] = report[7]&0x40 != 0
		buttons["lb"] = report[7]&0x80 != 0
		buttons["zr"] = report[5]&0x40 != 0
		buttons["rb"] = report[5]&0x80 != 0
		axes = decodeBothSticks(report)
		triggers = [2]float64{float64(report[61]) / 255, float64(report[62]) / 255}
	case productLeft:
		buttons["back"] = report[6]&0x01 != 0
		buttons["l3"] = report[6]&0x08 != 0
		buttons["capture"] = report[6]&0x20 != 0
		buttons["lb"] = report[7]&0x40 != 0
		buttons["zl"] = report[7]&0x80 != 0
		buttons["paddleL"] = report[8]&0x02 != 0
		buttons["dpadDown"] = report[7]&0x01 != 0
		buttons["dpadUp"] = report[7]&0x02 != 0
		buttons["dpadRight"] = report[7]&0x04 != 0
		buttons["dpadLeft"] = report[7]&0x08 != 0
		leftX, leftY := decodeStick(report[11], report[12], report[13])
		axes[0], axes[1] = normalizeStick(leftX), normalizeStick(leftY)
		triggers[0] = boolFloat(buttons["zl"])
	case productRight:
		decodeFaceButtons(buttons, report[5])
		buttons["start"] = report[6]&0x02 != 0
		buttons["r3"] = report[6]&0x04 != 0
		buttons["home"] = report[6]&0x10 != 0
		buttons["c"] = report[6]&0x40 != 0
		buttons["rb"] = report[5]&0x40 != 0
		buttons["zr"] = report[5]&0x80 != 0
		buttons["paddleR"] = report[8]&0x01 != 0
		rightX, rightY := decodeStick(report[14], report[15], report[16])
		axes[2], axes[3] = normalizeStick(rightX), normalizeStick(rightY)
		triggers[1] = boolFloat(buttons["zr"])
	}

	buttons["guide"], buttons["misc1"] = buttons["home"], buttons["capture"]
	buttons["paddleLeft1"], buttons["paddleRight1"] = buttons["paddleL"], buttons["paddleR"]
	return model.GamepadState{
		ID: id, Name: name, Ecosystem: "switch2",
		Axes: axes, Triggers: triggers, Buttons: buttons,
	}, nil
}

func decodeStandardButtons(buttons map[string]bool, report []byte) {
	decodeFaceButtons(buttons, report[5])
	buttons["back"] = report[6]&0x01 != 0
	buttons["start"] = report[6]&0x02 != 0
	buttons["r3"] = report[6]&0x04 != 0
	buttons["l3"] = report[6]&0x08 != 0
	buttons["home"] = report[6]&0x10 != 0
	buttons["capture"] = report[6]&0x20 != 0
	buttons["c"] = report[6]&0x40 != 0
	buttons["dpadDown"] = report[7]&0x01 != 0
	buttons["dpadUp"] = report[7]&0x02 != 0
	buttons["dpadRight"] = report[7]&0x04 != 0
	buttons["dpadLeft"] = report[7]&0x08 != 0
}

func decodeFaceButtons(buttons map[string]bool, value byte) {
	buttons["west"] = value&0x01 != 0
	buttons["north"] = value&0x02 != 0
	buttons["south"] = value&0x04 != 0
	buttons["east"] = value&0x08 != 0
}

func decodeBothSticks(report []byte) [4]float64 {
	leftX, leftY := decodeStick(report[11], report[12], report[13])
	rightX, rightY := decodeStick(report[14], report[15], report[16])
	return [4]float64{
		normalizeStick(leftX), normalizeStick(leftY),
		normalizeStick(rightX), normalizeStick(rightY),
	}
}

func decodeStick(first, middle, last byte) (uint16, uint16) {
	x := uint16(first) | (uint16(middle&0x0f) << 8)
	y := uint16(middle>>4) | (uint16(last) << 4)
	return x, y
}

func normalizeStick(value uint16) float64 {
	if value > 4095 {
		value = 4095
	}
	return float64(value)/2048 - 1
}

func boolFloat(value bool) float64 {
	if value {
		return 1
	}
	return 0
}

func deviceID(path string) string {
	return fmt.Sprintf("switch2-usb:%x", stablePathHash(path))
}

func stablePathHash(path string) uint64 {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(path))
	return hash.Sum64()
}
