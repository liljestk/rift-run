package main

import (
	"testing"
)

func TestDeepFrontierCatalogAndEligibility(t *testing.T) {
	if len(content.Endgame.RiftRanks) != maxRiftRank {
		t.Fatalf("expected %d rift ranks, got %d", maxRiftRank, len(content.Endgame.RiftRanks))
	}
	if len(content.Endgame.Operations) != 3 || len(content.Endgame.Projects) != 3 {
		t.Fatalf("expected 3 operations and 3 projects, got %d and %d",
			len(content.Endgame.Operations), len(content.Endgame.Projects))
	}
	var rookie career
	if unlocked := effectiveRiftRank(rookie); unlocked != 0 {
		t.Fatalf("fresh rookie should have RiftRank 0, got %d", unlocked)
	}
	if ok, _ := riftRankUnlocked(rookie, 1, false); ok {
		t.Fatal("fresh rookie should not unlock Rift Rank I online")
	}
	if ok, _ := riftRankUnlocked(rookie, 5, true); !ok {
		t.Fatal("offline P2P should unlock Rift Rank V in sandbox")
	}
	vet := career{RealXP: workshop.Thresholds[39]}
	if unlocked := effectiveRiftRank(vet); unlocked != 1 {
		t.Fatalf("rank 40 pilot should auto-open Rift Rank I, got %d", unlocked)
	}
	if ok, _ := riftRankUnlocked(vet, 1, false); !ok {
		t.Fatal("rank 40 pilot should be allowed into Rift Rank I")
	}
	if ok, _ := riftRankUnlocked(vet, 2, false); ok {
		t.Fatal("rank 40 pilot without Rift I kill should be locked out of Rift Rank II")
	}
	slayer := career{Journal: journalRecord{BossKills: 1}}
	if effectiveRiftRank(slayer) != 1 {
		t.Fatal("pilot with guardian kill should auto-open Rift Rank I")
	}
}

func TestDeepFrontierRoomSeparationAndClock(t *testing.T) {
	pool := newRooms(701)
	vet := Profile{Career: career{
		RealXP: workshop.Thresholds[44], RiftRank: 3,
		Stations: [stationCount]uint8{4, 4, 4, 4},
	}}
	inStd := Input{Join: true, Real: true, SectorID: "blackout_citadel"}
	inR1 := Input{Join: true, Real: true, SectorID: "blackout_citadel", RiftRank: 1}
	inR2 := Input{Join: true, Real: true, SectorID: "blackout_citadel", RiftRank: 2}

	pStd := deploy(inStd, vet)
	pR1 := deploy(inR1, vet)
	pR2 := deploy(inR2, vet)
	pool.join("std", &pStd, inStd)
	pool.join("r1", &pR1, inR1)
	pool.join("r2", &pR2, inR2)

	rStd, r1, r2 := pool.locate("std"), pool.locate("r1"), pool.locate("r2")
	if rStd == r1 || r1 == r2 || rStd == r2 {
		t.Fatal("standard, Rift I, and Rift II pilots must be separated into distinct rooms")
	}
	if r1.Ticks != deepFrontierSeconds*hz {
		t.Fatalf("Deep Frontier raid clock = %d ticks, want %d (8 min)", r1.Ticks, deepFrontierSeconds*hz)
	}
	pR1b := deploy(inR1, vet)
	pool.join("r1b", &pR1b, inR1)
	if pool.locate("r1b") != r1 {
		t.Fatal("second pilot at same Rift Rank and Sector should join existing room")
	}
}

func TestDeepFrontierRanks1to3(t *testing.T) {
	r1 := regionalRaid(801, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 1}, defaultDistricts)
	r2 := regionalRaid(801, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 2}, defaultDistricts)
	r3 := regionalRaid(801, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 3}, defaultDistricts)

	if elites := countEliteDrones(r1); elites < 3 {
		t.Fatalf("Rift I expected >= 3 elite patrols, got %d", elites)
	}
	w1, w2 := findWarden(r1), findWarden(r2)
	if w1 == nil || w2 == nil || w2.MaxHP <= w1.MaxHP {
		t.Fatalf("Rift II Warden HP should exceed Rift I (w1=%v w2=%v)", w1 != nil, w2 != nil)
	}
	if r2.wardenCoolTicks(45) >= 45 {
		t.Fatalf("Rift II Warden cooldown should be faster than 45, got %d", r2.wardenCoolTicks(45))
	}
	if r3.raidM3.anomaly == nil || r3.raidM5.extraAnomaly == nil || r3.raidM3.anomaly.ID == r3.raidM5.extraAnomaly.ID {
		t.Fatal("Rift III must activate two distinct simultaneous environmental modifiers")
	}
}

