package main

import (
	"os"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var sig signals
var keys cadence
var next, second int64

var load, copying bool
var cpu [3]uint64
var auto int

var reader = syscall.NewCallback(func(hwnd, lp uintptr) uintptr {
	var cls [64]uint16
	ui("GetClassNameW", hwnd, uintptr(unsafe.Pointer(&cls)), 64)
	if syscall.UTF16ToString(cls[:]) == "OperationStatusWindow" && ui("IsWindowVisible", hwnd) != 0 {
		copying = true
		return 0
	}
	return 1
})

func monitor(t int64) {
	if t < next || c.Quiet || held || inMenu {
		return
	}
	next = t + 60
	info := [2]uint32{8, 0}
	if ui("GetLastInputInfo", uintptr(unsafe.Pointer(&info))) == 0 {
		return
	}
	sample := uint32(call(k, "GetTickCount"))
	idle := int64(sample - info[1])
	if t >= second {
		second = t + 1000
		var a [3]uint64
		if call(k, "GetSystemTimes", uintptr(unsafe.Pointer(&a[0])), uintptr(unsafe.Pointer(&a[1])), uintptr(unsafe.Pointer(&a[2]))) != 0 {
			total := a[1] - cpu[1] + a[2] - cpu[2]
			load = cpu[1] != 0 && total > 0 && (a[0]-cpu[0])*10 <= total
			cpu = a
		}
		copying = false
		if !c.NoCopy {
			ui("EnumWindows", reader, 0)
		}
	}
	h := time.Now().Hour()
	if c.NoNight {
		h = 12
	}
	r := sig.pick(t, idle, h, t < keys.until && !c.NoInput, load && !c.NoCPU, copying && !c.NoCopy)
	if m.row != 0 && auto == 0 {
		return
	}
	if r != auto || m.row != r {
		m.set(r, t)
		auto = r
		if r == wake {
			auto = 0
		}
	}
	if r == 0 && t-m.start > 25000 {
		m.set([]int{6, 7, 8, 3, 4}[int(t/25000)%5], t)
	}
}
func notify(other uintptr) bool {
	if len(os.Args) < 2 || os.Args[1] != "--event" {
		return false
	}
	if len(os.Args) != 4 || other == 0 {
		return true
	}
	kind := map[string]uintptr{"start": 1, "done": 2, "error": 3, "end": 4}[os.Args[2]]
	id, e := strconv.ParseUint(os.Args[3], 16, 32)
	if e == nil && kind != 0 {
		ui("PostMessageW", other, 0x8003, kind, uintptr(id))
	}
	return true
}
func frame(t int64) int {
	if !held && auto == enter && m.row == enter && !c.Quiet {
		return sig.keys.frame(t) % counts[enter]
	}
	if !held && auto != 0 && auto == m.row && !c.Quiet {
		return int((t-m.start)/periods[m.row]) % counts[m.row]
	}
	return m.tick(t, held)
}
