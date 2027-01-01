// Tests for delayed 40-tile Bounty Zone pings and Standing-tiered contract locks/rewards.
package main

import (
	"math"
	"testing"
)

func TestBountyZone(t *testing.T) {
	t.Run("PulseOffsetAndPrune", testBountyPulseOffsetAndPrune)
	t.Run("CountdownZeroAndBorderClamp", testBountyCountdownAndBorders)
	t.Run("ModeExemption", testBountyModeExemption)
}

func assertBountyDist(t *testing.T, got bountyZoneView, target Point, lo, hi float64) {
	t.Helper()
	d := math.Hypot(got.X-target.X, got.Y-target.Y)
	if d < lo || d > hi {
		t.Fatalf("bounty offset=%.2f want [%.1f, %.1f]", d, lo, hi)
	}
}

func testBountyPulseOffsetAndPrune(t *testing.T) {
	r := m4SectorRaid(15000)
	r.Seed, r.W, r.H = 777, 4480, 1200
	pm, pr := standingTestProfile(-80, 0), standingTestProfile(-79, 0)
	marked := standingTestPilot(&pm, Point{500, 400})
	marked.Name = "Outlaw"
	r.Players["m"], r.Players["r"] = marked, standingTestPilot(&pr, Point{520, 400})

	hookStepM4World(r)
	zones := hookVisibleBounties(r)
	if len(zones) != 1 || zones[0].TargetID != "m" || zones[0].Name != "Outlaw" {
		t.Fatalf("unexpected bounty zone: %+v", zones)
	}
	if zones[0].Radius != 40.0 || zones[0].Sec != 45 {
		t.Fatalf("unexpected radius/sec: %+v", zones[0])
	}
	assertBountyDist(t, zones[0], marked.Point, 8.0, 16.01)
	first := zones[0]

	marked.Point = Point{600, 420}
	r.Ticks -= 10 * hz
	hookStepM4World(r)
	mid := hookVisibleBounties(r)
	if len(mid) != 1 || mid[0].X != first.X || mid[0].Y != first.Y || mid[0].Sec != 35 {
		t.Fatalf("mid-pulse bounty mutated: %+v vs %+v", mid, first)
	}

	r.Ticks -= 35 * hz
	hookStepM4World(r)
	next := hookVisibleBounties(r)
	if len(next) != 1 || next[0].Sec != 45 || (next[0].X == first.X && next[0].Y == first.Y) {
		t.Fatalf("next pulse failed to update: %+v", next)
	}
	assertBountyDist(t, next[0], marked.Point, 8.0, 16.01)

	marked.Status = "extracted"
	hookStepM4World(r)
	if len(hookVisibleBounties(r)) != 0 {
		t.Fatal("extracted target bounty zone was not pruned")
	}
}

func testBountyCountdownAndBorders(t *testing.T) {
	for _, start := range []int{15000, 0, -100} {
		r := m4SectorRaid(start)
		r.Seed, r.W, r.H = 42, 4480, 1200
		pm := standingTestProfile(-95, 0)
		marked := standingTestPilot(&pm, Point{2, 2})
		r.Players["m"] = marked
		hookStepM4World(r)
		z := hookVisibleBounties(r)[0]
		if z.X < 40 || z.X > float64(r.W)-40 || z.Y < 40 || z.Y > float64(r.H)-40 {
			t.Fatalf("start=%d: zone center out of clamp bounds: (%.1f, %.1f)", start, z.X, z.Y)
		}
		r.Ticks -= 45 * hz
		marked.Point = Point{4478, 1198}
		hookStepM4World(r)
		z2 := hookVisibleBounties(r)[0]
		if z2.X < 40 || z2.X > float64(r.W)-40 || z2.Y < 40 || z2.Y > float64(r.H)-40 {
			t.Fatalf("start=%d: far-corner center out of bounds: (%.1f, %.1f)", start, z2.X, z2.Y)
		}
	}
	r := m4SectorRaid(15000)
	r.Seed, r.W, r.H = 99, 4480, 1200
	pm := standingTestProfile(-90, 0)
	marked := standingTestPilot(&pm, Point{40, 40})
	r.Players["m"] = marked
	for seq := range 20 {
		r.raidM4.bountySeq = uint64(seq)
		r.raidM4.bountyInit = false
		hookStepM4World(r)
		assertBountyDist(t, hookVisibleBounties(r)[0], marked.Point, 8.0, 40.0)
	}
}

