// Resolve radial damage, terrain removal and bounded one-generation bursts.
package main

import "math"

func (r *Raid) detonate(s *Shot) {
	t := tools[s.Gear]
	radius := t.Blast
	if s.Mini {
		radius = 3
	}
	if len(r.blasts) < flashLimit {
		r.blasts = append(r.blasts, Blast{Point: s.Point, ID: s.ID, Radius: radius})
	}
	r.emitVibration(s.Point, 3)
	if !s.Mini && (t.Kind == "egg" || t.Kind == "prism") {
		a := math.Atan2(s.VY, s.VX)
		spread := .14
		if t.Kind == "egg" {
			a = -math.Pi / 2
			spread = .86
		}
		for i := -1; i <= 1; i++ {
			r.spawnShot(s.owner, s.Point, s.Gear, a+float64(i)*spread, true)
		}
	}
	r.extinguishTorches(s.Point, float64(radius)+1)
	r.triggerSourcesBy(s.Point, radius, s.owner)
	structScale := hookNamedStructScale(s.Gear) * hookSkillDemolition(s.owner)
	power, canBreach := blastBreakPower(s.Gear, false)
	if hint := r.craterWithPower(s.Point, radius, s.owner, structScale, power, canBreach, !canBreach); hint != "" && s.owner != nil {
		setDigHint(s.owner, hint)
	}
	r.splashScaled(s, float64(radius)+2, t, structScale)
	hookNamedImpact(r, s)
}

func (r *Raid) crater(at Point, radius int) {
	r.craterBy(at, radius, nil)
}

func (r *Raid) craterBy(at Point, radius int, owner *Pilot) {
	r.craterScaled(at, radius, owner, hookSkillDemolition(owner))
}

func (r *Raid) craterScaled(at Point, radius int, owner *Pilot, structScale float64) {
	r.craterWithPower(at, radius, owner, structScale, stdBlastPower, false, true)
}

func (r *Raid) craterWithPower(at Point, radius int, owner *Pilot, structScale float64, power int, canBreach, blockH4 bool) string {
	var tally materialTally
	hint := ""
	rSq := float64(radius * radius)
	masonR := radius
	if structScale > 1 {
		masonR = int(math.Round(float64(radius) * min(1.5, structScale)))
	}
	mSq := float64(masonR * masonR)
	wakeR := r.biomeWakeRadius(at, radius)
	for y := max(0, int(at.Y)-masonR); y <= min(r.H-1, int(at.Y)+masonR); y++ {
		dy := float64(y) + .5 - at.Y
		dy2 := dy * dy
		for x := max(0, int(at.X)-masonR); x <= min(r.W-1, int(at.X)+masonR); x++ {
			dx := float64(x) + .5 - at.X
			m := r.Rows[y][x]
			if m == '.' {
				continue
			}
			d2 := dx*dx + dy2
			if d2 > rSq && (m != 'b' || d2 > mSq) {
				continue
			}
			_, ch := r.craterHitCell(x, y, m, power, canBreach, blockH4, wakeR, &tally)
			hint = preferDigHint(hint, m, ch)
		}
	}
	mat := dominantBlastMaterial(tally)
	if tally.total() > 0 {
		r.stampBlastMaterial(at, mat)
	}
	r.fractureScaled(at, radius, owner, structScale)
	if radius >= 4 && tally.total() >= 6 {
		r.ejectMaterial(at, radius, mat, owner)
	}
	r.biomeBlastHeat(at, radius)
	return hint
}

// miniDamage scales split sub-munitions; ricochetBonus rewards banked Skipper shots.
const (
	miniDamage    = .45
	ricochetBonus = 1.25
	cometKnock    = 1.6
)

