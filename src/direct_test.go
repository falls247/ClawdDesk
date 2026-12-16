package main

import "testing"

func TestPetDrag(t *testing.T) {
	var d localDrag
	var m motion
	d.begin(1, point{-100, 100}, point{-120, 50}, 0, &m)
	if _, move, done, open := d.update(0, point{-97, 100}, 1, &m); move || done || open {
		t.Fatal("jitter")
	}
	if p, move, done, open := d.update(0, point{100, 120}, 2, &m); p != (point{80, 70}) || !move || done || open || m.row != 1 {
		t.Fatal(p)
	}
	if p, move, done, open := d.update(0, point{-200, 101}, 3, &m); p != (point{-220, 51}) || !move || done || open || m.row != 2 {
		t.Fatal(p)
	}
	if p, move, done, open := d.update(2, point{-200, 101}, 4, &m); p != (point{-220, 51}) || !move || !done || open || m.row != 4 {
		t.Fatal(p)
	}
}
func TestPetMenu(t *testing.T) {
	var d localDrag
	var m motion
	d.begin(4, point{}, point{}, 0, &m)
	if _, move, done, open := d.update(8, point{1, 2}, 1, &m); move || !done || !open {
		t.Fatal()
	}
	if _, _, _, open := d.update(8, point{}, 2, &m); open {
		t.Fatal()
	}
	d.begin(1, point{}, point{}, 3, &m)
	if _, move, done, open := d.update(2, point{1, 2}, 4, &m); move || !done || open {
		t.Fatal()
	}
}
