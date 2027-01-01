// Regression tests for M3 Task 3 Fix Round 1/5 review findings.
package main

import "testing"

func verifyWeaponModRegressions(t *testing.T) {
	t.Helper()
	checkDoubleCheckoutModSync(t)
	checkStoreFieldWeaponNoClipLeak(t)
	checkAssistPickupPreservesMods(t)
	checkDeployWeaponModRequiresOwnership(t)
	checkSellPrunesWeaponModCopies(t)
	checkReplaceBagWeaponExtendedMagFromHandgun(t)
}

func verifyArmorLiningRegressions(t *testing.T) {
	t.Helper()
	checkBrokenAndReplacedPlateClearsLining(t)
	checkSellPrunesArmorModCopies(t)
}

// Finding 1: Owning 2 modded copies must pop only 1 per deploy and keep in-memory next == SQLite.
func checkDoubleCheckoutModSync(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	stock := maxedModProfile()
	stock.Stash[w] = 2
	stock.Career.ModCopies[0] = moddedCopy{UID: "w40-1", Kind: "weapon", ItemID: w, Mods: [4]string{"silencer"}}
	stock.Career.ModCopies[1] = moddedCopy{UID: "w40-2", Kind: "weapon", ItemID: w, Mods: [4]string{"compensator"}}
	l := testLedger(t)
	if err := l.create("dup", stock); err != nil {
		t.Fatal(err)
	}
	in := Input{Real: true, SectorID: "outer_ridge", Gear: w}
	p1 := deploy(in, stock)
	items1 := makeReservation(in, stock, &p1)
	next1, err := l.begin("dup", "run1", stock, items1)
	if err != nil {
		t.Fatal(err)
	}
	db1, err := l.load("dup")
	if err != nil || next1 != db1 {
		t.Fatalf("after run1 begin: mem != db (err=%v)\nmem=%+v\ndb=%+v", err, next1.Career.ModCopies[:2], db1.Career.ModCopies[:2])
	}
	if next1.Career.ModCopies[0].Kind != "" || next1.Career.ModCopies[1].Mods[0] != "compensator" {
		t.Fatalf("run1 popped wrong number of copies: %+v", next1.Career.ModCopies[:2])
	}
	// Direct checkout with untracked reservation must not silently pop a ModCopy.
	direct, err := next1.checkout(reservation{Real: true, Gear: w})
	if err != nil || direct.Career.ModCopies[1].Mods[0] != "compensator" {
		t.Fatalf("direct untracked checkout popped ModCopy: %+v err=%v", direct.Career.ModCopies[:2], err)
	}
	// Loss commits run1; second deploy using next1 must succeed against SQLite.
	lossMoves := []itemMove{{copyRef{"run1/weapon", "checkout"}, "weapon", w, "dropped"}}
	if _, _, err := l.settle("dup", "run1", outcome{Report: RunReport{Outcome: "lost", Cause: "disconnect"}, Moves: lossMoves}); err != nil {
		t.Fatal(err)
	}
	p2 := deploy(in, next1)
	items2 := makeReservation(in, next1, &p2)
	next2, err := l.begin("dup", "run2", next1, items2)
	if err != nil {
		t.Fatalf("run2 begin failed after run1 desync: %v", err)
	}
	db2, err := l.load("dup")
	if err != nil || next2 != db2 || next2.Career.ModCopies[1].Kind != "" {
		t.Fatalf("after run2 begin: mem != db or copy remained: %+v err=%v", next2.Career.ModCopies[:2], err)
	}
}

