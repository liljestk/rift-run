// Physics-based flight steering, gap-jumping ground navigation, target leading and burrowing.
package main

import "math"

func faceToward(from, to float64) float64 {
	if to < from {
		return -1
	}
	return 1
}

// maxLeadTicks caps how far ahead shooters extrapolate a moving pilot.
const maxLeadTicks = 26.0

// turnToward rotates by at most maxStep along the shorter arc. Angles stay in [-π, π].
func turnToward(cur, target, maxStep float64) float64 {
	diff := math.Remainder(target-cur, 2*math.Pi)
	if math.Abs(diff) <= maxStep {
		return math.Remainder(target, 2*math.Pi)
	}
	if diff > 0 {
		return math.Remainder(cur+maxStep, 2*math.Pi)
	}
	return math.Remainder(cur-maxStep, 2*math.Pi)
}

func leadPoint(from Point, target *Pilot, shotSpeed, leadFactor float64) Point {
	if target == nil {
		return from
	}
	if shotSpeed <= 0 || leadFactor <= 0 {
		return target.Point
	}
	t := min(maxLeadTicks, from.distance(target.Point)/shotSpeed) * leadFactor
	return Point{X: target.X + target.vx*t, Y: target.Y + target.vy*t}
}

func (r *Raid) orbitPoint(center Point, phase int, rx, ry, freq float64) Point {
	a := float64(r.Ticks+phase) * freq
	return Point{center.X + math.Cos(a)*rx, center.Y + math.Sin(a*1.4)*ry}
}

func (r *Raid) separation(b *Drone) (float64, float64) {
	sx, sy := 0.0, 0.0
	for i := range r.Drones {
		o := &r.Drones[i]
		if o.ID == b.ID || o.Kind == "turret" || o.Kind == outpostTurretKind {
			continue
		}
		minD := b.Radius + o.Radius + 1.4
		dx, dy := b.X-o.X, b.Y-o.Y
		d := math.Hypot(dx, dy)
		if d > 0.05 && d < minD {
			push := (minD - d) / minD * 0.045
			sx += dx / d * push
			sy += dy / d * push
		}
	}
	return sx, sy
}

func (r *Raid) avoidWhisker(b *Drone, ux, uy float64) (float64, float64) {
	probe := b.Radius + 2.4
	if !r.solid(b.X+ux*probe, b.Y+uy*probe) {
		return ux, uy
	}
	base := math.Atan2(uy, ux)
	for _, off := range [...]float64{0.6, -0.6, 1.3, -1.3, 2.1, -2.1, math.Pi} {
		cx, cy := math.Cos(base+off), math.Sin(base+off)
		if !r.solid(b.X+cx*probe, b.Y+cy*probe) {
			return cx, cy
		}
	}
	return ux, uy
}

func (r *Raid) forbiddenEnemyPos(b *Drone, pt Point) bool {
	if b.Neutral || b.zone == "approach" || b.zone == "surge" {
		return false
	}
	return r.quietRoad(pt) || (!r.Compact && r.nearSpawn(pt))
}

func (r *Raid) flyToward(b *Drone, goal Point, speed, accel float64) {
	if r.forbiddenEnemyPos(b, goal) {
		goal = b.home
		if b.roamCenter != (Point{}) {
			goal = b.roamCenter
		}
	}
	dx, dy := goal.X-b.X, goal.Y-b.Y
	d := math.Hypot(dx, dy)
	ux, uy := 0.0, 0.0
	if d > 0.25 {
		ux, uy = r.avoidWhisker(b, dx/d, dy/d)
		if math.Abs(dx) > 0.2 {
			b.Facing = faceToward(b.X, goal.X)
		}
	}
	if d > 2.0 && b.distance(b.lastPos) < 0.08 {
		b.stuckTicks++
		if b.stuckTicks > 18 {
			ux, uy = -uy, ux
			if b.stuckTicks > 36 {
				b.hasWaypoint = false
				b.stuckTicks = 0
			}
		}
	} else {
		b.stuckTicks = 0
	}
	b.lastPos = b.Point
	sx, sy := r.separation(b)
	b.VX = b.VX*0.9 + ux*speed*accel*4.2 + sx
	b.VY = b.VY*0.9 + uy*speed*accel*4.2 + sy
	mag := math.Hypot(b.VX, b.VY)
	if mag > speed && mag > 0 {
		b.VX = b.VX / mag * speed
		b.VY = b.VY / mag * speed
	}
	r.applyFlightStep(b)
}

