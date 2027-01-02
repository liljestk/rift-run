// Deep Frontier (Rift Ranks I-V): validation, eligibility, clock, Surge scaling,
// Guardian aggression/Apex Phase 3 hooks, and replay-safe rank advancement.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

const (
	deepSurgeWarnTicks   = 180 * hz // 3:00 remaining
	deepSurgeBunker1Tick = 135 * hz // 2:15 remaining
	deepSurgeBunker2Tick = 90 * hz  // 1:30 remaining
	deepSurgeFinalTicks  = 60 * hz  // 1:00 remaining
	deepSurgeOvertime    = 60 * hz  // -1:00 overtime cutoff
	earlySurgeShiftTicks = 60 * hz  // Community consequence: 60s earlier warning
	apexVentTicks        = 60
	apexReactorMult      = 2.0
)

func init() {
	hookInitM5Raid = initM5Raid
	hookInitM5Pilot = initM5Pilot
	hookSettleM5 = settleM5
	hookDeepSnapshot = deepSnapshot
	hookGuardianHPMult = guardianHPMult
	hookGuardianLeashBonus = guardianLeashBonus
	hookWardenCool = wardenCoolHook
	hookWardenApexPhase = wardenApexPhase
	hookGuardianExtraDrops = guardianExtraDrops
}

func riftRankDefByNum(rank int) (riftRankDef, bool) {
	if rank < 1 || rank > len(content.Endgame.RiftRanks) {
		return riftRankDef{}, false
	}
	return content.Endgame.RiftRanks[rank-1], true
}

func effectiveRiftRank(c career) int {
	rk := min(maxRiftRank, int(c.RiftRank))
	if rk > 0 {
		return rk
	}
	if c.level() >= 40 || c.ChapterStage >= chapterMissionCount || c.Journal.BossKills >= 1 {
		return 1
	}
	return 0
}

func riftRankUnlocked(c career, rank int, p2p bool) (bool, string) {
	if rank <= 0 {
		return true, ""
	}
	if rank > maxRiftRank {
		return false, "Invalid Rift Rank"
	}
	if p2p {
		return true, ""
	}
	cur := effectiveRiftRank(c)
	if cur == 0 {
		return false, "Reach Rank 40, finish Chapter 4, or slay a Guardian to unlock Deep Frontier"
	}
	if rank > cur {
		return false, fmt.Sprintf("Defeat The Warden and extract its Core/Relic at Rift Rank %d first", rank-1)
	}
	return true, ""
}

func defaultDeepSector(c career) string {
	for _, id := range []string{"blackout_citadel", "cinder_caldera", "fungal_abyss"} {
		if ok, _ := sectorUnlocked(c, id, false); ok {
			return id
		}
	}
	return "fungal_abyss"
}

func deepSectorValid(sectorID string) bool {
	sec, ok := sectorByID(sectorID)
	return ok && sec.HasGuardian
}

func formatForKey(key roomKey) raidFormat {
	if key.real && !key.compact && key.riftRank > 0 {
		f := content.Formats[modeFrontier]
		if !frontierOverridden {
			f.Seconds = deepFrontierSeconds
			f.AdmitSeconds = deepFrontierAdmit
		} else if f.Seconds > deepFrontierSeconds {
			f.Seconds = deepFrontierSeconds
			f.AdmitSeconds = min(f.AdmitSeconds, deepFrontierAdmit)
		}
		return f
	}
	return formatForRule(key.compact, key.real)
}

func (r *Raid) surgePhaseTicks() (warn, b1, b2, final, overtime int) {
	if r.raidM5.riftRank > 0 {
		warn, b1, b2, final, overtime = deepSurgeWarnTicks, deepSurgeBunker1Tick, deepSurgeBunker2Tick, deepSurgeFinalTicks, deepSurgeOvertime
	} else {
		warn, b1, b2, final, overtime = surgeWarningTicks, surgeBunker1Tick, surgeBunker2Tick, surgeFinalTicks, surgeOvertimeTicks
	}
	if r.raidM5.earlySurge {
		warn += earlySurgeShiftTicks
	}
	return
}

func (r *Raid) surgeWaveCadence(finalPhase bool) int {
	base := surgeWaveInterval
	if finalPhase {
		base = surgeFinalWaveInterval
	}
	if def, ok := riftRankDefByNum(r.raidM5.riftRank); ok && def.WaveScale > 0 && def.WaveScale < 1 {
		return max(12*hz, int(math.Round(float64(base)*def.WaveScale)))
	}
	return base
}

