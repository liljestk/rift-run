//go:build !js

package main

import (
	"database/sql"
	"strconv"
	"testing"
)

func seedActivity(t *testing.T, db *ledger, key string, ts int64) {
	t.Helper()
	err := db.transact(func(tx *sql.Tx) error {
		_, err := tx.Exec(
			"INSERT OR REPLACE INTO profile_activity(owner,last_real_unix) VALUES(?,?)",
			key, ts,
		)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func saveTestProfile(t *testing.T, db *ledger, key string, p Profile) {
	t.Helper()
	if err := db.transact(func(tx *sql.Tx) error { return saveProfile(tx, key, p) }); err != nil {
		t.Fatal(err)
	}
}

func TestCommunityFrozenTarget(t *testing.T) {
	dir := t.TempDir()
	origCycle, origClock := projectCycleSec, communityClock
	defer func() {
		projectCycleSec, communityClock = origCycle, origClock
		setActiveConsequence("", 0)
	}()
	projectCycleSec = 3600
	now := int64(3600 * 99) // relay_grid
	communityClock = func() int64 { return now }

	db, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.db.Close()
	seedActivity(t, db, "p1", now-3600)
	seedActivity(t, db, "p2", now-86400)
	seedActivity(t, db, "p3", now-6*86400)
	seedActivity(t, db, "old", now-10*86400)

	view := db.communityState("p1", now)
	wantTarget := 3 * projectDefForCycle(99).BasePerPilot
	if view == nil || view.ActivePilots != 3 || view.Target != wantTarget {
		t.Fatalf("expected 3 active pilots and target %d, got %+v", wantTarget, view)
	}
	// Adding a 4th active pilot mid-cycle must not alter frozen target.
	seedActivity(t, db, "p4", now+10)
	if again := db.communityState("p1", now+10); again.Target != wantTarget {
		t.Fatalf("target changed mid-cycle: %d vs %d", again.Target, wantTarget)
	}
}

func TestCommunityExactOnceAndRestart(t *testing.T) {
	dir := t.TempDir()
	origCycle, origClock := projectCycleSec, communityClock
	defer func() {
		projectCycleSec, communityClock = origCycle, origClock
		setActiveConsequence("", 0)
	}()
	projectCycleSec = 3600
	now := int64(3600 * 99)
	communityClock = func() int64 { return now }

	db, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	p1 := Profile{Name: "Alpha"}
	saveTestProfile(t, db, "p1", p1)
	if _, err := db.begin("p1", "run-1", p1, reservation{Real: true}); err != nil {
		_ = db.db.Close()
		t.Fatal(err)
	}
	res := outcome{Report: RunReport{
		Outcome: "extracted", Real: true, Cores: 2, Amber: 15,
		fieldRecord: fieldRecord{ActiveTicks: 180, Discoveries: 2},
	}}
	_, rep, err := db.settle("p1", "run-1", res)
	if err != nil || rep.ProjectContrib <= 0 {
		_ = db.db.Close()
		t.Fatalf("expected positive contribution, err=%v contrib=%d", err, rep.ProjectContrib)
	}
	firstProg := db.communityState("p1", now+20).Progress
	if _, _, err := db.settle("p1", "run-1", res); err != nil {
		_ = db.db.Close()
		t.Fatal(err)
	}
	if got := db.communityState("p1", now+25).Progress; got != firstProg {
		_ = db.db.Close()
		t.Fatalf("replayed receipt duplicated contribution: %d vs %d", got, firstProg)
	}
	wantTarget := db.communityState("p1", now+25).Target
	_ = db.db.Close()

	db2, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.db.Close()
	after := db2.communityState("p1", now+30)
	if after.Progress != firstProg || after.Target != wantTarget {
		t.Fatalf("restart lost state: prog=%d/%d target=%d/%d", after.Progress, firstProg, after.Target, wantTarget)
	}
}

func TestCommunitySuccessClaimAndSafeFailureConsequence(t *testing.T) {
	dir := t.TempDir()
	origCycle, origClock := projectCycleSec, communityClock
	defer func() {
		projectCycleSec, communityClock = origCycle, origClock
		setActiveConsequence("", 0)
	}()
	projectCycleSec = 3600
	now := int64(3600 * 99) // relay_grid (BasePerPilot=12)
	communityClock = func() int64 { return now }

	db, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.db.Close()

	p1 := Profile{Name: "Hero", Bank: 10}
	p1.Stash[2] = 1
	saveTestProfile(t, db, "p1", p1)
	if _, err := db.begin("p1", "run-win", p1, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	winRes := outcome{Report: RunReport{
		Outcome: "extracted", Real: true, Cores: 5,
		fieldRecord: fieldRecord{ActiveTicks: 180},
	}}
	if _, _, err := db.settle("p1", "run-win", winRes); err != nil {
		t.Fatal(err)
	}
	st := db.communityState("p1", now+10)
	if st.Status != "succeeded" || len(st.Claimable) != 1 {
		t.Fatalf("expected succeeded project with 1 claimable reward, got %+v", st)
	}
	cycleStr := strconv.FormatInt(st.Cycle, 10)
	afterClaim, err := db.shop("p1", Input{Work: "claim_project", Target: cycleStr, Request: "cl1"})
	if err != nil || afterClaim.Bank <= p1.Bank {
		t.Fatalf("expected successful project claim, err=%v bank=%d", err, afterClaim.Bank)
	}
	if _, err := db.shop("p1", Input{Work: "claim_project", Target: cycleStr, Request: "cl2"}); err == nil {
		t.Fatal("second claim on same cycle should be rejected")
	}

	// Cycle 100 expires failed -> temporary consequence applies with ZERO gear loss.
	now = int64(3600 * 100)
	_ = db.communityState("p1", now)
	now = int64(3600*101) + 10
	nextView := db.communityState("p1", now)
	if nextView.ConsequenceKind != "early_surge" || !communityEarlySurge() {
		t.Fatalf("expected early_surge consequence after failed cycle 100, got %+v", nextView)
	}
	loaded, err := db.load("p1")
	if err != nil || loaded.Stash[2] != 1 {
		t.Fatalf("expired failed project must never remove essential equipment: stash[2]=%d", loaded.Stash[2])
	}
}