func TestDeepFrontierRanks4to5(t *testing.T) {
	r1 := regionalRaid(801, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 1}, defaultDistricts)
	r4 := regionalRaid(801, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 4}, defaultDistricts)
	r5 := regionalRaid(801, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 5}, defaultDistricts)

	if countSealedGates(r4) == 0 || r4.openExitCount() < 2 {
		t.Fatalf("Rift IV must pre-seal outer bunkers while keeping >= 2 open exits (sealed=%d open=%d)",
			countSealedGates(r4), r4.openExitCount())
	}
	if r4.surgeWaveCadence(false) >= r1.surgeWaveCadence(false) {
		t.Fatal("Rift IV should accelerate Surge reinforcement wave cadence")
	}
	w5 := findWarden(r5)
	if w5 == nil || countRelicContainers(r5) <= countRelicContainers(r1) {
		t.Fatal("Rift V expected Warden and extra Relic vault containers")
	}
	w5.HP = w5.MaxHP / 5
	w5.State, w5.windup, w5.burst, w5.cool = "patrol", 0, 0, 0
	r5.Players["solo"] = &Pilot{Point: Point{w5.X + 10, w5.Y}, Status: "live", HP: 100}
	r5.stepWarden(w5)
	if w5.phase&wardenApexFlag == 0 {
		t.Fatal("Rift V Warden below 25% HP must enter Apex Phase 3")
	}
	beforeCont := len(r5.containers)
	r5.bossWreckKind(w5.Point, warden)
	if len(r5.containers) <= beforeCont {
		t.Fatal("Rift V Warden wreckage should drop an Apex Relic cache container")
	}
}

func countEliteDrones(r *Raid) int {
	n := 0
	for _, d := range r.Drones {
		if d.Elite != "" {
			n++
		}
	}
	return n
}

func countSealedGates(r *Raid) int {
	n := 0
	for _, g := range r.Gates {
		if g.Sealed {
			n++
		}
	}
	return n
}

func TestDeepFrontierRankAdvancementAndReplaySafety(t *testing.T) {
	prof := Profile{Career: career{
		RealXP: workshop.Thresholds[40], RiftRank: 1,
		Stations: [stationCount]uint8{4, 4, 4, 4},
	}}
	// Guardian kill + Core extraction at Rift I advances to Rift II.
	rep := RunReport{
		Outcome: "extracted", Real: true, SectorID: "blackout_citadel",
		RiftRank: 1, Cores: 1, fieldRecord: fieldRecord{Guardian: true, ActiveTicks: 100},
	}
	res := outcome{Report: rep}
	got := prof.apply(reservation{Real: true}, res)
	if prof.Career.RiftRank != 2 || got.RiftUnlocked != 2 {
		t.Fatalf("expected RiftRank 2 after Rift I Guardian+Core extract, got rank=%d unlocked=%d",
			prof.Career.RiftRank, got.RiftUnlocked)
	}
	// Replaying the exact same Rift I report must NOT advance to Rift III.
	gotReplay := prof.apply(reservation{Real: true}, res)
	if prof.Career.RiftRank != 2 || gotReplay.RiftUnlocked != 0 {
		t.Fatalf("replayed Rift I settlement must not double-advance, got rank=%d unlocked=%d",
			prof.Career.RiftRank, gotReplay.RiftUnlocked)
	}
	// Extracting without Guardian kill or required cargo must NOT advance.
	noCargo := outcome{Report: RunReport{
		Outcome: "extracted", Real: true, SectorID: "blackout_citadel",
		RiftRank: 2, Cores: 0, fieldRecord: fieldRecord{Guardian: true, ActiveTicks: 100},
	}}
	prof.apply(reservation{Real: true}, noCargo)
	if prof.Career.RiftRank != 2 {
		t.Fatalf("extracting without required Core/Apex Relic cargo must not unlock Rift III, got %d", prof.Career.RiftRank)
	}
}

func findWarden(r *Raid) *Drone {
	for i := range r.Drones {
		if r.Drones[i].Kind == warden {
			return &r.Drones[i]
		}
	}
	return nil
}

func countRelicContainers(r *Raid) int {
	n := 0
	for _, c := range r.containers {
		for _, it := range c.Items {
			if it.Category == "relic" {
				n++
				break
			}
		}
	}
	return n
}
