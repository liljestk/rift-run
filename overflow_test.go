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
	testPartialAmmoExtractionAndOverflowMerge(t)
	testOverflowLiquidationAndCustody(t)
	testLootSwapAndDropCustody(t)
	testSameRunReclaimAndUncommittedGate(t)
}

func testSameRunReclaimAndUncommittedGate(t *testing.T) {
	t.Helper()
	const w1 = legacy
	const w2 = legacy + patterns*perks
	stock := qualified(Profile{})
	stock.Stash[w1] = 1
	l := fundedLedger(t, stock)
	if _, err := l.begin("test", "runR", stock, reservation{Real: true, Gear: w1}); err != nil {
		t.Fatal(err)
	}
	r := newContainerTestRaid("outer_ridge")
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: w1}, stock)
	rival := deploy(Input{Real: true, SectorID: "outer_ridge"}, Profile{})
	p.Point, rival.Point = r.Starts[0], r.Starts[0]
	p.release = new(bool)
	r.Players["test"], r.Players["rival"] = &p, &rival
	r.track(&p, "runR")
	r.track(&rival, "runB")
	p.pilotM2.pack.Items = append(p.pilotM2.pack.Items,
		packItem{DefID: "weapon", Category: "weapon", ToolID: w1, Qty: 1, ref: p.copies.weapons[0]})
	p.Bag, p.Ammo, p.copies.weapons[0] = nil, nil, copyRef{}
	// lootDrop -> rival blocked while live/uncommitted -> owner lootTake reclaims original ref.
	r.containers = nil
	if !hookHandleLootAction(r, &p, Input{LootAction: "drop", PackSlot: 0}) {
		t.Fatal("lootDrop failed")
	}
	cid := r.containers[len(r.containers)-1].ID
	if hookHandleLootAction(r, &rival, Input{LootAction: "take", LootContainer: cid, LootSlot: 0}) {
		t.Fatal("rival stole uncommitted live weapon drop")
	}
	if !hookHandleLootAction(r, &p, Input{LootAction: "take", LootContainer: cid, LootSlot: 0}) {
		t.Fatal("owner failed same-run lootTake reclaim")
	}
	// lootSwap out -> lootSwap back restores original ref before settling.
	r.containers = []lootContainer{{
		ID: 88, Kind: "armory_case", Point: p.Point,
		Items: []packItem{{DefID: "weapon", Category: "weapon", ToolID: w2, Qty: 1}},
	}}
	if !hookHandleLootAction(r, &p, Input{LootAction: "swap", LootContainer: 88, LootSlot: 0, PackSlot: 0}) {
		t.Fatal("first lootSwap failed")
	}
	if !hookHandleLootAction(r, &p, Input{LootAction: "swap", LootContainer: 88, LootSlot: 0, PackSlot: 0}) {
		t.Fatal("second lootSwap reclaim failed")
	}
	recordExtract(&p)
	saved, _, err := l.settle("test", "runR", outcome{Report: *p.Report, Moves: p.transfers()})
	if err != nil || saved.Stash[w1] != 1 {
		t.Fatalf("same-run reclaim settle failed: err=%v stash=%d", err, saved.Stash[w1])
	}
}

func testPartialAmmoExtractionAndOverflowMerge(t *testing.T) {
	t.Helper()
	var prof Profile
	def, _ := lootByID("ammo_kinetic")
	rep := RunReport{
		Outcome: "extracted", Real: true,
		PackLoot: []packItem{{DefID: "ammo_kinetic", Category: "ammo", Qty: 2, Loaded: 5}},
	}
	hookSettlePackLoot(&prof, &rep)
	cal := ammoIndex("kinetic")
	if prof.Career.AmmoStock[cal] != 1 || rep.LiquidatedAmber <= 0 || rep.LiquidatedAmber >= def.Value {
		t.Fatalf("partial ammo box wrong settlement: stock=%d liq=%d", prof.Career.AmmoStock[cal], rep.LiquidatedAmber)
	}
	var trayProf Profile
	pushOverflow(&trayProf, nil, packItem{DefID: "ammo_kinetic", Category: "ammo", Qty: 1, Loaded: 5})
	pushOverflow(&trayProf, nil, packItem{DefID: "ammo_kinetic", Category: "ammo", Qty: 1, Loaded: 0})
	if trayProf.Career.Overflow[0].Loaded != 5 || trayProf.Career.Overflow[1].Qty != 1 {
		t.Fatalf("pushOverflow merged partial ammo box: %+v", trayProf.Career.Overflow[:2])
	}
}

