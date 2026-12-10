package uinav

import (
	"errors"
	"strings"
	"testing"
	"unsafe"
)

func TestBitmapInfoHeaderLayout(t *testing.T) {
	if got := unsafe.Sizeof(bitmapInfoHeader{}); got != 40 {
		t.Fatalf("BITMAPINFOHEADER size = %d, want 40", got)
	}
}

func TestPixelBoundsAndDecodeDIBPixelsBGRX(t *testing.T) {
	if _, _, _, ok := pixelBounds(nil); ok {
		t.Fatal("empty points should not produce valid bounds")
	}
	if _, _, _, ok := pixelBounds([]Point{{0, 0}, {10000, 10000}}); ok {
		t.Fatal("oversized bounds should be rejected")
	}

	// Include negative multi-monitor coordinates and verify compact bounding box + BGRX decode.
	points := []Point{
		{-100, 200},
		{-97, 200},
		{-98, 202},
		{-100, 202},
	}
	origin, width, height, ok := pixelBounds(points)
	if !ok || origin != (Point{-100, 200}) || width != 4 || height != 3 {
		t.Fatalf("bounds = (%v, %dx%d, ok=%v), want ({-100 200}, 4x3, true)", origin, width, height, ok)
	}

	buf := make([]byte, width*height*4)
	putBGRX := func(x, y int, c RGB) {
		off := y*width*4 + x*4
		buf[off] = c[2]   // B
		buf[off+1] = c[1] // G
		buf[off+2] = c[0] // R
		buf[off+3] = 0xff // X/A
	}
	want := []RGB{
		{250, 210, 95},
		{12, 34, 240},
		{180, 90, 45},
		{66, 93, 92},
	}
	putBGRX(0, 0, want[0])
	putBGRX(3, 0, want[1])
	putBGRX(2, 2, want[2])
	putBGRX(0, 2, want[3])

	got, err := decodeDIBPixels(buf, origin, width, height, points)
	if err != nil {
		t.Fatalf("decodeDIBPixels failed: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("decoded len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pixel[%d] at %v = %v, want %v", i, points[i], got[i], want[i])
		}
	}

	if _, err := decodeDIBPixels(buf[:4], origin, width, height, points); err == nil {
		t.Fatal("truncated DIB buffer should fail")
	}
	if _, err := decodeDIBPixels(buf, origin, width, height, []Point{{-95, 200}}); err == nil {
		t.Fatal("out-of-bounds point should fail")
	}
}

func TestSamplePixelsFromDCOffscreenSingleBitBlt(t *testing.T) {
	// Create a private offscreen 32-bit top-down DIB DC with known colors and read them
	// through the exact production samplePixelsFromDC path (no desktop or game window touched).
	const srcW, srcH = 64, 48
	srcDC, _, err := createCompatibleDC.Call(0)
	if srcDC == 0 {
		t.Fatalf("CreateCompatibleDC: %v", err)
	}
	defer deleteDC.Call(srcDC)

	info := bitmapInfo{
		Header: bitmapInfoHeader{
			Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			Width:       srcW,
			Height:      -srcH,
			Planes:      1,
			BitCount:    32,
			Compression: biRGB,
		},
	}
	var srcBits unsafe.Pointer
	srcBitmap, _, err := createDIBSection.Call(srcDC, uintptr(unsafe.Pointer(&info)), dibRGBColors, uintptr(unsafe.Pointer(&srcBits)), 0, 0)
	if srcBitmap == 0 || srcBits == nil {
		t.Fatalf("CreateDIBSection: %v", err)
	}
	defer deleteObject.Call(srcBitmap)
	prev, _, err := selectObject.Call(srcDC, srcBitmap)
	if prev == 0 || prev == ^uintptr(0) {
		t.Fatalf("SelectObject: %v", err)
	}
	defer selectObject.Call(srcDC, prev)

	raw := unsafe.Slice((*byte)(srcBits), srcW*srcH*4)
	expected := map[Point]RGB{
		{5, 3}:   {255, 12, 34},
		{60, 3}:  {17, 240, 88},
		{31, 22}: {248, 210, 101},
		{5, 45}:  {66, 93, 92},
		{60, 45}: {94, 65, 23},
	}
	var points []Point
	for p, c := range expected {
		off := p.Y*srcW*4 + p.X*4
		raw[off] = c[2]   // B
		raw[off+1] = c[1] // G
		raw[off+2] = c[0] // R
		raw[off+3] = 0xff
		points = append(points, p)
	}
	gdiFlush.Call()

	got, sampleErr := samplePixelsFromDC(srcDC, points, sourceCopy)
	if sampleErr != nil {
		t.Fatalf("samplePixelsFromDC failed: %v", sampleErr)
	}
	if len(got) != len(points) {
		t.Fatalf("got %d pixels, want %d", len(got), len(points))
	}
	for i, p := range points {
		if got[i] != expected[p] {
			t.Fatalf("point %v = %v, want %v", p, got[i], expected[p])
		}
	}

	// GdiFlush returning 0 must fail and refuse to read unflushed DIB memory.
	origFlush := gdiFlushCall
	t.Cleanup(func() { gdiFlushCall = origFlush })
	gdiFlushCall = func() (uintptr, error) { return 0, errors.New("flush failed") }
	if pixels, err := samplePixelsFromDC(srcDC, points, sourceCopy); err == nil || pixels != nil || !strings.Contains(err.Error(), "GdiFlush") {
		t.Fatalf("GdiFlush failure did not propagate error: pixels=%v err=%v", pixels, err)
	}
	gdiFlushCall = origFlush

	// ReleaseDC returning 0 must propagate failure when sampling itself succeeded,
	// and preserve the original sampling error when sampling already failed.
	origGetDC, origReleaseDC := getDCCall, releaseDCCall
	t.Cleanup(func() {
		getDCCall = origGetDC
		releaseDCCall = origReleaseDC
	})
	getDCCall = func(uintptr) (uintptr, error) { return srcDC, nil }
	releaseDCCall = func(uintptr, uintptr) (uintptr, error) { return 0, errors.New("release failed") }
	if pixels, err := samplePixels(0, points, sourceCopy); err == nil || pixels != nil || !strings.Contains(err.Error(), "ReleaseDC") {
		t.Fatalf("ReleaseDC failure did not propagate: pixels=%v err=%v", pixels, err)
	}
	gdiFlushCall = func() (uintptr, error) { return 0, errors.New("flush failed") }
	if pixels, err := samplePixels(0, points, sourceCopy); err == nil || pixels != nil || !strings.Contains(err.Error(), "GdiFlush") {
		t.Fatalf("ReleaseDC failure overwrote prior error: pixels=%v err=%v", pixels, err)
	}
}

func TestOwnershipAnchorsCapsChecksAndPreservesSmallSets(t *testing.T) {
	small := []Point{{10, 20}, {30, 40}}
	if got := ownershipAnchors(small); len(got) != 2 {
		t.Fatalf("small set len = %d, want 2", len(got))
	}
	var many []Point
	for y := 20; y <= 1040; y += 170 {
		for x := 60; x <= 1860; x += 200 {
			many = append(many, Point{x, y})
		}
	}
	anchors := ownershipAnchors(many)
	if len(anchors) == 0 || len(anchors) > 6 {
		t.Fatalf("anchors len = %d, want 1..6 (from %d points)", len(anchors), len(many))
	}
	seen := make(map[Point]bool, len(anchors))
	for _, a := range anchors {
		if seen[a] {
			t.Fatalf("duplicate anchor %v", a)
		}
		seen[a] = true
	}
}
