package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// Start with legacy on-disk JSON, without using the current Profile marshaler.
// This catches accidental default credits and reusing a request after restart.
func TestUpgradeAndWorkshopRestart(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, ledgerFile))
	if err != nil {
		t.Fatal(err)
	}
	const v3 = `
 PRAGMA user_version=3;
 CREATE TABLE profiles (id TEXT PRIMARY KEY,body BLOB,legacy_backup BLOB);
 CREATE TABLE expeditions (id TEXT PRIMARY KEY,owner TEXT,reserved BLOB,pending BLOB,receipt BLOB);
 INSERT INTO profiles VALUES('key','{"Bank":5,"XP":70,"Stash":[0,0,1],"Locker":[1],"Campaign":2}',NULL);
 INSERT INTO expeditions VALUES('old','key','{"Real":true,"Gear":0}',
 '{"Report":{"Outcome":"extracted","Amber":5,"Cores":1}}',NULL);`
	if _, err = db.Exec(v3); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	saved, rep, err := l.resume("key")
	if err != nil || rep == nil || saved.Bank != 10 || saved.XP != 70 || saved.Career.Cores != 0 || saved.Campaign != 2 {
		t.Fatal("old result", err)
	}
	if saved.Locker[0] != 1 || saved.Stash[2] != 1 || saved.Career.eligible("w2") {
		t.Fatal("legacy stock changed")
	}
	testCommittedSpend(t, l, dir, saved)
}

func testCommittedSpend(t *testing.T, l *ledger, dir string, saved Profile) {
	t.Helper()
	if _, err := l.begin("key", "new", saved, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	result := outcome{Report: RunReport{Real: true, Outcome: "extracted", Cores: 1, Parts: parts{Scrap: 1}}}
	if _, _, err := l.settle("key", "new", result); err != nil {
		t.Fatal(err)
	}
	project := order("research", "a6", "learn")
	build := order("build", "a6", "make")
	if _, err := l.shop("key", project); err != nil {
		t.Fatal(err)
	}
	before, err := l.shop("key", build)
	if err != nil {
		t.Fatal(err)
	}
	if err = l.db.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer again.db.Close()
	for _, in := range []Input{project, build} {
		after, err := again.shop("key", in)
		if err != nil || after != before || after.Bank != 6 || after.Locker[5] != 1 {
			t.Fatal("lost order receipt", err)
		}
	}
}
