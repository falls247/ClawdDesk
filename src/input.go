package main

// Only header type 1 (RIM_TYPEKEYBOARD) counts. No keyboard payload.
type cadence struct {
	recent [5]int64
	n      int
	until  int64
}

func (q *cadence) notice(device uint32, t int64) {
	if device != 1 {
		return
	}
	q.recent[q.n%5] = t
	q.n++
	if q.n >= 5 && t-q.recent[q.n%5] <= 1100 {
		q.until = t + 1300
	}
}
func (m *motion) clickAt(g *gesture, t int64, local bool) bool {
	if m.row == angry && t < m.angryUntil {
		m.angryUntil = t + 3000
		return true
	}
	action := g.click(t)
	if action == angry {
		m.set(angry, t)
		m.angryUntil = t + 3000
		return true
	}
	if local {
		m.set(3, t)
		return true
	}
	return false
}
