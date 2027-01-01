package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func worldItem(tag, kind string, id int) itemMove {
	return itemMove{copyRef{"test/loot/" + tag, "world"}, kind, id, "banked"}
}

func beginEmpty(t *testing.T, l *ledger, key, run string) {
	t.Helper()
	if _, err := l.begin(key, run, Profile{}, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
}

func commitDrop(t *testing.T, l *ledger, r *Raid, p *Pilot, key, run string) {
	t.Helper()
	r.recordLoss(p, "disconnect")
	r.drop(p)
	if _, _, err := l.settle(key, run, outcome{Report: *p.Report, Moves: p.transfers()}); err != nil {
		t.Fatal(err)
	}
}

func TestCopyChain(t *testing.T) {
	stock := qualified(Profile{})
	stock.Stash[7] = 1
	l := fundedLedger(t, stock)
	r := gameRoom(44, false, true)
	r.Caches = nil
	a := deploy(Input{Gear: 7}, stock)
	r.track(&a, "first")
	if _, err := l.begin("test", "first", stock, reservation{Real: true, Gear: 7}); err != nil {
		t.Fatal(err)
	}
	a.takeWeapon(Cache{Gear: 7, ref: r.newCopy()})
	commitDrop(t, l, r, &a, "test", "first")
	b := deploy(Input{}, Profile{})
	beginEmpty(t, l, "two", "second")
	r.track(&b, "second")
	r.pickup(&b)
	r.pickup(&b)
	if len(b.Bag) != 2 || b.copies.weapons[0].Token == b.copies.weapons[1].Token {
		t.Fatal("merged identical copies")
	}
	commitDrop(t, l, r, &b, "two", "second")
	c := deploy(Input{}, Profile{})
	beginEmpty(t, l, "three", "third")
	r.track(&c, "third")
	r.pickup(&c)
	r.pickup(&c)
	recordExtract(&c)
	result := outcome{Report: *c.Report, Moves: c.transfers()}
	saved, _, err := l.settle("three", "third", result)
	if err != nil || saved.Stash[7] != 2 {
		t.Fatal("chain settlement", err)
	}
	beginEmpty(t, l, "other", "fourth")
	if _, _, err = l.settle("other", "fourth", result); err == nil {
		t.Fatal("same drop banked twice")
	}
	if err = l.transact(recoverActive); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"test", "two", "other"} {
		p, err := l.load(key)
		if err != nil || p.Stash[7] != 0 {
			t.Fatal("recovered someone else's gear", err)
		}
	}
}

func TestArmorCustody(t *testing.T) {
	stock := qualified(Profile{})
	stock.Locker[0] = 1
	l := fundedLedger(t, stock)
	p := deploy(Input{Armor: outfit{1}}, stock)
	r := gameRoom(3, false, true)
	r.track(&p, "run")
	if _, err := l.begin("test", "run", stock, reservation{Real: true, Armor: p.Armor}); err != nil {
		t.Fatal(err)
	}
	r.Caches = nil
	r.bossCache(Cache{Gear: -1, Armor: 4, Strength: 33, Point: p.Point})
	raw, err := json.Marshal(r.Caches)
	if err != nil || bytes.Contains(raw, []byte("run/loot")) {
		t.Fatal("private token on wire")
	}
	r.pickup(&p)
	p.hurt(34)
	recordExtract(&p)
	moves := p.transfers()
	if len(moves) != 2 || moves[0].Action != "replaced" || moves[1].Action != "broken" {
		t.Fatal(moves)
	}
	saved, _, err := l.settle("test", "run", outcome{Report: *p.Report, Moves: moves})
	if err != nil || saved.Locker != ([15]int{}) {
		t.Fatal("discarded plate banked", err)
	}
}

func TestInvalidTransferRollback(t *testing.T) {
	l := testLedger(t)
	beginEmpty(t, l, "pilot", "run")
	rep := RunReport{Outcome: "extracted", Weapons: []int{2}}
	valid := worldItem("1", "weapon", 2)
	forged := valid
	forged.Source = "drop/unknown"
	for _, moves := range [][]itemMove{nil, {worldItem("1", "weapon", 3)}, {forged}, {valid, valid}} {
		if _, _, err := l.settle("pilot", "run", outcome{Report: rep, Moves: moves}); err == nil {
			t.Fatal("accepted invalid moves")
		}
	}
	saved, _, err := l.settle("pilot", "run", outcome{Report: rep, Moves: []itemMove{valid}})
	if err != nil || saved.Stash[2] != 1 {
		t.Fatal("retry after rejected transfer", err)
	}
}

func TestMarkLiquidatedPrefersWorld(t *testing.T) {
	l := testLedger(t)
	tx, err := l.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO item_moves(token,source,run,kind,item,action) VALUES
		('c1','checkout','rP','weapon',?,'banked'),
		('w1','world','rP','weapon',?,'banked')`, legacy, legacy); err != nil {
		t.Fatal(err)
	}
	if err := markLiquidatedWeapons(tx, "rP", []int{legacy}); err != nil {
		t.Fatal(err)
	}
	var src string
	if err := tx.QueryRow("SELECT source FROM item_moves WHERE run='rP' AND action='sold'").Scan(&src); err != nil || src != "world" {
		t.Fatalf("expected world copy liquidated first, got source=%q err=%v", src, err)
	}
}
