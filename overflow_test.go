package main

import "testing"

func TestStashOverflowRecoveryTray(t *testing.T) {
	l := testLedger(t)
	base := fullStashProfile()
	rep := overflowExtractReport()
	bankBefore := base.Bank
	overflowed := hookSettlePackLoot(&base, &rep)
	if overflowed == 0 || !hasOverflow(base.Career) {
		t.Fatalf("expected excess loot routed to Overflow, got overflowed=%d", overflowed)
	}
	assertMasksAndAmber(t, base, bankBefore)
	assertDeployBlockedByOverflow(t, l, base)
	assertClearAndSellOverflow(t, &base)
	assertDeathKeepsOnlySecure(t)
}

func fullStashProfile() Profile {
	var base Profile
	base.Bank = 10
	for i := range baseStashCap {
		base.Stash[loanerWeapons+i] = 1
	}
	return base
}

func overflowExtractReport() RunReport {
	return RunReport{
		Outcome:  "extracted",
		Real:     true,
		Headlamp: true,
		PackLoot: []packItem{
			makeLootPackItem("scrap_steel", 3),
			makeLootPackItem("medkit", 2),
			makeLootPackItem("relic_compass", 1),
			makeLootPackItem("schematic_pistol", 1),
		},
		SecureLoot: []packItem{makeLootPackItem("vault_keycard", 1)},
	}
}

func assertMasksAndAmber(t *testing.T, base Profile, bankBefore int) {
	t.Helper()
	if got := base.Career.RelicMask & relicBit("relic_compass"); got == 0 {
		t.Fatal("relic mask not marked without using stash slots")
	}
	if got := base.Career.SchematicMask & schematicBit("schematic_pistol"); got == 0 {
		t.Fatal("schematic mask not marked without using stash slots")
	}
	if base.Bank <= bankBefore {
		t.Fatalf("expected amber bonus for relic+schematic: before=%d after=%d", bankBefore, base.Bank)
	}
}

func assertDeployBlockedByOverflow(t *testing.T, l *ledger, base Profile) {
	t.Helper()
	if err := saveProfileDirect(l, "ovf", base); err != nil {
		t.Fatal(err)
	}
	s := &session{id: "1", key: "ovf", profile: base}
	h := &hub{store: l, pool: newRooms(40), clients: map[string]*session{"1": s}}
	h.pool.lobby.Players["1"] = &Pilot{Status: "ready"}
	h.deploy(s, h.pool.lobby.Players["1"], Input{Join: true, Real: true, SectorID: "outer_ridge"})
	if s.feed.failure != "Clear Post-Raid Recovery Tray before deploying" {
		t.Fatalf("expected deploy block error, got %q", s.feed.failure)
	}
}

func assertClearAndSellOverflow(t *testing.T, base *Profile) {
	t.Helper()
	base.Stash[loanerWeapons] = 0
	if !base.craft(Input{Work: "clear_overflow", Request: "co1"}) || base.Career.Keycards != 1 {
		t.Fatalf("expected vault_keycard deposited first, got keycards=%d overflow=%+v", base.Career.Keycards, base.Career.Overflow)
	}
	base.Stash[loanerWeapons+1] = 0
	if !base.craft(Input{Work: "clear_overflow", Request: "co2"}) || base.Career.MatBank[matIndex("scrap_steel")] != 3 {
		t.Fatalf("expected scrap_steel deposited, got %+v", base.Career.MatBank)
	}
	bankBeforeSell := base.Bank
	if !base.craft(Input{Work: "sell_overflow", Target: "2", Request: "so0"}) || base.Bank <= bankBeforeSell {
		t.Fatalf("sell_overflow slot 2 failed: bank=%d before=%d ovf=%+v", base.Bank, bankBeforeSell, base.Career.Overflow)
	}
	if !base.craft(Input{Work: "sell_overflow", Target: "all", Request: "so1"}) || hasOverflow(base.Career) {
		t.Fatalf("sell_overflow all failed: %+v", base.Career.Overflow)
	}
}

func assertDeathKeepsOnlySecure(t *testing.T) {
	t.Helper()
	deathRep := RunReport{
		Outcome:    "lost",
		Real:       true,
		SecureLoot: []packItem{makeLootPackItem("encrypted_drive", 1)},
		PackLoot:   []packItem{makeLootPackItem("scrap_steel", 5)},
		Headlamp:   true,
	}
	var deathProf Profile
	hookSettlePackLoot(&deathProf, &deathRep)
	if deathProf.Career.SchematicMask&schematicBit("encrypted_drive") == 0 {
		t.Fatal("death lost encrypted_drive from SecureLoot")
	}
	if deathProf.Career.MatBank[matIndex("scrap_steel")] != 0 || deathProf.Career.Headlamps != 0 {
		t.Fatalf("death leaked non-secure loot: %+v", deathProf.Career)
	}
}

func saveProfileDirect(l *ledger, key string, p Profile) error {
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	if err := saveProfile(tx, key, p); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
