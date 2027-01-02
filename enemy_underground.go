// Subterranean fauna AI: agile skitter packs and Predator-cloak wraith ambushers.
package main

import "math"

const (
	wraithCloakBreakTicks = 3 * hz
	wraithFlareBreakDist  = 14.0
	wraithTorchBreakDist  = 8.0
)

func onUndergroundDroneHit(d *Drone, dmg int) {
	if d.Kind == "wraith" && dmg > 0 {
		d.Cloak = 0
		d.cloakBreak = wraithCloakBreakTicks
	}
}

func (r *Raid) stepUndergroundEnemy(b *Drone, target *Pilot, dist float64) bool {
	switch b.Kind {
	case "skitter":
		r.skitterStep(b, target, dist)
		return true
	case "wraith":
		r.wraithStep(b, target, dist)
		return true
	case "wyrm":
		r.wyrmStep(b, target, dist)
		return true
	default:
		return false
	}
}

func (r *Raid) skitterPackSize(b *Drone) int {
	count := 0
	r.forEachDroneX(b.X-18, b.X+18, func(_ int, o *Drone) bool {
		if o.HP <= 0 || o.Kind != "skitter" {
			return true
		}
		if (b.squadID > 0 && o.squadID == b.squadID) || b.distance(o.Point) <= 18 {
			count++
		}
		return true
	})
	return max(1, count)
}

func (r *Raid) skitterStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		r.skitterIdle(b, spec)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	if b.HP*2 <= b.MaxHP && r.skitterPackSize(b) <= 1 {
		b.State = "flee"
		away := -b.Facing
		b.Facing = away
		r.walkSmart(b, away, spec.Speed*1.15, spec.Accel, true)
		r.groundPhysics(b)
		return
	}
	b.State = "alert"
	dir := b.Facing
	if dist > 6 && b.squadID > 0 && b.ID%2 == 0 {
		dir = r.flankSideFor(b, target.Point)
	}
	if !r.walkSmart(b, dir, spec.Speed, spec.Accel, true) && b.Grounded {
		b.VY = -0.95
		b.VX = dir * spec.Speed * 1.6
		b.Grounded = false
	}
	r.groundPhysics(b)
	if dist < b.Radius+1.4 && b.cool == 0 {
		r.melee(target, 7, b.Facing*0.9, -0.45, "skitter pack")
		b.VX = -b.Facing * 0.45
		b.VY = -0.5
		b.cool = 18
	}
}

func (r *Raid) skitterIdle(b *Drone, spec enemySpec) {
	b.State = "patrol"
	wantMove := true
	if b.memory > 0 {
		b.State = "search"
		b.Facing = faceToward(b.X, r.searchGoal(b).X)
	} else {
		goal, move := r.stepRoamGoal(b, true)
		wantMove = move
		b.Facing = faceToward(b.X, goal.X)
	}
	if wantMove && !r.walkSmart(b, b.Facing, spec.Speed*0.75, spec.Accel, true) {
		b.Facing = -b.Facing
		b.hasWaypoint = false
	} else if !wantMove {
		b.VX *= 0.5
	}
	r.groundPhysics(b)
}

func (r *Raid) wraithLitByWorld(at Point) bool {
	for _, fl := range r.flares {
		if fl.Ticks > 0 && at.distance(fl.Point) <= wraithFlareBreakDist {
			return true
		}
	}
	for _, t := range r.Torches {
		if at.distance(t) <= wraithTorchBreakDist {
			return true
		}
	}
	return false
}

func (r *Raid) updateWraithCloak(b *Drone) {
	if b.cloakBreak > 0 {
		b.cloakBreak--
		b.Cloak = 0
		return
	}
	if b.windup > 0 || b.State == "windup" {
		b.Cloak = 0
		return
	}
	ceiling := 92
	if b.Wet > 0 || b.Burn > 0 || b.Chill > 0 {
		ceiling = 12
	} else if r.wraithLitByWorld(b.Point) {
		ceiling = 30
	} else if math.Hypot(b.VX, b.VY) > 0.35 || !b.Grounded {
		ceiling = 55
	}
	if int(b.Cloak) > ceiling {
		b.Cloak = uint8(ceiling)
		return
	}
	b.Cloak = uint8(min(ceiling, int(b.Cloak)+6))
}

func (r *Raid) wraithStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if target == nil {
		r.wraithIdle(b, spec)
		r.updateWraithCloak(b)
		return
	}
	b.Facing = faceToward(b.X, target.X)
	aim := leadPoint(b.Point, target, 2.0, spec.LeadFactor)
	b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
	if b.windup > 0 {
		r.wraithFinishWindup(b, target, dist, aim)
	} else {
		r.wraithStalk(b, target, dist, spec)
	}
	r.groundPhysics(b)
	r.updateWraithCloak(b)
}

func (r *Raid) wraithIdle(b *Drone, spec enemySpec) {
	b.windup = 0
	b.State = "patrol"
	wantMove := true
	if b.memory > 0 {
		b.State = "search"
		b.Facing = faceToward(b.X, r.searchGoal(b).X)
	} else {
		goal, move := r.stepRoamGoal(b, true)
		wantMove = move
		b.Facing = faceToward(b.X, goal.X)
	}
	if wantMove && !r.walkSmart(b, b.Facing, spec.Speed*0.65, spec.Accel, true) {
		b.Facing = -b.Facing
		b.hasWaypoint = false
	} else if !wantMove {
		b.VX *= 0.5
	}
	r.groundPhysics(b)
}

func (r *Raid) wraithFinishWindup(b *Drone, target *Pilot, dist float64, aim Point) {
	b.State = "windup"
	b.Cloak = 0
	b.VX *= 0.45
	b.windup--
	if b.windup > 0 {
		return
	}
	b.cloakBreak = 2 * hz
	if dist < 14 {
		b.VX = max(-1.1, min(1.1, (aim.X-b.X)/9))
		b.VY = -1.1
		b.Grounded = false
		b.cool = 36
		return
	}
	r.spawnHostileTyped(Point{b.X + b.Facing*1.0, b.Y - 0.5}, b.Angle, 2.0, 14, 0, 0, "sniper", "wraith stalker")
	b.cool = 44
}

func (r *Raid) wraithStalk(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	if dist < b.Radius+1.5 && b.cool == 0 {
		r.melee(target, 15, b.Facing*1.1, -0.5, "wraith stalker")
		b.cool = 24
		b.cloakBreak = 2 * hz
		b.Cloak = 0
		return
	}
	ambushRange := 18.0
	if b.attacker != nil || b.Cloak < 40 {
		ambushRange = spec.AttackRange
	}
	if dist < ambushRange && b.cool == 0 && r.clearLine(b.Point, target.Point) {
		b.windup = 10
		b.State = "windup"
		b.Cloak = 0
		return
	}
	b.State = "alert"
	dir := b.Facing
	if dist > 12 {
		dir = faceToward(b.X, target.X+r.flankSideFor(b, target.Point)*5)
	}
	r.walkSmart(b, dir, spec.Speed*0.85, spec.Accel, true)
}
