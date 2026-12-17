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

// stop ends typing at an Enter press. The recent notices are dropped too, so a
// key released just after Enter cannot restart typing once the strike ends.
func (q *cadence) stop() { *q = cadence{} }

// Only VK_RETURN is compared. The key code is neither stored nor forwarded.
type enterKey struct{ down bool }

// press reports a fresh Enter press. Auto-repeat while held does not count.
func (e *enterKey) press(vkey, flags uint16) bool {
	if vkey != 0x0D {
		return false
	}
	if flags&1 != 0 {
		e.down = false
		return false
	}
	fresh := !e.down
	e.down = true
	return fresh
}

// ownKey reports keys that have their own reaction and must not count as typing.
func ownKey(vkey uint16, enter, arrows bool) bool {
	_, isArrow := arrow(vkey)
	return (enter && vkey == 0x0D) || (arrows && isArrow)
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
