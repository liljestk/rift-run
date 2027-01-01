// 24-mission chapter tracker, visited sector settlement, and 8 Codex milestones.
package main

import "math/bits"

type codexMilestone struct {
	Index       int
	Name        string
	Detail      string
	RewardAmber int
	RewardXP    int
	met         func(career) bool
}

var codexMilestones = []codexMilestone{
	{0, "Trailblazer", "Extract from 3 distinct Sectors", 20, 150, func(c career) bool {
		return bits.OnesCount16(c.SectorsVisited) >= 3
	}},
	{1, "Cartographer", "Extract from all 7 Sectors", 60, 500, func(c career) bool {
		return bits.OnesCount16(c.SectorsVisited) >= expectedSectorCount
	}},
	{2, "Curator", "Recover 3 distinct Sector Relics", 25, 200, func(c career) bool {
		return bits.OnesCount32(c.RelicMask) >= 3
	}},
	{3, "Archivist", "Recover 7 distinct Sector Relics", 55, 450, func(c career) bool {
		return bits.OnesCount32(c.RelicMask) >= 7
	}},
	{4, "Apex Collector", "Recover all 14 Sector Relics", 120, 1000, func(c career) bool {
		return bits.OnesCount32(c.RelicMask) >= len(relicOrder)
	}},
	{5, "Cryptographer", "Decode 3 Schematics at the Research Lab", 30, 250, func(c career) bool {
		return bits.OnesCount32(c.DecodedMask) >= 3
	}},
	{6, "Deep Survey", "Complete Chapter 2 (12 chapter missions)", 50, 400, func(c career) bool {
		return c.ChapterStage >= 12
	}},
	{7, "Citadel Master", "Complete Chapter 4 (24 chapter missions)", 150, 1200, func(c career) bool {
		return c.ChapterStage >= chapterMissionCount
	}},
}

func init() {
	hookStepChapter = stepChapter
	hookSettleM3 = settleM3
}

func stepChapter(r *Raid, p *Pilot) {
	if r == nil || p == nil || !r.Real || r.SectorID == "" || p.permit == nil {
		return
	}
	p.pilotM3.sectorID = r.SectorID
	if p.Y >= float64(stratum3Y) {
		p.pilotM3.deepVisited = true
	}
	stage := p.pilotM3.chapterStage
	if p.pilotM3.chapterDone || stage < 0 || stage >= len(content.Chapters.Entries) {
		return
	}
	m := content.Chapters.Entries[stage]
	if r.SectorID == m.SectorID && chapterObjectiveMet(p, m) {
		p.pilotM3.chapterDone = true
	}
}

func chapterObjectiveMet(p *Pilot, m chapterMission) bool {
	switch m.Objective {
	case "loot_weapon":
		return max(p.Finds, countLootedWeapons(p)) >= m.Target
	case "loot_armor":
		return countLootedArmor(p) >= m.Target
	case "collect_amber":
		return p.Cargo >= m.Target
	case "kill_enemies":
		return p.Kills >= m.Target
	case "visit_site":
		return bits.OnesCount16(p.credits.site) >= m.Target
	case "extract_core":
		return p.Cores >= m.Target
	case "survive_deep":
		return p.pilotM3.deepVisited
	case "kill_boss":
		return flag(p.credits.guardian) >= m.Target
	case "extract_sector":
		return true
	}
	return false
}

func countLootedWeapons(p *Pilot) int {
	n := 0
	for _, it := range p.pilotM2.pack.Items {
		if it.ToolID > 0 && it.ref.Source != "checkout" {
			n++
		}
	}
	if p.copies == nil {
		return n
	}
	for i := range p.Bag {
		if i < len(p.copies.weapons) && p.copies.weapons[i].Token != "" && p.copies.weapons[i].Source != "checkout" {
			n++
		}
	}
	return n
}

func countLootedArmor(p *Pilot) int {
	n := len(p.PackedArmor)
	for _, it := range p.pilotM2.pack.Items {
		if it.ArmorID > 0 && it.ref.Source != "checkout" {
			n++
		}
	}
	if p.copies == nil {
		return n
	}
	for slot, id := range p.Armor {
		if id > 0 && p.copies.armor[slot].Token != "" && p.copies.armor[slot].Source != "checkout" {
			n++
		}
	}
	return n
}

func settleM3(prof *Profile, rep *RunReport) {
	if prof == nil || rep == nil || rep.Outcome != "extracted" || rep.Cause == "disconnect" {
		return
	}
	if idx := sectorIndexByID(rep.SectorID); idx >= 0 {
		prof.Career.SectorsVisited |= 1 << uint(idx)
	}
	stage := int(prof.Career.ChapterStage)
	if !rep.ChapterDone || rep.ChapterStage != stage || stage >= len(content.Chapters.Entries) {
		return
	}
	m := content.Chapters.Entries[stage]
	prof.Career.ChapterStage++
	creditAmber(prof, m.RewardAmber)
	addCappedRealXP(&prof.Career, m.RewardXP)
}

func sectorIndexByID(id string) int {
	if id == "" {
		return -1
	}
	for i, sec := range content.Sectors.Entries {
		if sec.ID == id {
			return i
		}
	}
	return -1
}

func parseCodexIndex(target string) int {
	if len(target) != 1 || target[0] < '0' || target[0] >= '0'+byte(len(codexMilestones)) {
		return -1
	}
	return int(target[0] - '0')
}

func claimCodexMilestone(p *Profile, idx int) bool {
	if p == nil || idx < 0 || idx >= len(codexMilestones) {
		return false
	}
	bit := uint32(1) << uint(idx)
	if p.Career.CodexClaims&bit != 0 || !codexMilestones[idx].met(p.Career) {
		return false
	}
	p.Career.CodexClaims |= bit
	creditAmber(p, codexMilestones[idx].RewardAmber)
	addCappedRealXP(&p.Career, codexMilestones[idx].RewardXP)
	return true
}

func addCappedRealXP(c *career, amount int) {
	if amount <= 0 {
		return
	}
	c.RealXP = min(workshop.Thresholds[maxLevel-1], c.RealXP+amount)
}
