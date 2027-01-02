// Staged Rift Surge escalation, exit sealing invariants, and 90s collapse overtime.
package main

import (
	"cmp"
	"slices"
)

const (
	surgeWarningTicks      = 7 * 60 * hz // 7:00 remaining
	surgeBunker1Tick       = 330 * hz    // 5:30 remaining (90s seal countdown from 7:00)
	surgeBunker2Tick       = 210 * hz    // 3:30 remaining
	surgeFinalTicks        = 2 * 60 * hz // 2:00 remaining
	surgeOvertimeTicks     = 90 * hz     // -1:30 overtime cutoff
	surgeWaveInterval      = 45 * hz     // Phase 2 border sweeper/stalker push cadence
	surgeFinalWaveInterval = 30 * hz     // Phase 3 border wave cadence
	surgeChipInterval      = 3 * hz      // exposure chip cadence during overtime
	surgeSurfaceChip       = 4           // HP / 3s exposed surface after 0:00
	surgeDeepChip          = 6           // HP / 3s underground after -0:45
	surgeDeepChipStart     = -45 * hz    // -0:45 overtime
)

func init() {
	hookStepSurge = stepSurge
	hookSurgeSnapshot = surgeSnapshot
}

func (r *Raid) surgeEnabled() bool {
	return r.Real && !r.Compact && len(r.Gates)+len(r.exits) > 0
}

func (r *Raid) endTick() int {
	if r.surgeEnabled() {
		_, _, _, _, ot := r.surgePhaseTicks()
		return -ot
	}
	return 0
}

func (r *Raid) expirePilot(p *Pilot) {
	cause := "timeout"
	if r.surgeEnabled() {
		cause = "collapse"
	}
	r.recordLoss(p, cause)
	r.drop(p)
}

func (r *Raid) surgeStratumLine() float64 {
	if r.SectorID != "" {
		return sectorDeepStratumY
	}
	return deepStratumY
}

func (r *Raid) exitOpenForSurge(g Gate) bool {
	if g.Sealed || g.hidden || r.wet(g.Point) || r.solid(g.X, g.Y) {
		return false
	}
	return g.Kind == emergencyLift || g.Wait == 0
}

func (r *Raid) openExitCount() int {
	n := 0
	for _, group := range [][]Gate{r.Gates, r.exits} {
		for _, g := range group {
			if r.exitOpenForSurge(g) {
				n++
			}
		}
	}
	return n
}

func (r *Raid) surgeBlocksRecovery() bool {
	if !r.surgeEnabled() || !r.surge.initialized || r.openExitCount() < 2 {
		return false
	}
	for _, g := range r.Gates {
		if g.Sealed {
			return true
		}
	}
	return false
}

func sealSeconds(g Gate, ticks int) int {
	if g.Sealed || g.sealTick <= 0 || ticks <= g.sealTick {
		return 0
	}
	return (ticks - g.sealTick + hz - 1) / hz
}

func (r *Raid) wireGates() []Gate {
	gates := r.knownExits()
	if !r.surgeEnabled() {
		return gates
	}
	for i := range gates {
		gates[i].SealSec = sealSeconds(gates[i], r.Ticks)
	}
	return gates
}

func stepSurge(r *Raid) {
	if !r.surgeEnabled() {
		return
	}
	warn, _, _, final, _ := r.surgePhaseTicks()
	if r.Ticks > warn {
		r.surge.phase = 1
		return
	}
	if !r.surge.initialized {
		r.initSurge()
	}
	if r.Ticks > final {
		r.stepSurgeWarning()
		return
	}
	r.stepSurgeCollapse()
}

func (r *Raid) initSurge() {
	r.surge.initialized = true
	r.surge.nextWave = r.Ticks
	r.surge.nextChip = 0
	r.pickSealingBunkers()
	r.pickFinalExits()
	if r.weather.Condition == "normal" {
		r.weather.Condition = "blizzard"
	}
}

