// The Warden: Frostline Frontier depot guardian combat state machine,
// two-phase attacks and ground/thruster collapse recovery.
package main

import "math"

const (
	wardenStompRange    = 14.0
	wardenKineticWindup = 24
	wardenKineticRounds = 4
	wardenKineticGap    = 4
	wardenKineticSpeed  = 2.15
	wardenKineticDamage = 13
	wardenStompWindup   = 18
	wardenStompDamage   = 20
	wardenBarrageWindup = 26
	wardenBarrageDamage = 22
	wardenVentTicks     = 75 // 2.5s at 30 Hz
	wardenBreachRadius  = 6
	wardenPatrolSpan    = 18.0
	wardenHoverDepth    = 12.0
	wardenBreachedFlag  = 1 << 8
)

func (r *Raid) stepWarden(b *Drone) {
	phase := b.bossPhase()
	if phase == 2 && b.phase&wardenBreachedFlag == 0 {
		b.phase |= wardenBreachedFlag
		r.wardenBreachPulse(b)
	}
	if hookWardenApexPhase(r, b) {
		return
	}
	if b.State == "vent" && b.windup > 0 {
		r.stepWardenVent(b)
		return
	}
	if b.windup > 0 || b.burst > 0 {
		r.stepWardenAttack(b)
		return
	}
	r.setWardenWeakPoint(b, "")
	b.Lock = nil
	b.cool = max(0, b.cool-1)
	target, dist := r.wardenTarget(b)
	spec := b.combatSpec(dist, r.Real)
	if target != nil {
		b.Facing = faceToward(b.X, target.X)
		b.Angle = math.Atan2(target.Y-b.Y, target.X-b.X)
		b.State = "pursuit"
		if b.cool == 0 && dist <= spec.AttackRange {
			r.startWardenAttack(b, target, dist, phase, spec)
			return
		}
	} else {
		b.State = "patrol"
	}
	r.wardenMove(b, target, dist, spec)
}

func (r *Raid) wardenTarget(b *Drone) (*Pilot, float64) {
	if b.attacker != nil {
		return b.attacker, b.distance(b.attacker.Point)
	}
	def := guardianFor(warden)
	var target *Pilot
	best := def.EngageRadius
	for _, p := range r.Players {
		if p.Status != "live" || p.HP <= 0 || (!r.Compact && p.distance(b.home) > def.LeashRadius+hookGuardianLeashBonus(r)) {
			continue
		}
		if d := b.distance(p.Point); d <= best {
			best, target = d, p
		}
	}
	return target, best
}

func (r *Raid) startWardenAttack(b *Drone, target *Pilot, dist float64, phase int, spec enemySpec) {
	if phase == 2 {
		lock := leadPoint(b.Point, target, 2.2, spec.LeadFactor)
		b.State, b.windup, b.Lock = "barrage", wardenBarrageWindup, &lock
		b.Angle = math.Atan2(lock.Y-b.Y, lock.X-b.X)
		r.setWardenWeakPoint(b, "")
		return
	}
	if dist <= wardenStompRange && b.phase%2 == 0 {
		lock := b.Point
		b.State, b.windup, b.Lock = "stomp", wardenStompWindup, &lock
		r.setWardenWeakPoint(b, "")
		return
	}
	lock := leadPoint(b.Point, target, wardenKineticSpeed, spec.LeadFactor)
	b.State, b.windup, b.Lock = "windup", wardenKineticWindup, &lock
	b.Angle = math.Atan2(lock.Y-b.Y, lock.X-b.X)
	r.setWardenWeakPoint(b, "legs")
}

func (r *Raid) stepWardenVent(b *Drone) {
	b.VX *= 0.4
	r.wardenStabilize(b)
	r.setWardenWeakPoint(b, "reactor")
	b.windup--
	if b.windup <= 0 {
		r.setWardenWeakPoint(b, "")
		b.State, b.cool = "recover", hookWardenCool(r, hz)
	}
}

