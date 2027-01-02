// Real rank and inventory settle from the same frozen outcome. Only the
// hub's receipt can grant these rewards. Previewing a run has no side effects.
package main

import "math"

const (
	introClears    = 2
	fullExitXP     = 20
	fullContractXP = 40
	exploreXP      = 10
	coreXP         = 4
	recoveryXP     = 1
	multiCoreAmber = 6
)

func multiCoreBounty(cores int) int {
	return multiCoreAmber * max(0, cores-1)
}

// Each pair gives extraction and contract XP, respectively. Only the best
// route counts. Working a console with a Core keeps its credit after a new pickup.
func (rep RunReport) returnXP(introductory bool) (int, int) {
	switch {
	case introductory && rep.Bonus > 0, rep.Guardian, rep.Jammed:
		return fullExitXP, fullContractXP
	case rep.Objective, rep.DeepCache, rep.EliteKills > 0, rep.WyrmKills > 0, rep.Kills >= 3, rep.Discoveries > 0, rep.Cores >= 2, rep.HunterKill:
		return exploreXP, exploreXP
	case rep.Cores > 0:
		return coreXP, coreXP
	default:
		return recoveryXP, recoveryXP
	}
}

func (rep RunReport) fieldGain() bool {
	return rep.Bonus > 0 || rep.SecondBonus > 0 || rep.Amber > 0 || rep.Cores > 0 || rep.Parts != (parts{}) ||
		rep.Kills > 0 || rep.Discoveries > 0 || rep.Guardian || rep.Objective || rep.DeepCache || rep.HunterKill
}

func newEquipment(moves []itemMove) bool {
	for _, move := range moves {
		if move.Action == "banked" && move.Source != "checkout" {
			return true
		}
	}
	return false
}

func isOpStageCleared(rep *RunReport, c career) bool {
	return rep.OpDone && rep.OpID > 0 && rep.OpID == c.OpID && rep.OpStage == c.OpStage
}

func (p *Profile) scoreReal(rep *RunReport, mission string, index int, done bool, moves []itemMove) {
	stage := done && index == p.Campaign && index < len(campaign)
	chapter := rep.ChapterDone && rep.ChapterStage == int(p.Career.ChapterStage) && rep.ChapterStage < len(content.Chapters.Entries)
	rep.StartLevel = p.Career.level()
	rep.Retreat = rep.Outcome == "extracted" && !stage && !chapter && !isOpStageCleared(rep, p.Career) && !rep.fieldGain() && !newEquipment(moves)
	intro := p.missionCount(mission) < introClears
	xp := rep.rankXP(stage, intro)
	if rep.Outcome == "extracted" && !rep.Retreat && rep.CoopExtract {
		exitXP, _ := rep.returnXP(intro)
		rep.CoopXPBonus = max(1, int(math.Round(float64(exitXP)*0.25)))
		xp += rep.CoopXPBonus
	}
	rep.XP = max(0, min(xp, workshop.Thresholds[maxLevel-1]-p.Career.RealXP))
}

type returnQuote struct {
	XP      int
	Retreat bool `json:",omitempty"`
}

func (p *Profile) preview(pilot *Pilot) *returnQuote {
	if pilot.permit == nil || pilot.copies == nil || pilot.Status != "live" || !pilot.canExtractLoot() {
		return nil
	}
	rep := pilot.extraction()
	var moves []itemMove
	if !rep.fieldGain() {
		moves = pilot.transfers()
	}
	p.scoreReal(&rep, contracts[pilot.Mission].ID, pilot.Stage, pilot.StageDone, moves)
	return &returnQuote{rep.XP, rep.Retreat}
}

type routeRates struct {
	Clears, Full, Explore, Core, Recovery int
}

func rates() routeRates {
	return routeRates{introClears, fullExitXP + fullContractXP, 2 * exploreXP, 2 * coreXP, 2 * recoveryXP}
}
