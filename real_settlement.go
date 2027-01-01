//go:build !js

package main

func (p *Profile) applyReal(rep *RunReport, items reservation, result outcome) {
	mission := result.missionID()
	p.scoreReal(rep, mission, result.Stage, result.StageDone, result.Moves)
	intact := rep.Real
	rep.Real = true
	rep.Grapple = items.Grapple
	c := &p.Career
	c.RealXP += rep.XP
	c.ActiveTicks += rep.ActiveTicks
	if rep.Outcome != "extracted" {
		return
	}
	rep.CoreBonus = multiCoreBounty(rep.Cores)
	// Older pending results already included the sale price in Amber.
	if intact {
		c.Cores += rep.Cores
	}
	c.parts.add(rep.Parts)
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
	if !rep.Retreat {
		p.Runs++
	}
	if rep.Bonus > 0 {
		p.recordMission(mission)
	}
	p.Bank += rep.Amber + rep.Bonus + rep.CoreBonus
	p.Earned += rep.Amber + rep.Bonus + rep.CoreBonus
}
