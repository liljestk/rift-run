// Resolve radial damage, terrain removal and bounded one-generation bursts.
package main

import "math"

func (r *Raid) detonate(s *Shot) {
	t := tools[s.Gear]
	radius := t.Blast
	if s.Mini {
		radius = 3
	}
	if len(r.blasts) < flashLimit {
		r.blasts = append(r.blasts, Blast{Point: s.Point, ID: s.ID, Radius: radius})
	}
	if !s.Mini && (t.Kind == "egg" || t.Kind == "prism") {
		a := math.Atan2(s.VY, s.VX)
		spread := .31
		if t.Kind == "egg" {
			a = -math.Pi / 2
			spread = .86
		}
		for i := -1; i <= 1; i++ {
			r.spawnShot(s.owner, s.Point, s.Gear, a+float64(i)*spread, true)
		}
	}
	r.crater(s.Point, radius)
	r.splash(s, float64(radius)+2, t)
}

func (r *Raid) crater(at Point, radius int) {
	removed := 0
	for y := max(0, int(at.Y)-radius); y <= min(r.H-1, int(at.Y)+radius); y++ {
		for x := max(0, int(at.X)-radius); x <= min(r.W-1, int(at.X)+radius); x++ {
			if r.Rows[y][x] == '.' || math.Hypot(float64(x)+.5-at.X, float64(y)+.5-at.Y) > float64(radius) {
				continue
			}
			if r.Rows[y][x] == '#' {
				removed++
			}
			r.Rows[y][x] = '.'
			for i := -1; i <= 1; i++ {
				r.wake(x+i, y-1)
			}
		}
	}
	r.fracture(at, radius)
	if radius >= 4 && removed >= 6 {
		r.eject(at, radius)
	}
}

func (r *Raid) splash(s *Shot, radius float64, t Tool) {
	kills := 0
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := r.Drones[i]
		reach := radius + max(0, d.Radius-1.5)
		dist := d.distance(s.Point)
		if math.Abs(d.X-s.X) <= reach && dist <= reach {
			factor := 1 - .5*dist/reach
			angle := math.Atan2(d.Y-s.Y, d.X-s.X)
			ix, iy := math.Cos(angle)*factor*1.2, math.Sin(angle)*factor*1.2-0.3
			if r.damageDroneImpulse(i, max(12, int(float64(t.Damage)*factor)), ix, iy, s.owner, false) {
				if d.Kind != "drifter" && d.Kind != leviathan {
					kills++
				}
			}
		}
	}
	for _, p := range r.Players {
		if p.Status != "live" {
			continue
		}
		if p.Hunter != nil && p.Hunter.distance(s.Point) <= radius {
			p.Hunter = nil
			p.delay = pursuitDelay * 2
			kills++
		}
		dist := p.distance(s.Point)
		if dist > radius {
			continue
		}
		factor := 1 - .6*dist/radius
		angle := math.Atan2(p.Y-s.Y, p.X-s.X)
		p.vx += math.Cos(angle) * factor * radius * .14
		p.vy += math.Sin(angle) * factor * radius * .14
		if p == s.owner {
			continue
		}
		if s.Mini {
			factor *= .45
		}
		r.inflict(p, int(float64(t.Damage)*factor), math.Cos(angle)*factor*2.6, math.Sin(angle)*factor*2.6, "pilot", r.pilotID(s.owner), s.Gear)
	}
	r.blastGates(s.Point, radius, t.Damage, t.Blast >= gateMinCraterR)
	for range kills {
		r.killEffect(s.owner, s.Point, t.Effect)
	}
}

func (r *Raid) visibleShots(focus Point) ([]Shot, []Blast) {
	var shots []Shot
	var blasts []Blast
	for _, s := range r.shots {
		if focus.distance(s.Point) < 200 {
			shots = append(shots, s)
		}
	}
	for _, b := range r.blasts {
		if focus.distance(b.Point) < 210 {
			blasts = append(blasts, b)
		}
	}
	return shots, blasts
}
