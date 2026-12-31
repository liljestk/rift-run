// Campaign stages, mission records and the schema 3 migration.
package main

import (
	"database/sql"
	"testing"
)

func TestCampaignStages(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	relay := stationByID(t, r, "relay_station")
	a := deploy(Input{}, Profile{Campaign: 1})
	b := deploy(Input{}, Profile{Campaign: 1})
	late := deploy(Input{}, Profile{Campaign: 1})
	a.Point, a.input = relay.Panel, Input{Use: true}
	b.Point = Point{relay.Panel.X + 4, relay.Panel.Y}
	late.Point = Point{relay.Panel.X + shareRadius + 50, relay.Panel.Y}
	r.Players = map[string]*Pilot{"1": &a, "2": &b, "3": &late}
	if a.Stage != 1 || deploy(Input{}, Profile{Campaign: 99}).Stage != len(campaign) {
		t.Fatal("deploy stage")
	}
	holdSite(r, &a)
	for _, p := range []*Pilot{&a, &b, &late} {
		r.equipment(p)
	}
	if !a.StageDone || !b.StageDone {
		t.Fatal("both pilots share the stage")
	}
	if late.StageDone || !late.StageBlocked {
		t.Fatal("late pilot should be blocked only for this raid")
	}
	// The stage stays open for the next raid at the same committed index.
	fresh := sizedRaid(95, false, true, 4)
	next := deploy(Input{}, Profile{Campaign: 1})
	fresh.equipment(&next)
	if next.StageBlocked || next.Stage != 1 {
		t.Fatal("campaign permanently blocked")
	}
}

func TestCampaignCommit(t *testing.T) {
	won := outcome{Report: RunReport{Outcome: "extracted"}, Stage: 0, StageDone: true}
	for name, tc := range map[string]struct {
		real   bool
		result outcome
		want   int
	}{
		"real extract": {true, won, 1},
		"fast extract": {false, won, 1},
		"lost":         {true, outcome{Report: RunReport{Outcome: "lost"}, StageDone: true}, 0},
		"disconnect":   {true, outcome{Report: RunReport{Outcome: "extracted", Cause: "disconnect"}, StageDone: true}, 0},
		"unfinished":   {true, outcome{Report: RunReport{Outcome: "extracted"}}, 0},
		"stale stage":  {true, outcome{Report: RunReport{Outcome: "extracted"}, Stage: 3, StageDone: true}, 0},
	} {
		p := Profile{}
		p.apply(reservation{Real: tc.real}, tc.result)
		if p.Campaign != tc.want {
			t.Error(name, p.Campaign)
		}
	}
	done := Profile{Campaign: len(campaign)}
	done.apply(reservation{Real: true}, outcome{Report: RunReport{Outcome: "extracted"}, Stage: len(campaign), StageDone: true})
	if done.Campaign != len(campaign) {
		t.Fatal("advanced past the final stage")
	}
}

func TestCampaignLedgerReplay(t *testing.T) {
	l := testLedger(t)
	if _, err := l.begin("key", "id", Profile{}, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	result := outcome{Report: RunReport{Outcome: "extracted", Bonus: 7}, MissionID: "dead_frequency", StageDone: true}
	p, _, err := l.settle("key", "id", result)
	if err != nil || p.Campaign != 1 || p.missionCount("dead_frequency") != 1 {
		t.Fatal("first settlement", p, err)
	}
	q, _, err := l.settle("key", "id", result)
	if err != nil || q != p {
		t.Fatal("replayed settlement changed progress", err)
	}
}

func TestMissionRecords(t *testing.T) {
	p := Profile{Completed: 1<<0 | 1<<2 | 1<<30}
	p.migrateCompleted()
	if p.Completed != 0 || p.missionCount("salvage") != 1 || p.missionCount("redline") != 1 || p.completedMask() != 5 {
		t.Fatal("migration", p.Missions)
	}
	p.recordMission("redline")
	p.recordMission("")
	if p.missionCount("redline") != 2 || p.Missions[2] != (missionRecord{}) {
		t.Fatal("records", p.Missions)
	}
	if (outcome{Mission: 1}).missionID() != "blackout" || (outcome{Mission: 99}).missionID() != "" {
		t.Fatal("legacy journal mission")
	}
}

func TestSchemaMigration(t *testing.T) {
	dir := t.TempDir()
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	legacy := `{"Bank":4,"Completed":2}`
	if _, err = l.db.Exec("INSERT INTO profiles(id,body) VALUES('key',?)", legacy); err != nil {
		t.Fatal(err)
	}
	if _, err = l.db.Exec("PRAGMA user_version=2"); err != nil {
		t.Fatal(err)
	}
	if err = l.db.Close(); err != nil {
		t.Fatal(err)
	}
	l = reopen(t, dir)
	p, err := l.load("key")
	if err != nil || p.Bank != 4 || p.Completed != 0 || p.missionCount("blackout") != 1 {
		t.Fatal("schema 3 migration", p, err)
	}
	var version int
	if err = l.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatal("version", version, err)
	}
}

func reopen(t *testing.T, dir string) *ledger {
	t.Helper()
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l.db.Close(); err != nil && err != sql.ErrConnDone {
			t.Error(err)
		}
	})
	return l
}
