//go:build !js

package main

import "testing"

func TestJournalEnemyAndWeaponTracking(t *testing.T) {
	p := deploy(Input{Gear: 25}, fastLoaners())
	if p.runJournal != (journalDelta{}) {
		t.Fatalf("fast loaner deploy polluted runJournal: %+v", p.runJournal)
	}
	for i, kind := range journalEnemies {
		hookRecordEnemyKill(&p, kind)
		if p.runJournal.Enemies&(1<<uint(i)) == 0 {
			t.Fatalf("enemy %q did not set bit %d", kind, i)
		}
	}
	before := p.runJournal.Enemies
	hookRecordEnemyKill(&p, "unknown_enemy")
	hookRecordEnemyKill(nil, "mite")
	if p.runJournal.Enemies != before || len(journalEnemies) != 21 {
		t.Fatalf("unexpected enemy mask=%b count=%d", p.runJournal.Enemies, len(journalEnemies))
	}

	r := newRaid(41)
	picker := deploy(Input{}, fastLoaners())
	picker.Point = Point{100, 100}
	r.clearBox(96, 104, 96, 104)
	r.Caches = []Cache{
		{Point: Point{100, 100}, Gear: 25},
		{Point: Point{100, 100}, Gear: lastAvalancheID},
	}
	r.pickup(&picker)
	r.pickup(&picker)
	var rec journalRecord
	mergeJournalDelta(&rec, picker.runJournal)
	if !rec.hasWeapon(25) || !rec.hasWeapon(lastAvalancheID) {
		t.Fatalf("in-raid pickups missing from WeaponsSeen: %+v", picker.runJournal.WeaponsSeen)
	}
}

func TestJournalLandmarkObservation(t *testing.T) {
	fast := sizedRaid(94, false, false, 4)
	fp := deploy(Input{}, fastLoaners())
	for i, id := range journalLandmarks {
		s := stationByID(t, fast, id)
		fp.Point = s.Point
		hookObserveFastLandmarks(fast, &fp)
		if fp.runJournal.Landmarks&(1<<uint(i)) == 0 {
			t.Fatalf("fast landmark %q did not set bit %d", id, i)
		}
	}
	if fp.visited != 0 || fp.record.ActiveTicks != 0 {
		t.Fatalf("fast landmark granted Real progress: visited=%d ticks=%d", fp.visited, fp.record.ActiveTicks)
	}

	realRaid := sizedRaid(94, false, true, 4)
	rp := deploy(Input{Real: true}, Profile{})
	rp.Point = stationByID(t, realRaid, "machine_depot").Point
	realRaid.observeReal(&rp, rp.Point, 0)
	if rp.visited == 0 || rp.runJournal.Landmarks&(1<<3) == 0 {
		t.Fatalf("real observeReal missed landmark bit: visited=%b mask=%b", rp.visited, rp.runJournal.Landmarks)
	}
}

func TestJournalDisconnectAndFastSettlement(t *testing.T) {
	delta := journalDelta{Enemies: 1 | (1 << 14), Landmarks: 1 << 3, Events: 1 << 1}
	delta.markWeapon(landlordID)
	for _, rep := range []RunReport{
		{Real: true, Outcome: "interrupted", Kills: 12, Amber: 40},
		{Real: true, Outcome: "lost", Cause: "disconnect", Kills: 12, Amber: 40},
	} {
		p := Profile{}
		p.apply(reservation{Real: true}, outcome{Report: rep, Journal: delta})
		if p.Career.Journal != (journalRecord{}) {
			t.Fatalf("forfeited run modified journal: %+v", p.Career.Journal)
		}
	}

	fastProf := Profile{}
	fastOut := outcome{
		Report: RunReport{
			Outcome: "extracted", Kills: 15, Amber: 50, Bonus: 20,
			fieldRecord: fieldRecord{Guardian: true},
			Claim:       &claim{ID: "c1", Posting: "p1", Reward: prize{Kind: "weapon", Item: 24}},
		},
		Journal: delta,
	}
	fastProf.apply(reservation{Real: false}, fastOut)
	fj := fastProf.Career.Journal
	if fj.Enemies != delta.Enemies || fj.Landmarks != delta.Landmarks || fj.Events != delta.Events {
		t.Fatalf("fast extraction missed discovery merge: %+v", fj)
	}
	if !fj.hasWeapon(landlordID) || !fj.hasWeapon(24) || fj.BestAmber != 0 || fj.BestKills != 0 || fj.BossKills != 0 {
		t.Fatalf("unexpected fast journal state: %+v", fj)
	}
}

