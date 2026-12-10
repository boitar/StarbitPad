package hud

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestParseICOAndTrayPNGMatchPixelAssets(t *testing.T) {
	icoPath := filepath.Join("..", "..", "assets", "icons", "starbitpad.ico")
	icoData, err := os.ReadFile(icoPath)
	if err != nil {
		t.Fatalf("read %s: %v", icoPath, err)
	}
	entries, err := ParseICO(icoData)
	if err != nil {
		t.Fatalf("ParseICO: %v", err)
	}
	if len(entries) != 5 {
		t.Fatalf("ico entry count = %d, want 5 (16/32/64/128/256)", len(entries))
	}
	wantSizes := []int{16, 32, 64, 128, 256}
	for i, want := range wantSizes {
		if entries[i].Width != want || entries[i].Height != want {
			t.Fatalf("entry[%d] = %dx%d, want %dx%d", i, entries[i].Width, entries[i].Height, want, want)
		}
	}

	// Verify 16px & 32px tray PNG extraction matches starbitpad-16.png and starbitpad-32.png pixel-for-pixel.
	for _, tc := range []struct {
		size int
		ref  string
	}{
		{16, filepath.Join("..", "..", "assets", "icons", "starbitpad-16.png")},
		{32, filepath.Join("..", "..", "assets", "icons", "starbitpad-32.png")},
	} {
		gotBytes, err := TrayPNGFromICO(icoData, tc.size)
		if err != nil {
			t.Fatalf("TrayPNGFromICO(%d): %v", tc.size, err)
		}
		gotImg, err := png.Decode(bytes.NewReader(gotBytes))
		if err != nil {
			t.Fatalf("decode TrayPNGFromICO(%d): %v", tc.size, err)
		}
		refBytes, err := os.ReadFile(tc.ref)
		if err != nil {
			t.Fatalf("read %s: %v", tc.ref, err)
		}
		refImg, err := png.Decode(bytes.NewReader(refBytes))
		if err != nil {
			t.Fatalf("decode %s: %v", tc.ref, err)
		}
		if gotImg.Bounds() != refImg.Bounds() {
			t.Fatalf("size %d bounds = %v, want %v", tc.size, gotImg.Bounds(), refImg.Bounds())
		}
		b := refImg.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				gr, gg, gb, ga := gotImg.At(x, y).RGBA()
				rr, rg, rb, ra := refImg.At(x, y).RGBA()
				if gr != rr || gg != rg || gb != rb || ga != ra {
					t.Fatalf("size %d pixel (%d,%d) mismatch: got (%d,%d,%d,%d) want (%d,%d,%d,%d)",
						tc.size, x, y, gr, gg, gb, ga, rr, rg, rb, ra)
				}
			}
		}
	}
}