// Finding 2: Breaking or replacing a lined plate with an unlined plate must clear armorLinings/armorUIDs.
func checkBrokenAndReplacedPlateClearsLining(t *testing.T) {
	t.Helper()
	prof := maxedModProfile()
	c := prof.Career
	p := &Pilot{Status: "live", HP: 100, permit: &c, Armor: outfit{1}, Plates: outfit{10}, Capacity: 10}
	p.pilotM3.armorLinings[0] = "cold"
	p.pilotM3.armorUIDs[0] = "a1-1"
	p.hurt(50) // breaks slot 0 plate (10 HP)
	if p.Armor[0] != 0 || p.pilotM3.armorLinings[0] != "" || p.pilotM3.armorUIDs[0] != "" {
		t.Fatalf("broken plate kept lining state: armor=%v lin=%v uid=%v", p.Armor, p.pilotM3.armorLinings, p.pilotM3.armorUIDs)
	}
	// Replacing intact lined plate with stronger unlined plate (both tracked and untracked).
	for _, tracked := range []bool{false, true} {
		q := &Pilot{Status: "live", HP: 100, permit: &c, Armor: outfit{1}, Plates: outfit{8}, Capacity: 8}
		q.pilotM3.armorLinings[0] = "thermal"
		q.pilotM3.armorUIDs[0] = "a1-2"
		if tracked {
			q.copies = startBook("rep", 0, q.Armor)
		}
		if !q.recoverPlate(Cache{Armor: 2, Strength: 18, ref: copyRef{"rep/loot/1", "world"}}) {
			t.Fatal("recoverPlate rejected stronger unlined plate")
		}
		if q.Armor[0] != 2 || q.pilotM3.armorLinings[0] != "" || q.pilotM3.armorUIDs[0] != "" {
			t.Fatalf("tracked=%v replace leaked lining onto unlined plate: lin=%v uid=%v", tracked, q.pilotM3.armorLinings, q.pilotM3.armorUIDs)
		}
	}
}

// Finding 3: Packing an unmodded field weapon while holding extended_mag must use baseline t.Clip.
func checkStoreFieldWeaponNoClipLeak(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	plain := w + 1
	p := modTestPilot(w, 1, "extended_mag")
	r := gameRoom(7, false, true)
	r.SectorID = "outer_ridge"
	if !storeFieldWeaponInPack(r, p, Cache{Gear: plain, ref: r.newCopy()}) {
		t.Fatal("storeFieldWeaponInPack rejected unmodded field weapon")
	}
	it := p.pilotM2.pack.Items[0]
	wantClip := tools[plain].Clip
	if it.Loaded != wantClip || it.Reserve != wantClip*3 {
		t.Fatalf("field weapon inherited extended_mag clip/reserve: got %d/%d want %d/%d", it.Loaded, it.Reserve, wantClip, wantClip*3)
	}
}

// Finding 4: Assisted background pickup restores Slot/Gear and must preserve active weaponMods.
func checkAssistPickupPreservesMods(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	plain := w + 1
	p := modTestPilot(w, 0, "silencer")
	p.input.Assist = true
	p.input.Pick = false
	r := gameRoom(8, false, true)
	r.SectorID = "" // non-sector so takeCacheGear pushes into p.Bag
	if !r.takeCacheGear(p, Cache{Gear: plain, ref: r.newCopy()}) {
		t.Fatal("takeCacheGear rejected assist pickup")
	}
	if p.Slot != 1 || p.Gear != w || p.pilotM3.weaponMods[0] != "silencer" {
		t.Fatalf("assist pickup wiped active weaponMods: slot=%d gear=%d mods=%v", p.Slot, p.Gear, p.pilotM3.weaponMods)
	}
}

// Finding 5: Stale ModCopies entry for an unowned weapon must not populate bagMods[0] on deploy.
func checkDeployWeaponModRequiresOwnership(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	prof := maxedModProfile()
	prof.Stash[w] = 0 // unowned
	prof.Career.ModCopies[0] = moddedCopy{UID: "w40-stale", Kind: "weapon", ItemID: w, Mods: [4]string{"extended_mag"}}
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: w}, prof)
	if hasAnyMod(p.pilotM3.bagMods[0]) || p.pilotM3.bagUIDs[0] != "" || hasAnyMod(p.pilotM3.weaponMods) {
		t.Fatalf("unowned stale ModCopy attached on deploy: bagMods=%v uid=%q active=%v", p.pilotM3.bagMods[0], p.pilotM3.bagUIDs[0], p.pilotM3.weaponMods)
	}
}

