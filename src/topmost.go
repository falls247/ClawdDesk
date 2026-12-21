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
