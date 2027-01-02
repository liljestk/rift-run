//go:build !js

package main

func init() {
	hookApplyJournal = applyJournalOutcome
}

func (p *Profile) applyReal(rep *RunReport, items reservation, result outcome) {
	mission := result.missionID()
	p.scoreReal(rep, mission, result.Stage, result.StageDone, result.Moves)
	intact := rep.Real
	rep.Real = true
	rep.Grapple = items.Grapple
	c := &p.Career
	c.RealXP += rep.XP
	c.ActiveTicks += rep.ActiveTicks
	hookSettleStanding(p, rep)
	if rep.Outcome != "extracted" {
		hookSettlePackLoot(p, rep)
		return
	}
	rep.CoreBonus = multiCoreBounty(rep.Cores)
	// Older pending results already included the sale price in Amber.
	if intact {
		c.Cores += rep.Cores
	}
	c.parts.add(rep.Parts)
	if rep.AlloyBonus > 0 {
		c.MatBank[matIndex("abyssal_alloy")] += rep.AlloyBonus
	}
	if rep.Grapple {
		c.Hooks++
	}
	if rep.Gadget > 0 && rep.Gadget <= gadgetSlots && rep.GadgetCharges > 0 {
		c.Gadgets[rep.Gadget-1]++
	}
	for _, id := range rep.PackedArmor {
		p.Locker[id-1]++
	}
	p.restore(rep.Weapons, rep.Armor)
	hookSettlePackLoot(p, rep)
	if !rep.Retreat {
		p.Runs++
	}
	if rep.Bonus > 0 {
		p.recordMission(mission)
	}
	p.Bank += rep.Amber + rep.Bonus + rep.SecondBonus + rep.CoreBonus
	p.Earned += rep.Amber + rep.Bonus + rep.SecondBonus + rep.CoreBonus
	hookSettleM3(p, rep)
	hookSettleM5(p, rep)
	hookSettleMods(p, rep)
}

// applyJournalOutcome commits run discoveries and Real-only personal records
// inside finishRun. Interrupted runs and voluntary disconnects commit nothing.
func applyJournalOutcome(p *Profile, items reservation, result outcome) {
	rep := result.Report
	if rep.Outcome == "interrupted" || rep.Cause == "disconnect" {
		return
	}
	j := &p.Career.Journal
	mergeJournalDelta(j, result.Journal)
	if rep.Outcome == "extracted" {
		markSettledWeapons(j, items.Real, rep)
	}
	if !items.Real {
		return
	}
	j.BestKills = max(j.BestKills, rep.Kills)
	if rep.Outcome != "extracted" {
		return
	}
	coreBonus := max(rep.CoreBonus, multiCoreBounty(rep.Cores))
	j.BestAmber = max(j.BestAmber, rep.Amber+rep.Bonus+rep.SecondBonus+coreBonus)
	if rep.Guardian || (rep.Breakdown != nil && rep.Breakdown.Guardian > 0) {
		j.BossKills++
	}
}

func markSettledWeapons(j *journalRecord, real bool, rep RunReport) {
	if real {
		for _, id := range rep.Weapons {
			if physicalWeapon(id) {
				j.markWeapon(id)
			}
		}
	}
	if rep.Claim != nil && rep.Claim.Reward.Kind == "weapon" && physicalWeapon(rep.Claim.Reward.Item) {
		j.markWeapon(rep.Claim.Reward.Item)
	}
}
