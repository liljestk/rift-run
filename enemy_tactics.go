// Tiered tactical AI: hazard avoidance, safe ledge drops, flanking, active search, sniper patrol/relocate, and NPC-vs-NPC combat.
package main

import "math"

func (r *Raid) hazardAt(pt Point) bool {
	k := r.substance(tile(pt))
	return k == lava || k == flame
}

func (r *Raid) hazardAhead(b *Drone, dir float64) bool {
	h := hullFor(b)
	feet := b.Y + h.sole
	for dx := h.half + 0.6; dx <= h.half+4.0; dx += 0.9 {
		px := b.X + dir*dx
		if r.hazardAt(Point{px, feet - 0.3}) || r.hazardAt(Point{px, feet + 0.3}) {
			return true
		}
	}
	return false
}

func (r *Raid) canDropLedge(b *Drone, dir float64) bool {
	h := hullFor(b)
	feet := b.Y + h.sole
	lx := b.X + dir*(h.half+1.2)
	baseY := math.Floor(feet)
	for drop := 2.0; drop <= 10.0; drop++ {
		y := baseY + drop
		if !r.solid(lx, y) {
			continue
		}
		if !r.fitsEnemy(h, lx, y-h.sole) {
			return false
		}
		if r.hazardAt(Point{lx, y - 0.5}) || r.hazardAt(Point{lx, y - 1.5}) || r.hazardAt(Point{lx + dir, y - 0.5}) {
			return false
		}
		return true
	}
	return false
}

func (r *Raid) flankSideFor(b *Drone, target Point) float64 {
	left, right := 0, 0
	r.forEachDroneX(target.X-36, target.X+36, func(_ int, o *Drone) bool {
		if o.ID == b.ID || o.HP <= 0 || o.Neutral || factionsHostile(b.Faction, o.Faction) {
			return true
		}
		if o.X < target.X {
			left++
		} else {
			right++
		}
		return true
	})
	if left > right {
		return 1
	}
	if right > left {
		return -1
	}
	return faceToward(target.X, b.X)
}

func (r *Raid) searchGoal(b *Drone) Point {
	goal := b.lastSeen
	if b.intelTier >= intelSquad && math.Hypot(b.lastVel.X, b.lastVel.Y) >= 0.04 {
		proj := Point{
			X: clampFloat(b.lastSeen.X+clampFloat(b.lastVel.X*12, -14, 14), 14, float64(max(28, r.W-14))),
			Y: clampFloat(b.lastSeen.Y+clampFloat(b.lastVel.Y*8, -8, 8), 10, float64(max(20, r.H-8))),
		}
		if !r.solid(proj.X, proj.Y) {
			goal = proj
		}
	}
	if !b.Neutral && b.zone != "approach" && b.zone != "surge" && (r.quietRoad(goal) || (!r.Compact && r.nearSpawn(goal))) {
		if b.roamCenter != (Point{}) {
			return b.roamCenter
		}
		return b.home
	}
	return goal
}

func (r *Raid) stepSniperPatrol(b *Drone, spec enemySpec) {
	holdTelegraph(b, sniperWindup)
	if b.memory > 0 {
		b.State = "search"
		goal := r.searchGoal(b)
		b.Facing = faceToward(b.X, goal.X)
		if math.Abs(b.X-goal.X) > 3 && !r.walkSmart(b, b.Facing, spec.Speed*0.75, spec.Accel, true) {
			b.VX *= 0.4
		}
		r.groundPhysics(b)
		return
	}
	if goal, move := r.stepRoamGoal(b, true); move {
		b.Facing = faceToward(b.X, goal.X)
		if !r.walkSmart(b, b.Facing, spec.Speed*0.65, spec.Accel, true) {
			b.hasWaypoint = false
			b.Facing = -b.Facing
		}
	} else {
		b.VX *= 0.5
	}
	r.groundPhysics(b)
}

func (r *Raid) sniperPickPerch(b *Drone, target Point) float64 {
	dir := r.flankSideFor(b, target)
	if r.solid(b.X+dir*2, b.Y+hullFor(b).sole-1.5) && !r.solid(b.X+dir*2, b.Y+hullFor(b).sole-2.5) {
		return dir
	}
	return -faceToward(b.X, target.X)
}

func (r *Raid) drifterThreatPoint(b *Drone) (Point, bool) {
	var best Point
	bestD := 16.0
	r.forEachDroneX(b.X-16, b.X+16, func(_ int, o *Drone) bool {
		if o.ID == b.ID || o.Faction != factionFauna || o.HP <= 0 {
			return true
		}
		if d := b.distance(o.Point); d < bestD {
			bestD, best = d, o.Point
		}
		return true
	})
	return best, bestD < 16.0
}

func (r *Raid) stepNPCCombat(b *Drone) bool {
	if isFactionProtected(b) || b.Kind == "wyrm" || b.Kind == "digger" || b.Kind == "repair_drone" {
		return false
	}
	if b.Kind == "shield_carrier" && b.shieldDown > 0 {
		return false
	}
	rivalIdx, rival := r.resolveRivalTarget(b)
	if rival == nil {
		return false
	}
	dist := b.distance(rival.Point)
	b.State = "alert"
	b.Alert = 2
	b.Facing = faceToward(b.X, rival.X)
	b.Angle = math.Atan2(rival.Y-b.Y, rival.X-b.X)
	spec := specFor(b.Kind)
	if isGroundRoamerKind(b.Kind) {
		r.stepGroundNPCCombat(b, rivalIdx, rival, dist, spec)
		if b.Kind == "wraith" {
			r.updateWraithCloak(b)
		}
		return true
	}
	r.stepAirNPCCombat(b, rivalIdx, rival, dist, spec)
	return true
}

