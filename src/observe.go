package main

// Only tracks an observed gesture. No reference to the pet's window position.
type observer struct {
	button          uint16
	begin, previous point
	active          bool
	shake           gesture
	last            int64
}

func (o *observer) sample(flags uint16, p point, t int64, m *motion) (started, ended bool) {
	if o.button == 0 {
		if flags&1 != 0 {
			o.button = 1
		} else if flags&4 != 0 {
			o.button = 4
		} else {
			return
		}
		o.begin = p
		o.previous = p
		o.shake = gesture{stamp: t}
	}
	o.last = t
	dx, dy := int64(p.X-o.begin.X), int64(p.Y-o.begin.Y)
	if !o.active && dx*dx+dy*dy >= 36 {
		o.active = true
		started = true
		m.anchor = o.begin
		m.last = t
		m.set(0, t)
	}
	if o.active {
		o.shake.move(p.X-o.previous.X, t)
		m.drag(p, t)
	}
	o.previous = p
	if flags&(o.button<<1) != 0 {
		if o.active {
			ended = true
			if o.shake.violent {
				m.set(dizzy, t)
			} else {
				m.set(4, t)
			}
		}
		*o = observer{}
	}
	return
}