func (r *Raid) pickSealingBunkers() {
	var idxs []int
	for i, g := range r.Gates {
		if g.Kind == "" && !g.Sealed {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) == 0 {
		return
	}
	slices.SortFunc(idxs, func(a, b int) int {
		return cmp.Compare(r.Gates[a].X, r.Gates[b].X)
	})
	outer := []int{idxs[0]}
	if len(idxs) > 1 {
		outer = append(outer, idxs[len(idxs)-1])
	}
	open := r.openExitCount()
	_, b1, b2, _, _ := r.surgePhaseTicks()
	ticks := [2]int{b1, b2}
	for i, gi := range outer {
		if open-len(r.surge.sealingIDs) <= 2 {
			break
		}
		r.Gates[gi].sealTick = ticks[i]
		r.surge.sealingIDs = append(r.surge.sealingIDs, r.Gates[gi].ID)
	}
}

func (r *Raid) pickFinalExits() {
	line := r.surgeStratumLine()
	all := make([]Gate, 0, len(r.Gates)+len(r.exits))
	all = append(all, r.Gates...)
	all = append(all, r.exits...)
	target := min(2, len(all))
	sealing := make(map[int]bool, len(r.surge.sealingIDs))
	for _, id := range r.surge.sealingIDs {
		sealing[id] = true
	}
	r.pickPreferredFinals(all, sealing, line)
	r.appendFallbackFinals(all, sealing, target)
}

func (r *Raid) pickPreferredFinals(all []Gate, sealing map[int]bool, line float64) {
	surfID, deepID := 0, 0
	for _, g := range all {
		if g.Sealed || sealing[g.ID] || g.Kind != emergencyLift {
			continue
		}
		if g.ID >= deepLiftBaseID || g.Y >= line {
			if deepID == 0 {
				deepID = g.ID
			}
		} else if surfID == 0 {
			surfID = g.ID
		}
	}
	if surfID != 0 {
		r.surge.finalIDs = append(r.surge.finalIDs, surfID)
	}
	if deepID != 0 {
		r.surge.finalIDs = append(r.surge.finalIDs, deepID)
	}
}

func (r *Raid) appendFallbackFinals(all []Gate, sealing map[int]bool, target int) {
	add := func(match func(Gate) bool) {
		for _, g := range all {
			if len(r.surge.finalIDs) >= target {
				return
			}
			if g.Sealed || slices.Contains(r.surge.finalIDs, g.ID) || !match(g) {
				continue
			}
			r.surge.finalIDs = append(r.surge.finalIDs, g.ID)
		}
	}
	add(func(g Gate) bool { return !sealing[g.ID] && !g.hidden && g.Kind != maintenanceExit })
	add(func(g Gate) bool { return !sealing[g.ID] })
	add(func(Gate) bool { return true })
}

func (r *Raid) stepSurgeWarning() {
	r.surge.phase = 2
	r.applyScheduledSeals()
	if r.Ticks <= r.surge.nextWave {
		r.spawnSurgeWave()
		r.surge.nextWave = r.Ticks - r.surgeWaveCadence(false)
	}
}

func (r *Raid) applyScheduledSeals() {
	for _, group := range [][]Gate{r.Gates, r.exits} {
		for i := range group {
			g := &group[i]
			if g.Sealed || g.sealTick <= 0 || r.Ticks > g.sealTick {
				continue
			}
			if r.openExitCount() > 2 {
				g.Sealed = true
				g.sealTick = 0
			}
		}
	}
}

func (r *Raid) stepSurgeCollapse() {
	r.surge.phase = 3
	r.enforceFinalExits()
	if r.Ticks <= r.surge.nextWave {
		r.spawnSurgeWave()
		r.surge.nextWave = r.Ticks - r.surgeWaveCadence(true)
	}
	if r.Ticks <= 0 && r.Ticks <= r.surge.nextChip {
		r.applyOvertimeChip()
		r.surge.nextChip = r.Ticks - surgeChipInterval
	}
}

func (r *Raid) enforceFinalExits() {
	for _, group := range [][]Gate{r.Gates, r.exits} {
		for i := range group {
			r.enforceOneFinalExit(&group[i])
		}
	}
}

func (r *Raid) enforceOneFinalExit(g *Gate) {
	if slices.Contains(r.surge.finalIDs, g.ID) {
		if g.Kind == emergencyLift && !g.Sealed {
			g.Wait = 0
		} else if g.Kind == maintenanceExit && !g.Sealed {
			g.hidden = false
		}
		return
	}
	if !g.Sealed && (r.openExitCount() > 2 || g.hidden || (g.Kind == maintenanceExit && g.Wait < 0)) {
		g.Sealed = true
		g.sealTick = 0
	}
}

func surgeSnapshot(r *Raid) *surgeView {
	if !r.surgeEnabled() || r.surge.phase < 2 {
		return nil
	}
	if r.surge.phase == 2 {
		return &surgeView{
			Phase:   2,
			Label:   "RIFT SURGE — OUTER BUNKERS SEALING",
			Sealing: slices.Clone(r.surge.sealingIDs),
			Final:   slices.Clone(r.surge.finalIDs),
		}
	}
	label, overtime := "FINAL EVAC — 2 EXITS OPEN", 0
	if r.Ticks <= 0 {
		_, _, _, _, ot := r.surgePhaseTicks()
		label, overtime = "FINAL EVAC — COLLAPSE OVERTIME", max(0, (ot+r.Ticks+hz-1)/hz)
	}
	return &surgeView{
		Phase:       3,
		Label:       label,
		OvertimeSec: overtime,
		Final:       slices.Clone(r.surge.finalIDs),
	}
}
