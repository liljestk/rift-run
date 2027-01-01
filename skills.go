// Authoritative Real skill tree economy, validation and per-pilot effect modifiers.
package main

import (
	"math"
	"strconv"
)

const (
	skillCuttingEdge    = 0
	skillReinforcedSuit = 1
	skillDemolition     = 2
	skillRopeHandling   = 3
	skillSureFooting    = 4
	skillAscender       = 5
	skillQuickHands     = 6
	skillReinforcement  = 7
	skillTargeting      = 8
	skillDeepAuger      = 9
	skillOreVein        = 10
	skillSilentTread    = 11
	skillRebreather     = 12
	skillRecoilDamp     = 13
	skillFieldMedic     = 14

	skillMaxRank           = 3
	skillPointCap          = 24
	skillRespecCost        = 15
	skillFreeRespecMaxRank = 15
	minDigInterval         = 4
	cuttingEdgeStep        = 0.10
	reinforcedSuitStep     = 0.05
	demolitionStep         = 0.10
	ropeHandlingStep       = 0.08
	sureFootingStep        = 0.05
	ascenderStep           = 0.08
	quickHandsStep         = 0.05
	reinforcementPct       = 5
	targetingStep          = 0.05
	deepAugerYieldStep     = 0.12
	oreVeinStep            = 0.15
	silentTreadStep        = 0.12
	rebreatherAirStep      = 0.20
	rebreatherMedStep      = 0.10
	recoilDampStep         = 0.10
	fieldMedicStep         = 0.15
)

func init() {
	hookApplySkill = applySkill
	hookSkillDigInterval = skillDigInterval
	hookSkillBlastMitigation = skillBlastMitigation
	hookSkillDemolition = skillDemolitionScale
	hookSkillWeakPoint = skillWeakPointScale
}

func skillPoints(level int) int {
	return min(skillPointCap, max(0, (level-1)/2))
}

func parseSkillIndex(target string) int {
	idx, err := strconv.Atoi(target)
	if err != nil || strconv.Itoa(idx) != target || idx < 0 || idx >= skillCount {
		return -1
	}
	return idx
}

func spentSkillPoints(skills [skillCount]uint8) int {
	total := 0
	for _, r := range skills {
		total += int(r)
	}
	return total
}

func applySkill(p *Profile, in Input) bool {
	if p == nil {
		return false
	}
	spent := spentSkillPoints(p.Career.Skills)
	if in.Target == "reset" {
		if spent == 0 {
			return false
		}
		if p.Career.level() > skillFreeRespecMaxRank {
			if p.Bank < skillRespecCost {
				return false
			}
			p.Bank -= skillRespecCost
		}
		p.Career.Skills = [skillCount]uint8{}
		return true
	}
	idx := parseSkillIndex(in.Target)
	if idx < 0 || p.Career.Skills[idx] >= skillMaxRank || spent >= skillPoints(p.Career.level()) {
		return false
	}
	p.Career.Skills[idx]++
	return true
}

// Fast and offline P2P pilots always stay at neutral baseline (permit == nil or zeroed skills).
func (p *Pilot) skillRank(idx int) int {
	if p == nil || p.permit == nil || idx < 0 || idx >= skillCount {
		return 0
	}
	return min(int(p.skills[idx]), skillMaxRank)
}

func skillDigInterval(p *Pilot) int {
	r := p.skillRank(skillCuttingEdge)
	if r == 0 {
		return digInterval
	}
	return max(minDigInterval, int(math.Floor(float64(digInterval)*(1-cuttingEdgeStep*float64(r)))))
}

func skillBlastMitigation(p *Pilot, dmg int) int {
	if dmg <= 0 {
		return dmg
	}
	r := p.skillRank(skillReinforcedSuit)
	if r == 0 {
		return dmg
	}
	return max(1, int(math.Round(float64(dmg)*(1-reinforcedSuitStep*float64(r)))))
}

func skillDemolitionScale(p *Pilot) float64 {
	return 1 + demolitionStep*float64(p.skillRank(skillDemolition))
}

func (p *Pilot) ropeSpeedScale() float64 {
	return 1 + ropeHandlingStep*float64(p.skillRank(skillRopeHandling))
}

