package main

import "encoding/json"

type config struct {
	Pos                                      point
	WardrobeVersion                          int
	Scale, Skin                              int
	Quiet, NoDrag, Through, NoScroll         bool
	NoInput, NoCopy, NoCPU, NoNight, NoAgent bool
}

var names = []string{"デフォルト（衣装なし）", "工事作業員", "魔法使い", "探検家", "Mix（自動着せ替え）"}

func skinIndex(old, version int) int {
	if version == 0 {
		switch old {
		case 0:
			return 4
		case 1, 2:
			return old
		case 5:
			return 3
		default:
			return 0
		}
	}
	if old < 0 || old >= len(names) {
		return 0
	}
	return old
}

func decodeConfig(b []byte, scales int) (config, bool) {
	var v config
	if json.Unmarshal(b, &v) != nil || v.Scale < 0 || v.Scale >= scales {
		return config{Scale: 2, WardrobeVersion: 1}, true
	}
	v.Skin = skinIndex(v.Skin, v.WardrobeVersion)
	v.WardrobeVersion = 1
	return v, false
}
