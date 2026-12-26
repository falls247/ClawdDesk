package main

// topmostEvery は最前面フラグを確かめる間隔（ms）。
// シェルや他アプリが外した WS_EX_TOPMOST を描画タイマー上で戻すための間引き。
const topmostEvery = 2000

// topGuard は最前面フラグを確かめる時刻を間引く。
type topGuard struct{ last int64 }

// due は前回の確認から topmostEvery 以上経っていれば true を返し、時刻を記録する。
func (g *topGuard) due(t int64) bool {
	if t-g.last < topmostEvery && t >= g.last {
		return false
	}
	g.last = t
	return true
}

// desktopShortcut ? D ?????????Win+D ????????
type desktopShortcut struct{ dDown bool }

func (s *desktopShortcut) update(key uintptr, down, win, modifier bool) bool {
	if key != 0x44 {
		return false
	}
	fire := down && !s.dDown && win && !modifier
	s.dDown = down
	return fire
}

// desktopVisibility ?????????????????
type desktopVisibility struct{ suspended, wasVisible bool }

func (s *desktopVisibility) toggle(visible bool) bool {
	if s.suspended {
		s.suspended = false
		return s.wasVisible
	}
	s.suspended, s.wasVisible = true, visible
	return false
}
