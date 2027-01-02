// Support enemies: directional Shield Carrier barrier/weak-point and Repair Drone LOS healing.
package main

import "math"

const (
	shieldCarrierMax       = 80
	shieldCarrierHalfArc   = math.Pi / 3 // ±60 degrees around facing
	shieldCarrierAllyRange = 10.0
	shieldCarrierDownTicks = 5 * hz
	shieldStaggerTicks     = hz
	repairRange            = 22.0
	repairInterval         = 10 // 1 HP every 10 ticks = 3 HP/s at 30 Hz
)

func init() {
	hookStepSupportEnemy = func(r *Raid, b *Drone, target *Pilot, dist float64) bool {
		return r.stepSupportDrone(b, target, dist)
	}
	hookShieldAbsorb = absorbShieldDamage
}

func initSupportDrone(d *Drone) {
	if d.Kind == "shield_carrier" {
		d.ShieldMax = shieldCarrierMax
		d.ShieldHP = shieldCarrierMax
		d.ShieldAngle = facingAngle(d.Facing)
	}
}

func facingAngle(facing float64) float64 {
	if facing < 0 {
		return math.Pi
	}
	return 0
}

func shieldAngle(b *Drone) float64 {
	if math.Cos(b.ShieldAngle)*b.Facing < 0 {
		return facingAngle(b.Facing)
	}
	return b.ShieldAngle
}

func inFrontArc(center, attacker Point, aim float64) bool {
	dir := math.Atan2(attacker.Y-center.Y, attacker.X-center.X)
	return math.Abs(math.Remainder(dir-aim, 2*math.Pi)) <= shieldCarrierHalfArc
}

func absorbShieldDamage(r *Raid, i int, origin Point, dmg int, source *Pilot, pierce bool) (int, bool) {
	if pierce || dmg <= 0 || i < 0 || i >= len(r.Drones) {
		return dmg, false
	}
	d := &r.Drones[i]
	if d.Kind == "shield_carrier" {
		return absorbCarrierSelf(r, d, origin, dmg, source)
	}
	if d.Neutral {
		return dmg, false
	}
	for j := range r.Drones {
		sc := &r.Drones[j]
		if !carrierCoversAlly(sc, d, origin) {
			continue
		}
		applyShieldHit(r, sc, dmg, source)
		r.provokeDrone(d, specFor(d.Kind), source)
		return 0, true
	}
	return dmg, false
}

func absorbCarrierSelf(r *Raid, d *Drone, origin Point, dmg int, source *Pilot) (int, bool) {
	if inFrontArc(d.Point, origin, shieldAngle(d)) {
		if d.ShieldHP > 0 && d.shieldDown == 0 {
			applyShieldHit(r, d, dmg, source)
			return 0, true
		}
		return dmg, false
	}
	if mult := hookSkillWeakPoint(source) + hookWeaponModWeakPoint(source); mult > 1 {
		dmg = max(1, int(math.Round(float64(dmg)*mult)))
	}
	return dmg, false
}

func carrierCoversAlly(sc, ally *Drone, origin Point) bool {
	if sc.Kind != "shield_carrier" || sc.ID == ally.ID || sc.ShieldHP <= 0 || sc.shieldDown > 0 || factionsHostile(sc.Faction, ally.Faction) {
		return false
	}
	if sc.distance(ally.Point) > shieldCarrierAllyRange {
		return false
	}
	aim := shieldAngle(sc)
	if !inFrontArc(sc.Point, origin, aim) {
		return false
	}
	ahead := (ally.X-sc.X)*math.Cos(aim) + (ally.Y-sc.Y)*math.Sin(aim)
	return ahead <= 0.5
}

func applyShieldHit(r *Raid, sc *Drone, dmg int, source *Pilot) {
	sc.ShieldHP = max(0, sc.ShieldHP-dmg)
	if sc.ShieldHP == 0 {
		sc.shieldDown = shieldCarrierDownTicks
	}
	r.provokeDrone(sc, specFor(sc.Kind), source)
}

func (r *Raid) stepSupportDrone(b *Drone, target *Pilot, dist float64) bool {
	switch b.Kind {
	case "shield_carrier":
		r.shieldCarrierStep(b, target, dist)
		return true
	case "repair_drone":
		r.repairDroneStep(b, target, dist)
		return true
	default:
		return false
	}
}

func (r *Raid) shieldCarrierStep(b *Drone, target *Pilot, dist float64) {
	if b.shieldDown > 0 {
		b.shieldDown--
		if b.shieldDown == 0 {
			b.ShieldHP = b.ShieldMax
		}
		if b.shieldDown > shieldCarrierDownTicks-shieldStaggerTicks {
			b.State = "stagger"
			b.VX *= 0.4
			r.groundPhysics(b)
			return
		}
	}
	spec := b.combatSpec(dist, r.Real)
	dir, wantMove := r.carrierIntent(b, target, dist, spec)
	b.Facing = dir
	b.ShieldAngle = facingAngle(b.Facing)
	if wantMove {
		if !r.walkSmart(b, dir, spec.Speed, spec.Accel, true) && target == nil {
			b.Facing = -b.Facing
			b.ShieldAngle = facingAngle(b.Facing)
		}
	} else {
		b.VX *= 0.55
	}
	r.groundPhysics(b)
	if target != nil && dist <= spec.AttackRange && r.clearLine(b.Point, target.Point) && b.cool == 0 {
		r.spawnHostileShot(Point{b.X + b.Facing*1.1, b.Y - 0.3}, b.Angle, 1.45, 8, "shield carrier")
		b.cool = 44
	}
}

