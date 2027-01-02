// World-level ticking and snapshot projection for active flares, smoke screens, and breach charges.
package main

import (
	"math"
	"slices"
)

func init() {
	hookStepM2World = stepM2World
	hookVisibleFlares = visibleFlares
	hookVisibleSmokes = visibleSmokes
}

func stepM2World(r *Raid) {
	if r == nil {
		return
	}
	stepFlares(r)
	stepSmokes(r)
	stepBreachCharges(r)
	hookStepM3World(r)
	hookStepM4World(r)
}

func stepFlares(r *Raid) {
	for i := len(r.flares) - 1; i >= 0; i-- {
		f := &r.flares[i]
		f.Ticks--
		if f.Ticks <= 0 {
			r.flares = slices.Delete(r.flares, i, i+1)
			continue
		}
		if f.VY >= 0 && r.solid(f.X, f.Y+0.6) {
			f.VX, f.VY = 0, 0
			continue
		}
		f.VY = min(1.0, f.VY+flareGravity)
		nx := max(1, min(float64(r.W-2), f.X+f.VX))
		ny := max(1, min(float64(r.H-2), f.Y+f.VY))
		if r.solid(nx, ny) {
			f.VX, f.VY = 0, 0
			continue
		}
		f.X, f.Y = nx, ny
	}
}

func stepSmokes(r *Raid) {
	for i := len(r.smokes) - 1; i >= 0; i-- {
		r.smokes[i].Ticks--
		if r.smokes[i].Ticks <= 0 {
			r.smokes = slices.Delete(r.smokes, i, i+1)
		}
	}
}

func stepBreachCharges(r *Raid) {
	for i := len(r.charges2) - 1; i >= 0; i-- {
		r.charges2[i].Ticks--
		if r.charges2[i].Ticks > 0 {
			continue
		}
		c := r.charges2[i]
		r.charges2 = slices.Delete(r.charges2, i, i+1)
		detonateBreachCharge(r, c)
	}
}

func detonateBreachCharge(r *Raid, c breachCharge) {
	owner := r.Players[c.Owner]
	if owner != nil && owner.Status != "live" {
		owner = nil
	}
	if len(r.blasts) < flashLimit {
		r.serial++
		r.blasts = append(r.blasts, Blast{Point: c.Point, Radius: breachBlastRadius, ID: r.serial})
	}
	r.extinguishTorches(c.Point, float64(breachBlastRadius)+1)
	r.emitVibration(c.Point, 3)
	r.triggerSourcesBy(c.Point, breachBlastRadius, owner)
	scale := chargeStructScale * hookSkillDemolition(owner)
	power, canBreach := blastBreakPower(0, true)
	r.craterWithPower(c.Point, breachBlastRadius, owner, scale, power, canBreach, false)
	t := Tool{Name: "Breaching Charge", Damage: breachDamage, Blast: breachBlastRadius}
	r.splashScaled(&Shot{Point: c.Point, owner: owner}, float64(breachBlastRadius)+2, t, scale)
}

func visibleFlares(r *Raid, focus Point) []flareView {
	var out []flareView
	for _, f := range r.flares {
		if f.Ticks > 0 && math.Abs(f.X-focus.X) <= viewWidth && math.Abs(f.Y-focus.Y) <= viewHeight {
			out = append(out, flareView{ID: f.ID, Point: f.Point, Ticks: f.Ticks})
		}
	}
	return out
}

func visibleSmokes(r *Raid, focus Point) []smokeView {
	var out []smokeView
	for _, s := range r.smokes {
		if s.Ticks > 0 && math.Abs(s.X-focus.X) <= viewWidth && math.Abs(s.Y-focus.Y) <= viewHeight {
			out = append(out, smokeView{ID: s.ID, Point: s.Point, Radius: s.Radius, Ticks: s.Ticks})
		}
	}
	return out
}
