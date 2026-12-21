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
