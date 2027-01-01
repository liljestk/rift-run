// 20s Downed bleedout, hostile execute, and stabilize/revive (Ruling M4-3 Sector-gated).
package main

import "math"

const (
	downedDurationTicks  = 20 * hz
	downedExecuteHP      = 40
	downedReviveHP       = 35
	reviveBaseTicks      = 3 * hz
	reviveMedkitTicks    = 45
	reviveMinTicks       = 15
	reviveReach          = 4.5
	standingReviveReward = 8
)

func init() {
	hookTryEnterDowned = tryEnterDowned
	hookPilotDownedView = pilotDownedView
}

func canEnterDowned(r *Raid, p *Pilot) bool {
	return r != nil && p != nil && r.Real && !r.Compact && r.SectorID != "" && p.pilotM4.downedTicks == 0
}

func tryEnterDowned(r *Raid, p *Pilot, cause, killerID string) bool {
	if !canEnterDowned(r, p) {
		return false
	}
	_ = cause
	if killerID != "" {
		victimID := r.pilotID(p)
		if hookInSamePact(r, killerID, victimID) {
			onPactBetrayal(r, killerID, victimID)
		}
		if p.pilotM4.betrayedBy == killerID && r.Ticks > p.pilotM4.betrayedExp {
			p.pilotM4.betrayedDowned = true
		}
	}
	p.HP = 1
	p.pilotM4.downedTicks = downedDurationTicks
	p.pilotM4.downedHP = downedExecuteHP
	resetRevive(p)
	p.releaseRope()
	p.vx, p.vy = 0, 0
	p.Hold, p.holdingID = 0, 0
	p.work = stationHold{}
	cancelStow(&p.pilotM2.pack)
	p.pilotM2.pack.MedTicks = 0
	r.bleed(p, 0, -0.8, 12, false)
	return true
}

func applyDownedDamage(r *Raid, p *Pilot, dmg int, vx, vy float64, killerID string, killerGear int) {
	p.pilotM4.downedHP -= dmg
	resetRevive(p)
	if p.pilotM4.downedHP > 0 {
		r.bleed(p, vx, vy, dmg, false)
		return
	}
	p.pilotM4.downedTicks = 0
	p.pilotM4.downedHP = 0
	p.HP = 0
	if killer := r.Players[killerID]; killer != nil && killerGear == dinnerBellID {
		hookNamedKill(r, killer, p.Point)
	}
	r.eliminate(p)
}

func clampDownedInputs(r *Raid) {
	for _, id := range r.liveIDs() {
		p := r.Players[id]
		if p.pilotM4.downedTicks <= 0 {
			continue
		}
		p.input.Fire, p.input.Dig, p.input.Hook, p.input.Use = false, false, false, false
		p.input.Jump, p.input.Boost, p.input.Dash, p.input.Climb = false, false, false, false
		p.input.Left, p.input.Right, p.input.Pick, p.input.Reload = false, false, false, false
		p.input.UseGadget, p.input.HeadlampScan, p.input.Truce = false, false, false
		p.input.BeltSlot, p.input.Signal = 0, 0
		p.input.LootAction = ""
	}
}

func disruptReviveBy(r *Raid, rev *Pilot) {
	if r == nil || rev == nil {
		return
	}
	revID := r.pilotID(rev)
	if revID == "" {
		return
	}
	for _, p := range r.Players {
		if p != nil && p.pilotM4.downedTicks > 0 && p.pilotM4.reviverID == revID {
			resetRevive(p)
		}
	}
}

func resetRevive(p *Pilot) {
	p.pilotM4.reviveTicks = 0
	p.pilotM4.revivePct = 0
	p.pilotM4.reviverID = ""
	p.pilotM4.reviverHP = 0
	p.pilotM4.reviverFired = 0
}

func findBeltMedkit(rev *Pilot) (bool, int) {
	for i := range rev.pilotM2.pack.Belt {
		slot := rev.pilotM2.pack.Belt[i]
		if slot.DefID == "medkit" && slot.Qty > 0 {
			return true, i
		}
	}
	return false, -1
}

