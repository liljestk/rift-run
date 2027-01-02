// Aerial hostile AI (mite, scout, sentry, striker) and neutral alpine drifter NPCs.
package main

import "math"

func (r *Raid) miteStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		if b.memory > 0 {
			b.State = "search"
			r.flyToward(b, b.lastSeen, spec.Speed*0.8, spec.Accel)
			return
		}
		b.State = "patrol"
		goal := r.orbitPoint(b.home, b.phase, 5, 3, 0.08)
		r.flyToward(b, goal, spec.Speed*0.5, spec.Accel)
		return
	}
	b.State = "alert"
	juke := math.Sin(float64(r.Ticks+b.phase)*0.28) * 3.2
	goal := Point{target.X + juke, target.Y + math.Cos(float64(r.Ticks+b.phase)*0.22)*1.8}
	r.flyToward(b, goal, spec.Speed, spec.Accel)
	b.Angle = math.Atan2(b.VY, b.VX)
	if dist < specFor(b.Kind).AttackRange && b.cool == 0 {
		r.melee(target, 5, b.VX*1.5, b.VY*1.2-0.3, "mite swarm")
		b.VX *= -0.7
		b.VY -= 0.25
		b.cool = 16
	}
}

func (r *Raid) scoutStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		if b.memory > 0 {
			b.State = "search"
			r.flyToward(b, r.searchGoal(b), spec.Speed*0.75, spec.Accel)
			return
		}
		if b.roamRadius > 24 {
			if goal, move := r.stepRoamGoal(b, false); move {
				r.flyToward(b, goal, spec.Speed*0.6, spec.Accel)
			} else {
				b.VX *= 0.85
				b.VY *= 0.85
			}
			return
		}
		b.State = "patrol"
		goal := r.orbitPoint(b.home, b.phase, 10, 3.2, 0.04)
		r.flyToward(b, goal, spec.Speed*0.5, spec.Accel)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	if b.attacker == nil && b.HP <= b.MaxHP/3 && dist < 14 {
		b.State = "flee"
		away := Point{b.X + (b.X-target.X)*1.5, b.Y - 6}
		r.flyToward(b, away, spec.Speed, spec.Accel)
		return
	}
	b.State = "alert"
	flank := math.Sin(float64(r.Ticks+b.phase)*0.12) * 5.5
	goal := Point{target.X + flank, target.Y - 2.6}
	if dist < 8 {
		goal = target.Point
	}
	r.flyToward(b, goal, spec.Speed, spec.Accel)
	if dist < specFor(b.Kind).AttackRange && b.cool == 0 {
		dx, dy := target.X-b.X, target.Y-b.Y
		r.melee(target, 8, dx*1.1, dy*1.1-0.4, "scout drone")
		b.VX = -dx * 0.16
		b.VY = -0.25
		b.cool = 18
	}
}

func (r *Raid) sentryStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		if b.memory > 0 {
			b.State = "search"
			r.flyToward(b, r.searchGoal(b), spec.Speed*0.7, spec.Accel)
			return
		}
		if b.roamRadius > 24 {
			if goal, move := r.stepRoamGoal(b, false); move {
				r.flyToward(b, goal, spec.Speed*0.5, spec.Accel)
			}
			return
		}
		b.State = "patrol"
		goal := r.orbitPoint(b.home, b.phase, 7, 2.5, 0.035)
		r.flyToward(b, goal, spec.Speed*0.45, spec.Accel)
		return
	}
	b.State = "alert"
	b.Facing = faceToward(b.X, target.X)
	orbitA := float64(r.Ticks+b.phase) * 0.055
	goal := Point{target.X + math.Cos(orbitA)*spec.MinRange, target.Y - 3 + math.Sin(orbitA)*3.5}
	r.flyToward(b, goal, spec.Speed, spec.Accel)
	if dist < b.Radius+1.3 && b.cool == 0 {
		dx, dy := target.X-b.X, target.Y-b.Y
		r.melee(target, 11, dx*1.2, dy*1.2-0.4, "sentry drone")
		b.cool = 16
		return
	}
	r.sentryFire(b, target, dist, spec)
}

func (r *Raid) sentryFire(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	if dist > spec.AttackRange || !r.clearLine(b.Point, target.Point) {
		return
	}
	aim := leadPoint(b.Point, target, 1.45, spec.LeadFactor)
	b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
	if b.cool == 0 {
		r.spawnHostileShot(b.Point, b.Angle, 1.45, 9, "sentry drone")
		b.cool = 42
	}
}

