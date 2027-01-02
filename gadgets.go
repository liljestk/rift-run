// Active consumable utilities (Medical Injector, Survey Pulse, Remote Charge)
// triggered on the rising edge of Input.UseGadget, with custody and drop/pickup rules.
package main

import (
	"math"
	"slices"
)

const (
	injectorHeal           = 30
	injectorCooldown       = 45 // 1.5s at 30 Hz
	surveyDuration         = 6 * hz
	surveyCooldown         = 15 // 0.5s at 30 Hz
	surveyScanRadius       = 60.0
	chargeThrowReach       = 10.0
	chargeThrowStep        = 0.25
	chargeBlastRadius      = 7
	chargeDamage           = 56
	chargeStructScale      = 1.5
	chargeDetonateCooldown = 10
	gadgetHeldMask         = 1 << 20
)

func init() {
	hookStepGadgets = stepGadgets
	hookDropGadget = dropGadget
	hookPickupGadget = pickupGadget
	hookVisibleCharges = visibleCharges
	hookScanRemaining = scanRemaining
	hookNearbyCaches = nearbyCachesWithScan
}

func stepGadgets(r *Raid, p *Pilot) {
	if p.scanUntil > 0 {
		p.scanUntil--
	}
	r.pruneCharges()
	held := p.gadgetCool&gadgetHeldMask != 0
	cool := p.gadgetCool &^ gadgetHeldMask
	if cool > 0 {
		cool--
	}
	if p.input.UseGadget && !held && cool == 0 {
		cool = r.activateGadget(p)
	}
	if p.input.UseGadget {
		p.gadgetCool = cool | gadgetHeldMask
	} else {
		p.gadgetCool = cool
	}
}

func (r *Raid) activateGadget(p *Pilot) int {
	if idx := r.findArmedCharge(r.pilotID(p)); idx >= 0 {
		r.detonateCharge(p, idx)
		return chargeDetonateCooldown
	}
	if p.Gadget <= 0 || p.GadgetCharges <= 0 || !p.canUse(gadgetKey(p.Gadget)) {
		return 0
	}
	switch p.Gadget {
	case gadgetInjector:
		return useMedicalInjector(p)
	case gadgetSurvey:
		return r.useSurveyPulse(p)
	case gadgetCharge:
		return r.useRemoteCharge(p)
	}
	return 0
}

func useMedicalInjector(p *Pilot) int {
	limit := maxHP(p.Suit)
	if p.HP >= limit {
		return 0
	}
	p.HP = min(limit, p.HP+injectorHeal)
	consumeGadgetCharge(p)
	return injectorCooldown
}

func (r *Raid) revealNearbyHatches(at Point) {
	for i := range r.exits {
		g := &r.exits[i]
		if g.Kind == maintenanceExit && g.hidden && at.distance(g.Point) <= surveyScanRadius {
			g.hidden = false
		}
	}
}

func (r *Raid) useSurveyPulse(p *Pilot) int {
	p.scanUntil = surveyDuration
	r.revealNearbyHatches(p.Point)
	consumeGadgetCharge(p)
	return surveyCooldown
}

func (r *Raid) useRemoteCharge(p *Pilot) int {
	if !r.throwCharge(p) {
		return 0
	}
	consumeGadgetCharge(p)
	return 0
}

func consumeGadgetCharge(p *Pilot) {
	p.GadgetCharges--
	if p.GadgetCharges <= 0 {
		p.GadgetCharges = 0
		p.retireGadget("consumed")
	}
}

func (r *Raid) throwCharge(p *Pilot) bool {
	angle := math.Atan2(p.input.Aim.Y-p.Y, p.input.Aim.X-p.X)
	cosA, sinA := math.Cos(angle), math.Sin(angle)
	for d := 0.5; d <= chargeThrowReach; d += chargeThrowStep {
		hit := Point{p.X + d*cosA, p.Y + d*sinA}
		if hit.X < 0 || hit.X >= float64(r.W) || hit.Y < 0 || hit.Y >= float64(r.H) {
			return false
		}
		if !r.solid(hit.X, hit.Y) {
			continue
		}
		stick := Point{p.X + (d-chargeThrowStep)*cosA, p.Y + (d-chargeThrowStep)*sinA}
		r.chargeSerial++
		r.charges = append(r.charges, remoteCharge{
			ID: r.chargeSerial, Owner: r.pilotID(p), Point: stick, Angle: angle, Armed: true,
		})
		return true
	}
	return false
}

func (r *Raid) findArmedCharge(owner string) int {
	for i, c := range r.charges {
		if c.Armed && c.Owner == owner {
			return i
		}
	}
	return -1
}