func checkSellPrunesWeaponModCopies(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	prof := maxedModProfile()
	prof.Stash[w] = 1
	prof.Career.ModCopies[0] = moddedCopy{UID: "w40-1", Kind: "weapon", ItemID: w, Mods: [4]string{"silencer"}}
	if !sellSingle(&prof, weaponKey(w)) || prof.Career.ModCopies[0].Kind != "" {
		t.Fatalf("sellSingle kept ghost weapon ModCopy: stash=%d mc=%+v", prof.Stash[w], prof.Career.ModCopies[0])
	}
	prof.Stash[w] = 1
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: w}, prof)
	if hasAnyMod(p.pilotM3.bagMods[0]) || hasAnyMod(p.pilotM3.weaponMods) {
		t.Fatalf("new unmodded weapon inherited sold ModCopy: bag=%v active=%v", p.pilotM3.bagMods[0], p.pilotM3.weaponMods)
	}
	prof.Stash[w] = 2
	prof.Career.ModCopies[0] = moddedCopy{UID: "w40-a", Kind: "weapon", ItemID: w, Mods: [4]string{"silencer"}}
	prof.Career.ModCopies[1] = moddedCopy{UID: "w40-b", Kind: "weapon", ItemID: w, Mods: [4]string{"compensator"}}
	if !sellDuplicates(&prof) || prof.Career.ModCopies[0].UID != "w40-a" || prof.Career.ModCopies[1].Kind != "" {
		t.Fatalf("sellDuplicates failed to trim trailing weapon ModCopies: stash=%d mc=%+v", prof.Stash[w], prof.Career.ModCopies[:2])
	}
}

func checkSellPrunesArmorModCopies(t *testing.T) {
	t.Helper()
	prof := maxedModProfile()
	prof.Locker[0] = 1
	prof.Career.ModCopies[0] = moddedCopy{UID: "a1-1", Kind: "armor", ItemID: 1, Lining: "cold"}
	if !sellSingle(&prof, plateKey(1)) || prof.Career.ModCopies[0].Kind != "" {
		t.Fatalf("sellSingle kept ghost armor ModCopy: locker=%d mc=%+v", prof.Locker[0], prof.Career.ModCopies[0])
	}
	prof.Locker[0] = 2
	prof.Career.ModCopies[0] = moddedCopy{UID: "a1-a", Kind: "armor", ItemID: 1, Lining: "cold"}
	prof.Career.ModCopies[1] = moddedCopy{UID: "a1-b", Kind: "armor", ItemID: 1, Lining: "thermal"}
	if !sellDuplicates(&prof) || prof.Career.ModCopies[0].UID != "a1-a" || prof.Career.ModCopies[1].Kind != "" {
		t.Fatalf("sellDuplicates failed to trim trailing armor ModCopies: locker=%d mc=%+v", prof.Locker[0], prof.Career.ModCopies[:2])
	}
}

func checkReplaceBagWeaponExtendedMagFromHandgun(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	old := w + 1
	p := modTestPilot(old, 0, "")
	p.Slot = 0
	p.Gear = handgunID
	p.pilotM2.pack.Items = []packItem{{
		DefID: "weapon", Category: "weapon", ToolID: w, Qty: 1,
		Mods: [4]string{"", "extended_mag"}, HasAmmo: false,
	}}
	r := gameRoom(9, false, true)
	r.SectorID = "outer_ridge"
	if !r.replaceBagWeapon(p, 0, p.pilotM2.pack.Items[0]) {
		t.Fatal("replaceBagWeapon rejected extended_mag swap from handgun")
	}
	wantClip := weaponModClip(p, tools[w].Clip)
	if p.Ammo[0].Loaded != wantClip || wantClip <= tools[w].Clip {
		t.Fatalf("extended_mag swap from handgun got clip=%d want %d (base %d)", p.Ammo[0].Loaded, wantClip, tools[w].Clip)
	}
}
