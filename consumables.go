// Real-mode survival consumables (keys 5/6/7), Tactical Headlamp scan pulse, and flare/smoke/charge simulation.
package main

import (
	"math"
	"slices"
)

const (
	medkitChannelTicks   = 75 // 2.5s at 30 Hz
	medkitHeal           = 45
	breachChargeTicks    = 90 // 3s at 30 Hz
	breachAlertRadius    = 32.0
	breachBlastRadius    = 6
	breachDamage         = 48
	chemFlareTicks       = 900 // 30s at 30 Hz
	chemFlareLightRadius = 14.0
	flareThrowSpeed      = 0.9
	flareLift            = 0.35
	flareGravity         = 0.06
	maxActiveFlares      = 32
	smokeTicks           = 180 // 6s at 30 Hz
	smokeRadius          = 9.0
	smokeSightScale      = 0.35
	maxActiveSmokes      = 24
	headlampScanCooldown = 15 * hz
)

func stepConsumables(r *Raid, p *Pilot, from Point, hpBefore, firedBefore int) {
	if p.pilotM2.scanCool > 0 {
		p.pilotM2.scanCool--
	}
	beltSlot := p.input.BeltSlot
	beltEdge := beltSlot >= 1 && beltSlot <= 3 && beltSlot != p.pilotM2.lastBelt
	useEdge := p.input.UseGadget && !p.pilotM2.lastUseGadget
	scanEdge := p.input.HeadlampScan && !p.pilotM2.lastHeadlamp
	p.pilotM2.lastBelt = beltSlot
	p.pilotM2.lastUseGadget = p.input.UseGadget
	p.pilotM2.lastHeadlamp = p.input.HeadlampScan

	if beltEdge {
		tryUseBeltSlot(r, p, beltSlot-1)
	} else if useEdge && p.Gadget == 0 && r.findArmedCharge(r.pilotID(p)) < 0 {
		if !tryUseFirstBelt(r, p) && !hasAnyBeltItem(p.pilotM2.pack.Belt) {
			tryHeadlampScan(r, p)
		}
	} else if scanEdge {
		tryHeadlampScan(r, p)
	}
	stepMedkitChannel(p, from, hpBefore, firedBefore)
}

func tryUseFirstBelt(r *Raid, p *Pilot) bool {
	for i := range p.pilotM2.pack.Belt {
		if p.pilotM2.pack.Belt[i].DefID != "" && p.pilotM2.pack.Belt[i].Qty > 0 {
			if tryUseBeltSlot(r, p, i) {
				return true
			}
		}
	}
	return false
}

func hasAnyBeltItem(belt [3]packItem) bool {
	for _, b := range belt {
		if b.DefID != "" && b.Qty > 0 {
			return true
		}
	}
	return false
}

func tryUseBeltSlot(r *Raid, p *Pilot, idx int) bool {
	if idx < 0 || idx >= len(p.pilotM2.pack.Belt) {
		return false
	}
	slot := &p.pilotM2.pack.Belt[idx]
	if slot.DefID == "" || slot.Qty <= 0 {
		return false
	}
	switch consumableIndex(slot.DefID) {
	case 0: // medkit
		return startMedkitChannel(p, idx)
	case 1: // breaching_charge
		if !throwBreachingCharge(r, p) {
			return false
		}
		consumeBeltSlot(&p.pilotM2.pack, idx)
		return true
	case 2: // chem_flare
		if !throwChemFlare(r, p) {
			return false
		}
		consumeBeltSlot(&p.pilotM2.pack, idx)
		return true
	case 3: // o2_canister
		if p.AirUsed <= 0 {
			return false
		}
		p.AirUsed = 0
		consumeBeltSlot(&p.pilotM2.pack, idx)
		return true
	case 4: // smoke_dampener
		if !dropSmokeDampener(r, p) {
			return false
		}
		consumeBeltSlot(&p.pilotM2.pack, idx)
		return true
	default:
		return false
	}
}

func consumeBeltSlot(ps *packState, idx int) {
	slot := &ps.Belt[idx]
	slot.Qty--
	if slot.Qty <= 0 {
		*slot = packItem{}
	}
}

func startMedkitChannel(p *Pilot, idx int) bool {
	if p.pilotM2.pack.MedTicks > 0 || p.HP >= maxHP(p.Suit) {
		return false
	}
	p.pilotM2.pack.MedTicks = medkitTicksFor(p)
	p.pilotM2.medSlot = idx
	p.pilotM2.medHP = p.HP
	return true
}

func stepMedkitChannel(p *Pilot, from Point, hpBefore, firedBefore int) {
	ps := &p.pilotM2.pack
	if ps.MedTicks <= 0 {
		return
	}
	idx := p.pilotM2.medSlot
	hurt := p.HP < hpBefore || (p.pilotM2.medHP > 0 && p.HP < p.pilotM2.medHP)
	sprinted := p.input.Boost && p.Point != from
	validSlot := idx >= 0 && idx < len(ps.Belt) && ps.Belt[idx].DefID == "medkit" && ps.Belt[idx].Qty > 0
	if !validSlot || p.Fired != firedBefore || hurt || p.input.Dash || sprinted {
		ps.MedTicks = 0
		p.pilotM2.medHP = 0
		return
	}
	p.pilotM2.medHP = p.HP
	ps.MedTicks--
	if ps.MedTicks > 0 {
		return
	}
	p.HP = min(maxHP(p.Suit), p.HP+medkitHealAmount(p))
	p.pilotM2.medHP = 0
	consumeBeltSlot(ps, idx)
}

func tryHeadlampScan(r *Raid, p *Pilot) bool {
	if !p.pilotM2.pack.Headlamp || p.pilotM2.scanCool > 0 {
		return false
	}
	p.scanUntil = surveyDuration
	p.pilotM2.scanCool = headlampScanCooldown
	r.revealNearbyHatches(p.Point)
	return true
}

func throwBreachingCharge(r *Raid, p *Pilot) bool {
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
		r.fxSerial++
		r.charges2 = append(r.charges2, breachCharge{
			ID: r.fxSerial, Owner: r.pilotID(p), Point: stick, Ticks: breachChargeTicks,
		})
		r.alertBreachNoise(stick)
		return true
	}
	return false
}

func (r *Raid) alertBreachNoise(at Point) {
	reach := breachAlertRadius * r.biomeEchoScale(at)
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.Neutral || d.zone == "approach" || isGuardian(d.Kind) || d.distance(at) > reach {
			continue
		}
		d.lastSeen = at
		d.memory = max(d.memory, digAlertMemory)
	}
}

func throwChemFlare(r *Raid, p *Pilot) bool {
	if len(r.flares) >= maxActiveFlares {
		r.flares = slices.Delete(r.flares, 0, 1)
	}
	angle := math.Atan2(p.input.Aim.Y-p.Y, p.input.Aim.X-p.X)
	r.fxSerial++
	r.flares = append(r.flares, activeFlare{
		ID: r.fxSerial, Point: p.Point,
		VX: math.Cos(angle) * flareThrowSpeed, VY: math.Sin(angle)*flareThrowSpeed - flareLift,
		Ticks: chemFlareTicks,
	})
	return true
}

func dropSmokeDampener(r *Raid, p *Pilot) bool {
	if len(r.smokes) >= maxActiveSmokes {
		r.smokes = slices.Delete(r.smokes, 0, 1)
	}
	r.fxSerial++
	r.smokes = append(r.smokes, activeSmoke{
		ID: r.fxSerial, Point: p.Point, Radius: smokeRadius, Ticks: smokeTicks,
	})
	return true
}
