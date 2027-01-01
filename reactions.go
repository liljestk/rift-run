package main

import "math"

func (r *Raid) applyImpact(v impact) {
	def := content.Elements.Tools[v.kind-1]
	r.flash(v.at.center(), def.Radius/2)
	if v.kind == frost {
		r.freeze(v.at, def, v.owner)
		return
	}
	if v.kind == gust {
		r.gustAt(v, def)
		return
	}
	r.splashElement(v, def)
}

func (r *Raid) splashElement(v impact, def elementTool) {
	at := v.at.center()
	rad := float64(def.Radius)
	if v.kind == water {
		r.extinguishTorches(at, rad)
	}
	for _, p := range r.Players {
		if p.Status != "live" || p.distance(at) > rad {
			continue
		}
		if v.kind == water {
			p.Burn = 0
			p.pilotM4.burnSource = nil
			p.Wet = hz * 3
		}
		if v.kind == flame && p.Wet == 0 {
			p.Burn = hz * 2
			if v.owner != nil && v.owner != p {
				p.pilotM4.burnSource = v.owner
			}
		}
	}
	r.splashEnemyElement(v, at, rad)
	left := def.Volume
	for radius := 0; radius <= def.Radius; radius++ {
		for x := -radius; x <= radius; x++ {
			for y := -radius; y <= radius; y++ {
				if r.reactCell(v, v.at.offset(x, y), radius, left) {
					left--
				}
			}
		}
	}
}

func (r *Raid) splashEnemyElement(v impact, at Point, rad float64) {
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.distance(at) > rad+d.Radius {
			continue
		}
		if v.kind == water {
			d.Burn = 0
			d.Wet = hz * 3
		}
		if v.kind == flame && d.Wet == 0 {
			d.Burn = hz*2 + 15
			d.burnSource = v.owner
		}
	}
}

func (r *Raid) reactCell(v impact, a cell, ring, left int) bool {
	if left == 0 || max(absInt(v.at.x-a.x), absInt(v.at.y-a.y)) != ring {
		return false
	}
	k := r.substance(a)
	switch v.kind {
	case water:
		if k == flame {
			return r.change(a, steam, content.Elements.SteamTicks)
		}
		if k == lava {
			return r.coolLava(a)
		}
		if k == 0 {
			return r.change(a, water, 0)
		}
	case flame:
		if k == frost && r.volume[a].expires < r.tick+content.Elements.IceTicks {
			return r.change(a, water, 0)
		}
		if k == 0 && r.solid(float64(a.x), float64(a.y+1)) {
			return r.ignite(a)
		}
	}
	return false
}

func (r *Raid) coolLava(a cell) bool {
	if r.protected(a) {
		return false
	}
	r.change(a, 0, 0)
	r.Rows[a.y][a.x] = '#'
	up := a.offset(0, -1)
	if r.freeLiquid(up) {
		r.change(up, steam, content.Elements.SteamTicks)
	}
	return true
}

func (r *Raid) ignite(a cell) bool {
	if r.substance(a) != 0 {
		return false
	}
	for _, n := range cardinal {
		if r.substance(a.offset(n.x, n.y)) == water {
			return false
		}
	}
	return r.change(a, flame, content.Elements.FireTicks)
}

// Follow connected water at its surface. A bounded breadth-first search
// prevents distant lakes from freezing across a separating wall.
func (r *Raid) freeze(at cell, def elementTool, owner *Pilot) {
	queue := []cell{at}
	seen := map[cell]bool{at: true}
	for i := 0; i < len(queue) && i < def.Volume; i++ {
		a := queue[i]
		if r.substance(a) == water && !r.protected(a) {
			r.change(a, frost, content.Elements.IceTicks)
		}
		for _, d := range []cell{{1, 0}, {-1, 0}, {0, -1}} {
			b := a.offset(d.x, d.y)
			if !seen[b] && r.substance(b) == water && b.center().distance(at.center()) <= float64(def.Radius) {
				queue = append(queue, b)
				seen[b] = true
			}
		}
	}
	for _, p := range r.Players {
		if p.Status == "live" && p.distance(at.center()) < 4 {
			p.Chill = hookArmorLiningResist(p, "cold", hz*2)
		}
	}
	r.chillEnemies(at.center(), max(6, float64(def.Radius)*0.75), owner)
}