func testBountyModeExemption(t *testing.T) {
	pm := standingTestProfile(-95, 0)
	for _, tc := range []struct {
		name          string
		real, compact bool
	}{
		{"fast", false, false},
		{"vault", true, true},
	} {
		r := standingTestRaid(tc.real, tc.compact)
		r.Players["m"] = standingTestPilot(&pm, Point{60, 40})
		hookStepM4World(r)
		if len(hookVisibleBounties(r)) != 0 {
			t.Fatalf("%s emitted bounty zones", tc.name)
		}
	}
}

func TestStandingContracts(t *testing.T) {
	t.Run("DefinitionsAndLocks", testStandingContractDefsAndLocks)
	t.Run("DeployGuards", testStandingContractDeployGuards)
	t.Run("VaultRejectsTierTagContracts", testStandingContractVaultSanitize)
	t.Run("ReparationAndAlloySettlement", testStandingContractSettlement)
}

func testStandingContractDefsAndLocks(t *testing.T) {
	if len(contracts) < 11 {
		t.Fatalf("contracts len=%d want >= 11", len(contracts))
	}
	want8 := Contract{
		ID: "vanguard_escort", Name: "Vanguard Escort", Goal: "Recover 2 field finds and extract clean",
		Objective: "finds", Target: 2, Bonus: 24, TierTag: "vanguard", StandingMin: 40,
	}
	want9 := Contract{
		ID: "vanguard_reparation", Name: "Vanguard Reparation", Goal: "Recover 2 caches with 0 PvP kills (+15 Standing)",
		Objective: "finds", Target: 2, Bonus: 8, TierTag: "reparation", StandingMax: -20, StandingReward: 15,
	}
	want10 := Contract{
		ID: "black_market_heist", Name: "Black Market Heist", Goal: "Extract a Rift Core for +32 amber & 2 Abyssal Alloy",
		Objective: "cores", Target: 1, Bonus: 32, TierTag: "outlaw", StandingMax: -50, AlloyReward: 2,
	}
	if contracts[8] != want8 || contracts[9] != want9 || contracts[10] != want10 {
		t.Fatalf("contract mismatch:\n8=%+v\n9=%+v\n10=%+v", contracts[8], contracts[9], contracts[10])
	}
	for _, sc := range []int{-100, 0, 100} {
		if msg := contractStandingLock(career{Standing: sc}, 0); msg != "" {
			t.Fatalf("base contract locked at standing %d: %s", sc, msg)
		}
	}
	if contractStandingLock(career{Standing: 39}, 8) == "" || contractStandingLock(career{Standing: 40}, 8) != "" {
		t.Fatal("vanguard lock boundary mismatch")
	}
	if contractStandingLock(career{Standing: -19}, 9) == "" || contractStandingLock(career{Standing: -20}, 9) != "" {
		t.Fatal("reparation lock boundary mismatch")
	}
	if contractStandingLock(career{Standing: -49}, 10) == "" || contractStandingLock(career{Standing: -50}, 10) != "" {
		t.Fatal("outlaw lock boundary mismatch")
	}
}

func testStandingContractDeployGuards(t *testing.T) {
	h := &hub{}
	neut := &session{profile: standingTestProfile(0, 0)}
	neut.profile.Career.Stations[stationSurvey] = maxStationLv
	inPrimary := Input{Real: true, Mode: modeFrontier, Mission: 8, SectorID: "outer_ridge"}
	if h.canDeploySector(neut, &inPrimary) || neut.feed.failure == "" {
		t.Fatal("hub allowed locked primary vanguard contract")
	}
	inSecond := Input{Real: true, Mode: modeFrontier, Mission: 0, SecondMission: 11, SectorID: "outer_ridge"}
	neut.feed.failure = ""
	if h.canDeploySector(neut, &inSecond) || neut.feed.failure == "" {
		t.Fatal("hub allowed locked second outlaw contract")
	}
	inFast := Input{Real: false, Mode: modeFrontier, Mission: 8}
	if !h.canDeploySector(neut, &inFast) {
		t.Fatal("fast mode should ignore standing contract locks")
	}
	if p := deploy(inPrimary, neut.profile); p.Mission != 0 {
		t.Fatalf("deploy kept locked primary mission %d", p.Mission)
	}
	if p2 := deploy(inSecond, neut.profile); p2.pilotM3.secondMission != 0 {
		t.Fatalf("deploy kept locked second mission %d", p2.pilotM3.secondMission)
	}
}

