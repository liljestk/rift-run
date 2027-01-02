//go:build !js

package main

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

func seedV5Ledger(t *testing.T, dir string) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(dir, ledgerFile))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(schema + "PRAGMA user_version=5;"); err != nil {
		t.Fatal(err)
	}
	legacyStash := make([]int, 343)
	legacyStash[20] = 2
	legacyResearch := make([]bool, 26)
	legacyResearch[0] = true
	body, err := json.Marshal(map[string]any{
		"Name":   "V5Pilot",
		"Bank":   40,
		"XP":     12,
		"Stash":  legacyStash,
		"Career": map[string]any{"RealXP": 150, "Cores": 2, "Research": legacyResearch},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO profiles(id,body) VALUES(?,?)", "p1", body); err != nil {
		t.Fatal(err)
	}
	reserved, _ := json.Marshal(reservation{Real: true, Gear: 20})
	pending, _ := json.Marshal(outcome{
		Report: RunReport{Outcome: "extracted", Real: true, Amber: 8, Weapons: []int{20}, Kills: 2},
		Moves:  []itemMove{{copyRef{"run1/weapon", "checkout"}, "weapon", 20, "banked"}},
	})
	if _, err := db.Exec("INSERT INTO item_moves(token,source,run,kind,item,action) VALUES(?,?,?,?,?,?)",
		"run1/weapon", "stash", "run1", "weapon", 20, "checkout"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO expeditions(id,owner,reserved,pending) VALUES(?,?,?,?)",
		"run1", "p1", reserved, pending); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSchema5To6MigrationAndBackfill(t *testing.T) {
	dir := t.TempDir()
	seedV5Ledger(t, dir)
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.db.Close()
	var version int
	if err := l.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("version=%d err=%v", version, err)
	}
	p, err := l.load("p1")
	if err != nil {
		t.Fatal(err)
	}
	if p.Stash[20] != 3 || p.Bank != 48 || p.XP != 12 {
		t.Fatalf("unexpected migrated profile: stash=%d bank=%d xp=%d", p.Stash[20], p.Bank, p.XP)
	}
	if !p.Career.Journal.hasWeapon(20) {
		t.Fatal("expected WeaponsSeen backfill for weapon 20")
	}
	pCopy := p
	if pCopy != p {
		t.Fatal("Profile must stay comparable")
	}
}

func TestWave0CatalogAndCommands(t *testing.T) {
	if storageSize != 346 || len(tools) != 346 {
		t.Fatalf("storageSize=%d len(tools)=%d", storageSize, len(tools))
	}
	wantNames := map[int]string{
		lastAvalancheID: "Last Avalanche",
		landlordID:      "Landlord",
		dinnerBellID:    "Dinner Bell",
	}
	for id, name := range wantNames {
		if tools[id].Name != name || !physicalWeapon(id) {
			t.Fatalf("named weapon %d: got %q", id, tools[id].Name)
		}
	}
	if len(content.Enemies.Entries) != 21 {
		t.Fatalf("expected 21 enemies, got %d", len(content.Enemies.Entries))
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"move","UseGadget":true,"Signal":2}`)); err != nil {
		t.Fatalf("valid move gadget/signal rejected: %v", err)
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"move","Signal":5}`)); err == nil {
		t.Fatal("invalid signal 5 accepted")
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"join","Join":true,"Gadget":2}`)); err != nil {
		t.Fatalf("valid join gadget rejected: %v", err)
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"join","Join":true,"Gadget":4}`)); err == nil {
		t.Fatal("invalid join gadget 4 accepted")
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"loadout","Request":"r1","KitSlot":1,"KitName":"Boss Kit","Gadget":1}`)); err != nil {
		t.Fatalf("valid loadout command rejected: %v", err)
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"loadout","Request":"r1","KitSlot":3,"KitName":"Bad"}`)); err == nil {
		t.Fatal("invalid kit slot 3 accepted")
	}
}