func (r *Raid) resolveRivalTarget(b *Drone) (int, *Drone) {
	if idx, d := r.findDroneByID(b.targetDroneID); d != nil && d.HP > 0 && !isFactionProtected(d) && factionsHostile(b.Faction, d.Faction) {
		if b.distance(d.Point) <= specFor(b.Kind).SightRange*1.2 {
			return idx, d
		}
	}
	rival, _ := r.acquireRivalDrone(b)
	if rival == nil {
		b.targetDroneID = 0
		return -1, nil
	}
	b.targetDroneID = rival.ID
	return r.findDroneByID(rival.ID)
}

func (r *Raid) stepGroundNPCCombat(b *Drone, rivalIdx int, rival *Drone, dist float64, spec enemySpec) {
	dir := faceToward(b.X, rival.X)
	if dist < spec.MinRange {
		dir = -dir
	}
	if dist > spec.MinRange+3 || dist < spec.MinRange {
		r.walkSmart(b, dir, spec.Speed, spec.Accel, b.Kind != "colossus")
	} else {
		b.VX *= 0.55
	}
	r.groundPhysics(b)
	r.npcEngageRival(b, rivalIdx, rival, dist, spec)
}

func (r *Raid) stepAirNPCCombat(b *Drone, rivalIdx int, rival *Drone, dist float64, spec enemySpec) {
	flank := r.flankSideFor(b, rival.Point) * max(4.0, spec.MinRange)
	goal := Point{rival.X + flank, rival.Y - 3.5}
	if spec.AttackRange <= 4.5 {
		goal = rival.Point
	}
	r.flyToward(b, goal, spec.Speed, spec.Accel)
	r.npcEngageRival(b, rivalIdx, rival, dist, spec)
}

func (r *Raid) npcEngageRival(b *Drone, rivalIdx int, rival *Drone, dist float64, spec enemySpec) {
	if b.cool > 0 {
		return
	}
	if dist < b.Radius+rival.Radius+1.6 {
		b.cool = 24
		if b.Kind == "wraith" {
			b.Cloak = 0
			b.cloakBreak = 2 * hz
		}
		facing := b.Facing
		r.damageDroneNPC(rivalIdx, max(6, spec.HP/4), facing*0.9, -0.4)
		return
	}
	if spec.AttackRange < 8 || dist > spec.AttackRange || !r.clearLine(b.Point, rival.Point) {
		return
	}
	spd, dmg, style, cool := 1.45, 9, "", 38
	if b.Kind == "sniper" {
		spd, dmg, style, cool = sniperShotSpeed, 19, "sniper", 68
	} else if b.Kind == "striker" {
		spd, dmg, cool = strikerShotSpeed, 11, 44
	} else if b.Kind == "colossus" {
		spd, dmg, style, cool = colossusMortarSpeed, 16, "mortar", 72
	} else if b.Kind == "wraith" {
		spd, dmg, style, cool = 2.0, 14, "sniper", 44
		b.Cloak = 0
		b.cloakBreak = 2 * hz
	}
	r.spawnFactionShot(Point{b.X + b.Facing*0.9, b.Y - 0.3}, b.Angle, spd, dmg, style, b.Kind, b.Faction)
	b.cool = cool
}

func (r *Raid) turretNPCCombat(b *Drone) bool {
	if isFactionProtected(b) {
		return false
	}
	_, rival := r.resolveRivalTarget(b)
	if rival == nil {
		return false
	}
	spec := specFor(b.Kind)
	dist := b.distance(rival.Point)
	if dist > spec.AttackRange || !r.clearLine(b.Point, rival.Point) {
		return false
	}
	desired := math.Atan2(rival.Y-b.Y, rival.X-b.X)
	b.Angle = turnToward(b.Angle, desired, 0.22)
	b.Facing = faceToward(b.X, rival.X)
	b.State = "alert"
	if b.cool == 0 {
		r.spawnFactionShot(b.Point, b.Angle, turretShotSpeed, 10, "", "defense turret", b.Faction)
		b.cool = 32
	}
	return true
}

func (r *Raid) hitRivalDroneHostile(s *Shot) bool {
	if s.faction == factionNone {
		return false
	}
	hitIdx := -1
	r.forEachDroneX(s.X-6, s.X+6, func(i int, d *Drone) bool {
		if d.HP <= 0 || isFactionProtected(d) || !factionsHostile(s.faction, d.Faction) {
			return true
		}
		rad := max(1.2, d.Radius)
		if d.distSq(s.Point) < rad*rad {
			hitIdx = i
			return false
		}
		return true
	})
	if hitIdx < 0 {
		return false
	}
	r.damageDroneNPC(hitIdx, s.damage, s.VX*1.1, s.VY*1.1)
	r.hostileImpact(s.Point, s)
	return true
}
