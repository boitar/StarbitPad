package gamepad

import "testing"

func TestClassificationAndXInputSlotDeduplication(t *testing.T) {
	tests := []struct {
		name        string
		vendor      uint16
		product     uint16
		gamepadType uint32
		want        string
	}{
		{name: "Switch 2 Pro", vendor: 0x057e, product: 0x2069, want: "switch2"},
		{name: "Switch Pro", vendor: 0x057e, product: 0x2009, want: "switch1"},
		{name: "PS4 controller", vendor: 0x054c, want: "ps5"},
		{name: "DualSense", want: "ps5"},
		{name: "Xbox controller", vendor: 0x045e, want: "xbox"},
		{name: "standard controller", gamepadType: 1, want: ""},
	}
	for _, test := range tests {
		if got := classify(test.name, test.vendor, test.product, test.gamepadType); got != test.want {
			t.Errorf("classify(%q) = %q, want %q", test.name, got, test.want)
		}
	}
	present := map[uint32]struct{}{1: {}}
	if got := missingXInputSlots(present, []uint32{0, 1, 2, 3}); len(got) != 3 || got[0] != 0 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("unrepresented XInput slots = %v", got)
	}
}

func TestAxisNormalizationEndpoints(t *testing.T) {
	if normalizeSignedAxis(-32768) != -1 || normalizeSignedAxis(32767) != 1 {
		t.Fatal("signed axis endpoints are not normalized to [-1, 1]")
	}
	for _, test := range []struct {
		name  string
		value int16
		want  float64
	}{
		{name: "zero", value: 0, want: 0},
		{name: "maximum", value: 32767, want: 1},
		{name: "negative clamp", value: -1, want: 0},
	} {
		if got := normalizeTriggerAxis(test.value); got != test.want {
			t.Errorf("normalizeTriggerAxis(%d) = %v, want %v", test.value, got, test.want)
		}
	}
}

func TestContainsCStringRequiresNULTerminator(t *testing.T) {
	if !containsCString([]byte("SDL_HIDAPI_LIBUSB\x00SDL_HIDAPI_LIBUSB_WHITELIST\x00"), "SDL_HIDAPI_LIBUSB") {
		t.Fatal("exact NUL-terminated string was not found")
	}
	for _, contents := range [][]byte{
		[]byte("SDL_HIDAPILIBUSB_WHITELIST\x00"),
		[]byte("SDL_HIDAPILIBUSB_GAMECUBE\x00"),
	} {
		if containsCString(contents, "SDL_HIDAPILIBUSB") {
			t.Errorf("accepted a prefixed/suffixed symbol without an exact NUL string: %q", contents)
		}
	}
}