func (r *Raid) wardenCoolTicks(base int) int {
	if def, ok := riftRankDefByNum(r.raidM5.riftRank); ok && def.BossCoolScale > 0 && def.BossCoolScale < 1 {
		return max(15, int(math.Round(float64(base)*def.BossCoolScale)))
	}
	return base
}

func wardenCoolHook(r *Raid, base int) int {
	return r.wardenCoolTicks(base)
}

func guardianHPMult(r *Raid) float64 {
	if def, ok := riftRankDefByNum(r.raidM5.riftRank); ok && def.BossHPMult > 1 {
		return def.BossHPMult
	}
	return 1
}

func guardianLeashBonus(r *Raid) float64 {
	if def, ok := riftRankDefByNum(r.raidM5.riftRank); ok && def.BossLeashBonus > 0 {
		return def.BossLeashBonus
	}
	return 0
}

func wardenApexPhase(r *Raid, b *Drone) bool {
	def, ok := riftRankDefByNum(r.raidM5.riftRank)
	if !ok || !def.ApexBoss || b.Kind != warden || b.MaxHP <= 0 || b.HP*4 > b.MaxHP {
		return false
	}
	if b.phase&wardenApexFlag != 0 {
		return false
	}
	b.phase |= wardenApexFlag
	r.wardenBreachPulse(b)
	r.wardenStomp(b)
	r.wardenBarrage(b)
	b.windup = apexVentTicks
	return true
}

func guardianExtraDrops(r *Raid, at Point, rng *rand.Rand) {
	def, ok := riftRankDefByNum(r.raidM5.riftRank)
	if !ok || !def.ApexBoss {
		return
	}
	r.Cores = append(r.Cores, Point{at.X + 2, at.Y - 1})
	relicID := pickApexRelic(r.SectorID, rng)
	if relicID == "" {
		return
	}
	r.worldM2.nextContainerID++
	c := lootContainer{
		ID:    r.worldM2.nextContainerID,
		Kind:  "vault_safe",
		Point: Point{at.X, at.Y},
		Items: []packItem{
			{DefID: relicID, Category: "relic", Qty: 1},
			{DefID: "rift_shards", Category: "material", Qty: 2},
		},
	}
	r.containers = append(r.containers, c)
}

func initM5Pilot(p *Pilot, in Input, c career) {
	if !in.Real || in.Mode == modeVault {
		return
	}
	p.pilotM5.riftRank = in.RiftRank
	if c.OpID > 0 && int(c.OpID) <= len(content.Endgame.Operations) {
		p.pilotM5.opID = c.OpID
		p.pilotM5.opStage = min(c.OpStage, opStageCount-1)
	}
}

func hasDeepAdvanceCargo(rep *RunReport) bool {
	if rep.Cores > 0 {
		return true
	}
	for _, it := range rep.PackLoot {
		if it.Category == "relic" {
			return true
		}
	}
	return false
}

func settleM5(p *Profile, rep *RunReport) {
	if p == nil || rep == nil || !rep.Real || rep.Outcome != "extracted" || rep.Cause == "disconnect" {
		return
	}
	c := &p.Career
	cur := effectiveRiftRank(*c)
	if cur > int(c.RiftRank) {
		c.RiftRank = uint8(cur)
	}
	if rep.RiftRank > 0 && rep.RiftRank < maxRiftRank && cur == rep.RiftRank && rep.Guardian && hasDeepAdvanceCargo(rep) {
		c.RiftRank = uint8(rep.RiftRank + 1)
		rep.RiftUnlocked = int(c.RiftRank)
	}
	settleOperationRun(p, rep)
}

func deepSnapshot(r *Raid) *deepView {
	def, ok := riftRankDefByNum(r.raidM5.riftRank)
	if !ok {
		return nil
	}
	dv := &deepView{
		Rank:          def.Rank,
		Code:          def.Code,
		Name:          def.Name,
		YieldPct:      def.YieldPct,
		RestrictExits: def.RestrictExits,
		ApexBoss:      def.ApexBoss,
	}
	if r.raidM3.anomaly != nil {
		dv.Anomalies = append(dv.Anomalies, *r.raidM3.anomaly)
	}
	if r.raidM5.extraAnomaly != nil {
		dv.Anomalies = append(dv.Anomalies, *r.raidM5.extraAnomaly)
	}
	return dv
}
