package main

import "math/bits"

const (
	landmarkRadius = 16
	combatCap      = 100
	explorationCap = 50
)

type fieldRecord struct {
	ActiveTicks  int
	EliteKills   int
	WyrmKills    int `json:",omitempty"`
	Discoveries  int
	HunterExcess int `json:",omitempty"`
	Guardian     bool
	Objective    bool `json:",omitempty"`
	DeepCache    bool `json:",omitempty"`
	Jammed       bool `json:",omitempty"`
	HunterKill   bool `json:",omitempty"`
}

type fieldProgress struct {
	permit      *career
	visited     uint16
	record      fieldRecord
	Parts       parts
	Grapple     bool  `json:",omitempty"`
	PackedArmor []int `json:",omitempty"`
	strengths   [bagLimit]int
}

func (p *Pilot) packSize() int { return len(p.Bag) + len(p.PackedArmor) }

func (p *Pilot) canExtractLoot() bool {
	return p.Case || p.Cargo > 0 || p.Cores > 0 || p.Parts != (parts{}) || p.packSize() > 0 ||
		p.Armor != (outfit{}) || p.Bonus > 0 || p.secondBonus > 0 || p.Grapple ||
		(p.Gadget > 0 && p.GadgetCharges > 0) || p.StageDone || p.chapterDone || p.pilotM5.opDone
}

// Only count actual play. Aim updates, blocked movement and a held use key
// outside an interaction cannot advance the active-time requirement.
func (r *Raid) observeReal(p *Pilot, from Point, fired int) {
	if !r.Real || p.HP <= 0 {
		return
	}
	in := p.input
	if p.activeReal(from, fired, in) {
		p.record.ActiveTicks++
	}
	d := int(p.X) / district
	if d < 0 || d >= len(r.Chart) {
		return
	}
	for _, site := range r.Chart[d].Sites {
		if p.distance(site.Point) <= landmarkRadius || p.distance(site.Panel) <= landmarkRadius {
			p.visited |= site.Bit
			p.runJournal.Landmarks |= journalLandmarkBit(site.ID)
		}
	}
}

func (p *Pilot) activeReal(from Point, fired int, in Input) bool {
	travel := from != p.Point && (in.Left || in.Right || in.Jump || in.Up || in.Down)
	return travel || p.Hold > 0 || p.work.ticks > 0 || p.Fired != fired || p.Beam != nil || p.Throw != nil
}

func (p *Pilot) fieldReceipt() fieldRecord {
	rec := p.record
	rec.Discoveries = bits.OnesCount16(p.visited)
	rec.Guardian = p.credits.guardian
	c := p.credits
	rec.Objective = c.elite || c.delivered || c.exposed > 0 || c.fallen != 0 || c.site != 0
	return rec
}

type xpLines struct{ Field, Extraction, Contract, Campaign, Guardian int }

func (rep *RunReport) rankXP(stage, introductory bool) int {
	ordinary := rep.Kills - rep.EliteKills - rep.WyrmKills - rep.HunterExcess
	if rep.Guardian {
		ordinary--
	}
	combat := min(combatCap, 5*max(0, ordinary)) + 20*rep.EliteKills + 30*rep.WyrmKills
	line := &xpLines{Field: combat + min(explorationCap, 10*rep.Discoveries)}
	rep.Breakdown = line
	if rep.Outcome != "extracted" {
		line.Field /= 4
		return line.Field
	}
	if rep.Retreat {
		return 0
	}
	line.Extraction, line.Contract = rep.returnXP(introductory)
	if rep.Bonus == 0 {
		line.Contract = 0
	}
	if stage {
		line.Campaign = 100
	}
	if rep.Guardian {
		line.Guardian = 100
	}
	return line.Field + line.Extraction + line.Contract + line.Campaign + line.Guardian
}

func (m *parts) add(other parts) {
	m.Scrap += other.Scrap
	m.Circuits += other.Circuits
	m.Alloy += other.Alloy
}
