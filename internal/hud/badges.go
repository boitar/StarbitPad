package hud

import "math"

// BadgeItem describes a single screen-space keycap hint badge anchored next to
// a backpack item detail action button.
type BadgeItem struct {
	Slot  int
	Label string
	X, Y  int
	Scale float64
}

// BadgeSurface holds a tightly-bounded premultiplied BGRA bitmap ready for
// Win32 UpdateLayeredWindow(ULW_ALPHA).
type BadgeSurface struct {
	X, Y          int
	Width, Height int
	Pixels        []byte
}

// BadgeLabel returns the controller-family-aware keycap text for backpack
// detail action slot 0..2:
//   - Xbox:   X / Y / LT
//   - PS5:    □ / △ / L2
//   - Switch: Y / X / ZL
func BadgeLabel(ecosystem string, slot int) string {
	switch ecosystem {
	case "ps5":
		switch slot {
		case 0:
			return "□"
		case 1:
			return "△"
		case 2:
			return "L2"
		}
	case "switch1", "switch2":
		switch slot {
		case 0:
			return "Y"
		case 1:
			return "X"
		case 2:
			return "ZL"
		}
	default:
		switch slot {
		case 0:
			return "X"
		case 1:
			return "Y"
		case 2:
			return "LT"
		}
	}
	return ""
}

// 7-pixel-tall crisp 8-bit pixel bitmap glyphs for controller keycap labels.
var badgeGlyphs = map[rune][]string{
	'X': {
		"#...#",
		"#...#",
		".#.#.",
		"..#..",
		".#.#.",
		"#...#",
		"#...#",
	},
	'Y': {
		"#...#",
		"#...#",
		".#.#.",
		"..#..",
		"..#..",
		"..#..",
		"..#..",
	},
	'L': {
		"#....",
		"#....",
		"#....",
		"#....",
		"#....",
		"#....",
		"#####",
	},
	'T': {
		"#####",
		"..#..",
		"..#..",
		"..#..",
		"..#..",
		"..#..",
		"..#..",
	},
	'Z': {
		"#####",
		"....#",
		"...#.",
		"..#..",
		".#...",
		"#....",
		"#####",
	},
	'2': {
		".###.",
		"#...#",
		"....#",
		"..##.",
		".#...",
		"#....",
		"#####",
	},
	'□': {
		"#######",
		"#.....#",
		"#.....#",
		"#.....#",
		"#.....#",
		"#.....#",
		"#######",
	},
	'△': {
		"...#...",
		"..#.#..",
		"..#.#..",
		".#...#.",
		".#...#.",
		"#.....#",
		"#######",
	},
}

type badgeRect struct {
	item   BadgeItem
	px     int
	cols   int
	rows   int
	left   int
	top    int
	width  int
	height int
}

func badgePixelUnit(scale float64) int {
	if math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0 {
		scale = 1
	}
	return max(2, int(math.Round(2*scale)))
}

func labelGridWidth(label string) int {
	runes := []rune(label)
	width := 0
	for i, r := range runes {
		g := badgeGlyphs[r]
		if len(g) == 0 {
			continue
		}
		if i > 0 {
			width += 2 // 2-unit gap between glyphs
		}
		width += len(g[0])
	}
	return width
}

func measureBadge(item BadgeItem) badgeRect {
	px := badgePixelUnit(item.Scale)
	glyphW := max(5, labelGridWidth(item.Label))
	// 1px border + 3px horizontal padding on each side, minimum 13 units wide (square-ish for single char).
	cols := max(13, glyphW+8)
	// 1px top border + 1px highlight + 2px pad + 7px glyph + 1px pad + 1px bevel + 1px bottom border = 14 units + 1 shadow row.
	rows := 14
	width := cols * px
	height := (rows + 1) * px
	left := item.X
	top := item.Y - (rows*px)/2
	return badgeRect{item: item, px: px, cols: cols, rows: rows, left: left, top: top, width: width, height: height}
}

