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
	Element int `json:",omitempty"`
	Point
	VX, VY        float64
	Gear, Age, ID int
	Mini          bool
	Hostile       bool
	Style         string
	owner         *Pilot
	banks         int
	bounced       bool
	damage        int
	gravity       float64
	blast         int
	cause         string
	faction       uint8
}
type Blast struct {
	Point
	Radius, ID, Age int
	Material        string `json:",omitempty"`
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
	spread := .098
	if t.Base < namedStart {
		switch t.Pattern {
		case 2:
			count = 2
			spread = .026
		case 4:
			count = 3
			spread = .115
		}
	}
	if t.Kind == "hail" {
		count += 4
	}
	spread = hookWeaponModSpread(p, spread) * recoilSpreadScale(p)
	if !hasModID(p, "silencer") {
		r.emitVibration(p.Point, 2)
	}
	for i := range count {
		angle := a + spread*(float64(i)-float64(count-1)/2)
		r.spawnShot(p, p.Point, p.Gear, angle, false)
	}
}
func familyFor(t Tool) family {
	if idx := t.Base - legacy; idx >= 0 && idx < len(families) {
		return families[idx]
	}
	for _, v := range families {
		if v.Kind == t.Kind {
			return v
		}
	}
	return families[0]
}

func (r *Raid) spawnShot(p *Pilot, at Point, id int, angle float64, mini bool) {
	if len(r.shots) >= shotLimit {
		return
	}
	t := tools[id]
	v := familyFor(t)
	speed, banks := v.Speed, v.Banks
	if t.Pattern == 1 {
		banks += 3
	}
	if !mini && t.Effect == "kick" {
		speed *= 1.2
	}
	if mini {
		speed = 2.3
		banks = 1
	} else {
		speed = hookWeaponModSpeed(p, speed)
	}
	dmg := t.Damage
	if id != handgunID {
		dmg = hookWeaponModDamage(p, t.Damage)
	}
	r.serial++
	r.shots = append(r.shots, Shot{Point: at, Gear: id, owner: p, Mini: mini, ID: r.serial,
		VX: math.Cos(angle) * speed, VY: math.Sin(angle) * speed, banks: banks, damage: dmg})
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
		// A pilot killed earlier this tick cannot keep firing or heal through kills.
		alive := s.Hostile || (s.owner != nil && s.owner.Status == "live" && s.owner.HP > 0)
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
	if s.Element > 0 {
		r.biomeShotDrift(s, 0)
		return r.advanceElement(s)
	}
	if s.Hostile {
		return r.advanceHostile(s)
	}
	if s.Gear == handgunID {
		return r.advanceHandgun(s)
	}
	t := tools[s.Gear]
	v := familyFor(t)
	s.Age++
	r.steer(s, v)
	if s.expired(t, v) {
		r.detonateShot(s)
		return true
	}
	steps := math.Max(1, math.Ceil(2*math.Sqrt(s.VX*s.VX+s.VY*s.VY)))
	for range int(steps) {
		next := Point{s.X + s.VX/steps, s.Y + s.VY/steps}
		if r.solid(next.X, next.Y) {
			if s.banks > 0 {
				s.reflect(r.World, next)
				return false
			}
			if t.Kind != "borer" || s.Age > 10 || !r.digForShot(next, s) {
				r.detonateShot(s)
				return true
			}
		}
		s.Point = next
		if r.touches(s) {
			r.detonateShot(s)
			return true
		}
	}
	return false
}

func (r *Raid) detonateShot(s *Shot) {
	r.hitFortFeatures(s.Point, 1.5, s.owner)
	if s.Mini && s.owner != nil {
		prev := s.owner.feastCount
		s.owner.feastCount = -1
		r.detonate(s)
		s.owner.feastCount = prev
		return
	}
	r.detonate(s)
}

func (s *Shot) reflect(w World, next Point) {
	if w.solid(next.X, s.Y) {
		s.VX *= -.91
	} else {
		s.VY *= -.91
	}
	s.banks--
	s.bounced = true
}

func (r *Raid) steer(s *Shot, v family) {
	if s.Mini {
		if s.Gear == dinnerBellID {
			r.homeDrone(s, 18, .22)
		}
		if v.Kind != "prism" {
			s.VY += .044
		}
		return
	}
	s.VY += v.Weight
	r.biomeShotDrift(s, v.Weight)
	switch v.Kind {
	case "chicken":
		s.VY += .24 * (math.Sin(float64(s.Age)*.54) - math.Sin(float64(s.Age-1)*.54))
	case "spiral":
		s.VY += .55 * (math.Sin(float64(s.Age)*.63) - math.Sin(float64(s.Age-1)*.63))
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
		r.homeDrone(s, 22, .28)
	}
}

func (r *Raid) homeDrone(s *Shot, reach, pull float64) {
	closestSq := reach * reach
	var target Point
	r.forEachDroneX(s.X-reach, s.X+reach, func(_ int, d *Drone) bool {
		if distSq := d.distSq(s.Point); distSq < closestSq {
			closestSq = distSq
			target = d.Point
		}
		return true
	})
	if closestSq < reach*reach {
		s.seek(target, pull)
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
	hitDrone := false
	r.forEachDroneX(s.X-8, s.X+8, func(_ int, d *Drone) bool {
		rad := max(1.2, d.Radius)
		if math.Abs(d.X-s.X) >= rad || math.Abs(d.Y-s.Y) >= rad {
			return true
		}
		if isGuardian(d.Kind) && d.distSq(s.Point) > rad*rad {
			return true
		}
		hitDrone = true
		return false
	})
	if hitDrone || r.wyrmHitIndex(s.Point, 0.2) >= 0 {
		return true
	}
	if r.shotHitsPilot(s) || r.emitterAt(s.Point) || r.hitsFortFeatureInFlight(s.Point, 0.2) {
		return true
	}
	return r.shotHitsGate(s)
}

func (r *Raid) shotHitsPilot(s *Shot) bool {
	for _, p := range r.Players {
		if p.Status != "live" {
			continue
		}
		if p != s.owner && p.distSq(s.Point) < 1.9*1.9 {
			return true
		}
		if p.Hunter != nil && p.Hunter.distSq(s.Point) < 2.6*2.6 {
			return true
		}
	}
	return false
}

func (s *Shot) expired(t Tool, v family) bool {
	return s.Age >= v.Life || s.Mini && s.Age >= 14 || t.Kind == "prism" && !s.Mini && s.Age == 6
}
