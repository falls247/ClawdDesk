package main

import "encoding/json"

type config struct {
	Pos                                      point
	WardrobeVersion                          int
	Scale, Skin                              int
	Quiet, NoDrag, Through, NoScroll         bool
	NoInput, NoCopy, NoCPU, NoNight, NoAgent bool
	NoEnter, NoArrow                         bool
	// Width is the pet width in px (0 in settings from 1.0.1 or earlier: use
	// sizes[Scale]). Scale stays for older versions reading the same file.
	Width int32
	// ExtraEvery is the 1-in-N rate of the extra action after a double Enter
	// (0 = default). NoExtra turns it off.
	ExtraEvery int
	NoExtra    bool
}

var names = []string{"デフォルト（衣装なし）", "工事作業員", "魔法使い", "探検家", "筋トレ", "サイバーパンク", "Mix（自動着せ替え）"}

// wardrobeVersion is the outfit numbering saved in settings.json.
const wardrobeVersion = 3

func skinIndex(old, version int) int {
	if version == 0 {
		switch old {
		case 0:
			old = 4
		case 1, 2:
		case 5:
			old = 3
		default:
			old = 0
		}
		version = 1
	}
	// Version 2 inserted 筋トレ at 4 and moved Mix to 5.
	if version == 1 && old == 4 {
		old = 5
		version = 2
	}
	// Version 3 inserted サイバーパンク at 5 and moved Mix to 6.
	if version == 2 && old == 5 {
		old = 6
	}
	if old < 0 || old >= len(names) {
		return 0
	}
	return old
}

func decodeConfig(b []byte, scales int) (config, bool) {
	var v config
	if json.Unmarshal(b, &v) != nil || v.Scale < 0 || v.Scale >= scales {
		return config{Scale: 2, WardrobeVersion: wardrobeVersion, Width: sizes[2], ExtraEvery: extraDefault}, true
	}
	if v.Width == 0 && v.Scale < len(sizes) {
		v.Width = sizes[v.Scale]
	}
	v.Width = fixWidth(v.Width)
	v.ExtraEvery = extraEvery(false, v.ExtraEvery)
	v.Skin = skinIndex(v.Skin, v.WardrobeVersion)
	v.WardrobeVersion = wardrobeVersion
	return v, false
}
