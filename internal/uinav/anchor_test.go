package uinav

import "testing"

func TestResolveUnityAnchor(t *testing.T) {
	tests := []struct {
		name   string
		client Client
		anchor Anchor
		want   Point
	}{
		{"1080p top left", Client{Point{}, 1920, 1080}, Anchor{"top-left", 77, 216}, Point{77, 216}},
		{"1440p top center", Client{Point{}, 2560, 1440}, Anchor{"top-center", -167, 67}, Point{1057, 89}},
		{"4K bottom right", Client{Point{}, 3840, 2160}, Anchor{"bottom-right", -86, -67}, Point{3668, 2026}},
		{"16:10 center", Client{Point{}, 2560, 1600}, Anchor{"center", 100, -100}, Point{1428, 652}},
		{"ultrawide top right", Client{Point{}, 3440, 1440}, Anchor{"top-right", -614, 56}, Point{2621, 75}},
		{"window bottom left", Client{Point{-1400, 200}, 1920, 1080}, Anchor{"bottom-left", 200, -35}, Point{-1200, 1245}},
		{"window bottom center", Client{Point{100, -400}, 1920, 1080}, Anchor{"bottom-center", 42, -25}, Point{1102, 655}},
		{"upper bound", Client{Point{-40, 20}, 100, 100}, Anchor{"bottom-right", 10, 10}, Point{59, 119}},
		{"lower bound", Client{Point{-40, 20}, 100, 100}, Anchor{"top-left", -10, -10}, Point{-40, 20}},
		{"empty client", Client{Point{-40, 20}, 0, 0}, Anchor{"top-right", 10, 10}, Point{-40, 20}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.anchor.Resolve(test.client); got != test.want {
				t.Fatalf("Resolve() = %v, want %v", got, test.want)
			}
		})
	}
}
