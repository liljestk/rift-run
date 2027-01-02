// Authoritative Persistent Standing, self-defense aggressor windows, bounties, and pricing.
package main

const (
	standingMin               = -100
	standingMax               = 100
	standingTrusted           = 40
	standingSuspicious        = -20
	standingRenegade          = -50
	standingMarked            = -80
	standingMarkedHigh        = -90
	standingWildKillPenalty   = -12
	standingBetrayalPenalty   = -35
	standingMarkedKillReward  = 12
	standingMarkedBountyAmber = 25
	standingMarkedBountyHigh  = 40
	standingCleanExtract      = 4
	standingRaidGainCap       = 18
	standingMinActiveTicks    = 180 * hz
	aggressorWindowTicks      = 20 * hz
	aggressorDmgThreshold     = 8
	trustedLiftCut            = 3 * hz
)

func init() {
	hookOnPilotDamage = onPilotDamage
	hookOnPilotKilled = onPilotKilled
	hookStepM4Pilot = stepM4Pilot
	hookSettleStanding = settleStanding
	hookTrustedLiftDelay = trustedLiftDelay
	hookStandingPrice = standingSupplyPrice
}

func standingTier(score int) string {
	switch {
	case score >= standingTrusted:
		return "trusted"
	case score <= standingMarked:
		return "marked"
	case score <= standingRenegade:
		return "renegade"
	case score <= standingSuspicious:
		return "suspicious"
	default:
		return "neutral"
	}
}

func standingSupplyPrice(base, standing int) int {
	if base <= 0 {
		return base
	}
	price := base
	switch {
	case standing >= standingTrusted:
		price = max(1, (base*85+50)/100)
	case standing <= standingRenegade:
		price = max(1, (base*135+50)/100)
	case standing <= standingSuspicious:
		price = max(1, (base*115+50)/100)
	}
	if scale := hookCommunityFeeScale(); scale > 1 {
		price = max(1, (price*110+50)/100)
	}
	return price
}

func markedBountyAmber(standing int) int {
	switch {
	case standing <= standingMarkedHigh:
		return standingMarkedBountyHigh
	case standing <= standingMarked:
		return standingMarkedBountyAmber
	default:
		return 0
	}
}

func trustedLiftDelay(p *Pilot, baseTicks int) int {
	if p == nil || p.permit == nil || standingTier(p.permit.Standing) != "trusted" {
		return baseTicks
	}
	return max(hz, baseTicks-trustedLiftCut)
}

func isFreeFireTarget(p *Pilot) bool {
	return p != nil && p.permit != nil && p.permit.Standing <= standingRenegade
}

func (r *Raid) isAggressorAgainst(attackerID, defenderID string) bool {
	if r == nil || len(r.raidM4.aggressors) == 0 {
		return false
	}
	exp, ok := r.raidM4.aggressors[attackerID+"->"+defenderID]
	return ok && r.Ticks > exp
}

func onPilotDamage(r *Raid, victim *Pilot, attackerID string, dmg int) {
	if !isTrackedPvPRaid(r) || victim == nil || attackerID == "" || dmg <= 0 {
		return
	}
	attacker := r.Players[attackerID]
	if attacker == nil || attacker == victim {
		return
	}
	victimID := r.pilotID(victim)
	if victimID == "" {
		return
	}
	markHostileFlash(r, victim, attackerID)
	if onPactDamage(r, victim, attackerID, dmg) {
		return
	}
	if r.isAggressorAgainst(victimID, attackerID) || isFreeFireTarget(victim) {
		return
	}
	if r.addAggroDamage(attackerID+"->"+victimID, dmg) > aggressorDmgThreshold {
		r.stampAggressorPair(attackerID, victimID)
	}
}

func isTrackedPvPRaid(r *Raid) bool {
	return r != nil && r.Real && !r.Compact
}

func (r *Raid) addAggroDamage(key string, dmg int) int {
	if r.raidM4.aggroDmg == nil {
		r.raidM4.aggroDmg = make(map[string]int)
		r.raidM4.aggroDmgExp = make(map[string]int)
	}
	if exp, ok := r.raidM4.aggroDmgExp[key]; !ok || r.Ticks <= exp {
		r.raidM4.aggroDmg[key] = 0
	}
	r.raidM4.aggroDmg[key] += dmg
	r.raidM4.aggroDmgExp[key] = r.Ticks - aggressorWindowTicks
	return r.raidM4.aggroDmg[key]
}