func testStandingContractVaultSanitize(t *testing.T) {
	h := &hub{}
	prof := standingTestProfile(60, 0)
	prof.Career.Stations[stationSurvey] = maxStationLv
	sess := &session{profile: prof}
	for _, mission := range []int{8, 10} {
		in := Input{Real: true, Mode: modeVault, Mission: mission, SecondMission: 11}
		p := deploy(in, prof)
		if p.Mission != 0 || p.pilotM3.secondMission != 0 {
			t.Fatalf("vault deploy mission=%d kept %d/%d", mission, p.Mission, p.pilotM3.secondMission)
		}
		if p.Bonus != 0 || p.pilotM3.secondBonus != 0 {
			t.Fatalf("vault deploy awarded bonus %d/%d", p.Bonus, p.pilotM3.secondBonus)
		}
		if !h.canDeploySector(sess, &in) || in.Mission != 0 || in.SecondMission != 0 {
			t.Fatalf("canDeploySector failed to sanitize vault mission=%d: %+v", mission, in)
		}
	}
	vPilot := standingTestPilot(&prof, Point{20, 20})
	vPilot.Mission, vPilot.Bonus, vPilot.pilotM4.compactRun = 8, contracts[8].Bonus, true
	recordExtract(vPilot)
	if vPilot.Report.ReparationDone || vPilot.Report.AlloyBonus != 0 {
		t.Fatalf("vault run leaked standing contract bonuses: %+v", vPilot.Report)
	}
}

func testStandingContractSettlement(t *testing.T) {
	ps := standingTestProfile(-30, 0)
	repPilot := standingTestPilot(&ps, Point{20, 20})
	repPilot.Mission, repPilot.Bonus = 9, contracts[9].Bonus
	repPilot.record.ActiveTicks = standingMinActiveTicks
	repPilot.Cargo = 1
	recordExtract(repPilot)
	if !repPilot.Report.ReparationDone {
		t.Fatal("expected ReparationDone on clean extract")
	}
	ps.applyReal(repPilot.Report, reservation{Real: true}, outcome{Report: *repPilot.Report})
	if ps.Career.Standing != -30+standingRaidGainCap {
		t.Fatalf("reparation standing=%d want %d", ps.Career.Standing, -30+standingRaidGainCap)
	}

	ps2 := standingTestProfile(-30, 0)
	pvpRep := standingTestPilot(&ps2, Point{20, 20})
	pvpRep.pilotM3.secondMission, pvpRep.pilotM3.secondBonus = 10, contracts[9].Bonus
	pvpRep.pilotM4.pvpKills = 1
	pvpRep.record.ActiveTicks = standingMinActiveTicks
	recordExtract(pvpRep)
	if pvpRep.Report.ReparationDone {
		t.Fatal("PvP kill should block ReparationDone")
	}

	ps3 := standingTestProfile(-30, 0)
	secRep := standingTestPilot(&ps3, Point{20, 20})
	secRep.pilotM3.secondMission, secRep.pilotM3.secondBonus = 10, contracts[9].Bonus
	secRep.record.ActiveTicks = standingMinActiveTicks
	secRep.Cargo = 1
	recordExtract(secRep)
	if !secRep.Report.ReparationDone {
		t.Fatal("expected ReparationDone from second contract")
	}

	po := standingTestProfile(-60, 0)
	outlaw := standingTestPilot(&po, Point{20, 20})
	outlaw.Mission, outlaw.Bonus = 10, contracts[10].Bonus
	recordExtract(outlaw)
	if outlaw.Report.AlloyBonus != 2 {
		t.Fatalf("AlloyBonus=%d want 2", outlaw.Report.AlloyBonus)
	}
	po.applyReal(outlaw.Report, reservation{Real: true}, outcome{Report: *outlaw.Report})
	if got := po.Career.MatBank[matIndex("abyssal_alloy")]; got != 2 {
		t.Fatalf("MatBank abyssal_alloy=%d want 2", got)
	}

	pv := standingTestPilot(&po, Point{20, 20})
	pv.Mission, pv.Bonus, pv.pilotM4.compactRun = 10, contracts[10].Bonus, true
	recordExtract(pv)
	if pv.Report.AlloyBonus != 0 {
		t.Fatalf("compact run awarded AlloyBonus=%d", pv.Report.AlloyBonus)
	}
}
