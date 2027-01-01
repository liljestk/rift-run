// Tests for indirect Standing attribution, Vault Run exemption, settlement, SQLite and snapshots.
package main

import (
	"encoding/json"
	"testing"
)

func TestStandingIndirectCollapseAndHailAttribution(t *testing.T) {
	r := standingTestRaid(true, false)
	pk, pv := standingTestProfile(0, 0), standingTestProfile(0, 0)
	killer := standingTestPilot(&pk, Point{20, 20})
	victim := standingTestPilot(&pv, Point{24, 20})
	victim.HP = 5
	r.Players["k"], r.Players["v"] = killer, victim
	chunk := &Chunk{Point: victim.Point, velocity: Point{0, 2}, Size: 2, Age: 5, owner: killer}
	r.crush(chunk, 2.0)
	if killer.pilotM4.standingDelta != standingWildKillPenalty || killer.pilotM4.pvpKills != 1 {
		t.Fatalf("collapse kill got delta=%d pvp=%d", killer.pilotM4.standingDelta, killer.pilotM4.pvpKills)
	}

	r2 := standingTestRaid(true, false)
	r2.matterField = newMatter()
	k2, v2 := standingTestPilot(&pk, Point{20, 20}), standingTestPilot(&pv, Point{24, 20})
	v2.HP = 5
	r2.Players["k"], r2.Players["v"] = k2, v2
	r2.blowObjects(impact{at: tile(v2.Point), dx: 1, owner: k2}, elementTool{Radius: 4}, false, true)
	if k2.pilotM4.standingDelta != standingWildKillPenalty || k2.pilotM4.pvpKills != 1 {
		t.Fatalf("hail kill got delta=%d pvp=%d", k2.pilotM4.standingDelta, k2.pilotM4.pvpKills)
	}
}

func TestStandingVaultRunAndFastExempt(t *testing.T) {
	for _, tc := range []struct {
		name          string
		real, compact bool
	}{
		{"fast", false, false},
		{"real_vault", true, true},
	} {
		r := standingTestRaid(tc.real, tc.compact)
		pk, pv := standingTestProfile(0, 0), standingTestProfile(-95, 0)
		killer := standingTestPilot(&pk, Point{20, 20})
		victim := standingTestPilot(&pv, Point{24, 20})
		r.Players["k"], r.Players["v"] = killer, victim
		stepM4Pilot(r, killer)
		r.inflict(victim, 200, 0, 0, "pilot", "k", 0)
		if killer.pilotM4.standingDelta != 0 || killer.pilotM4.standingGain != 0 || killer.pilotM4.bountyAmber != 0 {
			t.Fatalf("%s mutated standing: %+v", tc.name, killer.pilotM4)
		}
		recordExtract(killer)
		if tc.compact && !killer.Report.Compact {
			t.Fatalf("%s missing Compact flag on report", tc.name)
		}
		settleStanding(&pk, killer.Report)
		if pk.Career.Standing != 0 || pk.Bank != 0 {
			t.Fatalf("%s settled standing/bounty: standing=%d bank=%d", tc.name, pk.Career.Standing, pk.Bank)
		}
	}
}

func TestStandingSettlementCapAndAntiWinTrade(t *testing.T) {
	// Penalty settles immediately on death and clamps to -100; bounty pays on loss.
	pLoss := standingTestProfile(-95, 10)
	repLoss := RunReport{Real: true, Outcome: "lost", StandingDelta: -12, BountyAmber: 25}
	pLoss.applyReal(&repLoss, reservation{Real: true}, outcome{Report: repLoss})
	if pLoss.Career.Standing != -100 || pLoss.Bank != 35 || pLoss.Earned != 35 {
		t.Fatalf("loss settle standing=%d bank=%d earned=%d", pLoss.Career.Standing, pLoss.Bank, pLoss.Earned)
	}

	// Positive gain requires >= 3 min active time AND looting/combat activity.
	pShort := standingTestProfile(0, 0)
	repShort := RunReport{Real: true, Outcome: "extracted", StandingDelta: 12, Amber: 5}
	repShort.ActiveTicks = standingMinActiveTicks - 1
	settleStanding(&pShort, &repShort)
	if pShort.Career.Standing != 0 || repShort.StandingDelta != 0 {
		t.Fatalf("short raid granted standing: %d", pShort.Career.Standing)
	}
	pIdle := standingTestProfile(0, 0)
	repIdle := RunReport{Real: true, Outcome: "extracted", StandingDelta: 12}
	repIdle.ActiveTicks = standingMinActiveTicks
	settleStanding(&pIdle, &repIdle)
	if pIdle.Career.Standing != 0 {
		t.Fatalf("idle raid granted standing: %d", pIdle.Career.Standing)
	}

	// Positive gain caps at +18 per raid and clamps at +100.
	pCap := standingTestProfile(90, 0)
	repCap := RunReport{Real: true, Outcome: "extracted", StandingDelta: 25, Amber: 3}
	repCap.ActiveTicks = standingMinActiveTicks
	settleStanding(&pCap, &repCap)
	if pCap.Career.Standing != 100 || repCap.StandingDelta != 10 {
		t.Fatalf("cap/clamp standing=%d delta=%d", pCap.Career.Standing, repCap.StandingDelta)
	}
	pCap2 := standingTestProfile(0, 0)
	repCap2 := RunReport{Real: true, Outcome: "extracted", StandingDelta: 25, Cores: 1}
	repCap2.ActiveTicks = standingMinActiveTicks
	settleStanding(&pCap2, &repCap2)
	if pCap2.Career.Standing != standingRaidGainCap || repCap2.StandingDelta != standingRaidGainCap {
		t.Fatalf("raid cap standing=%d delta=%d", pCap2.Career.Standing, repCap2.StandingDelta)
	}
}

