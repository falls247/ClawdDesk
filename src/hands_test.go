package main

import (
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestMatchingHands(t *testing.T) {
	for idx := range names {
		f, e := os.Open("assets/" + string(rune(48+idx)) + ".png")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		a, e := png.Decode(f)
		if e != nil {
			t.Fatal(e)
		}
		for j, lifts := range [2][8]int{{0, 4, 7, 6, 3, 0, 5, 6}, {6, 4, 0, 3, 7, 4, 0, 4}} {
			for i, l := range lifts {
				x, y := i*192+57+22*j-l/3, 9*208+165-l
				c := []color.NRGBA{{189, 101, 75, 255}, {215, 119, 87, 255}}[j]
				for u := -7; u <= 7; u++ {
					for v := -5; v <= 6; v++ {
						inside := u >= -6 && u <= 6 && v <= 5
						if (a.At(x+u, y+v) == c) != inside {
							t.Fatalf("frame %d hand %d offset %d,%d", i, j, u, v)
						}
					}
				}
			}
		}
	}
}
