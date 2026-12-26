package main

import "testing"

func TestTopGuard(t *testing.T) {
	var g topGuard
	if !g.due(topmostEvery) {
		t.Fatal("first check should run")
	}
	if g.due(topmostEvery + 50) {
		t.Fatal("check within interval should be skipped")
	}
	if !g.due(2 * topmostEvery) {
		t.Fatal("check after interval should run")
	}
	if !g.due(10) {
		t.Fatal("clock going back should not block checks")
	}
}

func TestDesktopShortcut(t *testing.T) {
	var s desktopShortcut
	if s.update(0x44, true, false, false) || s.update(0x44, false, false, false) || s.update(0x44, true, true, true) {
		t.Fatal("unexpected shortcut")
	}
	s.update(0x44, false, true, false)
	if !s.update(0x44, true, true, false) || s.update(0x44, true, true, false) {
		t.Fatal("shortcut or repeat")
	}
	s.update(0x44, false, true, false)
	if s.update(0x41, true, true, false) || !s.update(0x44, true, true, false) {
		t.Fatal("wrong key or second shortcut")
	}
}

func TestDesktopVisibility(t *testing.T) {
	for _, visible := range []bool{false, true} {
		var s desktopVisibility
		if s.toggle(visible) || !s.suspended || s.toggle(false) != visible || s.suspended {
			t.Fatal("visibility not restored", visible)
		}
	}
	var s desktopVisibility
	s.toggle(true)
	s.suspended = false // ???????????????
	if s.toggle(true) || !s.suspended || !s.toggle(false) {
		t.Fatal("manual restore")
	}
}
