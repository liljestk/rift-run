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

	skillMaxRank       = 3
	skillUnlockOffset  = 2 // Level 1–2 earn 0 points; level 3 earns 1, up to 8 at level 10.
	minDigInterval     = 4
	cuttingEdgeStep    = 0.10
	reinforcedSuitStep = 0.05
	demolitionStep     = 0.10
	ropeHandlingStep   = 0.08
	sureFootingStep    = 0.05
	ascenderStep       = 0.08
	quickHandsStep     = 0.05
	reinforcementPct   = 5
	targetingStep      = 0.05
)

func init() {
	hookApplySkill = applySkill
	hookSkillDigInterval = skillDigInterval
	hookSkillBlastMitigation = skillBlastMitigation
	hookSkillDemolition = skillDemolitionScale
	hookSkillWeakPoint = skillWeakPointScale
}

func skillPoints(level int) int {
	return min(8, max(0, level-skillUnlockOffset))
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
		p.Career.Skills = [skillCount]uint8{}
		return true
	}
	if len(in.Target) != 1 {
		return false
	}
	idx, err := strconv.Atoi(in.Target)
	if err != nil || idx < 0 || idx >= skillCount {
		return false
	}
	if p.Career.Skills[idx] >= skillMaxRank || spent >= skillPoints(p.Career.level()) {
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