// RenderBadges renders 1..3 warm-gold 8-bit pixel keycaps into a single
// tightly-bounded premultiplied BGRA bitmap.
func RenderBadges(items []BadgeItem) (BadgeSurface, bool) {
	if len(items) == 0 {
		return BadgeSurface{}, false
	}
	rects := make([]badgeRect, 0, len(items))
	for _, item := range items {
		if item.Label == "" {
			continue
		}
		rects = append(rects, measureBadge(item))
	}
	if len(rects) == 0 {
		return BadgeSurface{}, false
	}
	minX, minY := rects[0].left, rects[0].top
	maxX, maxY := rects[0].left+rects[0].width, rects[0].top+rects[0].height
	for _, r := range rects[1:] {
		minX = min(minX, r.left)
		minY = min(minY, r.top)
		maxX = max(maxX, r.left+r.width)
		maxY = max(maxY, r.top+r.height)
	}
	width, height := maxX-minX, maxY-minY
	if width <= 0 || height <= 0 {
		return BadgeSurface{}, false
	}
	buf := make([]byte, width*height*4)
	for _, r := range rects {
		drawKeycap(buf, width, height, r.left-minX, r.top-minY, r)
	}
	return BadgeSurface{X: minX, Y: minY, Width: width, Height: height, Pixels: buf}, true
}

func fillPremulBlock(buf []byte, surfW, surfH, x, y, size int, r, g, b, a uint8) {
	pr := uint8((int(r)*int(a) + 127) / 255)
	pg := uint8((int(g)*int(a) + 127) / 255)
	pb := uint8((int(b)*int(a) + 127) / 255)
	for dy := 0; dy < size; dy++ {
		py := y + dy
		if py < 0 || py >= surfH {
			continue
		}
		for dx := 0; dx < size; dx++ {
			px := x + dx
			if px < 0 || px >= surfW {
				continue
			}
			off := (py*surfW + px) * 4
			buf[off] = pb
			buf[off+1] = pg
			buf[off+2] = pr
			buf[off+3] = a
		}
	}
}

func drawKeycap(buf []byte, surfW, surfH, ox, oy int, r badgeRect) {
	px := r.px
	cols, rows := r.cols, r.rows
	putCell := func(cx, cy int, cr, cg, cb, ca uint8) {
		fillPremulBlock(buf, surfW, surfH, ox+cx*px, oy+cy*px, px, cr, cg, cb, ca)
	}
	// Soft 1-unit drop shadow beneath bottom edge.
	for cx := 1; cx < cols-1; cx++ {
		putCell(cx, rows, 32, 24, 18, 110)
	}
	// 8-bit notched-corner keycap body:
	//   border:    #352E2A (53, 46, 42)
	//   highlight: #FFF9E4 (255, 249, 228)
	//   fill:      #FDE89D (253, 232, 157)
	//   bevel:     #E2AA3B (226, 170, 59)
	for cy := 0; cy < rows; cy++ {
		for cx := 0; cx < cols; cx++ {
			if (cx == 0 || cx == cols-1) && (cy == 0 || cy == rows-1) {
				continue // 1-unit 8-bit notched corner
			}
			border := cx == 0 || cx == cols-1 || cy == 0 || cy == rows-1 ||
				((cx == 1 || cx == cols-2) && (cy == 1 || cy == rows-2))
			if border {
				putCell(cx, cy, 53, 46, 42, 255)
			} else if cy == 1 {
				putCell(cx, cy, 255, 249, 228, 255)
			} else if cy == rows-2 {
				putCell(cx, cy, 226, 170, 59, 255)
			} else {
				putCell(cx, cy, 253, 232, 157, 255)
			}
		}
	}
	// Draw crisp centered pixel bitmap label in deep espresso (#2B2118).
	glyphW := labelGridWidth(r.item.Label)
	cursorX := (cols - glyphW) / 2
	startY := (rows - 7) / 2
	for _, ch := range []rune(r.item.Label) {
		g := badgeGlyphs[ch]
		if len(g) == 0 {
			continue
		}
		for gy, line := range g {
			for gx, cell := range line {
				if cell == '#' {
					putCell(cursorX+gx, startY+gy, 43, 33, 24, 255)
				}
			}
		}
		cursorX += len(g[0]) + 2
	}
}
