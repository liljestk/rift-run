// Ground-unit and emplacement AI: walker, leaper, sniper, turret and heavy colossus mech.
package main

import "math"

func (r *Raid) walkerStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	dir := b.Facing
	wantMove := true
	b.State = "patrol"
	if target != nil {
		b.State = "alert"
		dir = faceToward(b.X, target.X)
		b.Facing = dir
		aim := leadPoint(b.Point, target, 1.45, spec.LeadFactor)
		b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
		if dist < spec.MinRange || (b.HP*2 < b.MaxHP && b.cool > 14) {
			dir = r.coverDirection(b, target)
		} else if dist <= 18 && r.clearLine(b.Point, target.Point) {
			wantMove = false
		}
	} else if b.memory > 0 {
		b.State = "search"
		goal := r.searchGoal(b)
		dir = faceToward(b.X, goal.X)
		b.Facing = dir
		if math.Abs(b.X-goal.X) < 2 {
			wantMove = false
		}
	} else if b.roamRadius > 24 {
		goal, move := r.stepRoamGoal(b, true)
		wantMove = move
		dir = faceToward(b.X, goal.X)
		b.Facing = dir
	} else if math.Abs(b.X-b.home.X) > 22 {
		dir = faceToward(b.X, b.home.X)
		b.Facing = dir
	}
	if wantMove {
		if !r.walkSmart(b, dir, spec.Speed, spec.Accel, true) && target == nil {
			b.Facing = -b.Facing
		}
	} else {
		b.VX *= 0.55
	}
	r.groundPhysics(b)
	r.walkerFire(b, target, dist, spec)
}

func (r *Raid) walkerFire(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	if target == nil || dist > spec.AttackRange || !r.clearLine(b.Point, target.Point) {
		b.burst = 0 // A broken burst never carries into the next encounter.
		return
	}
	if b.cool != 0 {
		return
	}
	r.spawnHostileShot(Point{b.X + b.Facing*0.9, b.Y - 0.3}, b.Angle, 1.45, 9, "walker trooper")
	b.cool = 6
	if b.burst > 0 {
		b.burst--
		if b.burst == 0 {
			b.cool = 36
		}
		return
	}
	b.burst = 1
}

func (r *Raid) leaperStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		b.windup = 0
		b.State = "patrol"
		wantMove := true
		if b.memory > 0 {
			b.State = "search"
			b.Facing = faceToward(b.X, r.searchGoal(b).X)
		} else if b.roamRadius > 24 {
			goal, move := r.stepRoamGoal(b, true)
			wantMove = move
			b.Facing = faceToward(b.X, goal.X)
		} else if math.Abs(b.X-b.home.X) > 18 {
			b.Facing = faceToward(b.X, b.home.X)
		}
		if wantMove && !r.walkSmart(b, b.Facing, spec.Speed*0.65, spec.Accel, true) {
			b.Facing = -b.Facing
			b.hasWaypoint = false
		} else if !wantMove {
			b.VX *= 0.5
		}
		r.groundPhysics(b)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	if dist < b.Radius+1.4 && b.cool == 0 {
		r.melee(target, 14, b.VX*1.5+b.Facing*0.9, b.VY-0.5, "leaper stalker")
		b.cool = 22
	}
	r.groundPhysics(b)
	r.leaperPounce(b, target, dist, spec)
}

func (r *Raid) leaperPounce(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	if b.windup > 0 {
		b.State = "windup"
		b.VX *= 0.4
		b.windup--
		if b.windup == 0 {
			lead := leadPoint(b.Point, target, 1.1, spec.LeadFactor)
			b.VX = max(-1.15, min(1.15, (lead.X-b.X)/11))
			b.VY = -1.18 - max(0, (b.Y-lead.Y)*0.035)
			b.Grounded = false
			b.cool = 34
		}
		return
	}
	if !b.Grounded {
		b.State = "alert"
		return
	}
	if dist < spec.AttackRange && b.cool == 0 {
		b.windup = 2
		b.State = "windup"
		b.VX *= 0.4
		return
	}
	b.State = "alert"
	r.walkSmart(b, b.Facing, spec.Speed, spec.Accel, true)
}

func (r *Raid) sniperStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		r.stepSniperPatrol(b, spec)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	aim := leadPoint(b.Point, target, sniperShotSpeed, spec.LeadFactor)
	b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
	if dist < spec.MinRange {
		b.State = "flee"
		holdTelegraph(b, sniperWindup)
		r.walkSmart(b, -b.Facing, spec.Speed*1.15, spec.Accel, true)
		r.groundPhysics(b)
		return
	}
	if b.relocateCool > 0 {
		b.relocateCool--
		dir := r.sniperPickPerch(b, target.Point)
		r.walkSmart(b, dir, spec.Speed*0.95, spec.Accel, true)
	} else {
		b.VX *= 0.45
	}
	r.groundPhysics(b)
	if dist > spec.AttackRange || !r.clearLine(b.Point, target.Point) {
		b.State = "alert"
		holdTelegraph(b, sniperWindup)
		return
	}
	if b.cool == 0 {
		b.cool = 72
	}
	if b.cool <= sniperWindup {
		b.State = "windup"
		b.Lock = &aim
	} else {
		b.State = "alert"
	}
	if b.cool == 1 {
		r.spawnHostileTyped(Point{b.X + b.Facing*1.1, b.Y - 0.5}, b.Angle, sniperShotSpeed, 19, 0, 0, "sniper", "sniper marksman")
		b.relocateCool = 55
	}
}

