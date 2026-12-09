package gamepad

import (
	"bytes"
	"strings"
)

func classify(name string, vendor, product uint16, gamepadType uint32) string {
	lower := strings.ToLower(name)
	switch {
	case vendor == 0x057e && isSwitch2Product(product):
		return "switch2"
	case vendor == 0x057e || strings.Contains(lower, "switch pro") || strings.Contains(lower, "joy-con"):
		return "switch1"
	case vendor == 0x054c || strings.Contains(lower, "dualsense") || strings.Contains(lower, "dualshock") || strings.Contains(lower, "ps4") || strings.Contains(lower, "ps5") || gamepadType == 5 || gamepadType == 6:
		return "ps5"
	case vendor == 0x045e || strings.Contains(lower, "xbox") || gamepadType == 2 || gamepadType == 3:
		return "xbox"
	default:
		return ""
	}
}

func isSwitch2Product(product uint16) bool {
	switch product {
	case 0x2066, 0x2067, 0x2069, 0x2073:
		return true
	default:
		return false
	}
}

func normalizeSignedAxis(value int16) float64 {
	if value < 0 {
		return float64(value) / 32768
	}
	return float64(value) / 32767
}

func normalizeTriggerAxis(value int16) float64 {
	if value <= 0 {
		return 0
	}
	if value >= 32767 {
		return 1
	}
	return float64(value) / 32767
}

func containsCString(contents []byte, value string) bool {
	return bytes.Contains(contents, []byte(value+"\x00"))
}

func missingXInputSlots(present map[uint32]struct{}, slots []uint32) []uint32 {
	missing := make([]uint32, 0, len(slots))
	for _, slot := range slots {
		if _, ok := present[slot]; !ok {
			missing = append(missing, slot)
		}
	}
	return missing
}
