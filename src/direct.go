package main

type localDrag struct {
	tracker observer
	origin  point
}

func (d *localDrag) begin(button uint16, p, origin point, t int64, m *motion) {
	*d = localDrag{origin: origin}
	d.tracker.sample(button, p, t, m)
}
func (d *localDrag) update(flags uint16, p point, t int64, m *motion) (pos point, move, done, open bool) {
	b := d.tracker.button
	if b == 0 {
		return
	}
	anchor := d.tracker.begin
	_, ended := d.tracker.sample(flags, p, t, m)
	done = d.tracker.button == 0
	open = b == 4 && done && !ended
	move = b == 1 && (d.tracker.active || ended)
	if move {
		pos = point{d.origin.X + p.X - anchor.X, d.origin.Y + p.Y - anchor.Y}
	}
	return
}
