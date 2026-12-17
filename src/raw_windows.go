package main

import (
	"math/rand"
	"unsafe"
)

type rawDevice struct {
	Page, Usage uint16
	Flags       uint32
	Target      uintptr
}

var eyes gaze
var watch observer
var taps gesture
var receiving, failed, keyboard, keyboardFailed bool
var enterState enterKey

func resetWatch() {
	if held {
		auto = 0
		m.set(0, now())
	}
	held = false
	watch = observer{}
}
func listenKeys() {
	want := !hidden && !c.Quiet && (!c.NoInput || !c.NoEnter || !c.NoArrow)
	if !want || c.NoInput {
		keys = cadence{}
	}
	if !want || c.NoEnter {
		enterState = enterKey{}
	}
	if want == keyboard {
		return
	}
	dev := rawDevice{1, 6, 0x100, win}
	if !want {
		dev.Flags = 1
		dev.Target = 0
	}
	keyboardFailed = ui("RegisterRawInputDevices", uintptr(unsafe.Pointer(&dev)), 1, unsafe.Sizeof(dev)) == 0
	if !keyboardFailed {
		keyboard = want
	}
}
func listen() {
	eyes = gaze{}
	listenKeys()
	resetWatch()
	want := !hidden && (direct.tracker.button != 0 || (!c.Quiet && (!c.NoDrag || !c.NoScroll)))
	if want == receiving {
		return
	}
	// Generic desktop mouse, RIDEV_INPUTSINK only. No suppression flags.
	dev := rawDevice{1, 2, 0x100, win}
	if !want {
		dev.Flags = 1
		dev.Target = 0
	}
	failed = ui("RegisterRawInputDevices", uintptr(unsafe.Pointer(&dev)), 1, unsafe.Sizeof(dev)) == 0
	if !failed {
		receiving = want
	}
}
func observe(lp uintptr) {
	if hidden || inMenu {
		return
	}
	// RID_HEADER only: never request a keyboard's RAWINPUT payload.
	var header [3]uint64
	size := uint32(unsafe.Sizeof(header))
	if ui("GetRawInputData", lp, 0x10000005, uintptr(unsafe.Pointer(&header)), uintptr(unsafe.Pointer(&size)), 24) != 24 {
		return
	}
	kind := uint32(header[0])
	if kind != 0 {
		if keyboard && !c.Quiet {
			t := now()
			var vkey, flags uint16
			ok := false
			if kind == 1 && (!c.NoEnter || !c.NoArrow) {
				vkey, flags, ok = keyPacket(lp)
			}
			// Enter and arrow keys have their own reactions, so mashing them must not start typing.
			if !c.NoInput && !(ok && ownKey(vkey, !c.NoEnter, !c.NoArrow)) {
				keys.notice(kind, t)
			}
			if ok {
				if !c.NoEnter && enterState.press(vkey, flags) {
					sig.hit(t, extraEvery(c.NoExtra, c.ExtraEvery), rand.Intn)
					keys.stop() // Leftover typing time must not show again after the strike.
					// Start (or restart) now unless a manual action owns the pet.
					if !held && (m.row == 0 || auto != 0) {
						if m.row != enter {
							m.set(enter, t)
						}
						auto = enter
					}
				}
				if !c.NoArrow && !held && direct.tracker.button == 0 && flags&1 == 0 {
					if p, hit := arrow(vkey); hit {
						eyes.aim(p, t)
					}
				}
			}
		}
		return
	}
	if !receiving || (c.Quiet && direct.tracker.button == 0) {
		return
	}
	// Windows x64: 24 byte RAWINPUTHEADER, RAWMOUSE.usButtonFlags at offset 28.
	var packet [6]uint64
	n := uint32(unsafe.Sizeof(packet))
	if ui("GetRawInputData", lp, 0x10000003, uintptr(unsafe.Pointer(&packet)), uintptr(unsafe.Pointer(&n)), 24) != 48 || uint32(packet[0]) != 0 {
		return
	}
	flags := uint16(packet[3] >> 32)
	if !c.NoScroll && !c.Quiet && !held && direct.tracker.button == 0 && flags&0xC00 != 0 {
		eyes.wheel(flags, int16(packet[3]>>48), now())
	}
	if c.NoDrag && direct.tracker.button == 0 {
		return
	}
	if direct.tracker.button == 0 && watch.button == 0 && flags&5 == 0 {
		return
	}
	var pos point
	if ui("GetCursorPos", uintptr(unsafe.Pointer(&pos))) == 0 {
		resetWatch()
		return
	}
	if direct.tracker.button != 0 {
		updatePet(flags, pos)
		return
	}
	t := now()
	leftUp := watch.button == 1 && flags&2 != 0
	started, ended := watch.sample(flags, pos, t, &m)
	if leftUp && !ended && m.clickAt(&taps, t, false) {
		auto = 0

		render()
	}
	held = watch.active
	if started || ended {
		auto = 0
		render()
	}
}

// keyPacket reads RAWKEYBOARD only so the caller can compare VKey with Enter and
// the four arrow keys. Windows x64: 24 byte header, Flags at offset 26, VKey at offset 30.
// MakeCode and Message are discarded; nothing is stored or forwarded.
func keyPacket(lp uintptr) (vkey, flags uint16, ok bool) {
	var packet [5]uint64
	n := uint32(unsafe.Sizeof(packet))
	ok = ui("GetRawInputData", lp, 0x10000003, uintptr(unsafe.Pointer(&packet)), uintptr(unsafe.Pointer(&n)), 24) == 40 && uint32(packet[0]) == 1
	flags, vkey = uint16(packet[3]>>16), uint16(packet[3]>>48)
	packet = [5]uint64{}
	return
}

var direct localDrag

func startPet(button uint16) {
	if c.Through || hidden || inMenu || direct.tracker.button != 0 {
		return
	}
	resetWatch()
	direct.begin(button, cursor(), c.Pos, now(), &m)
	listen()
	if failed && !receiving {
		direct = localDrag{}
		if button == 4 {
			menu()
		}
		return
	}
	auto = 0
	held = true
	ui("SetTimer", win, 1, 16, 0)
}
func updatePet(flags uint16, p point) {
	t := now()
	b := direct.tracker.button
	position, move, done, open := direct.update(flags, p, t, &m)
	if move {
		c.Pos = position
	}
	if done {
		held = false
		if b == 1 && !move {
			m.clickAt(&taps, t, true)
		}
		bound()
		save()
		listen()
		ui("SetTimer", win, 1, 50, 0)
		if open {
			ui("PostMessageW", win, 0x8004, 0, 0)
		}
		render()
	}
}
func overlayStyle() uintptr {
	const layeredNoActivateTool = 0x08080080
	if c.Through {
		return layeredNoActivateTool | 32
	}
	return layeredNoActivateTool
}
