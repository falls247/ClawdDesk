package main

import "testing"

func TestMouseNeverTypes(t *testing.T) {
	var q cadence
	for _, flags := range []uint16{1, 2, 4, 8, 0x400, 0x800, 0} {
		for i := int64(0); i < 120; i++ {
			q.notice(0, i*10)
		}
		if q.n != 0 || q.until != 0 {
			t.Fatal(flags, q)
		}
	}
	for i := int64(0); i < 5; i++ {
		q.notice(1, i*200)
	}
	if q.until != 2100 {
		t.Fatal(q)
	}
	for i := int64(900); i < 3000; i += 10 {
		q.notice(0, i)
	}
	if q.until != 2100 {
		t.Fatal(q)
	}
}
func TestEnterEndsTyping(t *testing.T) {
	var q cadence
	var s signals
	for i := int64(0); i < 6; i++ {
		q.notice(1, i*100)
	}
	s.hit(550, 0, nil)
	q.stop()
	q.notice(1, 600) // release of the last key after Enter
	for ts := int64(560); ts < 2500; ts += 60 {
		if r := s.pick(ts, 0, 12, ts < q.until, false, false); r == typing {
			t.Fatal(ts, r)
		}
	}
	for i := int64(0); i < 5; i++ {
		q.notice(1, 2600+i*100)
	}
	if q.until != 4300 {
		t.Fatal(q)
	}
}
func TestRepeatedClicks(t *testing.T) {
	for _, local := range []bool{true, false} {
		var g gesture
		var m motion
		for i := int64(0); i < 8; i++ {
			t0 := i * 200
			if i >= 4 {
				m.tick(t0-50, true)
			}
			m.clickAt(&g, t0, local)
			if i >= 3 && (m.row != angry || m.start != 600) {
				t.Fatal(i, m)
			}
		}
		m.tick(4399, false)
		if m.row != angry {
			t.Fatal(m)
		}
		m.tick(4400, false)
		if m.row != 0 {
			t.Fatal(m)
		}
	}
}
func TestEnterOnly(t *testing.T) {
	var e enterKey
	for _, v := range []struct {
		vkey, flags uint16
		want        bool
	}{{0x41, 0, false}, {0x0D, 0, true}, {0x0D, 0, false}, {0x0D, 1, false}, {0x20, 0, false}, {0x0D, 2, true}, {0x0D, 3, false}} {
		if e.press(v.vkey, v.flags) != v.want {
			t.Fatal(v)
		}
	}
}
func TestOwnKeys(t *testing.T) {
	for _, v := range []struct {
		vkey          uint16
		enter, arrows bool
		want          bool
	}{{0x0D, true, false, true}, {0x0D, false, true, false}, {0x25, false, true, true}, {0x28, true, false, false}, {0x41, true, true, false}} {
		if ownKey(v.vkey, v.enter, v.arrows) != v.want {
			t.Fatal(v)
		}
	}
}