func (r *Raid) detonateCharge(p *Pilot, idx int) {
	c := r.charges[idx]
	r.charges = slices.Delete(r.charges, idx, idx+1)
	at := Point{c.X + math.Cos(c.Angle)*1.5, c.Y + math.Sin(c.Angle)*1.5}
	if r.W > 2 && r.H > 2 {
		at.X = max(1, min(float64(r.W-2), at.X))
		at.Y = max(1, min(float64(r.H-2), at.Y))
	}
	if len(r.blasts) < flashLimit {
		r.serial++
		r.blasts = append(r.blasts, Blast{Point: at, Radius: chargeBlastRadius, ID: r.serial})
	}
	r.extinguishTorches(at, float64(chargeBlastRadius)+1)
	r.emitVibration(at, 3)
	r.triggerSourcesBy(at, chargeBlastRadius, p)
	scale := chargeStructScale * hookSkillDemolition(p)
	power, canBreach := blastBreakPower(0, true)
	r.craterWithPower(at, chargeBlastRadius, p, scale, power, canBreach, false)
	t := Tool{Name: "Remote Charge", Damage: chargeDamage, Blast: chargeBlastRadius}
	s := &Shot{Point: at, owner: p}
	// splashScaled resolves drones, hunters, pilots and blastGatesScaled (preserving final-gate 1 HP).
	r.splashScaled(s, float64(chargeBlastRadius)+2, t, scale)
}

func (r *Raid) pruneCharges() {
	if len(r.charges) == 0 {
		return
	}
	r.charges = slices.DeleteFunc(r.charges, func(c remoteCharge) bool {
		if !c.Armed {
			return true
		}
		if c.Owner == "" {
			return false
		}
		owner := r.Players[c.Owner]
		return owner == nil || owner.Status != "live"
	})
}

func dropGadget(r *Raid, p *Pilot) {
	owner := r.pilotID(p)
	r.charges = slices.DeleteFunc(r.charges, func(c remoteCharge) bool {
		return c.Owner == owner
	})
	p.scanUntil = 0
	p.gadgetCool = 0
	if p.Gadget > 0 && p.GadgetCharges > 0 {
		space := len(r.Caches) < maxDrops
		action := "dropped"
		if !space {
			action = "discarded"
		}
		ref := p.retireGadget(action)
		if space {
			r.Caches = append(r.Caches, Cache{
				ref: ref, Point: p.Point, Gear: -1, Gadget: p.Gadget, GadgetCharges: p.GadgetCharges, Drop: true,
			})
		}
	} else if p.Gadget > 0 {
		p.retireGadget("consumed")
	}
	p.Gadget, p.GadgetCharges = 0, 0
}

func pickupGadget(_ *Raid, p *Pilot, c Cache) bool {
	if c.Gadget <= 0 || c.Gadget > gadgetSlots || c.GadgetCharges <= 0 {
		return false
	}
	if p.Gadget > 0 && p.GadgetCharges > 0 {
		return false
	}
	if p.Gadget > 0 {
		p.retireGadget("consumed")
	}
	p.Gadget = c.Gadget
	p.GadgetCharges = c.GadgetCharges
	p.gadgetCool = 0
	if p.copies != nil {
		p.copies.gadget = c.ref
	}
	return true
}

func visibleCharges(r *Raid, focus Point) []RemoteChargeView {
	var out []RemoteChargeView
	for _, c := range r.charges {
		if !c.Armed {
			continue
		}
		if c.Owner != "" {
			owner := r.Players[c.Owner]
			if owner == nil || owner.Status != "live" {
				continue
			}
		}
		if math.Abs(c.X-focus.X) <= viewWidth && math.Abs(c.Y-focus.Y) <= viewHeight {
			out = append(out, RemoteChargeView{ID: c.ID, Owner: c.Owner, Point: c.Point, Angle: c.Angle, Armed: c.Armed})
		}
	}
	// Timed breaching charges project with Armed:false and Ticks>0 so Remote Charge HUD ignores them.
	for _, c := range r.charges2 {
		if c.Ticks > 0 && math.Abs(c.X-focus.X) <= viewWidth && math.Abs(c.Y-focus.Y) <= viewHeight {
			out = append(out, RemoteChargeView{ID: c.ID, Owner: c.Owner, Point: c.Point, Ticks: c.Ticks})
		}
	}
	return out
}

func scanRemaining(_ *Raid, p *Pilot) int {
	if p == nil || p.Status != "live" || p.scanUntil <= 0 {
		return 0
	}
	return p.scanUntil
}

func nearbyCachesWithScan(r *Raid, x, y int, p *Pilot) []Cache {
	out := r.nearbyCaches(x, y)
	if p == nil || p.Status != "live" || p.scanUntil <= 0 {
		return out
	}
	for _, c := range r.Caches {
		inBox := c.X >= float64(x-4) && c.X <= float64(x+viewWidth+4) &&
			c.Y >= float64(y-4) && c.Y <= float64(y+viewHeight+4)
		if !inBox && p.distance(c.Point) <= surveyScanRadius {
			out = append(out, c)
		}
	}
	return out
}