func TestJournalRealRecordsAndReplay(t *testing.T) {
	realProf := Profile{}
	realDeath := outcome{
		Report:  RunReport{Real: true, Outcome: "lost", Cause: "drone", Kills: 7, Amber: 30, fieldRecord: fieldRecord{Guardian: true}},
		Journal: journalDelta{Enemies: 1 << 2, Landmarks: 1 << 0},
	}
	realProf.apply(reservation{Real: true}, realDeath)
	rj := realProf.Career.Journal
	if rj.Enemies != (1<<2) || rj.BestKills != 7 || rj.BestAmber != 0 || rj.BossKills != 0 {
		t.Fatalf("real death journal mismatch: %+v", rj)
	}

	realWin := outcome{
		Report: RunReport{
			Real: true, Outcome: "extracted", Kills: 11, Amber: 14, Bonus: 9, Cores: 3,
			fieldRecord: fieldRecord{Guardian: true},
		},
		Journal: journalDelta{Enemies: 1 << 14},
	}
	realProf.apply(reservation{Real: true}, realWin)
	rj = realProf.Career.Journal
	wantAmber := 14 + 9 + multiCoreBounty(3)
	if rj.BestAmber != wantAmber || rj.BestKills != 11 || rj.BossKills != 1 {
		t.Fatalf("real extraction records=%+v want amber=%d kills=11 boss=1", rj, wantAmber)
	}

	l := testLedger(t)
	if _, err := l.begin("pilot", "run-boss", Profile{}, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	saved, _, err := l.settle("pilot", "run-boss", realWin)
	if err != nil || saved.Career.Journal.BossKills != 1 {
		t.Fatalf("first settle bossKills=%d err=%v", saved.Career.Journal.BossKills, err)
	}
	replayed, _, err := l.settle("pilot", "run-boss", realWin)
	if err != nil || replayed.Career.Journal.BossKills != 1 || replayed != saved {
		t.Fatalf("replay altered profile or double-counted BossKills: %+v err=%v", replayed.Career.Journal, err)
	}
}

func TestAuthoredRecorderPlacement(t *testing.T) {
	a := sizedRaid(94, false, true, 4)
	b := sizedRaid(94, false, true, 4)
	recA := findRecorders(a.Caches)
	recB := findRecorders(b.Caches)
	if len(recA) != 1 || len(recB) != 1 || recA[0].Point != recB[0].Point || !recA[0].buried {
		t.Fatalf("expected one deterministic buried recorder, got A=%+v B=%+v", recA, recB)
	}
	if len(findRecorders(room(94, true).Caches)) != 0 {
		t.Fatal("Vault Run should not place a buried recorder")
	}
}

func TestAuthoredRecorderAndFallback(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	rec := findRecorders(r.Caches)[0]
	p := deploy(Input{Real: true}, Profile{Campaign: 2})
	p.Point = Point{rec.X, rec.Y - 2}
	r.Players["p1"] = &p
	exposeAt(r, rec.Point)
	r.equipment(&p)
	if p.credits.exposed != 1 || !p.StageDone {
		t.Fatalf("recorder did not complete Something Below: exposed=%d done=%v", p.credits.exposed, p.StageDone)
	}

	var fallback Cache
	for _, c := range r.Caches {
		if c.buried && !c.Recorder {
			fallback = c
			break
		}
	}
	if !fallback.buried {
		t.Fatal("expected fallback buried cache in Frontier")
	}
	other := deploy(Input{Real: true}, Profile{Campaign: 2})
	other.Point = Point{fallback.X, fallback.Y - 2}
	r.Players["p2"] = &other
	exposeAt(r, fallback.Point)
	r.equipment(&other)
	if other.credits.exposed != 1 || !other.StageDone {
		t.Fatalf("fallback buried cache did not complete Something Below: exposed=%d done=%v", other.credits.exposed, other.StageDone)
	}
}

func TestStationCollapseRocketCutterCredit(t *testing.T) {
	r := sizedRaid(94, false, false, 4)
	depot := stationByID(t, r, "machine_depot")
	r.dig(depot.Cuts[0])
	cut := depot.Cuts[1]
	cutter := missionPilot(t, r, "cutter", "demolition", Point{cut.X - 75, cut.Y})
	cutter.Stage = 3
	near := missionPilot(t, r, "near", "demolition", Point{depot.X + 10, depot.Y})
	bystander := missionPilot(t, r, "far", "demolition", Point{depot.X + collapseRadius + 40, depot.Y})

	rocketID := firstWeaponKind("rocket")
	r.serial++
	r.shots = []Shot{{Point: Point{cut.X - 1, cut.Y}, VX: 2.0, Gear: rocketID, ID: r.serial, owner: cutter}}
	r.advanceShots()
	for _, p := range []*Pilot{cutter, near, bystander} {
		r.equipment(p)
	}
	if r.stations.FallenSites&depot.Bit == 0 {
		t.Fatal("depot deck did not collapse")
	}
	if cutter.credits.fallen&depot.Bit == 0 || !cutter.StageDone || cutter.Bonus != contracts[cutter.Mission].Bonus {
		t.Fatalf("distant rocket cutter missed collapse credit: credits=%+v stageDone=%v", cutter.credits, cutter.StageDone)
	}
	if near.credits.fallen&depot.Bit == 0 || bystander.credits.fallen&depot.Bit != 0 || !bystander.Standby {
		t.Fatalf("unexpected collapse credit: near=%+v far=%+v standby=%v", near.credits, bystander.credits, bystander.Standby)
	}
}

func TestStationCollapseBeamCutterCredit(t *testing.T) {
	r := sizedRaid(94, false, false, 4)
	depot := stationByID(t, r, "machine_depot")
	r.dig(depot.Cuts[0])
	cut := depot.Cuts[1]
	r.clearBox(int(cut.X)-53, int(cut.X)-1, int(cut.Y)-1, int(cut.Y)+1)
	beamCutter := missionPilot(t, r, "beam", "demolition", Point{cut.X - 51, cut.Y})
	beamCutter.Gear = 1 // Lance (Reach 54 > collapseRadius 48)
	beamCutter.input.Aim = cut
	r.pulse(beamCutter)
	r.equipment(beamCutter)
	if r.stations.FallenSites&depot.Bit == 0 || beamCutter.credits.fallen&depot.Bit == 0 {
		t.Fatalf("distant beam cutter missed collapse credit: fallen=%b credits=%+v", r.stations.FallenSites, beamCutter.credits)
	}
}

func TestJournalTableParity(t *testing.T) {
	if len(journalEnemies) != len(content.Enemies.Entries) {
		t.Fatalf("journalEnemies=%d content=%d", len(journalEnemies), len(content.Enemies.Entries))
	}
	for _, e := range content.Enemies.Entries {
		if journalEnemyBit(e.ID) == 0 {
			t.Fatalf("missing journal enemy %q", e.ID)
		}
	}
	sites := siteIDs(content.Districts.Entries)
	if len(journalLandmarks) != len(sites) {
		t.Fatalf("journalLandmarks=%d sites=%d", len(journalLandmarks), len(sites))
	}
	for id := range sites {
		if journalLandmarkBit(id) == 0 {
			t.Fatalf("missing journal landmark %q", id)
		}
	}
	for i, kind := range journalEvents {
		if journalEventBit(kind) != 1<<uint(i) {
			t.Fatalf("journal event %q bit mismatch", kind)
		}
	}
}

func TestJournalTimeoutAndBreakdownBoss(t *testing.T) {
	p := Profile{}
	p.apply(reservation{Real: true}, outcome{
		Report:  RunReport{Real: true, Outcome: "lost", Cause: "timeout", Kills: 9, Amber: 25},
		Journal: journalDelta{Events: journalEventBit("exposed_vault")},
	})
	if p.Career.Journal.BestKills != 9 || p.Career.Journal.BestAmber != 0 || p.Career.Journal.Events != (1<<1) {
		t.Fatalf("real timeout journal mismatch: %+v", p.Career.Journal)
	}
	p.apply(reservation{Real: true}, outcome{
		Report: RunReport{
			Real: true, Outcome: "extracted", Kills: 4, Amber: 10,
			Breakdown: &xpLines{Guardian: 100},
		},
	})
	if p.Career.Journal.BossKills != 1 || p.Career.Journal.BestKills != 9 || p.Career.Journal.BestAmber != 10 {
		t.Fatalf("breakdown guardian extraction mismatch: %+v", p.Career.Journal)
	}
}

func findRecorders(caches []Cache) []Cache {
	var out []Cache
	for _, c := range caches {
		if c.Recorder {
			out = append(out, c)
		}
	}
	return out
}

func exposeAt(r *Raid, at Point) {
	r.clearBox(int(at.X)-1, int(at.X)+1, int(at.Y)-1, int(at.Y)+1)
	r.Ticks = hz * 10
	r.stepMissions()
}

func firstWeaponKind(kind string) int {
	for i := legacy; i < inventorySize; i++ {
		if tools[i].Kind == kind {
			return i
		}
	}
	return legacy
}
