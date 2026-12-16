package main

import "testing"

func TestReadOnly(t *testing.T) {
	for _, button := range []uint16{1, 4} {
		var o observer
		var m motion
		m.set(6, 0)
		run := func(f uint16, x, y int32, ts int64, r int) {
			o.sample(f, point{x, y}, ts, &m)
			if m.row != r {
				t.Fatal(m, o)
			}
		}
		run(button, 0, 0, 1, 6)
		run(button*2, 2, 1, 2, 6)
		run(button, 0, 0, 3, 6)
		run(0, 5, 0, 4, 6)
		run(0, 15, 0, 5, 1)
		run(0, -15, 0, 30, 2)
		run(button*2, -15, 0, 40, 4)
		if o.active || o.button != 0 {
			t.Fatal(o)
		}
		run(button, 5, 5, 50, 4)
		run(0, 5, -40, 60, 4)
		run(button*2, 5, -40, 80, 4)
		run(button, 0, 0, 90, 4)
		run(0, 80, 0, 130, 1)
		run(0, -80, 0, 200, 2)
		run(0, 80, 0, 250, 1)
		run(button*2, -80, 0, 300, 16)
	}
}
