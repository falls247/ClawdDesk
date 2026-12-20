package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestMigration(t *testing.T) {
	for old, want := range []int{6, 1, 2, 0, 0, 3, 0} {
		i := skinIndex(old, 0)
		if i != want || skinIndex(i, wardrobeVersion) != want {
			t.Fatal(old, i)
		}
	}
	// Version 1 had Mix at 4 and version 2 at 5; both move to 6, the others stay.
	for old, want := range []int{0, 1, 2, 3, 6} {
		if skinIndex(old, 1) != want {
			t.Fatal(old)
		}
	}
	for old, want := range []int{0, 1, 2, 3, 4, 6} {
		if skinIndex(old, 2) != want {
			t.Fatal(old)
		}
	}
}

func TestSavedSettings(t *testing.T) {
	for old, want := range []int{6, 1, 2, 0, 0, 3, 0} {
		b := []byte(fmt.Sprintf(`{"Skin":%d,"Scale":3,"NoScroll":true,"Pos":{"X":-99,"Y":222}}`, old))
		c, f := decodeConfig(b, 6)
		if f || c.Skin != want || !c.NoScroll || c.Scale != 3 || c.Pos.X != -99 {
			t.Fatal(c)
		}
		out, _ := json.Marshal(c)
		again, _ := decodeConfig(out, 6)
		if c != again {
			t.Fatal(again)
		}
	}
	c, f := decodeConfig(nil, 6)
	if !f || c.Skin != 0 {
		t.Fatal(c)
	}
}