func (r *Raid) strikerStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		if b.memory > 0 {
			b.State = "search"
			r.flyToward(b, r.searchGoal(b), spec.Speed*0.7, spec.Accel)
			return
		}
		if b.roamRadius > 24 {
			if goal, move := r.stepRoamGoal(b, false); move {
				r.flyToward(b, goal, spec.Speed*0.5, spec.Accel)
			}
			return
		}
		b.State = "patrol"
		goal := r.orbitPoint(b.home, b.phase, 9, 2.8, 0.03)
		r.flyToward(b, goal, spec.Speed*0.45, spec.Accel)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	aim := leadPoint(b.Point, target, strikerShotSpeed, spec.LeadFactor)
	b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
	r.strikerMove(b, target, dist, spec)
	if dist > spec.AttackRange || !r.clearLine(b.Point, target.Point) {
		b.State = "alert"
		holdTelegraph(b, strikerWindup)
		return
	}
	if b.cool == 0 {
		b.cool = 48
	}
	if b.cool <= strikerWindup {
		b.State = "windup"
		b.Lock = &aim
	} else {
		b.State = "alert"
	}
	if b.cool == 1 {
		r.spawnHostileShot(Point{b.X, b.Y + 0.6}, b.Angle-0.05, strikerShotSpeed, 11, "striker gunship")
		r.spawnHostileShot(Point{b.X, b.Y + 0.6}, b.Angle+0.05, strikerShotSpeed, 11, "striker gunship")
	}
}

func (r *Raid) strikerMove(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	strafe := math.Sin(float64(r.Ticks+b.phase)*0.06) * 5
	goal := Point{b.X + strafe*0.4, target.Y - 7}
	if dist < spec.MinRange {
		goal = Point{b.X + (b.X-target.X)*1.2, target.Y - 8}
	} else if dist > 26 {
		side := r.flankSideFor(b, target.Point)
		goal = Point{target.X + side*(spec.MinRange+3) + strafe*0.5, target.Y - 7}
	}
	r.flyToward(b, goal, spec.Speed, spec.Accel)
	if r.Ticks%6 == 0 {
		r.thrusterWash(b.Point)
	}
}

func (r *Raid) drifterStep(b *Drone, target *Pilot, dist float64) {
	spec := specFor(b.Kind)
	fauna, hasFauna := r.drifterThreatPoint(b)
	if (target != nil && dist < spec.MinRange) || b.provoked > 0 || hasFauna {
		r.drifterFlee(b, target, dist, spec, fauna, hasFauna)
		return
	}
	if loot, ok := r.findNearbyLoot(b.home, 26); ok {
		hover := Point{loot.X, loot.Y - 4.2}
		r.flyToward(b, hover, spec.Speed*0.65, spec.Accel)
		if b.distance(hover) < 2.2 {
			b.State = "scan"
			if r.Ticks%10 == 0 {
				r.thrusterWash(b.Point)
			}
			return
		}
	}
	if b.roamRadius > 24 {
		if goal, move := r.stepRoamGoal(b, false); move {
			r.flyToward(b, goal, spec.Speed*0.65, spec.Accel)
		} else {
			b.VX *= 0.88
			b.VY *= 0.88
		}
		return
	}
	b.State = "patrol"
	r.flyToward(b, r.orbitPoint(b.home, b.phase, 14, 4, 0.022), spec.Speed*0.55, spec.Accel)
}

func (r *Raid) drifterFlee(b *Drone, target *Pilot, dist float64, spec enemySpec, fauna Point, hasFauna bool) {
	b.State = "flee"
	threat := b.lastSeen
	if target != nil {
		threat = target.Point
	} else if hasFauna {
		threat = fauna
	}
	away := Point{b.X + (b.X-threat.X)*1.6, b.Y - 4.5}
	r.flyToward(b, away, spec.Speed*1.35, spec.Accel*1.4)
	if target != nil && b.provoked > 0 && dist < spec.AttackRange && b.cool == 0 && r.clearLine(b.Point, target.Point) {
		a := math.Atan2(target.Y-b.Y, target.X-b.X)
		r.spawnHostileShot(b.Point, a, 1.35, 6, "alpine drifter")
		b.cool = 50
	}
}
