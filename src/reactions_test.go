package main

import "testing"

func TestEvents(t *testing.T) {
	var s signals
	for _, v := range []struct {
		idle               int64
		hour               int
		fast, hot, copying bool
		want               int
	}{
		{0, 12, true, false, false, typing}, {1, 12, false, true, false, sweat}, {1, 12, false, false, true, carry}, {0, 23, false, false, false, night}, {299999, 5, false, false, false, 0}, {300000, 10, false, false, false, nap}, {599999, 10, false, false, false, nap}, {600000, 10, false, false, false, sleep}, {0, 10, false, false, false, wake}, {0, 10, false, false, false, 0}} {
		if got := s.pick(10, v.idle, v.hour, v.fast, v.hot, v.copying); got != v.want {
			t.Fatal(got, v)
		}
	}
}
func TestSessions(t *testing.T) {
	var s signals
	check := func(ts int64, r int) {
		if s.pick(ts, 0, 12, false, false, false) != r {
			t.Fatal(ts, r, s)
		}
	}
	s.event(1, 123, 0)
	s.event(1, 456, 0)
	check(1, busy)
	s.event(2, 123, 100)
	check(200, party)
	check(3000, busy)
	s.event(3, 456, 3010)
	s.event(2, 456, 3050)
	check(3100, 5)
	check(6000, 0)
	s.event(1, 12, 6100)
	s.event(1, 12, 6100+jobTTL/2) // tool use extends the deadline
	check(6100+jobTTL+1, busy)
	check(6100+jobTTL/2+jobTTL+1, 0) // no exit event (Ctrl+C) still clears
	s.event(1, 7, 2*jobTTL)
	s.event(4, 7, 2*jobTTL+10) // SessionEnd / Codex Interrupt
	check(2*jobTTL+20, 0)
}
func TestGestures(t *testing.T) {
	var g gesture
	for i := 0; i < 4; i++ {
		g.move([]int32{60, -60}[i%2], int64(150*i))
		r := g.click(int64(i * 200))
		if (r == angry) != (i == 3) {
			t.Fatal(i)
		}
	}
	if !g.violent {
		t.Fatal()
	}
}
func TestEnterStrike(t *testing.T) {
	var s signals
	s.hit(0, 0, nil)
	if s.keys.frame(0) != 1 || s.pick(1, 0, 12, true, false, false) != enter || s.pick(630, 0, 12, true, false, false) != typing {
		t.Fatal(s)
	}
	s.event(2, 1, 1000)
	s.hit(1100, 0, nil)
	if s.pick(1200, 0, 12, false, false, false) != party {
		t.Fatal(s)
	}
}
func TestEnterMash(t *testing.T) {
	for _, step := range []int64{10, 30, 50} {
		var k strikes
		hits, last := 0, -1
		presses := []int64{1000, 1040, 1080, 1500, 1830, 1900}
		for ts := int64(1000); ts < 3000; ts += step {
			for len(presses) > 0 && presses[0] <= ts {
				k.press(presses[0])
				presses = presses[1:]
			}
			if ts >= k.end() {
				continue
			}
			f := k.frame(ts)
			if f == 2 && last != 2 {
				hits++
			}
			last = f
		}
		if hits != 6 {
			t.Fatal(step, hits)
		}
	}
}