func (r *Raid) stepWardenAttack(b *Drone) {
	b.VX *= 0.5
	r.wardenStabilize(b)
	if b.State == "windup" || b.State == "fire" {
		r.setWardenWeakPoint(b, "legs")
	} else {
		r.setWardenWeakPoint(b, "")
	}
	if b.windup > 0 {
		b.windup--
		if b.windup > 0 {
			return
		}
	}
	switch b.State {
	case "windup":
		b.State, b.burst = "fire", wardenKineticRounds
		r.fireWardenKinetic(b)
	case "fire":
		r.fireWardenKinetic(b)
	case "stomp":
		r.wardenStomp(b)
	case "barrage":
		r.wardenBarrage(b)
	}
}

func (r *Raid) fireWardenKinetic(b *Drone) {
	if b.Lock != nil {
		b.Angle = math.Atan2(b.Lock.Y-b.Y, b.Lock.X-b.X)
	}
	muzzle := Point{b.X + b.Facing*2.4, b.Y - 1.6}
	spread := float64(b.burst-2) * 0.03
	r.spawnHostileTyped(muzzle, b.Angle+spread, wardenKineticSpeed, wardenKineticDamage, 0, 0, "kinetic", warden)
	b.burst--
	if b.burst > 0 {
		b.windup = wardenKineticGap
		return
	}
	r.setWardenWeakPoint(b, "")
	b.Lock, b.State, b.cool = nil, "recover", hookWardenCool(r, 45)
	b.phase = (b.phase & (wardenBreachedFlag | wardenApexFlag)) | ((b.phase + 1) & 0xff)
}

func (r *Raid) wardenStomp(b *Drone) {
	feet := Point{b.X, b.Y + hullFor(b).sole}
	r.disturbGround(feet, 10)
	r.flash(feet, 10)
	for _, p := range r.Players {
		if p.Status != "live" || p.Evade > 0 || p.distance(b.Point) > wardenStompRange+1.5 {
			continue
		}
		dx, dy := p.X-b.X, p.Y-b.Y
		if math.Abs(dx) < 0.1 {
			dx = b.Facing
		}
		a, poise := math.Atan2(dy, dx), p.poise()
		p.vx += math.Cos(a) * 3.6 * poise
		p.vy += (math.Sin(a)*3.6 - 1.2) * poise
		dmg := hookSkillBlastMitigation(p, wardenStompDamage)
		r.inflict(p, dmg, math.Cos(a)*2.4, math.Sin(a)*2.4-0.6, warden, "", 0)
	}
	b.Lock, b.State, b.cool = nil, "recover", hookWardenCool(r, 45)
	b.phase = (b.phase & (wardenBreachedFlag | wardenApexFlag)) | ((b.phase + 1) & 0xff)
}

func (r *Raid) wardenBarrage(b *Drone) {
	target := Point{b.X + math.Cos(b.Angle)*28, b.Y + math.Sin(b.Angle)*28}
	if b.Lock != nil {
		target = *b.Lock
	}
	muzzle := Point{b.X, b.Y - 2.0}
	ticks := max(10, muzzle.distance(target)/2.2)
	vx := (target.X - muzzle.X) / ticks
	vy := (target.Y-muzzle.Y)/ticks - siegeGravity*(ticks+1)/2
	angle, speed := math.Atan2(vy, vx), math.Hypot(vx, vy)
	for i := -2; i <= 2; i++ {
		r.spawnHostileTyped(muzzle, angle+0.14*float64(i), speed, wardenBarrageDamage, siegeGravity, 6, "siege", warden)
	}
	b.Lock, b.State, b.windup = nil, "vent", wardenVentTicks
	r.setWardenWeakPoint(b, "reactor")
}

func (r *Raid) wardenBreachPulse(b *Drone) {
	feet := Point{b.X, b.Y + hullFor(b).sole}
	r.flash(b.Point, 11)
	r.crater(feet, wardenBreachRadius)
	r.blastGates(b.Point, float64(wardenBreachRadius)+2.4, 24, true)
	r.disturbGround(feet, 6)
}