func (r *Raid) turretStep(b *Drone, target *Pilot, dist float64) bool {
	mount := hullFor(b).sole
	floor := r.solid(b.X, b.Y+mount+contactEpsilon)
	ceil := r.solid(b.X, b.Y-mount-contactEpsilon)
	if !floor && !ceil {
		return false
	}
	b.Ceiling = !floor && ceil
	if b.Ceiling {
		b.Y = math.Ceil(b.Y-mount-contactEpsilon) + mount
	} else {
		b.Y = math.Floor(b.Y+mount+contactEpsilon) - mount
	}
	spec := b.combatSpec(dist, r.Real)
	target, dist = r.resolveTurretTarget(b, target, dist)
	if target == nil && r.turretNPCCombat(b) {
		return true
	}
	if target == nil || dist > spec.AttackRange || !r.clearLine(b.Point, target.Point) {
		r.turretIdleSweep(b)
		return true
	}
	aim := leadPoint(b.Point, target, turretShotSpeed, spec.LeadFactor)
	desired := math.Atan2(aim.Y-b.Y, aim.X-b.X)
	b.Angle = turnToward(b.Angle, desired, 0.22)
	b.Facing = faceToward(b.X, target.X)
	if b.cool == 0 {
		b.cool = 36
	}
	if b.cool <= turretWindup {
		b.State = "windup"
		b.Lock = &aim
	} else {
		b.State = "alert"
	}
	if b.cool == 5 || b.cool == 1 {
		r.spawnHostileShot(b.Point, b.Angle, turretShotSpeed, 10, "defense turret")
	}
	return true
}

func (r *Raid) turretIdleSweep(b *Drone) {
	holdTelegraph(b, turretWindup)
	if b.memory > 0 {
		b.State = "search"
		b.Facing = faceToward(b.X, b.lastSeen.X)
		b.Angle = turnToward(b.Angle, math.Atan2(b.lastSeen.Y-b.Y, b.lastSeen.X-b.X), .22)
		return
	}
	b.State = "patrol"
	sweep := -math.Pi/2 + math.Sin(float64(r.Ticks+b.phase)*0.035)*0.8
	if b.Ceiling {
		sweep = -sweep
	}
	b.Angle = turnToward(b.Angle, sweep, 0.08)
}

func (r *Raid) colossusStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		b.State = "patrol"
		dir := b.Facing
		if b.memory > 0 {
			b.State = "search"
			dir = faceToward(b.X, b.lastSeen.X)
		} else if math.Abs(b.X-b.home.X) > 16 {
			dir = faceToward(b.X, b.home.X)
		}
		b.Facing = dir
		if !r.walkSmart(b, dir, spec.Speed*0.65, spec.Accel, false) {
			b.Facing = -b.Facing
		}
		r.groundPhysics(b)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	aim := leadPoint(b.Point, target, colossusMortarSpeed, spec.LeadFactor)
	b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
	if dist > spec.MinRange+6 {
		r.walkSmart(b, b.Facing, spec.Speed, spec.Accel, false)
	} else {
		b.VX *= 0.5
	}
	r.colossusCrushEnv(b, b.Facing)
	r.groundPhysics(b)
	r.colossusAttack(b, target, dist, aim, spec)
}

func (r *Raid) colossusAttack(b *Drone, target *Pilot, dist float64, aim Point, spec enemySpec) {
	if dist < b.Radius+2.4 && b.cool == 0 {
		dx := faceToward(b.X, target.X)
		r.melee(target, 18, dx*2.6, -1.6, "colossus slam")
		b.cool = 34
		return
	}
	if dist > spec.AttackRange {
		b.State = "alert"
		holdTelegraph(b, colossusWindup)
		return
	}
	if b.cool == 0 {
		b.cool = 76
	}
	if b.cool <= colossusWindup {
		b.State = "windup"
		b.Lock = &aim
	} else {
		b.State = "alert"
	}
	if b.cool == 1 {
		launch := math.Atan2(aim.Y-b.Y-dist*0.26, aim.X-b.X)
		muzzle := Point{b.X + b.Facing*1.4, b.Y - 1.4}
		r.spawnHostileTyped(muzzle, launch, colossusMortarSpeed, 18, 0.055, 2, "mortar", "colossus mortar")
	}
}
