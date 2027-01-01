package main

const airTicks = hz * 9

type exposureState struct {
	hailWait    int
	AirUsed     int    `json:",omitempty"`
	Burn        int    `json:",omitempty"`
	Wet         int    `json:",omitempty"`
	Chill       int    `json:",omitempty"`
	Heat        int    `json:",omitempty"`
	ElementWait int    `json:",omitempty"`
	Explored    uint32 `json:",omitempty"`
	Hidden      bool   `json:",omitempty"`
}

func (r *Raid) exposure(p *Pilot) {
	feet := tile(Point{p.X, p.Y + bodyHeight - .1})
	head := tile(Point{p.X, p.Y - bodyHeight + .2})
	p.Wet = max(0, p.Wet-1)
	p.hailWait = max(0, p.hailWait-1)
	p.Chill = max(0, p.Chill-1)
	p.Heat = max(0, p.Heat-1)
	p.Burn = max(0, p.Burn-1)
	if p.Burn == 0 {
		p.pilotM4.burnSource = nil
	}
	breath := p.breathLimit()
	if r.substance(head) == water {
		p.AirUsed = min(breath, p.AirUsed+1)
	} else {
		p.AirUsed = max(0, p.AirUsed-5)
	}
	switch r.substance(feet) {
	case water:
		p.Wet = hz * 2
		p.Burn = 0
		p.pilotM4.burnSource = nil
	case lava:
		p.Heat = hz
		p.Burn = hz * 2
	case flame:
		if p.Wet == 0 {
			p.Burn = hz * 2
		}
	}
	if r.tick%15 == 0 {
		r.applyHazardDamage(p)
	}
	if r.Real && !r.Compact {
		r.explore(p)
	}
}

func (r *Raid) applyHazardDamage(p *Pilot) {
	if p.Heat == 0 && p.AirUsed < p.breathLimit() && p.Burn > 0 && p.pilotM4.burnSource != nil && p.pilotM4.burnSource != p {
		dmg := hookArmorLiningResist(p, "thermal", 5)
		r.inflict(p, dmg, 0, 0, "fire", r.pilotID(p.pilotM4.burnSource), 0)
		return
	}
	p.hazardDamage()
}

func (p *Pilot) hazardDamage() {
	switch {
	case p.Heat > 0:
		p.markHit("lava", "", 0)
		p.hurt(hookArmorLiningResist(p, "thermal", 14))
	case p.AirUsed >= p.breathLimit():
		p.markHit("drowning", "", 0)
		p.hurt(8)
	case p.Burn > 0:
		p.markHit("fire", "", 0)
		p.hurt(hookArmorLiningResist(p, "thermal", 5))
	}
}
func (r *Raid) explore(p *Pilot) {
	for i, l := range r.layers {
		if p.X >= float64(l.Left-8) && p.X <= float64(l.Right+8) && p.Y >= float64(l.Floor-24) && p.Y < float64(l.Floor+14) {
			p.Explored |= 1 << i
		}
	}
}
func (p *Pilot) drag(w World) {
	if p.Chill > 0 {
		p.vx *= chillDragScale(p)
	}
	if !w.wet(p.Point) {
		return
	}
	p.vx *= .7
	p.vy = min(.25, p.vy*.8)
	if p.input.Jump || p.input.Up {
		p.vy = -.34
	}
}

func (w World) sourceView(x, y int) []emitter {
	if w.matterField == nil {
		return nil
	}
	var list []emitter
	for _, s := range w.emitters {
		if s.X >= float64(x-2) && s.X <= float64(x+viewWidth+2) && s.Y > float64(y-2) && s.Y < float64(y+viewHeight+2) {
			list = append(list, s)
		}
	}
	return list
}
