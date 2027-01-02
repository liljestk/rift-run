package main

import (
	"strings"
	"testing"
)

func launchRun(t *testing.T, before Profile, in Input) (*hub, *session, *Raid, *Pilot) {
	t.Helper()
	h := &hub{store: fundedLedger(t, before), pool: newRooms(40), clients: map[string]*session{}}
	s := &session{key: "test"}
	h.add(s)
	in.Join = true
	if !in.Real {
		in.Posting = news(h.currentTime()).Current.ID
	}
	h.command(s, in)
	r := h.roomFor(s)
	p := r.Players[s.id]
	if p == nil || p.Status != "live" {
		t.Fatal("drop failed")
	}
	return h, s, r, p
}

func TestFastLoanersCarryStage(t *testing.T) {
	h, s, r, p := launchRun(t, Profile{Campaign: 1}, Input{})
	p.Point = stationByID(t, r, "relay_station").Panel
	p.input = Input{Use: true}
	for range stationTicks {
		r.operate(p)
	}
	r.equipment(p)
	if p.Stage != 1 || !p.StageDone || p.Finds != 0 {
		t.Fatal("wrong Fast objective", p.campaignRun)
	}
	p.Point = r.Gates[0].Point
	for range holdTicks {
		r.step()
	}
	h.publish()
	if s.profile.Campaign != 2 || s.profile.Career.RealXP != 0 {
		t.Fatal("Fast stage did not commit independently")
	}
}

func TestRealWithdrawal(t *testing.T) {
	before := qualified(Profile{})
	before.Career.RealXP = 160
	before.Locker[5] = 1
	h, s, r, p := launchRun(t, before, Input{Real: true, Mode: modeVault, Armor: outfit{0, 6, 0}})
	if quote := s.profile.preview(p); quote == nil || !quote.Retreat || quote.XP != 0 {
		t.Fatal("withdrawal preview", quote)
	}
	p.input = Input{Left: true, Boost: true, Use: true}
	for n := 0; n < 200 && p.Status == "live"; n++ {
		r.step()
	}
	h.publish()
	if p.Status != "banked" || !p.Report.Retreat || p.Report.XP != 0 || p.Report.ActiveTicks == 0 {
		t.Fatal("expected safe withdrawal", p.Status, p.Report)
	}
	before.Career.ActiveTicks += p.Report.ActiveTicks
	if s.profile != before {
		t.Fatal("withdrawal changed inventory or paid escape rewards")
	}
}

func TestVaultPaysActualJob(t *testing.T) {
	before := Profile{Campaign: 1}
	before.recordMission("salvage")
	before.recordMission("salvage")
	h, s, r, p := launchRun(t, before, Input{Real: true, Mode: modeVault, Mission: siteContract(t, "high_voltage")})
	if !p.Standby || p.Mission != 0 {
		t.Fatal("delivery offered in Vault")
	}
	for n := 0; n < 1000 && p.Status == "live"; n++ {
		out := p.Finds == 0
		p.input = Input{Right: out, Left: !out, Pick: true, Boost: true, Use: !out}
		r.step()
	}
	h.publish()
	if p.Status != "banked" || p.Report.Bonus != 3 || p.Report.XP != 2 || !p.StageBlocked {
		t.Fatal("wrong backup payout", p.Status, p.Report)
	}
	if s.profile.missionCount("high_voltage") != 0 || s.profile.missionCount("salvage") != 3 || s.profile.Campaign != 1 {
		t.Fatal("wrong contract or campaign credit")
	}
}

