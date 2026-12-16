package main

import "testing"

func TestDirection(t *testing.T) {
	m := motion{}
	for _, v := range []struct {
		x, y int32
		ts   int64
		row  int
	}{{1, 0, 1, 0}, {5, 0, 2, 1}, {14, 0, 12, 1}, {13, 0, 13, 1}, {9, 0, 15, 2}, {6, 0, 18, 2}, {11, 1, 30, 1}} {
		m.drag(point{v.x, v.y}, v.ts)
		if m.row != v.row {
			t.Fatal(v, m)
		}
	}
	m.tick(200, true)
	if m.row != 0 {
		t.Fatal(m)
	}
	m.drag(point{11, 30}, 220)
	if m.row != 4 {
		t.Fatal(m)
	}
}
func TestAnimations(t *testing.T) {
	for r, n := range counts {
		m := motion{}
		m.set(r, 0)
		for i := 0; i < n; i++ {
			if m.tick(int64(i)*periods[r], false) != i {
				t.Fatal(r, i)
			}
		}
		m.tick(int64(n)*periods[r], false)
		if m.row != 0 {
			t.Fatal(r)
		}
	}
}
func TestMonitor(t *testing.T) {
	a := rect{-1920, 0, 0, 1040}
	if fit(point{-2000, 1020}, a, 192, 208) != (point{-1920, 832}) {
		t.Fatal()
	}
	if fit(point{500, -40}, a, 192, 208) != (point{-192, 0}) {
		t.Fatal()
	}
}