func TestStandingCleanExtractMixDisconnectAndSQLite(t *testing.T) {
	pClean := standingTestProfile(0, 0)
	clean := standingTestPilot(&pClean, Point{10, 10})
	clean.Cargo = 2
	clean.record.ActiveTicks = standingMinActiveTicks
	recordExtract(clean)
	settleStanding(&pClean, clean.Report)
	if pClean.Career.Standing != standingCleanExtract {
		t.Fatalf("clean extract standing=%d want %d", pClean.Career.Standing, standingCleanExtract)
	}

	// Penalty survives short raid even alongside a positive Marked Man gain.
	pMix := standingTestProfile(0, 0)
	mix := standingTestPilot(&pMix, Point{10, 10})
	mix.pilotM4.standingDelta = standingWildKillPenalty
	mix.pilotM4.standingGain = standingMarkedKillReward
	mix.Cargo = 2
	mix.record.ActiveTicks = 100
	recordExtract(mix)
	if mix.Report.StandingDelta != standingWildKillPenalty {
		t.Fatalf("short raid mix report delta=%d want %d", mix.Report.StandingDelta, standingWildKillPenalty)
	}
	settleStanding(&pMix, mix.Report)
	if pMix.Career.Standing != standingWildKillPenalty {
		t.Fatalf("short raid mix standing=%d want %d", pMix.Career.Standing, standingWildKillPenalty)
	}

	// Disconnect cannot claim bounty or positive gain via settleStanding directly.
	pDisc := standingTestProfile(0, 0)
	repDisc := RunReport{Real: true, Outcome: "lost", Cause: "disconnect", StandingDelta: 12, BountyAmber: 40, Amber: 5}
	repDisc.ActiveTicks = standingMinActiveTicks
	settleStanding(&pDisc, &repDisc)
	if pDisc.Career.Standing != 0 || pDisc.Bank != 0 {
		t.Fatalf("disconnect paid standing=%d bank=%d", pDisc.Career.Standing, pDisc.Bank)
	}

	// SQLite round-trip persists Career.Standing and Profile stays ==-comparable.
	l := testLedger(t)
	saved := standingTestProfile(-42, 20)
	if err := l.create("stander", saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := l.load("stander")
	if err != nil || loaded.Career.Standing != -42 || loaded != saved {
		t.Fatalf("sqlite round-trip got standing=%d eq=%v err=%v", loaded.Career.Standing, loaded == saved, err)
	}
}

func TestStandingDisconnectAndApplyPaths(t *testing.T) {
	l := testLedger(t)
	for _, tc := range []struct {
		key           string
		start, delta  int
		bounty, amber int
		compact, real bool
		outcome       string
		wantStanding  int
		wantBank      int
	}{
		{"disc_wild", 0, standingWildKillPenalty, 0, 0, false, true, "lost", -12, 0},
		{"disc_betray", -80, standingBetrayalPenalty, 0, 0, false, true, "lost", -100, 0},
		{"disc_gain", 0, standingMarkedKillReward, 40, 5, false, true, "lost", 0, 0},
		{"disc_compact", 0, standingWildKillPenalty, 0, 0, true, true, "lost", 0, 0},
		{"disc_fast", 0, standingWildKillPenalty, 0, 0, false, false, "lost", 0, 0},
	} {
		initProf := standingTestProfile(tc.start, 0)
		if err := l.create(tc.key, initProf); err != nil {
			t.Fatal(err)
		}
		res := reservation{Real: tc.real}
		if _, err := l.begin(tc.key, tc.key+"_run", initProf, res); err != nil {
			t.Fatal(err)
		}
		rep := RunReport{Outcome: tc.outcome, Cause: "disconnect", StandingDelta: tc.delta, BountyAmber: tc.bounty, Amber: tc.amber, Compact: tc.compact}
		rep.ActiveTicks = standingMinActiveTicks
		next, _, err := l.settle(tc.key, tc.key+"_run", outcome{Report: rep})
		if err != nil {
			t.Fatal(tc.key, err)
		}
		loaded, err := l.load(tc.key)
		if err != nil {
			t.Fatal(tc.key, err)
		}
		if next.Career.Standing != tc.wantStanding || loaded.Career.Standing != tc.wantStanding || loaded.Bank != tc.wantBank {
			t.Fatalf("%s got standing=%d/%d bank=%d want standing=%d bank=%d",
				tc.key, next.Career.Standing, loaded.Career.Standing, loaded.Bank, tc.wantStanding, tc.wantBank)
		}
	}
}

func TestStandingDisconnectMixAndInterrupted(t *testing.T) {
	// Interrupted runs never settle Standing penalties.
	pInt := standingTestProfile(0, 0)
	pInt.apply(reservation{Real: true}, outcome{Report: RunReport{Outcome: "interrupted", StandingDelta: standingWildKillPenalty}})
	if pInt.Career.Standing != 0 {
		t.Fatalf("interrupted run mutated standing to %d", pInt.Career.Standing)
	}

	// Disconnect after a wild kill and a Marked Man kill cannot wash away the -12 penalty.
	pMix := standingTestProfile(0, 0)
	r := standingTestRaid(true, false)
	mix := standingTestPilot(&pMix, Point{10, 10})
	mix.pilotM4.standingDelta = standingWildKillPenalty
	mix.pilotM4.standingGain = standingMarkedKillReward
	mix.Cargo = 5
	mix.record.ActiveTicks = standingMinActiveTicks
	r.Players["mix"] = mix
	r.recordLoss(mix, "disconnect")
	if mix.Report.StandingDelta != standingWildKillPenalty {
		t.Fatalf("disconnect mix report delta=%d want %d", mix.Report.StandingDelta, standingWildKillPenalty)
	}
	gotRep := pMix.apply(reservation{Real: true}, outcome{Report: *mix.Report})
	if pMix.Career.Standing != standingWildKillPenalty || gotRep.StandingDelta != standingWildKillPenalty {
		t.Fatalf("disconnect mix standing=%d report=%d want %d", pMix.Career.Standing, gotRep.StandingDelta, standingWildKillPenalty)
	}
}

func TestStandingSnapshotFields(t *testing.T) {
	r := standingTestRaid(true, false)
	pa := standingTestProfile(0, 0)
	a := standingTestPilot(&pa, Point{20, 20})
	r.Players["a"] = a
	oldC, oldP, oldT, oldB, oldD := hookVisibleContacts, hookPilotPactView, hookTruceOffers, hookVisibleBounties, hookPilotDownedView
	defer func() {
		hookVisibleContacts, hookPilotPactView, hookTruceOffers, hookVisibleBounties, hookPilotDownedView = oldC, oldP, oldT, oldB, oldD
	}()
	hookVisibleContacts = func(*Raid, *Pilot, Point) []contactView {
		return []contactView{{ID: "b", Visor: "amber", Tier: "trusted", Pact: true}}
	}
	hookPilotPactView = func(*Raid, *Pilot) *pactView { return &pactView{ID: 1, Members: []string{"a", "b"}} }
	hookTruceOffers = func(*Raid, *Pilot) []truceOfferView {
		return []truceOfferView{{FromID: "c", FromName: "Scout", Sec: 12}}
	}
	hookVisibleBounties = func(*Raid) []bountyZoneView {
		return []bountyZoneView{{TargetID: "m", Name: "Outlaw", X: 30, Y: 40, Radius: 18, Sec: 20}}
	}
	hookPilotDownedView = func(*Pilot) *downedView { return &downedView{BleedSec: 25, RevivePct: 50, Reviver: "b"} }

	snap := r.snapshot("a")
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"Contacts", "Pact", "TruceOffers", "BountyZones", "Downed"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("snapshot missing JSON field %q", key)
		}
	}
}
