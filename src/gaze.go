package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type gaze struct {
	from, to    point
	start, last int64
	on          bool
}

func tween(a, b point, u float64) point {
	if u >= 1 {
		return b
	}
	if u <= 0 {
		return a
	}
	u = u * u * (3 - 2*u)
	return point{a.X + int32(math.Round(float64(b.X-a.X)*u)), a.Y + int32(math.Round(float64(b.Y-a.Y)*u))}
}
func (g gaze) offset(t int64) (point, bool) {
	if !g.on || t-g.last >= 620 {
		return point{}, false
	}
	if t-g.last >= 420 {
		return tween(g.to, point{}, float64(t-g.last-420)/200), true
	}
	return tween(g.from, g.to, float64(t-g.start)/100), true
}
func (g *gaze) wheel(flags uint16, delta int16, t int64) {
	if delta == 0 {
		return
	}
	var p point
	sign := int32(1)
	if delta < 0 {
		sign = -1
	}
	switch {
	case flags&0x400 != 0:
		p.Y = -12 * sign
	case flags&0x800 != 0:
		p.X = 14 * sign
	default:
		return
	}
	g.aim(p, t)
}

// arrow maps only the four arrow keys to the same gaze as the matching wheel direction.
func arrow(vkey uint16) (point, bool) {
	switch vkey {
	case 0x25:
		return point{X: -14}, true
	case 0x26:
		return point{Y: -12}, true
	case 0x27:
		return point{X: 14}, true
	case 0x28:
		return point{Y: 12}, true
	}
	return point{}, false
}
func (g *gaze) aim(p point, t int64) {
	old, on := g.offset(t)
	if !on || g.to != p || t-g.last >= 420 {
		g.from = old
		g.to = p
		g.start = t
	}
	g.last = t
	g.on = true
}
func look(src *image.NRGBA, p point) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, 192, 208))
	draw.Draw(out, out.Bounds(), src, image.Point{}, draw.Src)
	for _, x := range []int{53, 129} {
		for y := 105; y <= 124; y++ {
			for u := x - 6; u <= x+14; u++ {
				if out.NRGBAAt(u, y) == (color.NRGBA{0, 0, 0, 255}) {
					out.SetNRGBA(u, y, color.NRGBA{215, 119, 87, 255})
				}
			}
		}
		a, b := x+int(p.X), 106+int(p.Y)
		draw.Draw(out, image.Rect(a, b, a+9, b+18), image.Black, image.Point{}, draw.Src)
	}
	return out
}