func TestRepeatRoutes(t *testing.T) {
	p := Profile{}
	items := reservation{Real: true}
	result := outcome{MissionID: "salvage", Report: RunReport{Real: true, Outcome: "extracted", Amber: 2, Bonus: 3}}
	for i, want := range []int{60, 60, 2, 2} {
		rep := p.apply(items, result)
		if rep.XP != want || rep.Retreat || p.Bank != (i+1)*5 {
			t.Fatal("starter payout", i, rep)
		}
	}
	if publicProfile(&p).Repeats != 1 || p.Career.level() != 2 {
		t.Fatal("wrong repeat mask or rank")
	}
	result.Report.Cores = 1
	if rep := p.apply(items, result); rep.XP != 8 {
		t.Fatal("Core detour", rep)
	}
	result.MissionID = "redline"
	result.Report.Bonus = 9
	if rep := p.apply(items, result); rep.XP != 60 {
		t.Fatal("first Redline did not receive its own introductory payout", rep)
	}
	result.MissionID = "salvage"
	result.Report.Bonus = 3
	result.Report.DeepCache = true
	if rep := p.apply(items, result); rep.XP != 20 {
		t.Fatal("stronger route should replace Core rate", rep)
	}
}

func TestRealReturnSources(t *testing.T) {
	items := reservation{Real: true}
	for _, source := range []string{"checkout", "world", "drop/run"} {
		p := Profile{}
		result := outcome{Report: RunReport{Real: true, Outcome: "extracted"}}
		result.Moves = []itemMove{{copyRef: copyRef{Source: source}, Action: "banked"}}
		if rep := p.apply(items, result); rep.Retreat != (source == "checkout") {
			t.Fatal("wrong custody result", source, rep)
		}
	}
	p := Profile{}
	r := outcome{StageDone: true, Report: RunReport{Real: true, Outcome: "extracted"}}
	if rep := p.apply(items, r); rep.Retreat || rep.Breakdown.Campaign != 100 || p.Runs != 1 {
		t.Fatal("stage alone is legitimate field work", rep)
	}
	if rep := p.apply(items, r); !rep.Retreat || rep.XP != 0 || p.Runs != 1 {
		t.Fatal("stale stage counted as field work", rep)
	}
}

func TestHunterConsole(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	panel := stationByID(t, r, "relay_station").Panel
	p, near := operator(panel), operator(panel)
	r.Players = map[string]*Pilot{"1": p, "2": near}
	p.Cores, near.Cores = 1, 1
	p.Hunter, near.Hunter = &Hunter{}, &Hunter{}
	if a := r.prompt(p); a == nil || !strings.Contains(a.Label, "jam hunter") {
		t.Fatal("no jam prompt")
	}
	for range stationTicks - 1 {
		r.operate(p)
	}
	p.input.Use = false
	r.operate(p)
	p.input.Use = true
	r.operate(p)
	if p.Jammed || p.Hunter == nil {
		t.Fatal("partial hold cleared pursuit")
	}
	for range stationTicks - 1 {
		r.operate(p)
	}
	for range stationTicks {
		r.operate(near)
		r.stepPursuit(p)
	}
	if !p.Jammed || p.Hunter != nil || p.Cores != 1 || near.Hunter == nil || near.Jammed || near.credits.site == 0 {
		t.Fatal("only the operator should jam, even when site credit is shared")
	}
	checkNextCore(t, r, p)
}

func checkNextCore(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	p.receiveCores(1, true)
	for range firstCoreDelay {
		r.stepPursuit(p)
	}
	if p.Jammed || p.Hunter != nil || p.Cores != 2 || !p.fieldReceipt().Jammed {
		t.Fatal("rearm grace or jam credit lost")
	}
	r.stepPursuit(p)
	if p.Hunter == nil {
		t.Fatal("second Core failed to restart pursuit")
	}
}

func TestJammedReceipt(t *testing.T) {
	before := Profile{Campaign: 1}
	before.recordMission("redline")
	before.recordMission("redline")
	h, s, r, p := launchRun(t, before, Input{Real: true, Mission: 2})
	p.Point = stationByID(t, r, "relay_station").Panel
	p.receiveCores(1, true)
	p.input = Input{Use: true}
	for range stationTicks {
		r.operate(p)
	}
	r.equipment(p)
	quote := s.profile.preview(p)
	if quote == nil || quote.XP != 160 || s.profile != before {
		t.Fatal("preview was wrong or mutated the profile", quote)
	}
	p.Point = r.Gates[0].Point
	for range holdTicks {
		r.step()
	}
	h.publish()
	if p.Status != "banked" || p.Report.XP != quote.XP || !p.Report.Jammed || s.profile.Campaign != 2 {
		t.Fatal("jammed return failed to settle", p.Status, p.Report)
	}
}