func reviveTargetTicks(rev *Pilot) (int, bool, int) {
	hasMed, medIdx := findBeltMedkit(rev)
	base := reviveBaseTicks
	if hasMed {
		base = reviveMedkitTicks
	}
	target := max(reviveMinTicks, int(math.Round(float64(base)/rev.reviveSpeedScale())))
	return target, hasMed, medIdx
}

func eligibleReviver(r *Raid, victim *Pilot, victimID, revID string) bool {
	if revID == victimID {
		return false
	}
	rev := r.Players[revID]
	if rev == nil || rev.Status != "live" || rev.pilotM4.downedTicks > 0 {
		return false
	}
	if !rev.input.Use || rev.distance(victim.Point) > reviveReach || !r.clearLine(rev.Point, victim.Point) {
		return false
	}
	return !r.isAggressorAgainst(revID, victimID)
}

func pickReviver(r *Raid, victim *Pilot, victimID string) (string, *Pilot) {
	if cur := victim.pilotM4.reviverID; cur != "" && eligibleReviver(r, victim, victimID, cur) {
		return cur, r.Players[cur]
	}
	for _, id := range r.liveIDs() {
		if eligibleReviver(r, victim, victimID, id) {
			return id, r.Players[id]
		}
	}
	return "", nil
}

func stepDowned(r *Raid, p *Pilot) {
	if p == nil || p.Status != "live" || p.pilotM4.downedTicks <= 0 {
		return
	}
	p.vx *= 0.25
	victimID := r.pilotID(p)
	revID, rev := pickReviver(r, p, victimID)
	if rev == nil {
		resetRevive(p)
		p.pilotM4.downedTicks--
		if p.pilotM4.downedTicks <= 0 {
			p.pilotM4.downedTicks = 0
			p.pilotM4.downedHP = 0
			p.HP = 0
			r.eliminate(p)
		}
		return
	}
	if p.pilotM4.reviverID != revID {
		p.pilotM4.reviverID = revID
		p.pilotM4.reviveTicks = 0
		p.pilotM4.reviverHP = rev.HP
		p.pilotM4.reviverFired = rev.Fired
	} else if rev.HP < p.pilotM4.reviverHP || rev.Fired != p.pilotM4.reviverFired {
		resetRevive(p)
		return
	}
	target, hasMed, medIdx := reviveTargetTicks(rev)
	p.pilotM4.reviveTicks++
	p.pilotM4.revivePct = min(100, (p.pilotM4.reviveTicks*100)/target)
	if p.pilotM4.reviveTicks >= target {
		completeRevive(r, p, victimID, revID, rev, hasMed, medIdx)
	}
}

func completeRevive(r *Raid, p *Pilot, victimID, revID string, rev *Pilot, hasMed bool, medIdx int) {
	p.pilotM4.downedTicks = 0
	p.pilotM4.downedHP = 0
	p.HP = downedReviveHP
	clearBetrayal(p)
	resetRevive(p)
	if hasMed && medIdx >= 0 {
		consumeBeltSlot(&rev.pilotM2.pack, medIdx)
	}
	rev.pilotM4.revives++
	recordPactSupport(r, revID, victimID)
	if p.permit != nil && p.permit.Standing <= standingSuspicious {
		return
	}
	if rev.pilotM4.revived == nil {
		rev.pilotM4.revived = make(map[string]bool)
	}
	if !rev.pilotM4.revived[victimID] {
		rev.pilotM4.revived[victimID] = true
		rev.pilotM4.standingGain += standingReviveReward
	}
}

func downedBleedSec(p *Pilot) int {
	if p == nil || p.pilotM4.downedTicks <= 0 {
		return 0
	}
	return (p.pilotM4.downedTicks + hz - 1) / hz
}

func pilotDownedView(p *Pilot) *downedView {
	if p == nil || p.pilotM4.downedTicks <= 0 {
		return nil
	}
	return &downedView{
		BleedSec:  downedBleedSec(p),
		RevivePct: p.pilotM4.revivePct,
		Reviver:   p.pilotM4.reviverID,
	}
}
