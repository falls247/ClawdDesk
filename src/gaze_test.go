package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"testing"
)

func TestGaze(t *testing.T) {
	for _, v := range []struct {
		flags uint16
		delta int16
		want  point
	}{{1024, 120, point{0, -12}}, {1024, -120, point{0, 12}}, {2048, 1, point{14, 0}}, {2048, -1, point{-14, 0}}} {
		var g gaze
		g.wheel(v.flags, v.delta, 0)
		if p, on := g.offset(100); !on || p != v.want {
			t.Fatal(p)
		}
		g.wheel(v.flags, v.delta, 300)
		if p, on := g.offset(700); !on || p != v.want {
			t.Fatal(p)
		}
		if p, on := g.offset(920); on || p != (point{}) {
			t.Fatal(p)
		}
	}
	var g gaze
	g.wheel(1, 120, 0)
	if g.on {
		t.Fatal("click")
	}
	g.wheel(1024, 120, 0)
	g.wheel(1024, -120, 120)
	if p, _ := g.offset(170); p.Y != 0 {
		t.Fatal(p)
	}
}
func TestEyeFrames(t *testing.T) {
	for i := 0; i < len(names); i++ {
		f, e := os.Open("assets/" + string(rune('0'+i)) + ".png")
		if e != nil {
			t.Fatal(e)
		}
		im, e := png.Decode(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		src := im.(*image.NRGBA)
		var g gaze
		var preview gif.GIF
		for tick := 0; tick < 88; tick++ {
			if tick%22 == 3 {
				g.wheel([]uint16{1024, 1024, 2048, 2048}[tick/22], []int16{120, -120, -120, 120}[tick/22], int64(tick*50))
			}
			p, _ := g.offset(int64(tick * 50))
			a := look(src, p)
			n := 0
			for y := 90; y < 143; y++ {
				for x := 36; x < 156; x++ {
					if a.NRGBAAt(x, y) == (color.NRGBA{0, 0, 0, 255}) {
						n++
					}
				}
			}
			if n != 324 {
				t.Fatal(i, tick, n)
			}
			if i == 0 && os.Getenv("PREVIEW") != "" {
				b := image.NewPaletted(image.Rect(0, 0, 192, 136), color.Palette{color.RGBA{249, 248, 245, 255}, color.Black, color.RGBA{215, 119, 87, 255}})
				draw.Draw(b, b.Bounds(), a, image.Pt(0, 64), draw.Over)
				preview.Image = append(preview.Image, b)
				preview.Delay = append(preview.Delay, 5)
			}
		}
		if len(preview.Image) > 0 {
			out, e := os.Create("../Clawd-Scroll.gif")
			if e != nil {
				t.Fatal(e)
			}
			if e = gif.EncodeAll(out, &preview); e != nil {
				t.Fatal(e)
			}
			out.Close()
		}
	}
}
func TestArrowGaze(t *testing.T) {
	for _, v := range []struct {
		vkey  uint16
		flags uint16
		delta int16
	}{{0x26, 1024, 120}, {0x28, 1024, -120}, {0x27, 2048, 1}, {0x25, 2048, -1}} {
		var a, w gaze
		p, ok := arrow(v.vkey)
		a.aim(p, 0)
		w.wheel(v.flags, v.delta, 0)
		if !ok || a != w {
			t.Fatal(v, a, w)
		}
	}
	for _, k := range []uint16{0x0D, 0x41, 0x24, 0x22, 0} {
		if _, ok := arrow(k); ok {
			t.Fatal(k)
		}
	}
}