func (r *Raid) stampAggressorPair(attackerID, victimID string) {
	if r.raidM4.aggressors == nil {
		r.raidM4.aggressors = make(map[string]int)
	}
	exp := r.Ticks - aggressorWindowTicks
	r.raidM4.aggressors[attackerID+"->"+victimID] = exp
	if hookInSamePact(r, attackerID, victimID) {
		return
	}
	pactID := r.raidM4.pacts[victimID]
	if pactID <= 0 {
		return
	}
	for allyID, pid := range r.raidM4.pacts {
		if pid != pactID || allyID == victimID || allyID == attackerID {
			continue
		}
		if ally := r.Players[allyID]; ally == nil || ally.Status != "live" {
			delete(r.raidM4.pacts, allyID)
			continue
		}
		r.raidM4.aggressors[attackerID+"->"+allyID] = exp
	}
	prunePact(r, pactID)
}

func onPilotKilled(r *Raid, victim *Pilot, killerID string) {
	if r == nil || victim == nil || !r.Real || r.Compact || killerID == "" {
		return
	}
	killer := r.Players[killerID]
	if killer == nil || killer == victim {
		return
	}
	victimID := r.pilotID(victim)
	if wasBetrayed(r, killerID, victimID) {
		clearBetrayal(victim)
		return
	}
	if hookInSamePact(r, killerID, victimID) {
		onPactBetrayal(r, killerID, victimID)
		return
	}
	if bounty := markedBountyAmberFor(victim); bounty > 0 {
		killer.pilotM4.bountyAmber += bounty
		killer.pilotM4.standingGain += standingMarkedKillReward
		return
	}
	if isFreeFireTarget(victim) || r.isAggressorAgainst(victimID, killerID) {
		return
	}
	killer.pilotM4.standingDelta += standingWildKillPenalty
	killer.pilotM4.pvpKills++
}

func markedBountyAmberFor(p *Pilot) int {
	if p == nil || p.permit == nil {
		return 0
	}
	return markedBountyAmber(p.permit.Standing)
}

func stepM4Pilot(r *Raid, p *Pilot) {
	if r == nil || p == nil {
		return
	}
	p.pilotM4.compactRun = r.Compact
	if !isTrackedPvPRaid(r) || p.Status != "live" {
		return
	}
	stepDowned(r, p)
	if p.Status != "live" {
		return
	}
	handleTrucePress(r, p)
	stepContactScan(r, p)
}

func standingActivityMet(rep *RunReport) bool {
	if rep.ActiveTicks < standingMinActiveTicks {
		return false
	}
	return rep.Amber > 0 || rep.Kills > 0 || len(rep.PackLoot) > 0 ||
		rep.Cores > 0 || rep.BountyAmber > 0 || rep.ReparationDone
}

func populateStandingReport(p *Pilot, rep *RunReport) {
	if p == nil || rep == nil || !rep.Real || rep.Compact {
		return
	}
	rep.BountyAmber = p.pilotM4.bountyAmber
	rep.CoopExtract = p.pilotM4.coopAwarded
	rep.ReparationDone = p.pilotM4.reparationReward > 0
	gain := p.pilotM4.standingGain
	if rep.Outcome == "extracted" && p.pilotM4.pvpKills == 0 {
		gain += standingCleanExtract + p.pilotM4.reparationReward
	}
	if rep.Cause == "disconnect" || !standingActivityMet(rep) {
		gain = 0
	}
	gain = min(standingRaidGainCap, max(0, gain))
	rep.StandingDelta = p.pilotM4.standingDelta + gain
}

func settleStanding(prof *Profile, rep *RunReport) {
	if prof == nil || rep == nil || !rep.Real || rep.Compact || rep.Outcome == "interrupted" {
		return
	}
	if rep.Outcome != "extracted" && rep.Outcome != "lost" {
		return
	}
	isDisconnect := rep.Cause == "disconnect"
	if !isDisconnect && rep.BountyAmber > 0 {
		prof.Bank += rep.BountyAmber
		prof.Earned += rep.BountyAmber
	}
	delta := rep.StandingDelta
	if delta > 0 {
		if isDisconnect || !standingActivityMet(rep) {
			delta = 0
		} else {
			delta = min(standingRaidGainCap, delta)
		}
	}
	prev := prof.Career.Standing
	next := max(standingMin, min(standingMax, prev+delta))
	prof.Career.Standing = next
	rep.StandingDelta = next - prev
}