func (r *Raid) wardenMove(b *Drone, target *Pilot, dist float64, spec enemySpec) {
	h := hullFor(b)
	if r.wardenNeedsHover(b, h) {
		goalX := b.home.X
		if target != nil && math.Abs(target.X-b.home.X) < guardianFor(warden).LeashRadius-12 {
			goalX = b.X + faceToward(b.X, target.X)*6
		}
		r.wardenHoverRecover(b, h, goalX)
		return
	}
	if target != nil {
		if dist > spec.MinRange+4 && math.Abs(b.X+b.Facing*4-b.home.X) < guardianFor(warden).LeashRadius-8 {
			r.walkSmart(b, b.Facing, spec.Speed, spec.Accel, false)
		} else {
			b.VX *= 0.6
		}
	} else {
		if b.X > b.home.X+wardenPatrolSpan {
			b.Facing = -1
		} else if b.X < b.home.X-wardenPatrolSpan {
			b.Facing = 1
		}
		if !r.walkSmart(b, b.Facing, spec.Speed*0.65, spec.Accel, false) {
			b.Facing = -b.Facing
		}
	}
	r.groundPhysics(b)
	if r.Ticks%10 == 0 && b.Grounded && math.Abs(b.VX) > 0.04 {
		r.disturbGround(Point{b.X, b.Y + h.sole}, 2)
	}
}

func (r *Raid) wardenStabilize(b *Drone) {
	h := hullFor(b)
	if r.wardenNeedsHover(b, h) {
		r.wardenHoverRecover(b, h, b.home.X)
		return
	}
	r.groundPhysics(b)
}

func (r *Raid) wardenNeedsHover(b *Drone, h enemyHull) bool {
	if b.Y > b.home.Y+14 || b.Y >= float64(r.H-14) || (!b.Grounded && b.VY > 0.45) {
		return true
	}
	feet := b.Y + h.sole
	for dy := 0.2; dy <= wardenHoverDepth; dy += 1.0 {
		y := feet + dy
		if r.solid(b.X, y) || r.solid(b.X-h.half*0.5, y) || r.solid(b.X+h.half*0.5, y) {
			return false
		}
	}
	return true
}

func (r *Raid) wardenHoverRecover(b *Drone, h enemyHull, goalX float64) {
	b.Grounded = false
	goalY := max(10.0, min(float64(r.H-16), b.home.Y))
	b.VY = max(-0.55, min(0.35, b.VY*0.84+max(-0.22, min(0.16, (goalY-b.Y)*0.08))))
	b.VX = max(-0.35, min(0.35, b.VX*0.85+max(-0.1, min(0.1, (goalX-b.X)*0.04))))
	r.wardenTryHover(b, h)
	if r.Ticks%4 == 0 {
		r.thrusterWash(b.Point)
	}
	if b.VY >= -0.05 && b.Y <= b.home.Y+14 && r.solid(b.X, b.Y+h.sole+0.3) {
		b.Y, b.Grounded, b.VY = math.Floor(b.Y+h.sole+0.3)-h.sole, true, 0
	}
}

func (r *Raid) wardenTryHover(b *Drone, h enemyHull) {
	def := guardianFor(warden)
	for _, next := range [...]Point{{b.X + b.VX, b.Y + b.VY}, {b.X, b.Y + b.VY}, {b.X + b.VX, b.Y}, {b.X, b.Y - 0.35}} {
		next.X = max(8, min(float64(r.W-8), next.X))
		next.Y = max(8, min(float64(r.H-14), next.Y))
		if !r.Compact && (next.distance(b.home) > def.LeashRadius || r.nearSpawn(next)) {
			continue
		}
		if r.fitsEnemy(h, next.X, next.Y) {
			b.Point = next
			return
		}
	}
	b.VX, b.VY = 0, 0
}
