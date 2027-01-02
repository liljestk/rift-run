package main

import (
	"testing"
)

func TestOperationsLobbySelectAndSwitch(t *testing.T) {
	prof := Profile{Career: career{
		RealXP:   workshop.Thresholds[29], // Rank 30
		Stations: [stationCount]uint8{3, 3, 3, 3},
	}}
	// Eligible for op_spore_vault (Rank 22, Survey 3) and op_cinder_forge (Rank 30, Survey 3),
	// locked out of op_blackout_spire (Rank 40, Survey 4).
	if !prof.craft(Input{Work: "operation", Target: "op_spore_vault", Request: "op1"}) {
		t.Fatal("expected op_spore_vault selection to succeed")
	}
	if prof.Career.OpID != 1 || prof.Career.OpStage != 0 {
		t.Fatalf("got OpID=%d OpStage=%d, want 1/0", prof.Career.OpID, prof.Career.OpStage)
	}
	if prof.craft(Input{Work: "operation", Target: "op_blackout_spire", Request: "op2"}) {
		t.Fatal("expected locked op_blackout_spire selection to fail")
	}
	// Advance to stage 1, re-selecting same operation preserves stage; switching resets stage.
	prof.Career.OpStage = 1
	if !prof.craft(Input{Work: "operation", Target: "op_spore_vault", Request: "op3"}) {
		t.Fatal("re-selecting current operation should succeed")
	}
	if prof.Career.OpStage != 1 {
		t.Fatalf("re-selecting same operation reset stage to %d", prof.Career.OpStage)
	}
	if !prof.craft(Input{Work: "operation", Target: "op_cinder_forge", Request: "op4"}) {
		t.Fatal("switching to op_cinder_forge should succeed")
	}
	if prof.Career.OpID != 2 || prof.Career.OpStage != 0 {
		t.Fatalf("switching op should set OpID=2 OpStage=0, got %d/%d", prof.Career.OpID, prof.Career.OpStage)
	}
	if !prof.craft(Input{Work: "operation", Target: "", Request: "op5"}) || prof.Career.OpID != 0 {
		t.Fatal("clearing active operation should succeed")
	}
}

func TestOperationsStages1And2WithFailureRetry(t *testing.T) {
	prof := Profile{Career: career{
		RealXP:   workshop.Thresholds[40],
		Stations: [stationCount]uint8{4, 4, 4, 4},
		OpID:     3,
		OpStage:  0,
	}}
	r := regionalRaid(910, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 0}, defaultDistricts)
	if !r.worldM5.opHasTarget {
		t.Fatal("expected operation facility target in blackout_citadel")
	}

	p1 := deploy(Input{Join: true, Real: true, SectorID: "blackout_citadel"}, prof)
	p1.Point = Point{r.worldM5.opFacility.X - 2, r.worldM5.opFacility.Y}
	r.Players["p1"] = &p1
	stepM5Pilot(r, &p1)
	if !p1.pilotM5.opLocated || !p1.pilotM5.opDone || !p1.canExtractLoot() {
		t.Fatal("Stage 1 near facility should locate, complete Stage 1, and permit extraction")
	}
	rep1 := p1.extraction()
	rep1.ActiveTicks = 120
	got1 := prof.apply(reservation{Real: true}, outcome{Report: rep1})
	if prof.Career.OpStage != 1 || got1.OpRewardAmber <= 0 {
		t.Fatalf("Stage 1 settlement failed: stage=%d amber=%d", prof.Career.OpStage, got1.OpRewardAmber)
	}

	// Die on Stage 2 -> must retain Stage 1 for retry.
	prof.apply(reservation{Real: true}, outcome{Report: RunReport{Outcome: "lost", Cause: "scout", Real: true, OpID: 3, OpStage: 1}})
	if prof.Career.OpID != 3 || prof.Career.OpStage != 1 {
		t.Fatalf("failed Stage 2 must retain OpID=3 OpStage=1, got %d/%d", prof.Career.OpID, prof.Career.OpStage)
	}

	p2 := deploy(Input{Join: true, Real: true, SectorID: "blackout_citadel"}, prof)
	p2.Point = Point{r.worldM5.opFacility.X - 1.5, r.worldM5.opFacility.Y}
	p2.input.Use = true
	r.Players["p2"] = &p2
	for range opDisableHoldTicks {
		stepM5Pilot(r, &p2)
	}
	if !p2.pilotM5.opDone {
		t.Fatal("Stage 2 2s Use hold at facility console must complete Stage 2")
	}
	rep2 := p2.extraction()
	rep2.ActiveTicks = 120
	prof.apply(reservation{Real: true}, outcome{Report: rep2})
	if prof.Career.OpStage != 2 {
		t.Fatalf("expected OpStage 2 after Stage 2 extract, got %d", prof.Career.OpStage)
	}
}

func TestOperationsStage3CompletionAndReplay(t *testing.T) {
	prof := Profile{Career: career{
		RealXP:   workshop.Thresholds[40],
		Stations: [stationCount]uint8{4, 4, 4, 4},
		OpID:     3,
		OpStage:  2,
	}}
	r := regionalRaid(911, roomKey{real: true, tier: depths, sectorID: "blackout_citadel", riftRank: 0}, defaultDistricts)
	p3 := deploy(Input{Join: true, Real: true, SectorID: "blackout_citadel"}, prof)
	p3.credits.guardian = true
	p3.Cores = 1
	r.Players["p3"] = &p3
	stepM5Pilot(r, &p3)
	if !p3.pilotM5.opDone {
		t.Fatal("Stage 3 with Guardian credit and Core must complete Stage 3")
	}
	rep3 := p3.extraction()
	rep3.ActiveTicks = 120
	bankBefore := prof.Bank
	got3 := prof.apply(reservation{Real: true}, outcome{Report: rep3})
	if prof.Career.OpStage != 0 || prof.Career.OpClears != 1 || prof.Career.OpDoneMask&(1<<2) == 0 || !got3.OpCompleted {
		t.Fatalf("Stage 3 completion mismatch: stage=%d clears=%d mask=%d completed=%v",
			prof.Career.OpStage, prof.Career.OpClears, prof.Career.OpDoneMask, got3.OpCompleted)
	}
	if prof.Bank <= bankBefore {
		t.Fatal("Stage 3 completion must award Amber payout")
	}
	bankAfter := prof.Bank
	prof.apply(reservation{Real: true}, outcome{Report: rep3})
	if prof.Career.OpClears != 1 || prof.Bank != bankAfter {
		t.Fatalf("replayed Stage 3 receipt double-paid: clears=%d bank=%d vs %d", prof.Career.OpClears, prof.Bank, bankAfter)
	}
}
