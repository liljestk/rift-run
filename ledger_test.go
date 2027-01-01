package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func testLedger(t testing.TB) *ledger {
	t.Helper()
	l, err := openLedger(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l.db.Close(); err != nil {
			t.Error(err)
		}
	})
	return l
}

func activeProfile(t *testing.T, h *hub, s *session) {
	t.Helper()
	h.store = testLedger(t)
	s.expedition = "run"
	if _, err := h.store.begin(s.key, s.expedition, s.profile, reservation{Real: s.real}); err != nil {
		t.Fatal(err)
	}
}

func TestImportAndRecovery(t *testing.T) {
	dir := t.TempDir()
	key := strings.Repeat("a", 64)
	path := filepath.Join(dir, key+".json")
	raw := `{"Bank":5,"Earned":12,"Name":"A","IP":"lan","XP":9,"Locker":[1],"Stash":[0,0,2],"Unlocked":8,"Runs":2,"Completed":3}`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := Profile{Bank: 5, Earned: 12, Name: "A", IP: "lan", XP: 9, Runs: 2}
	// Schema 3 converts the legacy Completed bits into mission ID records.
	before.recordMission("salvage")
	before.recordMission("blackout")
	before.Locker[0] = 1
	before.Stash[2], before.Stash[3] = 2, 1
	before.Career.Journal.markWeapon(2)
	before.Career.Journal.markWeapon(3)
	var backup string
	if err = l.db.QueryRow("SELECT legacy_backup FROM profiles WHERE id=?", key).Scan(&backup); err != nil || backup != raw {
		t.Fatal("missing backup", err)
	}
	if p, err := l.load(key); err != nil || p != before {
		t.Fatal("import changed progress", err)
	}
	before = qualified(before)
	checkReservation(t, l, key, before)
	if err = l.db.Close(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil || string(original) != raw {
		t.Fatal("legacy file changed", err)
	}
	if err = os.WriteFile(path, []byte("malformed"), 0600); err != nil {
		t.Fatal(err)
	}
	l, err = openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.db.Close()
	after, rep, err := l.settle(key, "one", outcome{Report: RunReport{Outcome: "extracted", Amber: 100}})
	if err != nil || after != before || rep.Outcome != "interrupted" {
		t.Fatal("incorrect recovery", err)
	}
}

func TestInvalidMigration(t *testing.T) {
	for _, raw := range []string{"null", "{", `{"Stash":[-1]}`, `{"XP":-1}`, `{"Locker":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,1]}`} {
		if _, err := decodeLegacy([]byte(raw)); err == nil {
			t.Fatal("accepted invalid legacy profile", raw)
		}
	}
}

func TestAtomicReceipt(t *testing.T) {
	l := testLedger(t)
	if _, err := l.begin("key", "id", Profile{}, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	result := outcome{Mission: 1, Report: RunReport{Outcome: "extracted", Amber: 3, Bonus: 6, Weapons: []int{2}, Armor: outfit{1}}}
	result.Moves = []itemMove{worldItem("1", "weapon", 2), worldItem("2", "armor", 1)}
	if _, err := l.db.Exec("CREATE TRIGGER broken BEFORE UPDATE OF receipt ON expeditions BEGIN SELECT RAISE(FAIL,'disk failure'); END"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.settle("key", "id", result); err == nil {
		t.Fatal("expected write failure")
	}
	if p, err := l.load("key"); err != nil || p != (Profile{}) {
		t.Fatal("partial payout", err)
	}
	if _, err := l.db.Exec("DROP TRIGGER broken"); err != nil {
		t.Fatal(err)
	}
	p, rep, err := l.settle("key", "id", outcome{})
	expected := Profile{Bank: 9, Earned: 9, Runs: 1}
	expected.Career.RealXP = 60
	expected.Career.Journal.BestAmber = 9
	expected.Career.Journal.markWeapon(2)
	expected.recordMission("blackout")
	expected.Locker[0] = 1
	expected.Stash[2] = 1
	if err != nil || p != expected {
		t.Fatal("settlement", err)
	}
	q, duplicate, err := l.settle("key", "id", outcome{})
	if err != nil || p != q || !reflect.DeepEqual(rep, duplicate) {
		t.Fatal("duplicate paid", err)
	}
	if _, _, err = l.settle("wrong", "id", result); err == nil {
		t.Fatal("cross-profile receipt")
	}
}

func checkReservation(t *testing.T, l *ledger, key string, before Profile) {
	t.Helper()
	if err := l.transact(func(tx *sql.Tx) error { return saveProfile(tx, key, before) }); err != nil {
		t.Fatal(err)
	}
	items := reservation{Real: true, Gear: 3, Armor: outfit{1}}
	next, err := l.begin(key, "one", before, items)
	if err != nil || next.Stash[3] != 0 || next.Locker[0] != 0 {
		t.Fatal("checkout", err)
	}
	if _, err = l.begin(key, "two", next, reservation{}); err == nil {
		t.Fatal("duplicate deployment")
	}
	bought, err := l.shop(key, Input{Buy: 2})
	if err == nil || bought.Bank != 5 {
		t.Fatal("shop allowed in raid")
	}
}
