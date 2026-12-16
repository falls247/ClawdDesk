package main

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }

var counts = []int{6, 8, 8, 4, 5, 8, 6, 6, 6}
var periods = []int64{290, 82, 82, 145, 125, 140, 220, 155, 180}

func clamp(x, l, h int32) int32 {
	if x < l {
		return l
	}
	if x > h {
		return h
	}
	return x
}
func fit(p point, r rect, w, h int32) point {
	return point{clamp(p.X, r.L, r.R-w), clamp(p.Y, r.T, r.B-h)}
}

type motion struct {
	angryUntil  int64
	row         int
	start, last int64
	anchor      point
}

func (m *motion) set(row int, t int64) { m.angryUntil = 0; m.row = row; m.start = t }
func (m *motion) drag(p point, t int64) {
	dx, dy := p.X-m.anchor.X, p.Y-m.anchor.Y
	r := m.row
	switch {
	case dx >= 3:
		r = 1
	case dx <= -3:
		r = 2
	case dy >= 4 || dy <= -4:
		if r != 1 && r != 2 {
			r = 4
		}
	default:
		return
	}
	m.anchor = p
	m.last = t
	if r != m.row {
		m.set(r, t)
	}
}
func (m *motion) tick(t int64, held bool) int {
	if m.row == angry && t < m.angryUntil {
		return int((t-m.start)/periods[angry]) % counts[angry]
	}
	if held && t-m.last > 165 && m.row != 0 {
		m.set(0, t)
	}
	f := int((t - m.start) / periods[m.row])
	if !held && m.row != 0 && f >= counts[m.row] {
		m.set(0, t)
		return 0
	}
	return f % counts[m.row]
}
