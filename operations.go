// Three-Stage Operations: lobby selection, in-raid stage tracking, independent settlement,
// failure retry preservation, and replay idempotency.
package main

const (
	opLocateRadius     = 10.5
	opScanLocateRadius = 26.0
	opConsoleRadius    = 5.0
	opDisableHoldTicks = 2 * hz // 2s Use hold to disable facility defenses
	opStaggerRadius    = 24.0
)

func init() {
	hookStepM5Pilot = stepM5Pilot
	hookApplyM5Work = applyM5Work
	hookOpSnapshot = opSnapshot
}

func operationByNum(num int) (operationDef, bool) {
	if num < 1 || num > len(content.Endgame.Operations) {
		return operationDef{}, false
	}
	return content.Endgame.Operations[num-1], true
}

func operationIndexByID(id string) int {
	for i, op := range content.Endgame.Operations {
		if op.ID == id {
			return i + 1
		}
	}
	return 0
}

func operationBySector(sectorID string) (operationDef, bool) {
	for _, op := range content.Endgame.Operations {
		if op.SectorID == sectorID {
			return op, true
		}
	}
	return operationDef{}, false
}

func validM5Work(in Input) bool {
	if in.Work == "operation" {
		return in.Target == "" || operationIndexByID(in.Target) > 0
	}
	if in.Work == "claim_project" {
		return validClaimProjectTarget(in.Target)
	}
	return false
}

func applyM5Work(p *Profile, in Input) bool {
	if in.Work != "operation" {
		return false
	}
	c := &p.Career
	if in.Target == "" {
		c.OpID = 0
		c.OpStage = 0
		return true
	}
	idx := operationIndexByID(in.Target)
	op, ok := operationByNum(idx)
	if !ok || c.level() < op.MinRank || c.stationLv(stationSurvey) < op.MinSurveyLv {
		return false
	}
	if c.OpID == uint8(idx) {
		return true
	}
	c.OpID = uint8(idx)
	c.OpStage = 0
	return true
}

func stepM5Pilot(r *Raid, p *Pilot) {
	if r == nil || p == nil || !r.Real || r.Compact || p.Status != "live" || p.pilotM5.opID == 0 {
		return
	}
	op, ok := operationByNum(int(p.pilotM5.opID))
	if !ok || op.SectorID != r.SectorID || p.pilotM5.opDone {
		p.pilotM5.opHoldTick = 0
		return
	}
	switch p.pilotM5.opStage {
	case 0:
		stepOpStageLocate(r, p)
	case 1:
		stepOpStageDisable(r, p)
	case 2:
		stepOpStageGuardian(p)
	}
}

func stepOpStageLocate(r *Raid, p *Pilot) {
	if !r.worldM5.opHasTarget {
		return
	}
	dist := p.distance(r.worldM5.opFacility)
	scanned := p.scanUntil > 0 && dist <= opScanLocateRadius
	seen := dist <= opLocateRadius && r.clearLine(p.Point, r.worldM5.opFacility)
	if scanned || seen {
		p.pilotM5.opLocated = true
		p.pilotM5.opDone = true
	}
}

func stepOpStageDisable(r *Raid, p *Pilot) {
	p.pilotM5.opLocated = true
	if !r.worldM5.opHasTarget || p.pilotM4.downedTicks > 0 || r.extracting(p) {
		p.pilotM5.opHoldTick = 0
		return
	}
	inRange := p.distance(r.worldM5.opFacility) <= opConsoleRadius && r.clearLine(p.Point, r.worldM5.opFacility)
	if !p.input.Use || !inRange {
		p.pilotM5.opHoldTick = 0
		return
	}
	p.pilotM5.opHoldTick++
	if p.pilotM5.opHoldTick < opDisableHoldTicks {
		return
	}
	p.pilotM5.opHoldTick = opDisableHoldTicks
	p.pilotM5.opDone = true
	r.raidM5.opDefended = true
	staggerOpGuards(r)
}

func staggerOpGuards(r *Raid) {
	for i := range r.Drones {
		d := &r.Drones[i]
		if !isGuardian(d.Kind) && d.distance(r.worldM5.opFacility) <= opStaggerRadius {
			d.cool = max(d.cool, 3*hz)
			d.State = "recover"
		}
	}
}

func stepOpStageGuardian(p *Pilot) {
	if !p.credits.guardian {
		return
	}
	if p.Cores > 0 || p.Cargo > 0 || pilotCarriesRelic(p) {
		p.pilotM5.opDone = true
	}
}

func pilotCarriesRelic(p *Pilot) bool {
	for _, it := range p.pilotM2.pack.Items {
		if it.Category == "relic" {
			return true
		}
	}
	return false
}

func settleOperationRun(p *Profile, rep *RunReport) {
	if !rep.OpDone || rep.OpID == 0 {
		return
	}
	c := &p.Career
	if c.OpID != rep.OpID || c.OpStage != rep.OpStage || int(rep.OpStage) >= opStageCount {
		return
	}
	op, ok := operationByNum(int(rep.OpID))
	if !ok {
		return
	}
	rew := op.StageRewards[rep.OpStage]
	p.Bank += rew.Amber
	p.Earned += rew.Amber
	c.RealXP = min(workshop.Thresholds[maxLevel-1], c.RealXP+rew.XP)
	c.Cores += rew.Cores
	if rew.Alloy > 0 {
		c.MatBank[matIndex("abyssal_alloy")] += rew.Alloy
	}
	if rew.Shards > 0 {
		c.MatBank[matIndex("rift_shards")] += rew.Shards
	}
	rep.OpRewardAmber = rew.Amber
	rep.OpRewardXP = rew.XP
	if int(rep.OpStage)+1 < opStageCount {
		c.OpStage++
		return
	}
	c.OpStage = 0
	c.OpClears++
	c.OpDoneMask |= 1 << (rep.OpID - 1)
	rep.OpCompleted = true
}

func opSnapshot(r *Raid, p *Pilot) *operationView {
	if r == nil || p == nil || !r.Real || r.Compact || p.pilotM5.opID == 0 {
		return nil
	}
	op, ok := operationByNum(int(p.pilotM5.opID))
	if !ok {
		return nil
	}
	stage := min(int(p.pilotM5.opStage), opStageCount-1)
	ov := &operationView{
		OpID:         int(p.pilotM5.opID),
		ID:           op.ID,
		Name:         op.Name,
		SectorID:     op.SectorID,
		Stage:        stage,
		StageGoal:    op.Stages[stage],
		Done:         p.pilotM5.opDone,
		Located:      p.pilotM5.opLocated || stage >= 1,
		SectorActive: op.SectorID == r.SectorID,
	}
	if stage == 1 && p.pilotM5.opHoldTick > 0 {
		ov.HoldPct = min(100, (p.pilotM5.opHoldTick*100)/opDisableHoldTicks)
	}
	if ov.SectorActive {
		populateOpTarget(r, ov, stage)
	}
	return ov
}

func populateOpTarget(r *Raid, ov *operationView, stage int) {
	if stage < 2 && r.worldM5.opHasTarget {
		pt := r.worldM5.opFacility
		ov.Target = &pt
		if stage == 0 {
			ov.TargetLabel = "SIGNAL"
		} else {
			ov.TargetLabel = "DEFENSE CONSOLE [E]"
		}
		return
	}
	if stage == 2 {
		for i := range r.Drones {
			if isGuardian(r.Drones[i].Kind) {
				pt := r.Drones[i].Point
				ov.Target = &pt
				ov.TargetLabel = "THE WARDEN"
				return
			}
		}
	}
}
