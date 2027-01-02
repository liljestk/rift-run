// Multi-phase Hunter combat: spawning, flank repositioning, LOS suppressive bolts,
// through-rock dive impacts via r.inflict, and passive orbit while target is Downed.
package main

import "math"

func hunterTargetHP(p *Pilot) int {
	hp := hunterBaseHP + p.coreThreat()*hunterCoreHP + p.hunterKills*hunterStepHP
	return min(hunterMaxHP, hp)
}

func hunterChargeFor(p *Pilot) int {
	return max(minChargeTicks, chargeTicks-p.coreThreat()*multiCoreChargeStep)
}

func hunterFlankFor(p *Pilot) int {
	return max(minFlankTicks, flankTicks-p.coreThreat()*multiCoreFlankStep)
}

func (r *Raid) spawnHunter(p *Pilot) {
	side := 1.0
	if p.X > float64(r.W-36) {
		side = -1.0
	}
	spawn := Point{clampFloat(p.X+side*28, 6, float64(max(12, r.W-6))), max(4, p.Y-16)}
	hp := hunterTargetHP(p)
	p.Hunter = &Hunter{
		Point:  spawn,
		Target: p.Point,
		Charge: hunterChargeFor(p),
		HP:     hp,
		MaxHP:  hp,
		side:   side,
	}
}

func (r *Raid) flankAnchor(p *Pilot, h *Hunter) Point {
	if h.side == 0 {
		h.side = 1
	}
	tx := p.X + h.side*25
	if tx < 12 || tx > float64(max(24, r.W-12)) {
		h.side = -h.side
		tx = clampFloat(p.X+h.side*25, 12, float64(max(24, r.W-12)))
	}
	ty := clampFloat(p.Y-14-float64(h.passes%2)*6, 4, float64(max(16, r.H-12)))
	return Point{tx, ty}
}

func (r *Raid) moveHunterToward(h *Hunter, goal Point) {
	dx, dy := goal.X-h.X, goal.Y-h.Y
	dist := math.Hypot(dx, dy)
	if dist < 0.01 {
		return
	}
	speed := hunterFlankSpeed
	if dist > 60 {
		speed = hunterCatchupSpeed
	}
	step := min(dist, speed)
	h.X += dx / dist * step
	h.Y += dy / dist * step
}

func (r *Raid) stepHunterFlank(p *Pilot, h *Hunter) {
	r.moveHunterToward(h, r.flankAnchor(p, h))
	h.Flank--
	if h.Flank == 0 {
		h.Charge = hunterChargeFor(p)
		h.Target = p.Point
	}
}

func (r *Raid) holdHunterDowned(p *Pilot, h *Hunter) {
	h.Charge = 0
	h.Dive = 0
	if h.Flank < 15 {
		h.Flank = 15
	}
	r.moveHunterToward(h, r.flankAnchor(p, h))
}

func (r *Raid) stepHunterCharge(p *Pilot, h *Hunter) {
	h.Charge--
	if h.Charge > hunterLockTicks {
		h.Target = p.Point
	}
	threat := p.coreThreat()
	if h.Charge == hunterLockTicks+5 || (threat >= 1 && h.Charge == hunterLockTicks+1) {
		r.fireHunterBolt(p, h, threat)
	}
	if h.Charge == 0 {
		h.Dive = diveTicks
		h.velocity = Point{(h.Target.X - h.X) / 8, (h.Target.Y - h.Y) / 8}
	}
}

func (r *Raid) fireHunterBolt(p *Pilot, h *Hunter, threat int) {
	if r.solid(h.X, h.Y) {
		return
	}
	dist := h.distance(p.Point)
	if dist > hunterBoltReach || !r.clearLine(h.Point, p.Point) {
		return
	}
	lead := 0.45 * dist / hunterBoltSpeed
	aim := Point{p.X + p.vx*lead, p.Y + p.vy*lead}
	angle := math.Atan2(aim.Y-h.Y, aim.X-h.X)
	dmg := hunterBoltDamage + threat*hunterBoltCoreStep
	r.spawnHostileTyped(h.Point, angle, hunterBoltSpeed, dmg, 0, 0, "sniper", "hunter")
}

func (r *Raid) stepHunterDive(p *Pilot, h *Hunter) {
	hit := h.sweep(p)
	if !hit && h.Dive > 0 {
		return
	}
	if hit && p.Evade == 0 {
		dmg := hunterDamage + p.coreThreat()*multiCoreDamageStep
		pushX := clampFloat(h.velocity.X*0.35, -1.6, 1.6)
		poise := p.poise()
		p.vx += pushX * poise
		p.vy -= 0.35 * poise
		r.inflict(p, dmg, pushX, -0.35, "hunter", "", 0)
		r.flash(h.Point, 3)
	}
	h.Dive = 0
	h.passes++
	if h.side == 0 {
		h.side = 1
	}
	h.side = -h.side
	h.Flank = hunterFlankFor(p)
}

func (h *Hunter) sweep(p *Pilot) bool {
	h.Dive--
	steps := max(1, math.Ceil(math.Hypot(h.velocity.X, h.velocity.Y)))
	for range int(steps) {
		h.X += h.velocity.X / steps
		h.Y += h.velocity.Y / steps
		if p.distance(h.Point) < hunterDiveHitRadius {
			return true
		}
	}
	return false
}

func (r *Raid) dropHunterAmber(at Point) {
	for k := range hunterKillAmberDrops {
		r.dropOre(at, (float64(k)-1.0)*oreDropSpacing)
	}
}

func clampFloat(v, lo, hi float64) float64 {
	return max(lo, min(hi, v))
}
