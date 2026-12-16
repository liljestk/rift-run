// Server-owned arcade projectiles. Sweep in sub-tile steps so fast shots cannot skip thin surfaces.
package main

import (
	"math"
	"slices"
)

const (
	shotLimit  = 360
	flashLimit = 100
)

type Shot struct {
	Point
	VX, VY        float64
	Gear, Age, ID int
	Mini          bool
	Hostile       bool
	Style         string
	owner         *Pilot
	banks         int
	damage        int
	gravity       float64
	blast         int
	cause         string
}
type Blast struct {
	Point
	Radius, ID, Age int
}
type ballistics struct {
	shots  []Shot
	blasts []Blast
	serial int
}

func (r *Raid) launch(p *Pilot, t Tool) {
	a := math.Atan2(p.input.Aim.Y-p.Y, p.input.Aim.X-p.X)
	if t.Effect == "kick" {
		p.vx -= 1.4 * math.Cos(a)
		p.vy -= 1.4 * math.Sin(a)
	}
	count := 1
	switch t.Pattern {
	case 2:
		count = 2
	case 4:
		count = 3
	}
	if t.Kind == "hail" {
		count += 4
	}
	for i := range count {
		angle := a + .098*(float64(i)-float64(count-1)/2)
		r.spawnShot(p, p.Point, p.Gear, angle, false)
	}
}
func (r *Raid) spawnShot(p *Pilot, at Point, id int, angle float64, mini bool) {
	if len(r.shots) >= shotLimit {
		return
	}
	t := tools[id]
	v := families[t.Base-legacy]
	speed, banks := v.speed, v.banks
	if t.Pattern == 1 {
		banks += 3
	}
	if mini {
		speed = 2.3
		banks = 1
	}
	r.serial++
	r.shots = append(r.shots, Shot{Point: at, Gear: id, owner: p, Mini: mini, ID: r.serial,
		VX: math.Cos(angle) * speed, VY: math.Sin(angle) * speed, banks: banks})
}

func (r *Raid) advanceShots() {
	r.blasts = slices.DeleteFunc(r.blasts, func(b Blast) bool { return b.Age >= 9 })
	for i := range r.blasts {
		r.blasts[i].Age++
	}
	// Children created by a split start moving next tick.
	n := len(r.shots)
	for i := n - 1; i >= 0; i-- {
		s := r.shots[i]
		alive := s.Hostile || (s.owner != nil && s.owner.Status == "live")
		if alive && !r.advance(&s) {
			r.shots[i] = s
			continue
		}
		end := len(r.shots) - 1
		r.shots[i] = r.shots[end]
		r.shots = r.shots[:end]
	}
}

func (r *Raid) advance(s *Shot) bool {
	if s.Hostile {
		return r.advanceHostile(s)
	}
	t := tools[s.Gear]
	v := families[t.Base-legacy]
	s.Age++
	r.steer(s, v)
	if s.Age >= v.life || s.Mini && s.Age >= 14 || t.Kind == "prism" && !s.Mini && s.Age == 6 {
		r.detonate(s)
		return true
	}
	steps := math.Max(1, math.Ceil(2*math.Hypot(s.VX, s.VY)))
	for range int(steps) {
		next := Point{s.X + s.VX/steps, s.Y + s.VY/steps}
		if r.solid(next.X, next.Y) {
			if s.banks > 0 {
				s.reflect(r.World, next)
				return false
			}
			if t.Kind != "borer" || s.Age > 10 {
				r.detonate(s)
				return true
			}
			r.dig(next)
		}
		s.Point = next
		if r.touches(s) {
			r.detonate(s)
			return true
		}
	}
	return false
}

func (s *Shot) reflect(w World, next Point) {
	if w.solid(next.X, s.Y) {
		s.VX *= -.91
	} else {
		s.VY *= -.91
	}
	s.banks--
}

func (r *Raid) steer(s *Shot, v family) {
	if s.Mini {
		s.VY += .044
		return
	}
	s.VY += v.weight
	switch v.kind {
	case "chicken":
		s.VY += .24 * math.Cos(float64(s.Age)*.54)
	case "spiral":
		s.VY += .63 * math.Cos(float64(s.Age)*.63)
	case "rocket":
		if s.Age < 19 {
			s.VY *= 1.067
			s.VX *= 1.067
		}
	case "disc":
		if s.Age >= 17 {
			s.seek(s.owner.Point, .38)
		}
	case "swarm":
		closest := 22.
		var target Point
		for _, d := range r.Drones {
			if dist := d.distance(s.Point); dist < closest {
				closest = dist
				target = d.Point
			}
		}
		if closest < 22 {
			s.seek(target, .28)
		}
	}
}

func (s *Shot) seek(target Point, pull float64) {
	angle := math.Atan2(target.Y-s.Y, target.X-s.X)
	s.VX = (1-pull)*s.VX + pull*3*math.Cos(angle)
	s.VY = (1-pull)*s.VY + pull*3*math.Sin(angle)
}
func (r *Raid) touches(s *Shot) bool {
	if !s.Mini && tools[s.Gear].Blast >= 5 && r.trunk(s.Point) {
		return true
	}
	for _, d := range r.Drones {
		rad := max(1.2, d.Radius)
		if d.Kind == leviathan && d.distance(s.Point) > rad {
			continue
		}
		if math.Abs(d.X-s.X) < rad && math.Abs(d.Y-s.Y) < rad {
			return true
		}
	}
	for _, p := range r.Players {
		if p.Status != "live" {
			continue
		}
		if p != s.owner && p.distance(s.Point) < 1.9 {
			return true
		}
		if p.Hunter != nil && p.Hunter.distance(s.Point) < 2.6 {
			return true
		}
	}
	return r.shotHitsGate(s)
}