func testOverflowLiquidationAndCustody(t *testing.T) {
	t.Helper()
	stock := fullStashProfile()
	stock.Stash[loanerWeapons+10] = 0
	const rifle = legacy + 3*patterns*perks
	if got, want := overflowItemValue(packItem{DefID: "weapon", ToolID: rifle, Qty: 1}), weaponSellPrice(rifle); got != want {
		t.Fatalf("overflowItemValue(weapon %d)=%d, want %d", rifle, got, want)
	}
	if got, want := overflowItemValue(packItem{DefID: "armor", ArmorID: 1, Qty: 1}), armorSellPrice(1); got != want {
		t.Fatalf("overflowItemValue(armor 1)=%d, want %d", got, want)
	}
	stock.Career.Research[4+3] = true
	stock.Career.Research[armorProject] = true
	stock.Career.RealXP = workshop.Thresholds[maxLevel-1]
	stock.Stash[rifle] = 1
	l := fundedLedger(t, stock)
	next, err := l.begin("test", "runL", stock, reservation{Real: true, Gear: rifle})
	if err != nil {
		t.Fatal(err)
	}
	// Fill Stash back to cap (40) and fill all 24 Overflow slots so rifle auto-liquidates.
	next.Stash[loanerWeapons+10] = 1
	for i := range maxOverflow {
		next.Career.Overflow[i] = packItem{DefID: "vault_keycard", Category: "keycard", Qty: 1}
	}
	if err := saveProfileDirect(l, "test", next); err != nil {
		t.Fatal(err)
	}
	r := newContainerTestRaid("outer_ridge")
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: rifle}, stock)
	r.Players["test"] = &p
	r.track(&p, "runL")
	p.pilotM2.pack.Items = append(p.pilotM2.pack.Items,
		packItem{DefID: "weapon", Category: "weapon", ToolID: rifle, Qty: 1, ref: p.copies.weapons[0]})
	p.Bag, p.Ammo, p.copies.weapons[0] = nil, nil, copyRef{}
	recordExtract(&p)
	saved, rep, err := l.settle("test", "runL", outcome{Report: *p.Report, Moves: p.transfers()})
	if err != nil || rep.LiquidatedAmber <= 0 || saved.Bank <= next.Bank {
		t.Fatalf("expected liquidated weapon settlement: err=%v rep=%+v bank=%d/%d", err, rep, saved.Bank, next.Bank)
	}
	var action string
	const q = "SELECT action FROM item_moves WHERE run='runL' AND source='checkout' AND kind='weapon'"
	if err := l.db.QueryRow(q).Scan(&action); err != nil || action != "sold" {
		t.Fatalf("expected liquidated weapon move marked sold, got action=%q err=%v", action, err)
	}
}

func testLootSwapAndDropCustody(t *testing.T) {
	t.Helper()
	const w1 = legacy
	const w2 = legacy + patterns*perks
	stock := qualified(Profile{})
	stock.Stash[w1] = 1
	l := fundedLedger(t, stock)
	if _, err := l.begin("test", "run1", stock, reservation{Real: true, Gear: w1}); err != nil {
		t.Fatal(err)
	}
	r := newContainerTestRaid("outer_ridge")
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: w1}, stock)
	p.Point = r.Starts[0]
	r.Players["test"] = &p
	r.track(&p, "run1")
	p.pilotM2.pack.Items = append(p.pilotM2.pack.Items,
		packItem{DefID: "weapon", Category: "weapon", ToolID: w1, Qty: 1, ref: p.copies.weapons[0]})
	p.Bag, p.Ammo, p.copies.weapons[0] = nil, nil, copyRef{}
	r.containers = []lootContainer{{
		ID: 99, Kind: "armory_case", Point: p.Point,
		Items: []packItem{{DefID: "weapon", Category: "weapon", ToolID: w2, Qty: 1}},
	}}
	if !hookHandleLootAction(r, &p, Input{LootAction: "swap", LootContainer: 99, LootSlot: 0, PackSlot: 0}) {
		t.Fatal("lootSwap failed")
	}
	recordExtract(&p)
	if err := validateHaul(outcome{Report: *p.Report, Moves: p.transfers()}); err != nil {
		t.Fatalf("validateHaul after lootSwap failed custody: %v", err)
	}
	if !hookHandleLootAction(r, &p, Input{LootAction: "drop", PackSlot: 0}) {
		t.Fatal("lootDrop failed")
	}
	recordExtract(&p)
	if _, _, err := l.settle("test", "run1", outcome{Report: *p.Report, Moves: p.transfers()}); err != nil {
		t.Fatalf("settle after lootSwap+lootDrop failed custody: %v", err)
	}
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
