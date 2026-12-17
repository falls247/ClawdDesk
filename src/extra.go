package main

import (
	"fmt"
	"sort"
	"strings"
)

// version is set at build time: -ldflags "-X main.version=<git describe or release>".
var version = "dev"

// versionLabel is the grayed menu line. A leading "v" from a git tag is dropped.
func versionLabel(v string) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" {
		v = "dev"
	}
	return "Clawd Desk バージョン " + v
}

// Extra action after an Enter strike (issue #6).
//
// Two Enter presses within 1 s make one "double Enter". Each double Enter has a
// 1-in-every chance to queue one extra action (jump, wave or done) that plays
// once the strike has finished. every <= 0 disables it.
const (
	extraWindow  = 1000
	extraDefault = 5
	extraMax     = 20
)

var extraRows = []int{4, 3, party} // ジャンプ, 手を振る, 完了

type encore struct {
	last  int64 // unpaired press; 0 = none
	row   int   // queued or playing extra action; 0 = none
	until int64 // 0 = queued, waiting for the strike to end
}

// press records one Enter press. roll(n) must return a value in [0, n).
func (e *encore) press(t int64, every int, roll func(int) int) {
	if e.until != 0 { // A new strike interrupts a playing extra action.
		*e = encore{last: e.last}
	}
	if e.last == 0 || t-e.last > extraWindow {
		e.last = t
		return
	}
	e.last = 0
	if every <= 0 || e.row != 0 || roll(every) != 0 {
		return
	}
	e.row = extraRows[roll(len(extraRows))]
}

// pick returns the extra action to show at t once the strike has ended, or 0.
func (e *encore) pick(t int64) int {
	if e.row == 0 {
		return 0
	}
	if e.until == 0 {
		e.until = t + 2*int64(counts[e.row])*periods[e.row]
	}
	if t < e.until {
		return e.row
	}
	*e = encore{last: e.last}
	return 0
}

// extraPresets are the rates offered in the menu (0 = off). Any other 1..20
// set in settings.json is shown as one extra checked line.
var extraPresets = []int{0, 1, 3, 5, 10, 20}

func extraChoices(every int) []int {
	out := append([]int{}, extraPresets...)
	if inPresets(every) {
		return out
	}
	out = append(out, every)
	sort.Ints(out)
	return out
}
func inPresets(n int) bool {
	for _, v := range extraPresets {
		if v == n {
			return true
		}
	}
	return false
}
func extraLabel(n int) string {
	switch {
	case n == 0:
		return "オフ"
	case n == 1:
		return "毎回"
	case inPresets(n):
		return fmt.Sprintf("%d回に1回", n)
	}
	return fmt.Sprintf("%d回に1回（設定ファイル）", n)
}

// extraEvery maps the saved setting to the effective rate (0 = off).
func extraEvery(off bool, every int) int {
	if off {
		return 0
	}
	if every < 1 || every > extraMax {
		return extraDefault
	}
	return every
}

// Pet width (issue #7). Ctrl + wheel over the pet changes it in 16 px steps.
var sizes = []int32{80, 112, 144, 192, 240, 288}

const (
	minWidth  = 64
	maxWidth  = 384
	widthStep = 16
)

func fixWidth(w int32) int32 { return clamp(w, minWidth, maxWidth) }

// zoom accumulates wheel deltas so high-resolution wheels and touchpads,
// which send fractions of 120, still change the size one step per notch.
type zoom struct{ rest int32 }

func (z *zoom) wheel(cur int32, delta int16) int32 {
	if (cur <= minWidth && delta < 0) || (cur >= maxWidth && delta > 0) {
		z.rest = 0 // Drop leftovers at a limit so reversing reacts at once.
		return fixWidth(cur)
	}
	z.rest += int32(delta)
	n := z.rest / 120
	z.rest -= n * 120
	if n == 0 {
		return cur
	}
	snapped := (cur + widthStep/2) / widthStep * widthStep
	return fixWidth(snapped + n*widthStep)
}
