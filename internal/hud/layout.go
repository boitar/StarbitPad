package hud

// Dock positions a DPI-scaled window within the primary work area.
func Dock(left, top, right, bottom, width, height, dpi int, position string) (x, y, w, h int) {
	if dpi < 48 {
		dpi = 96
	}
	w, h = min(width*dpi/96, right-left), min(height*dpi/96, bottom-top)
	margin := 28 * dpi / 96
	x, y = left+margin, top+margin
	switch position {
	case "top-right":
		x = right - w - margin
	case "bottom-left":
		y = bottom - h - margin
	case "bottom-right":
		x, y = right-w-margin, bottom-h-margin
	case "bottom-center":
		x, y = left+(right-left-w)/2, bottom-h-margin
	}
	return max(left, min(x, right-w)), max(top, min(y, bottom-h)), w, h
}
