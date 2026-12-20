package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"
)

func TestSheets(t *testing.T) {
	for i := 0; i < len(names); i++ {
		name := fmt.Sprintf("assets/%d.png", i)
		rows := counts
		f, e := os.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		a, e := png.Decode(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		b, ok := a.(*image.NRGBA)
		if !ok || b.Bounds() != image.Rect(0, 0, 1536, 208*len(rows)) {
			t.Fatal(i)
		}
		for r, n := range rows {
			for j := 0; j < 8; j++ {
				visible := false
				hat, scarf := false, false
				for y := 0; y < 208; y++ {
					for x := 0; x < 192; x++ {
						pixel := b.NRGBAAt(192*j+x, 208*r+y)
						if pixel.A == 255 {
							rgb := int(pixel.R)<<16 | int(pixel.G)<<8 | int(pixel.B)
							if rgb == 0xec434e {
								scarf = true
							}
							if i >= 1 && i <= 5 && rgb == []int{0, 0xffda70, 0x49418c, 0x525978, 0xfdfdfd, 0xff2bd6}[i] {
								hat = true
							}
							if i == 0 && (rgb == 0xffda70 || rgb == 0x49418c || rgb == 0x525978 || rgb == 0xec434e || rgb == 0x6259ac || rgb == 0xfdfdfd || rgb == 0xff2bd6) {
								t.Fatalf("unexpected outfit %d %d", r, j)
							}

							visible = true
						}
					}
				}
				if j < n && ((i >= 1 && i <= 5 && !hat) || (i == 3 && !scarf)) {
					t.Fatalf("outfit %d missing on row %d frame %d", i, r, j)
				}
				if visible != (j < n) {
					t.Fatal(i, r, j)
				}
			}
		}
	}
}

// TestBusyLamps guards issue #11: the working animation must light its five lamps
// in order and never replay earlier frames within one loop.
func TestBusyLamps(t *testing.T) {
	f, e := os.Open("assets/0.png")
	if e != nil {
		t.Fatal(e)
	}
	a, e := png.Decode(f)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	b := a.(*image.NRGBA)
	prev := 0
	for j := 0; j < counts[busy]; j++ {
		lit := 0
		for y := 0; y < 208; y++ {
			for x := 0; x < 192; x++ {
				p := b.NRGBAAt(192*j+x, 208*busy+y)
				if p.A == 255 && int(p.R)<<16|int(p.G)<<8|int(p.B) == 0x76daca {
					lit++
				}
			}
		}
		if lit == 0 || lit < prev {
			t.Fatalf("frame %d: lamps %d after %d", j, lit, prev)
		}
		prev = lit
	}
}
