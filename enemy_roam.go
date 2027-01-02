// Wide territory waypoint roaming, natural idle pause/scan rhythm, and pack/flock cohesion.
package main

import "math"

func (b *Drone) ensureRoamDefaults() {
	if b.roamRadius > 0 {
		return
	}
	b.roamCenter = b.home
	switch b.zone {
	case "patrol", "wander":
		b.roamRadius = 105
	case "ambient":
		b.roamRadius = 140
	case "base":
		b.roamRadius = 36
	default:
		b.roamRadius = 28
	}
}

func (r *Raid) safeRoamPoint(b *Drone, pt Point) bool {
	if pt.X < 14 || pt.X >= float64(r.W-14) || pt.Y < 10 || pt.Y >= float64(r.H-8) {
		return false
	}
	if b.Neutral {
		return !r.solid(pt.X, pt.Y)
	}
	if r.quietRoad(pt) || (!r.Compact && r.nearSpawn(pt)) {
		return false
	}
	return b.Kind == "digger" || b.Kind == "wyrm" || !r.solid(pt.X, pt.Y)
}

func (r *Raid) squadLeaderGoal(b *Drone) (Point, bool) {
	if b.squadID <= 0 || b.role == roleLeader {
		return Point{}, false
	}
	for i := range r.Drones {
		o := &r.Drones[i]
		if o.squadID == b.squadID && o.role == roleLeader && o.hasWaypoint {
			off := float64((b.ID%5)-2) * 4.5
			return Point{o.waypoint.X + off, o.waypoint.Y}, true
		}
	}
	return Point{}, false
}

func (r *Raid) pickRoamWaypoint(b *Drone, ground bool) Point {
	b.ensureRoamDefaults()
	if goal, ok := r.squadLeaderGoal(b); ok && r.safeRoamPoint(b, goal) {
		return goal
	}
	if b.zone == "patrol" && (b.ID+r.Ticks)%5 < 2 {
		if target, ok := r.rivalFortRaidTarget(b); ok {
			return target
		}
	}
	rad := b.roamRadius
	seed := uint64(b.ID)*2654435761 ^ uint64(max(1, r.Ticks+b.phase*13))*73856093
	for attempt := range 8 {
		h := (seed + uint64(attempt)*19349663) * 2654435761
		frac := float64(h>>16&0xfff)/4095.0*2 - 1
		if math.Abs(frac) < 0.25 {
			frac = math.Copysign(0.45, frac)
		}
		tx := clampFloat(b.roamCenter.X+frac*rad, 16, float64(max(32, r.W-16)))
		if ground {
			if pt, ok := r.groundSpot(tx, b.roamCenter.Y-4); ok && r.safeRoamPoint(b, pt) {
				return pt
			}
			continue
		}
		vSpan := min(24.0, rad*0.28)
		vFrac := float64((h>>28)&0xfff)/4095.0*2 - 1
		ty := clampFloat(b.roamCenter.Y+vFrac*vSpan, 14, float64(max(28, r.H-14)))
		cand := Point{tx, ty}
		if r.safeRoamPoint(b, cand) {
			return cand
		}
	}
	return b.roamCenter
}

// stepRoamGoal returns the active patrol destination and whether the unit should move.
// Paused units sweep facing cleanly to scan their surroundings before choosing the next leg.
func (r *Raid) stepRoamGoal(b *Drone, ground bool) (Point, bool) {
	b.ensureRoamDefaults()
	if b.pauseTicks > 0 {
		b.pauseTicks--
		b.State = "scan"
		if b.pauseTicks%35 == 0 {
			b.Facing = -b.Facing
		}
		return b.Point, false
	}
	if !b.hasWaypoint {
		b.waypoint = r.pickRoamWaypoint(b, ground)
		b.hasWaypoint = true
	}
	if !b.Neutral && (r.quietRoad(b.Point) || (!r.Compact && r.nearSpawn(b.Point))) {
		b.waypoint = b.roamCenter
		b.State = "patrol"
		return b.waypoint, true
	}
	arrived := b.distance(b.waypoint) < 4.5
	if ground {
		arrived = math.Abs(b.X-b.waypoint.X) < 3.0
	}
	if arrived {
		b.pauseTicks = 45 + (b.ID*17+absInt(r.Ticks))%95
		b.waypoint = r.pickRoamWaypoint(b, ground)
		b.State = "scan"
		return b.Point, false
	}
	b.State = "patrol"
	return b.waypoint, true
}

func isGroundRoamerKind(kind string) bool {
	switch kind {
	case "walker", "leaper", "stalker", "sniper", "colossus", "shield_carrier", "skitter", "wraith":
		return true
	}
	return false
}

func (r *Raid) stepFarRoam(b *Drone) {
	if isTurretKind(b.Kind) || b.zone == "approach" || isGuardian(b.Kind) {
		return
	}
	b.ensureRoamDefaults()
	ground := isGroundRoamerKind(b.Kind)
	goal, move := r.stepRoamGoal(b, ground)
	if !move {
		return
	}
	dx, dy := goal.X-b.X, goal.Y-b.Y
	d := math.Hypot(dx, dy)
	if d < 0.5 {
		return
	}
	step := min(d, specFor(b.Kind).Speed*3.0)
	r.advanceFarRoamStep(b, Point{b.X + dx/d*step, b.Y + dy/d*step}, goal, ground)
}

func (r *Raid) advanceFarRoamStep(b *Drone, cand, goal Point, ground bool) {
	if ground {
		spot, ok := r.groundSpot(cand.X, b.Y)
		if !ok || !r.safeRoamPoint(b, spot) {
			b.hasWaypoint = false
			return
		}
		b.X, b.Y = spot.X, spot.Y-hullFor(b).sole
		b.Facing = faceToward(b.X, goal.X)
		return
	}
	if b.Kind == "wyrm" {
		if r.wyrmProtectedPoint(cand) {
			b.hasWaypoint = false
			return
		}
		b.X, b.Y = cand.X, cand.Y
		b.Facing = faceToward(b.X, goal.X)
		updateWyrmSegments(b)
		return
	}
	free := b.Kind == "digger" || r.fitsEnemy(hullFor(b), cand.X, cand.Y)
	if r.safeRoamPoint(b, cand) && free {
		b.X, b.Y = cand.X, cand.Y
		b.Facing = faceToward(b.X, goal.X)
		return
	}
	b.hasWaypoint = false
}