func (r *Raid) canCrossGap(b *Drone, dir float64) bool {
	feet := b.Y + hullFor(b).sole
	for step := 2.0; step <= 4.5; step += 1.2 {
		lx := b.X + dir*step
		if !r.solid(lx, feet-1.0) && (r.solid(lx, feet+0.05) || r.solid(lx, feet+1.05)) {
			return true
		}
	}
	return false
}

func (r *Raid) walkBlockedAhead(b *Drone, dir, ahead float64) bool {
	return (b.intelTier >= intelSquad && r.hazardAhead(b, dir)) || r.forbiddenEnemyPos(b, Point{ahead, b.Y})
}

func (r *Raid) walkSmart(b *Drone, dir, speed, accel float64, canJump bool) bool {
	if !b.Grounded {
		b.VX = b.VX*0.96 + dir*accel*0.35
		return true
	}
	h := hullFor(b)
	feet := b.Y + h.sole
	ahead := b.X + dir*(h.half+0.6)
	if r.walkBlockedAhead(b, dir, ahead) {
		b.VX *= 0.4
		return false
	}
	hasFloor := r.solid(ahead, feet+0.05) || r.solid(ahead, feet+1.05)
	lowWall := r.solid(ahead, feet-0.2) && r.solid(ahead, feet-1.2)
	if (!hasFloor || lowWall) && canJump && r.tryWalkJump(b, h, dir, speed, feet, ahead, hasFloor, lowWall) {
		return true
	}
	if !hasFloor && !lowWall && r.canDropLedge(b, dir) {
		b.VX += (dir*speed - b.VX) * min(1.0, accel*8)
		return true
	}
	if !hasFloor || lowWall {
		b.VX *= 0.4
		return false
	}
	b.VX += (dir*speed - b.VX) * min(1.0, accel*8)
	return true
}

func (r *Raid) tryWalkJump(b *Drone, h enemyHull, dir, speed, feet, ahead float64, hasFloor, lowWall bool) bool {
	if !r.fitsEnemy(h, b.X, b.Y-1) {
		return false
	}
	canVault := lowWall && !r.solid(ahead, feet-2.4)
	canLeap := !hasFloor && r.canCrossGap(b, dir)
	if !canVault && !canLeap {
		return false
	}
	b.VX = dir * max(speed*2.1, 0.36)
	b.VY = -0.88
	b.Grounded = false
	return true
}

func (r *Raid) diggerStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	goal := r.orbitPoint(b.home, b.phase, 7, 3.5, 0.032)
	spd := spec.Speed * 0.55
	b.State = "patrol"
	if target != nil {
		b.State = "alert"
		lead := leadPoint(b.Point, target, 0.35, spec.LeadFactor)
		goal = Point{lead.X, lead.Y + 1.2}
		if dist < 9 {
			goal = target.Point
		}
		spd = spec.Speed
	} else if b.memory > 0 {
		b.State = "search"
		goal = b.lastSeen
		spd = spec.Speed * 0.85
	}
	r.stepDiggerMove(b, goal, spd, target != nil || b.memory > 0)
	if target != nil && dist < specFor(b.Kind).AttackRange && b.cool == 0 {
		r.melee(target, 13, math.Cos(b.Angle)*1.5, math.Sin(b.Angle)*1.5-0.3, "digger worm")
		b.cool = 18
	}
}

func (r *Raid) stepDiggerMove(b *Drone, goal Point, spd float64, aggressive bool) {
	dx, dy := goal.X-b.X, goal.Y-b.Y
	d := math.Hypot(dx, dy)
	if d <= 0.25 {
		return
	}
	desired := math.Atan2(dy, dx)
	b.Angle = turnToward(b.Angle, desired, 0.26)
	b.Facing = faceToward(b.X, goal.X)
	nx, ny := b.X+math.Cos(b.Angle)*spd, b.Y+math.Sin(b.Angle)*spd
	if r.solid(nx, ny) {
		if aggressive && r.Ticks%3 == 0 && r.digForEnemy(Point{nx, ny}) {
			r.disturbGround(Point{nx, ny}, 1)
			b.X, b.Y = nx, ny
		}
		return
	}
	b.X, b.Y = nx, ny
}