func (r *Raid) splashDrones(s *Shot, radius float64, t Tool) int {
	kills := 0
	dmgBase := t.Damage
	if s.damage > 0 {
		dmgBase = s.damage
	}
	scale := 1.0
	if s.Mini {
		scale = miniDamage
	} else if s.bounced && t.Pattern == 1 {
		scale = ricochetBonus
	}
	knock := 1.2
	if t.Effect == "kick" {
		knock *= cometKnock
	}
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		reach := radius + max(0, d.Radius-1.5)
		dist, ok := droneSplashDist(d, s.Point, reach)
		if !ok {
			continue
		}
		factor := 1 - .5*dist/reach
		angle := math.Atan2(d.Y-s.Y, d.X-s.X)
		ix, iy := math.Cos(angle)*factor*knock, math.Sin(angle)*factor*knock-0.3
		kind := d.Kind
		dmg := max(int(12*scale), int(float64(dmgBase)*factor*scale))
		if !s.Mini && t.Blast >= gateMinCraterR {
			dmg += enemyArmor(kind) / 2
		}
		if r.damageDroneAt(i, dmg, ix, iy, s.Point, s.owner, false, false) && !specFor(kind).Neutral && !isGuardian(kind) {
			kills++
		}
	}
	return kills
}

func droneSplashDist(d *Drone, at Point, reach float64) (float64, bool) {
	if d.Kind == "wyrm" {
		dist := wyrmClosestDist(d, at)
		return dist, dist <= reach
	}
	if math.Abs(d.X-at.X) > reach || math.Abs(d.Y-at.Y) > reach {
		return 0, false
	}
	distSq := d.distSq(at)
	if distSq > reach*reach {
		return 0, false
	}
	return math.Sqrt(distSq), true
}

func (r *Raid) splash(s *Shot, radius float64, t Tool) {
	r.splashScaled(s, radius, t, 1)
}

func (r *Raid) splashScaled(s *Shot, radius float64, t Tool, structScale float64) {
	kills := r.splashDrones(s, radius, t)
	dmgBase := t.Damage
	if s.damage > 0 {
		dmgBase = s.damage
	}
	rSq := radius * radius
	for _, p := range r.Players {
		if p.Status != "live" {
			continue
		}
		if p.Hunter != nil && p.Hunter.distSq(s.Point) <= rSq {
			r.hitHunter(s.owner, p, max(12, dmgBase), s.Point, t.Effect)
		}
		distSq := p.distSq(s.Point)
		if distSq > rSq {
			continue
		}
		dist := math.Sqrt(distSq)
		factor := 1 - .6*dist/radius
		angle := math.Atan2(p.Y-s.Y, p.X-s.X)
		push := factor * radius * .14
		if p != s.owner {
			push *= p.poise()
		}
		p.vx += math.Cos(angle) * push
		p.vy += math.Sin(angle) * push
		if p == s.owner {
			continue
		}
		if s.Mini {
			factor *= miniDamage
		} else if s.bounced && t.Pattern == 1 {
			factor *= ricochetBonus
		}
		dmg := hookSkillBlastMitigation(p, int(float64(dmgBase)*factor))
		r.inflict(p, dmg, math.Cos(angle)*factor*2.6, math.Sin(angle)*factor*2.6, "pilot", r.pilotID(s.owner), s.Gear)
	}
	r.blastGatesScaled(s.Point, radius, t.Damage, t.Blast >= gateMinCraterR, structScale)
	for range kills {
		r.killEffect(s.owner, s.Point, t.Effect)
	}
}

func (r *Raid) visibleShots(focus Point) ([]Shot, []Blast) {
	var shots []Shot
	var blasts []Blast
	for _, s := range r.shots {
		if math.Abs(focus.X-s.X) < 200 && math.Abs(focus.Y-s.Y) < 200 && focus.distSq(s.Point) < 200*200 {
			shots = append(shots, s)
		}
	}
	for _, b := range r.blasts {
		if math.Abs(focus.X-b.X) < 210 && math.Abs(focus.Y-b.Y) < 210 && focus.distSq(b.Point) < 210*210 {
			blasts = append(blasts, b)
		}
	}
	return shots, blasts
}
