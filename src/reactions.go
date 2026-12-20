package main

const (
	typing = 9 + iota
	nap
	sleep
	wake
	sweat
	carry
	angry
	dizzy
	night
	progress
	busy
	party
	enter
)

func init() {
	// busy reuses the 6-frame motion row 7 (progress lamps 1..5). Stretching it to
	// 8 frames would replay frames 0-1 and the lamps would appear to rewind.
	for r, v := range []int64{105, 270, 360, 105, 140, 140, 115, 140, 275, 150, 145, 150, 90} {
		n := 8
		if 9+r == busy {
			n = counts[7]
		}
		counts = append(counts, n)
		periods = append(periods, v)
	}
}

// jobTTL clears a working session that sent no further event. CLIs do not always
// report an exit (Ctrl+C, closed terminal, killed process), so each start and each
// tool use (hooks.py sends start on PostToolUse) extends the deadline.
const jobTTL = 600000

type signals struct {
	jobs   map[uintptr]int64
	failed map[uintptr]int64
	result int
	until  int64
	asleep bool
	keys   strikes
	more   encore
}

// strikes shows one Enter hit per press. Frame 1 is the wind-up, frame 2 the hit.
// A press during playback is queued; once the current hit has shown, the
// recovery is skipped and the animation rewinds to the wind-up for the next one.
type strikes struct {
	start  int64
	queued int
}

func (k *strikes) press(t int64) {
	// Past the hit with nothing queued: skip the recovery and wind up now.
	if t >= k.end() || (k.queued == 0 && k.frame(t) > 2) {
		k.start = t - periods[enter] // begin at the wind-up, no idle frame
		k.queued = 0
	} else if k.queued < 8 {
		k.queued++
	}
}
func (k *strikes) frame(t int64) int {
	p := periods[enter]
	f := int((t - k.start) / p)
	for k.queued > 0 && f > 2 {
		k.queued--
		k.start += 2 * p
		f = int((t - k.start) / p)
	}
	return f
}
func (k *strikes) end() int64 {
	if k.start == 0 && k.queued == 0 {
		return 0
	}
	return k.start + int64(8+2*k.queued)*periods[enter]
}

// hit plays one Enter strike. Completion and failure effects stay on top.
// every and roll drive the extra action after a double Enter (see encore).
func (s *signals) hit(t int64, every int, roll func(int) int) {
	s.keys.press(t)
	s.more.press(t, every, roll)
}

func (s *signals) event(kind, id uintptr, t int64) {
	if s.jobs == nil {
		s.jobs = map[uintptr]int64{}
		s.failed = map[uintptr]int64{}
	}
	switch kind {
	case 1:
		if len(s.jobs) < 256 {
			s.jobs[id] = t + jobTTL
		}
		delete(s.failed, id)
	case 2:
		delete(s.jobs, id)
		if s.failed[id] <= t {
			s.result = party
			s.until = t + 2400
		}
		delete(s.failed, id)
	case 3:
		delete(s.jobs, id)
		if len(s.failed) < 256 {
			s.failed[id] = t + 6000
		}
		s.result = 5
		s.until = t + 2400
	case 4:
		delete(s.jobs, id)
		delete(s.failed, id)
	}
}
func (s *signals) pick(t, idle int64, hour int, fast, hot, copying bool) int {
	for id, v := range s.jobs {
		if v <= t {
			delete(s.jobs, id)
		}
	}
	for id, v := range s.failed {
		if v <= t {
			delete(s.failed, id)
		}
	}
	if s.until > t {
		return s.result
	}
	if s.keys.end() > t {
		return enter
	}
	if r := s.more.pick(t); r != 0 {
		return r
	}
	if s.asleep && idle < 300000 {
		s.asleep = false
		return wake
	}
	if fast {
		return typing
	}
	if len(s.jobs) > 0 {
		return busy
	}
	if copying {
		return carry
	}
	if hot {
		return sweat
	}
	if idle >= 300000 {
		s.asleep = true
		if idle >= 600000 {
			return sleep
		}
		return nap
	}

	if hour >= 23 || hour < 5 {
		return night
	}
	return 0
}

type gesture struct {
	first, last, stamp int64
	clicks, turns, dir int
	distance           int32
	violent            bool
}

func (g *gesture) click(t int64) int {
	if t-g.first > 1500 || g.clicks == 0 {
		g.first = t
		g.clicks = 0
	}
	g.clicks++
	if g.clicks >= 4 {
		g.clicks = 0
		return angry
	}
	return 3
}
func (g *gesture) move(dx int32, t int64) {
	if t-g.stamp > 1200 {
		g.turns = 0
		g.dir = 0
		g.stamp = t
		g.distance = 0
	}
	if dx == 0 {
		return
	}
	dir := 1
	if dx < 0 {
		dir = -1
		dx = -dx
	}
	if dir != g.dir {
		g.distance = 0
		g.dir = dir
	}
	old := g.distance
	g.distance += dx
	if old < 45 && g.distance >= 45 {
		g.turns++
		if g.turns >= 4 {
			g.violent = true
		}
	}
}
