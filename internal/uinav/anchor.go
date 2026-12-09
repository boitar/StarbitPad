package uinav

import "math"

type Point struct{ X, Y int }

type Client struct {
	Origin        Point
	Width, Height int
}

func (c Client) valid() bool { return c.Width > 0 && c.Height > 0 }

func (c Client) contains(p Point) bool {
	return p.X >= c.Origin.X && p.Y >= c.Origin.Y &&
		p.X-c.Origin.X < c.Width && p.Y-c.Origin.Y < c.Height
}

type Anchor struct {
	At string  `json:"at"`
	DX float64 `json:"dx"`
	DY float64 `json:"dy"`
}

func (a Anchor) valid() bool {
	if math.IsNaN(a.DX) || math.IsNaN(a.DY) || math.IsInf(a.DX, 0) || math.IsInf(a.DY, 0) {
		return false
	}
	switch a.At {
	case "top-left", "top-center", "top-right", "center", "bottom-left", "bottom-center", "bottom-right":
		return true
	}
	return false
}

func (a Anchor) Resolve(c Client) Point {
	if !c.valid() {
		return c.Origin
	}
	var x, y float64
	switch a.At {
	case "top-center", "center", "bottom-center":
		x = float64(c.Width) / 2
	case "top-right", "bottom-right":
		x = float64(c.Width)
	}
	switch a.At {
	case "center":
		y = float64(c.Height) / 2
	case "bottom-left", "bottom-center", "bottom-right":
		y = float64(c.Height)
	}
	scale := float64(c.Height) / 1080
	x = min(max(math.Round(x+a.DX*scale), 0), float64(c.Width-1))
	y = min(max(math.Round(y+a.DY*scale), 0), float64(c.Height-1))
	return Point{c.Origin.X + int(x), c.Origin.Y + int(y)}
}
