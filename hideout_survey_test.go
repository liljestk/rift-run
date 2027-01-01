package main

import (
	"slices"
	"strings"
	"testing"
)

func TestHideoutSurveyLockAndSecondContract(t *testing.T) {
	maxRank := career{RealXP: workshop.Thresholds[maxLevel-1]}
	if ok, reason := sectorUnlocked(maxRank, "red_mesa", false); ok || !strings.Contains(reason, "Survey Command Lv 2") {
		t.Fatalf("Survey Lv 1 unlocked red_mesa: ok=%v reason=%q", ok, reason)
	}
	if got := defaultSectorForCareer(maxRank); got != "outer_ridge" {
		t.Fatalf("Survey Lv 1 default sector = %q, want outer_ridge", got)
	}
	maxRank.Stations[stationSurvey] = 2
	if ok, _ := sectorUnlocked(maxRank, "red_mesa", false); !ok {
		t.Fatal("Survey Lv 2 locked out of red_mesa")
	}
	if got := defaultSectorForCareer(maxRank); got != "red_mesa" {
		t.Fatalf("Survey Lv 2 default sector = %q, want red_mesa", got)
	}
	checkSecondContractAndAlloyPrize(t)
}

func checkSecondContractAndAlloyPrize(t *testing.T) {
	t.Helper()
	raw := `{"V":2,"Type":"join","Join":true,"Real":true,"SectorID":"outer_ridge","Mission":0,"SecondMission":2}`
	cmd, err := decodeCommand([]byte(raw))
	if err != nil || cmd.SecondMission != 2 {
		t.Fatalf("join SecondMission failed: cmd=%+v err=%v", cmd, err)
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"move","SecondMission":2}`)); err == nil {
		t.Fatal("move packet accepted SecondMission")
	}
	low := Profile{Career: career{Stations: [stationCount]uint8{1, 1, 1, 4}}}
	if pLow := deploy(cmd, low); pLow.secondMission != 0 {
		t.Fatalf("Survey Lv 4 armed SecondMission=%d", pLow.secondMission)
	}
	high := Profile{Career: career{RealXP: workshop.Thresholds[maxLevel-1], Stations: [stationCount]uint8{5, 5, 5, 5}}}
	p := deploy(cmd, high)
	dup := deploy(Input{Real: true, Mission: 0, SecondMission: 1}, high)
	if p.secondMission != 2 || dup.secondMission != 0 {
		t.Fatalf("secondMission deploy mismatch: distinct=%d dup=%d", p.secondMission, dup.secondMission)
	}
	r := newContainerTestRaid("outer_ridge")
	p.Finds = contracts[0].Target
	p.Kills = contracts[1].Target
	r.contractProgress(&p)
	recordExtract(&p)
	if p.Report.Bonus != contracts[0].Bonus || p.Report.SecondBonus != contracts[1].Bonus {
		t.Fatalf("missing contract bonus: primary=%d second=%d", p.Report.Bonus, p.Report.SecondBonus)
	}
	before := high.Bank
	high.apply(reservation{Real: true}, outcome{Report: *p.Report, Mission: p.Mission, MissionID: contracts[0].ID})
	if high.Bank != before+contracts[0].Bonus+contracts[1].Bonus {
		t.Fatalf("second bonus not paid: bank=%d want=%d", high.Bank, before+contracts[0].Bonus+contracts[1].Bonus)
	}
	checkAlloyPrize(t)
	checkDualFallbackCollision(t, high)
}

func checkDualFallbackCollision(t *testing.T, high Profile) {
	t.Helper()
	// Deploy-time Vault Run fallback collision: dead_frequency (index 3) falls back to salvage (index 0).
	vaultA := deploy(Input{Real: true, Mode: modeVault, Mission: 0, SecondMission: 4}, high)
	vaultB := deploy(Input{Real: true, Mode: modeVault, Mission: 3, SecondMission: 1}, high)
	if vaultA.secondMission != 0 || vaultA.secondStandby || vaultB.secondMission != 0 || vaultB.secondStandby {
		t.Fatalf("vault fallback collision leaked: a=(%d,%v) b=(%d,%v)",
			vaultA.secondMission, vaultA.secondStandby, vaultB.secondMission, vaultB.secondStandby)
	}
	// Mid-raid fallback collision: both dead_frequency (3) and high_voltage (7) fall back to finds (0)
	// when the Raid has no relay site or power cell.
	r := &Raid{World: World{Real: true, SectorID: "outer_ridge"}}
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Mission: 3, SecondMission: 8}, high)
	p.Finds = contracts[0].Target
	r.contractProgress(&p)
	if p.secondMission != 0 || p.secondBonus != 0 || p.Bonus != contracts[0].Bonus {
		t.Fatalf("mid-raid fallback collision double-paid: second=(%d,%d) bonus=%d",
			p.secondMission, p.secondBonus, p.Bonus)
	}
}

func checkAlloyPrize(t *testing.T) {
	t.Helper()
	l := testLedger(t)
	tx, err := l.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	var prizeProf Profile
	rep := RunReport{Outcome: "extracted", Claim: &claim{ID: "cl1", Posting: "p1", Reward: prize{Kind: "alloy", Amount: 3}}}
	if err := payPrize(tx, &prizeProf, "run-alloy", false, &rep); err != nil {
		t.Fatal(err)
	}
	tx.Rollback()
	if got := prizeProf.Career.MatBank[matIndex("abyssal_alloy")]; got != 3 || !slices.Contains(matOrder[:], "abyssal_alloy") {
		t.Fatalf("alloy prize went to wrong bank: mat=%d legacy=%d", got, prizeProf.Career.Alloy)
	}
}
