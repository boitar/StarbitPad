package hud

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
)

var pngSignature = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

// ICOEntry represents one image frame extracted from a Windows .ico container.
type ICOEntry struct {
	Width  int
	Height int
	Data   []byte
}

// ParseICO parses a Windows .ico payload into its directory entries.
func ParseICO(ico []byte) ([]ICOEntry, error) {
	if len(ico) < 6 {
		return nil, fmt.Errorf("ico too short: %d bytes", len(ico))
	}
	le := binary.LittleEndian
	reserved := le.Uint16(ico[0:2])
	typ := le.Uint16(ico[2:4])
	count := int(le.Uint16(ico[4:6]))
	if reserved != 0 || typ != 1 || count == 0 {
		return nil, fmt.Errorf("invalid ico header: reserved=%d type=%d count=%d", reserved, typ, count)
	}
	if len(ico) < 6+count*16 {
		return nil, fmt.Errorf("truncated ico directory for %d entries", count)
	}
	entries := make([]ICOEntry, 0, count)
	for i := 0; i < count; i++ {
		off := 6 + i*16
		w := int(ico[off])
		if w == 0 {
			w = 256
		}
		h := int(ico[off+1])
		if h == 0 {
			h = 256
		}
		size := int(le.Uint32(ico[off+8 : off+12]))
		dataOff := int(le.Uint32(ico[off+12 : off+16]))
		if size <= 0 || dataOff < 0 || dataOff+size > len(ico) {
			return nil, fmt.Errorf("ico entry %d out of bounds (off=%d size=%d len=%d)", i, dataOff, size, len(ico))
		}
		entries = append(entries, ICOEntry{
			Width:  w,
			Height: h,
			Data:   ico[dataOff : dataOff+size],
		})
	}
	return entries, nil
}

// SelectICOEntry chooses the sharpest frame for targetSize: exact match first,
// otherwise the smallest frame >= targetSize, otherwise the largest frame.
func SelectICOEntry(entries []ICOEntry, targetSize int) (ICOEntry, bool) {
	if len(entries) == 0 {
		return ICOEntry{}, false
	}
	if targetSize <= 0 {
		targetSize = 32
	}
	bestIdx := -1
	for i, e := range entries {
		if e.Width == targetSize && e.Height == targetSize {
			return e, true
		}
		if e.Width >= targetSize {
			if bestIdx < 0 || e.Width < entries[bestIdx].Width {
				bestIdx = i
			}
		}
	}
	if bestIdx >= 0 {
		return entries[bestIdx], true
	}
	largest := 0
	for i := 1; i < len(entries); i++ {
		if entries[i].Width > entries[largest].Width {
			largest = i
		}
	}
	return entries[largest], true
}

// TrayPNGFromICO extracts the crisp frame matching targetSize from an embedded
// .ico file and returns lossless PNG bytes suitable for MyGo's system tray.
func TrayPNGFromICO(ico []byte, targetSize int) ([]byte, error) {
	entries, err := ParseICO(ico)
	if err != nil {
		return nil, err
	}
	entry, ok := SelectICOEntry(entries, targetSize)
	if !ok {
		return nil, fmt.Errorf("ico contains no usable icon entry")
	}
	if bytes.HasPrefix(entry.Data, pngSignature) {
		return bytes.Clone(entry.Data), nil
	}
	return dibEntryToPNG(entry)
}

func dibEntryToPNG(entry ICOEntry) ([]byte, error) {
	if len(entry.Data) < 40 {
		return nil, fmt.Errorf("ico DIB entry too short: %d bytes", len(entry.Data))
	}
	le := binary.LittleEndian
	hdrSize := int(le.Uint32(entry.Data[0:4]))
	w := int(int32(le.Uint32(entry.Data[4:8])))
	h := int(int32(le.Uint32(entry.Data[8:12]))) / 2
	bpp := le.Uint16(entry.Data[14:16])
	comp := le.Uint32(entry.Data[16:20])
	if hdrSize < 40 || w <= 0 || h <= 0 || bpp != 32 || comp != 0 {
		return nil, fmt.Errorf("unsupported ico DIB format: hdr=%d %dx%d bpp=%d comp=%d", hdrSize, w, h, bpp, comp)
	}
	pixelBytes := w * h * 4
	if hdrSize+pixelBytes > len(entry.Data) {
		return nil, fmt.Errorf("truncated ico DIB pixel payload")
	}
	src := entry.Data[hdrSize : hdrSize+pixelBytes]
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		srcRow := (h - 1 - y) * w * 4
		dstRow := y * img.Stride
		for x := 0; x < w; x++ {
			b := src[srcRow+x*4]
			g := src[srcRow+x*4+1]
			r := src[srcRow+x*4+2]
			a := src[srcRow+x*4+3]
			img.Pix[dstRow+x*4] = r
			img.Pix[dstRow+x*4+1] = g
			img.Pix[dstRow+x*4+2] = b
			img.Pix[dstRow+x*4+3] = a
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
