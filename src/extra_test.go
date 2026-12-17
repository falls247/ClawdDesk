package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestDoubleEnterExtra(t *testing.T) {
	always := func(n int) int { return 0 } // extra action every time, first choice (jump)
	var s signals
	s.hit(1000, 1, always)
	s.hit(2500, 1, always) // 1.5 s apart: not a double Enter
	if s.more.row != 0 {
		t.Fatal("single presses queued", s.more)
	}
	s.hit(3000, 1, always) // 0.5 s after the previous press
	if s.more.row != extraRows[0] {
		t.Fatal("double Enter not queued", s.more)
	}
	if r := s.pick(3100, 0, 12, false, false, false); r != enter {
		t.Fatal("extra must wait for the strike", r)
	}
	end := s.keys.end()
	if r := s.pick(end, 0, 12, false, false, false); r != extraRows[0] {
		t.Fatal("extra did not follow the strike", r)
	}
	if r := s.pick(end+2*int64(counts[4])*periods[4], 0, 12, false, false, false); r != 0 {
		t.Fatal("extra did not end", r)
	}

	// Off, or a roll that misses, never queues anything.
	var off signals
	off.hit(0, 0, nil)
	off.hit(100, 0, nil)
	miss := func(n int) int { return n - 1 }
	off.hit(5000, 7, miss)
	off.hit(5100, 7, miss)
	if off.more.row != 0 {
		t.Fatal(off.more)
	}
	// The rate reaches roll as n, and every choice is one of the three actions.
	for i, want := range extraRows {
		var e encore
		var got []int
		e.press(10, 7, func(n int) int { got = append(got, n); return map[int]int{7: 0, 3: i}[n] })
		e.press(20, 7, func(n int) int { got = append(got, n); return map[int]int{7: 0, 3: i}[n] })
		if e.row != want || len(got) != 2 || got[0] != 7 || got[1] != 3 {
			t.Fatal(i, e, got)
		}
	}
}

func TestWheelZoom(t *testing.T) {
	var z zoom
	if w := z.wheel(144, 120); w != 160 {
		t.Fatal(w)
	}
	if w := z.wheel(144, -240); w != 112 {
		t.Fatal(w)
	}
	// Fine-grained wheels add up to one step per 120.
	w := int32(144)
	for i := 0; i < 3; i++ {
		w = z.wheel(w, 40)
	}
	if w != 160 {
		t.Fatal(w)
	}
	if w := z.wheel(70, -1200); w != minWidth {
		t.Fatal(w)
	}
	if w := z.wheel(380, 1200); w != maxWidth {
		t.Fatal(w)
	}
	// Leftover delta is dropped at a limit so reversing reacts at once.
	if w := z.wheel(minWidth, -60); w != minWidth || z.wheel(minWidth, 120) != minWidth+widthStep {
		t.Fatal(z)
	}
}

func TestSizeAndExtraSettings(t *testing.T) {
	// Settings from 1.0.1 have neither Width nor ExtraEvery.
	c, fresh := decodeConfig([]byte(`{"Scale":3}`), len(sizes))
	if fresh || c.Width != sizes[3] || c.ExtraEvery != extraDefault || extraEvery(c.NoExtra, c.ExtraEvery) != extraDefault {
		t.Fatal(c)
	}
	c, _ = decodeConfig([]byte(`{"Scale":1,"Width":9999,"ExtraEvery":12,"NoExtra":true}`), len(sizes))
	if c.Width != maxWidth || c.ExtraEvery != 12 || extraEvery(c.NoExtra, c.ExtraEvery) != 0 {
		t.Fatal(c)
	}
	c, fresh = decodeConfig(nil, len(sizes))
	if !fresh || c.Width != sizes[2] || c.ExtraEvery != extraDefault {
		t.Fatal(c)
	}
	if versionLabel("v1.0.2-3-gabc1234-dirty") != "Clawd Desk バージョン 1.0.2-3-gabc1234-dirty" || versionLabel("") != "Clawd Desk バージョン dev" {
		t.Fatal(versionLabel("v1.0.2"))
	}
}

func TestExtraMenu(t *testing.T) {
	for every, want := range map[int]string{5: "0 1 3 5 10 20", 0: "0 1 3 5 10 20", 7: "0 1 3 5 7 10 20", 2: "0 1 2 3 5 10 20"} {
		if got := strings.Trim(fmt.Sprint(extraChoices(every)), "[]"); got != want {
			t.Fatal(every, got)
		}
	}
	if extraLabel(7) != "7回に1回（設定ファイル）" || extraLabel(10) != "10回に1回" || extraLabel(1) != "毎回" || extraLabel(0) != "オフ" {
		t.Fatal(extraLabel(7))
	}
}