func TestBrokenPlateOnSuccess(t *testing.T) {
	p := deploy(Input{Real: true}, Profile{})
	p.Armor[1], p.Plates[1] = 6, 14
	p.markHit("hunter", "", 0)
	p.hurt(hunterDamage)
	recordExtract(&p)
	if p.Report.Armor[1] != 0 || len(p.Report.Broken) != 1 || p.Report.Broken[0] != (breakage{6, "hunter"}) {
		t.Fatal("missing cause on successful return", p.Report)
	}
}

// Seed 41 has a roadside console. Sprint to it without destroying the pursuer
// so the console jam frees the pilot and awards the top +60 XP route.
func TestRedlineConsoleRoute(t *testing.T) {
	before := Profile{Campaign: 1}
	before.recordMission("redline")
	before.recordMission("redline")
	h, s, r, p := launchRun(t, before, Input{Real: true, Mission: 2, Suit: vanguardSuit})
	for tick := 0; tick < 60*hz && p.Status == "live"; tick++ {
		p.input = Input{Right: !p.Jammed, Left: p.Jammed, Boost: true, Use: p.Jammed}
		if site, _ := r.stationFor(p); site != nil && !p.Jammed {
			p.input = Input{Use: true}
		}
		if p.Hunter != nil && p.Hunter.HP > 36 {
			p.input.Fire = true
			p.input.Aim = p.Hunter.Point
		}
		r.step()
	}
	h.publish()
	if p.Status != "banked" || !p.Report.Jammed || p.Report.Breakdown.Contract != 40 || s.profile.Career.Cores < 1 {
		t.Fatal("console detour failed", p.Status, p.Report)
	}
}

func TestHunterKillExploreXP(t *testing.T) {
	p := Profile{}
	p.recordMission("redline")
	p.recordMission("redline")
	items := reservation{Real: true}
	killed := p.apply(items, outcome{
		MissionID: "redline",
		Report:    RunReport{Real: true, Outcome: "extracted", Cores: 1, Bonus: 9, Kills: 1, fieldRecord: fieldRecord{HunterKill: true}},
	})
	if killed.Breakdown.Extraction != exploreXP || killed.Breakdown.Contract != exploreXP || killed.Breakdown.Field != 5 {
		t.Fatalf("hunter kill should pay Explore tier + 5 combat XP, got %+v", killed.Breakdown)
	}
	jammed := p.apply(items, outcome{
		MissionID: "redline",
		Report:    RunReport{Real: true, Outcome: "extracted", Cores: 1, Bonus: 9, Kills: 1, fieldRecord: fieldRecord{Jammed: true, HunterKill: true}},
	})
	if jammed.Breakdown.Extraction != fullExitXP || jammed.Breakdown.Contract != fullContractXP {
		t.Fatalf("console jam should retain Full tier precedence over HunterKill, got %+v", jammed.Breakdown)
	}
}

func TestConsoleJamDisabledAfterHunterKill(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	panel := stationByID(t, r, "relay_station").Panel
	p := operator(panel)
	p.Cores = 1
	p.HunterCleared = true
	r.Players = map[string]*Pilot{"1": p}
	if a := r.prompt(p); a == nil || strings.Contains(a.Label, "jam hunter") {
		t.Fatalf("unexpected jam prompt after hunter cleared: %+v", a)
	}
	for range stationTicks {
		r.operate(p)
	}
	if p.Jammed || p.record.Jammed {
		t.Fatal("console jammed an already-destroyed hunter")
	}
}