func (p *Pilot) fallBonusScale() float64 {
	return 1 + sureFootingStep*float64(p.skillRank(skillSureFooting))
}

func (p *Pilot) climbSpeedScale() float64 {
	return 1 + ascenderStep*float64(p.skillRank(skillAscender))
}

func (p *Pilot) reloadTicks(base int) int {
	if base <= 0 {
		return base
	}
	ticks := base
	if r := p.skillRank(skillQuickHands); r > 0 {
		ticks = max(1, int(math.Round(float64(base)*(1-quickHandsStep*float64(r)))))
	}
	return hookWeaponModReload(p, ticks)
}

// Exact integer ceiling for base*(1 + 0.05*r) avoids IEEE-754 overshoot on exact multiples of 20.
func (p *Pilot) plateStrength(base int) int {
	if base <= 0 {
		return base
	}
	r := p.skillRank(skillReinforcement)
	if r == 0 {
		return base
	}
	return (base*(100+reinforcementPct*r) + 99) / 100
}

func skillWeakPointScale(p *Pilot) float64 {
	return 1 + targetingStep*float64(p.skillRank(skillTargeting))
}

func skillCutterPower(p *Pilot) (power int, canBreachVault bool) {
	power, canBreachVault = 1, false
	if p != nil && p.pilotM2.pack.CutterTier >= 3 {
		power, canBreachVault = 3, true
	} else if p != nil && p.pilotM2.pack.CutterTier == 2 {
		power = 2
	}
	if p.skillRank(skillDeepAuger) >= skillMaxRank {
		power = min(3, power+1)
	}
	return power, canBreachVault
}

func skillYieldScale(p *Pilot) float64 {
	return 1 + deepAugerYieldStep*float64(p.skillRank(skillDeepAuger))
}

func applyDeepAugerStackBonus(p *Pilot, c *lootContainer, slot int) {
	if p == nil || c == nil || c.Corpse || c.Kind == "pilot_pack" || slot < 0 || slot >= len(c.Items) {
		return
	}
	it := &c.Items[slot]
	if it.bonusDone || it.Category != "material" || it.Qty <= 0 {
		return
	}
	scale := skillYieldScale(p)
	if scale <= 1 {
		return
	}
	extra := int(math.Ceil(float64(it.Qty) * (scale - 1)))
	it.bonusDone = true
	stackMax := it.Qty + extra
	if def, ok := lootByID(it.DefID); ok && def.StackMax > 0 {
		stackMax = def.StackMax
	}
	fit := min(extra, max(0, stackMax-it.Qty))
	it.Qty += fit
	rem := extra - fit
	for rem > 0 && len(c.Items) < maxLootSlotIndex {
		chunk := min(rem, max(1, stackMax))
		overflow := *it
		overflow.Qty = chunk
		c.Items = append(c.Items, overflow)
		rem -= chunk
	}
}

func skillOreValue(p *Pilot, base int) int {
	r := p.skillRank(skillOreVein)
	if base <= 0 || r == 0 {
		return base
	}
	return max(base+1, int(math.Ceil(float64(base)*(1+oreVeinStep*float64(r)))))
}

func silentTreadScale(p *Pilot) float64 {
	return 1 - silentTreadStep*float64(p.skillRank(skillSilentTread))
}

func rebreatherAirScale(p *Pilot) float64 {
	return 1 + rebreatherAirStep*float64(p.skillRank(skillRebreather))
}

func rebreatherMedScale(p *Pilot) float64 {
	return 1 - rebreatherMedStep*float64(p.skillRank(skillRebreather))
}

func recoilSpreadScale(p *Pilot) float64 {
	return 1 - recoilDampStep*float64(p.skillRank(skillRecoilDamp))
}

func medkitTicksFor(p *Pilot) int {
	return max(1, int(math.Round(float64(medkitChannelTicks)*rebreatherMedScale(p))))
}

func medkitHealAmount(p *Pilot) int {
	return max(1, int(math.Round(float64(medkitHeal)*(1+fieldMedicStep*float64(p.skillRank(skillFieldMedic))))))
}

func (p *Pilot) reviveSpeedScale() float64 {
	return 1 + fieldMedicStep*float64(p.skillRank(skillFieldMedic))
}