func (r *Raid) gustAt(v impact, def elementTool) {
	r.extinguishTorches(v.at.center(), float64(def.Radius))
	lift, shards := false, false
	var fires []cell
	for x := -def.Radius; x <= def.Radius; x++ {
		for y := -5; y <= 5; y++ {
			a := v.at.offset(x, y)
			switch r.substance(a) {
			case flame:
				fires = append(fires, a)
			case steam:
				lift = true
				r.change(a, 0, 0)
			case frost:
				shards = shards || r.sprayNear(a)
			}
		}
	}
	for _, a := range fires {
		r.blowFire(a, v.dx, r.biomeFireReach(a.center(), def.Volume), v.owner)
	}
	r.blowObjects(v, def, lift, shards)
}
func (r *Raid) blowObjects(v impact, def elementTool, lift, shards bool) {
	pt := v.at.center()
	pilotLift, _ := r.biomeSteamLift(pt)
	for _, p := range r.Players {
		if p.Status == "live" && p.distance(pt) <= float64(def.Radius) {
			poise := p.poise()
			p.vx = min(maxSpeed, max(-maxSpeed, p.vx+float64(v.dx)*1.3*poise))
			if lift {
				p.vy = pilotLift
			}
			if shards && p.hailWait == 0 {
				p.hailWait = hz / 2
				killerID := ""
				if v.owner != nil && v.owner != p {
					killerID = r.pilotID(v.owner)
				}
				r.inflict(p, hookArmorLiningResist(p, "cold", 12), float64(v.dx)*1.3, 0, "hail", killerID, 0)
			}
		}
	}
	r.blowEnemies(v, pt, float64(def.Radius), lift, shards)
	for i := range r.shots {
		s := &r.shots[i]
		if s.distance(pt) <= float64(def.Radius) && math.Abs(s.VX) < 4 {
			s.VX += float64(v.dx)
			if lift {
				s.VY = -2
			}
		}
	}
	if lift || shards {
		r.burst(v, lift)
	}
}

func (r *Raid) blowEnemies(v impact, pt Point, rad float64, lift, shards bool) {
	_, enemyLift := r.biomeSteamLift(pt)
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		if d.distance(pt) > rad+d.Radius {
			continue
		}
		mass := max(0.5, specFor(d.Kind).Mass)
		if d.Kind != "turret" && d.Kind != outpostTurretKind {
			d.VX += float64(v.dx) * 1.4 / mass
			if lift {
				d.VY = min(d.VY, enemyLift/mass)
				d.Grounded = false
			}
		}
		if d.Burn > 0 {
			d.Burn = hz*2 + 15
			d.cool = max(d.cool, 20)
			if r.damageDroneDirect(i, enemyFlareDamage, float64(v.dx)*0.6, -0.3, v.owner, true, true) {
				continue
			}
		}
		if shards {
			d.Chill = max(d.Chill, hz*3)
			r.damageDroneDirect(i, enemyHailDamage, float64(v.dx)*0.6, -0.3, v.owner, true, true)
		}
	}
}
func (r *Raid) blowFire(a cell, dx, count int, owner *Pilot) {
	for i := 1; i <= count; i++ {
		b := a.offset(i*dx, 0)
		if !r.fuel[b] || !r.ignite(b) {
			return
		}
		delete(r.fuel, b)
		pt := b.center()
		for j := range r.Drones {
			if r.Drones[j].distance(pt) <= 3.5 && r.Drones[j].Wet == 0 {
				r.Drones[j].Burn = hz*2 + 15
				r.Drones[j].burnSource = owner
			}
		}
	}
}
func (r *Raid) sprayNear(a cell) bool {
	for _, n := range cardinal {
		if r.substance(a.offset(n.x, n.y)) == water {
			return true
		}
	}
	return false
}
func (r *Raid) burst(v impact, lift bool) {
	for i := range 7 {
		a := v.at.offset(i-3, -2-i%3)
		if !r.freeLiquid(a) {
			continue
		}
		if lift {
			r.change(a, steam, 12)
		} else {
			r.change(a, hail, 15)
		}
	}
}
