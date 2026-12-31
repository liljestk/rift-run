package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A process exit after recording the result must pay out the original
// extraction exactly once, even if a later call supplies a different outcome.
func TestRestartDuringPayout(t *testing.T) {
	dir := t.TempDir()
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	beginEmpty(t, l, "pilot", "id")
	const fail = `CREATE TEMP TRIGGER fail BEFORE UPDATE OF receipt ON expeditions BEGIN SELECT RAISE(FAIL,'disk failure'); END`
	if _, err = l.db.Exec(fail); err != nil {
		t.Fatal(err)
	}
	result := outcome{Report: RunReport{Outcome: "extracted", Amber: 7, Weapons: []int{22}}}
	result.Moves = []itemMove{worldItem("1", "weapon", 22)}
	if _, _, err = l.settle("pilot", "id", result); err == nil {
		t.Fatal("expected failure")
	}
	if err = l.db.Close(); err != nil {
		t.Fatal(err)
	}
	l, err = openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.db.Close()
	saved, recovered, err := l.resume("pilot")
	if recovered == nil || recovered.Amber != 7 {
		t.Fatal("missing recovery receipt")
	}
	if err != nil || saved.Runs != 1 || saved.Bank != 7 || saved.Stash[22] != 1 {
		t.Fatal("missing recovery", err)
	}
	replayed, receipt, err := l.settle("pilot", "id", outcome{Report: RunReport{Outcome: "lost"}})
	if err != nil || replayed != saved || receipt.Outcome != "extracted" {
		t.Fatal("duplicate after recovery", err)
	}
}

func TestCheckoutRollback(t *testing.T) {
	stock := qualified(Profile{})
	stock.Stash[2] = 1
	l := fundedLedger(t, stock)
	const fail = `CREATE TEMP TRIGGER fail BEFORE UPDATE ON profiles BEGIN SELECT RAISE(FAIL,'disk failure'); END`
	if _, err := l.db.Exec(fail); err != nil {
		t.Fatal(err)
	}
	loadout := reservation{Real: true, Gear: 2}
	if _, err := l.begin("test", "id", stock, loadout); err == nil {
		t.Fatal("expected failed checkout")
	}
	if saved, err := l.load("test"); err != nil || saved != stock {
		t.Fatal("lost loadout", err)
	}
	if _, err := l.db.Exec("DROP TRIGGER fail"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.begin("test", "id", stock, loadout); err != nil {
		t.Fatal("orphan expedition", err)
	}
}

func TestMigrationRollback(t *testing.T) {
	dir := t.TempDir()
	good, bad := strings.Repeat("a", 64), strings.Repeat("b", 64)
	write := func(key, raw string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, key+".json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(good, `{"Bank":5}`)
	write(bad, "{")
	if l, err := openLedger(dir); err == nil {
		l.db.Close()
		t.Fatal("partial import")
	}
	write(bad, `{"Bank":6}`)
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.db.Close()
	for key, want := range map[string]int{good: 5, bad: 6} {
		if p, err := l.load(key); err != nil || p.Bank != want || p.Earned != want {
			t.Fatal("retry import failed", err)
		}
	}
}
func TestInterruptedLoadoutReceipt(t *testing.T) {
	stock := qualified(Profile{})
	stock.Stash[2] = 1
	l := fundedLedger(t, stock)
	if _, err := l.begin("test", "first", stock, reservation{Real: true, Gear: 2}); err != nil {
		t.Fatal(err)
	}
	if err := l.transact(recoverActive); err != nil {
		t.Fatal(err)
	}
	p, rep, err := l.resume("test")
	if err != nil || rep == nil || rep.Outcome != "interrupted" || p != stock {
		t.Fatal("refund receipt", err)
	}
	var count int
	if err = l.db.QueryRow("SELECT count(*) FROM item_moves WHERE action='refunded'").Scan(&count); err != nil || count != 1 {
		t.Fatal(err)
	}
	if _, err = l.begin("test", "second", p, reservation{}); err != nil {
		t.Fatal(err)
	}
	if _, rep, err = l.resume("test"); err != nil || rep != nil {
		t.Fatal("stale receipt", err)
	}
}