func (r *Raid) carrierIntent(b *Drone, target *Pilot, dist float64, spec enemySpec) (float64, bool) {
	if target != nil {
		b.State = "alert"
		dir := faceToward(b.X, target.X)
		aim := leadPoint(b.Point, target, 1.45, spec.LeadFactor)
		b.Angle = math.Atan2(aim.Y-b.Y, aim.X-b.X)
		if ally := r.nearestRangedAlly(b); ally != nil {
			guardX := ally.X + faceToward(ally.X, target.X)*3.2
			if math.Abs(b.X-guardX) > 1.5 {
				return faceToward(b.X, guardX), true
			}
			return dir, false
		}
		return dir, dist > spec.MinRange+2
	}
	if b.memory > 0 {
		b.State = "search"
		goal := r.searchGoal(b)
		return faceToward(b.X, goal.X), math.Abs(b.X-goal.X) >= 2
	}
	b.State = "patrol"
	if math.Abs(b.X-b.home.X) > 18 {
		return faceToward(b.X, b.home.X), true
	}
	return b.Facing, true
}

func (r *Raid) nearestRangedAlly(b *Drone) *Drone {
	var best *Drone
	bestD := 15.0
	for i := range r.Drones {
		o := &r.Drones[i]
		if o.ID == b.ID || o.Neutral || o.HP <= 0 || factionsHostile(b.Faction, o.Faction) {
			continue
		}
		if o.Kind != "walker" && o.Kind != "sniper" && o.Kind != "sentry" && o.Kind != "striker" {
			continue
		}
		if d := b.distance(o.Point); d < bestD {
			bestD, best = d, o
		}
	}
	return best
}

func (r *Raid) pickRepairTarget(b *Drone) *Drone {
	var best *Drone
	bestRatio := 2.0
	bestDist := repairRange + 1
	for i := range r.Drones {
		o := &r.Drones[i]
		if !eligibleRepairAlly(b, o) {
			continue
		}
		d := b.distance(o.Point)
		if d > repairRange || !r.clearLine(b.Point, o.Point) {
			continue
		}
		ratio := float64(o.HP) / float64(o.MaxHP)
		if ratio < bestRatio-1e-6 || (math.Abs(ratio-bestRatio) <= 1e-6 && d < bestDist) {
			best, bestRatio, bestDist = o, ratio, d
		}
	}
	return best
}

func eligibleRepairAlly(b, o *Drone) bool {
	return o.ID != b.ID && !o.Neutral && !isGuardian(o.Kind) && o.Kind != "repair_drone" && o.HP > 0 && o.HP < o.MaxHP && !factionsHostile(b.Faction, o.Faction)
}

func (r *Raid) repairDroneStep(b *Drone, target *Pilot, dist float64) {
	spec := b.combatSpec(dist, r.Real)
	if ally := r.pickRepairTarget(b); ally != nil {
		b.RepairTarget = ally.ID
		b.State = "repair"
		b.Facing = faceToward(b.X, ally.X)
		b.Angle = math.Atan2(ally.Y-b.Y, ally.X-b.X)
		hover := Point{ally.X, ally.Y - 4.2}
		if target != nil {
			hover = Point{ally.X - faceToward(ally.X, target.X)*3.2, ally.Y - 3.8}
		}
		r.flyToward(b, hover, spec.Speed, spec.Accel)
		b.burst++
		if b.burst >= repairInterval {
			ally.HP = min(ally.MaxHP, ally.HP+1)
			b.burst = 0
		}
		if target != nil && b.attacker != nil {
			r.repairDefenseFire(b, target, dist, spec)
		}
		return
	}
	b.RepairTarget = 0
	b.burst = 0
	if target == nil {
		if b.memory > 0 {
			b.State = "search"
			r.flyToward(b, b.lastSeen, spec.Speed*0.7, spec.Accel)
			return
		}
		b.State = "patrol"
		r.flyToward(b, r.orbitPoint(b.home, b.phase, 7, 2.5, 0.035), spec.Speed*0.45, spec.Accel)
		return
	}
	b.State = "alert"
	b.Facing = faceToward(b.X, target.X)
	orbitA := float64(r.Ticks+b.phase) * 0.05
	r.flyToward(b, Point{target.X + math.Cos(orbitA)*spec.MinRange, target.Y - 5 + math.Sin(orbitA)*3}, spec.Speed, spec.Accel)
	r.repairDefenseFire(b, target, dist, spec)
}

func (r *Raid) repairDefenseFire(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	if dist > spec.AttackRange || !r.clearLine(b.Point, target.Point) || b.cool > 0 {
		return
	}
	aim := leadPoint(b.Point, target, 1.45, spec.LeadFactor)
	angle := math.Atan2(aim.Y-b.Y, aim.X-b.X)
	if b.RepairTarget == 0 {
		b.Angle = angle
	}
	r.spawnHostileShot(b.Point, angle, 1.45, 6, "repair drone")
	b.cool = 45
}
