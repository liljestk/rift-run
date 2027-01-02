// Hostile NPC projectile spawning, sub-tile sweeping, cratering impacts and pilot hits.
package main

import "math"

// Ranged telegraph lengths in ticks, and shot speeds in tiles per tick that
// both the lead calculation and the projectile use.
const (
	strikerWindup       = 14
	sniperWindup        = 20
	turretWindup        = 12
	colossusWindup      = 18
	strikerShotSpeed    = 1.65
	sniperShotSpeed     = 2.8
	turretShotSpeed     = 1.9
	colossusMortarSpeed = 1.55
)

// holdTelegraph restarts an interrupted windup.
func holdTelegraph(b *Drone, windup int) {
	if b.cool > 0 && b.cool <= windup {
		b.cool = windup + 1
	}
}

// melee lands a contact hit unless the pilot is dashing through it.
func (r *Raid) melee(target *Pilot, dmg int, vx, vy float64, cause string) {
	if target.Evade > 0 {
		return
	}
	r.inflict(target, dmg, vx, vy, cause, "", 0)
}

func (r *Raid) spawnHostileShot(at Point, angle, speed float64, damage int, cause string) {
	r.spawnHostileTyped(at, angle, speed, damage, 0, 0, "", cause)
}

func (r *Raid) spawnHostileTyped(at Point, angle, speed float64, damage int, gravity float64, blast int, style, cause string) {
	if len(r.shots) >= shotLimit {
		return
	}
	r.serial++
	r.shots = append(r.shots, Shot{
		Point:   at,
		VX:      math.Cos(angle) * speed,
		VY:      math.Sin(angle) * speed,
		ID:      r.serial,
		Hostile: true,
		Style:   style,
		damage:  damage,
		gravity: gravity,
		blast:   blast,
		cause:   cause,
	})
}

func (r *Raid) spawnFactionShot(at Point, angle, speed float64, damage int, style, cause string, faction uint8) {
	if len(r.shots) >= shotLimit {
		return
	}
	r.serial++
	r.shots = append(r.shots, Shot{
		Point:   at,
		VX:      math.Cos(angle) * speed,
		VY:      math.Sin(angle) * speed,
		ID:      r.serial,
		Hostile: true,
		Style:   style,
		damage:  damage,
		cause:   cause,
		faction: faction,
	})
}

func (r *Raid) advanceHostile(s *Shot) bool {
	s.Age++
	s.VY += s.gravity
	if s.Style == "beam" {
		return r.advanceBeam(s)
	}
	if s.Age >= 78 {
		return true
	}
	steps := math.Max(1, math.Ceil(2*math.Hypot(s.VX, s.VY)))
	for range int(steps) {
		next := Point{s.X + s.VX/steps, s.Y + s.VY/steps}
		if r.solid(next.X, next.Y) {
			r.hostileImpact(next, s)
			return true
		}
		s.Point = next
		if r.hitRivalDroneHostile(s) || r.hitPilotHostile(s) {
			return true
		}
	}
	return false
}

func (r *Raid) hostileImpact(at Point, s *Shot) {
	r.flash(at, max(2, s.blast+1))
	if s.blast <= 0 {
		return
	}
	r.hostileSplash(at, s)
}

func (r *Raid) flash(at Point, rad int) {
	if len(r.blasts) < flashLimit {
		r.serial++
		r.blasts = append(r.blasts, Blast{Point: at, Radius: rad, ID: r.serial})
	}
}

func (r *Raid) hostileSplash(at Point, s *Shot) {
	if s.blast >= 2 {
		r.emitVibration(at, 3)
	}
	r.crater(at, s.blast)
	reach := float64(s.blast) + 2.4
	if isGuardian(s.cause) {
		r.blastGates(at, reach, s.damage, s.blast >= gateMinCraterR)
	}
	if s.Style == "slam" {
		reach = slamRange + 1.5
	}
	for _, p := range r.Players {
		if p.Status != "live" || p.Evade > 0 {
			continue
		}
		d := p.distance(at)
		if d > reach {
			continue
		}
		factor := 1 - 0.5*d/reach
		a := math.Atan2(p.Y-at.Y, p.X-at.X)
		if s.Style == "slam" {
			poise := p.poise()
			p.vx += math.Cos(a) * 3.8 * poise
			p.vy += (math.Sin(a)*3.8 - 1) * poise
			factor = 1
		}
		dmg := hookSkillBlastMitigation(p, int(float64(s.damage)*factor))
		r.inflict(p, dmg, math.Cos(a)*2.2, math.Sin(a)*2.2-0.5, s.cause, "", 0)
	}
}

func (r *Raid) hitPilotHostile(s *Shot) bool {
	for _, p := range r.Players {
		if p.Status != "live" || p.distance(s.Point) >= 1.9 {
			continue
		}
		if s.blast > 0 {
			r.hostileImpact(s.Point, s)
			return true
		}
		if p.Evade == 0 {
			poise := p.poise()
			p.vx += s.VX * .22 * poise
			p.vy += s.VY * .22 * poise
			r.inflict(p, s.damage, s.VX*1.4, s.VY*1.4, s.cause, "", 0)
		}
		r.hostileImpact(s.Point, s)
		return true
	}
	return false
}
