// End-to-end deploy, pack swap, interrupted refund, death drop, PvP loot, and extract custody tests for mods & linings.
package main

import (
	"math"
	"testing"
)

func verifyWeaponModsCustody(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	stock := maxedModProfile()
	stock.Stash[w] = 1
	if !installWeaponMod(&stock, w, "extended_mag") || !installWeaponMod(&stock, w, "silencer") {
		t.Fatal("setup mod install failed")
	}
	l := testLedger(t)
	if err := l.create("owner", stock); err != nil {
		t.Fatal(err)
	}
	in := Input{Real: true, SectorID: "outer_ridge", Gear: w}
	pilot := deploy(in, stock)
	wantClip := max(tools[w].Clip+1, int(math.Ceil(float64(tools[w].Clip)*1.35)))
	if pilot.pilotM3.weaponMods[0] != "silencer" || pilot.pilotM3.weaponMods[1] != "extended_mag" || pilot.Ammo[0].Loaded != wantClip {
		t.Fatalf("deploy did not apply mods: mods=%v ammo=%+v wantClip=%d", pilot.pilotM3.weaponMods, pilot.Ammo[0], wantClip)
	}
	items := makeReservation(in, stock, &pilot)
	checkedOut, err := l.begin("owner", "runInt", stock, items)
	if err != nil || checkedOut.Career.ModCopies[0].Kind != "" {
		t.Fatalf("checkout did not pop ModCopies: %+v err=%v", checkedOut.Career.ModCopies[0], err)
	}
	refunded, _, err := l.abandon("owner", "runInt")
	if err != nil || refunded.Career.ModCopies[0].Mods[0] != "silencer" || refunded.Career.ModCopies[0].Mods[1] != "extended_mag" {
		t.Fatalf("interrupted refund lost weapon mods: %+v err=%v", refunded.Career.ModCopies[0], err)
	}
	checkModPackSwapAndPvPLoot(t, l, refunded, in, w)
}

func checkModPackSwapAndPvPLoot(t *testing.T, l *ledger, stock Profile, in Input, w int) {
	t.Helper()
	owner := deploy(in, stock)
	items := makeReservation(in, stock, &owner)
	if _, err := l.begin("owner", "runDrop", stock, items); err != nil {
		t.Fatal(err)
	}
	r := gameRoom(9, false, true)
	r.SectorID = "outer_ridge"
	r.Caches, r.containers = nil, nil
	owner.Point, owner.release = Point{50, 50}, new(bool)
	r.Players["owner"] = &owner
	r.track(&owner, "runDrop")
	// Swap modded weapon into pack and back out to active bag slot.
	w2 := w + 1
	owner.pilotM2.pack.addItem(packItem{DefID: "weapon", Category: "weapon", ToolID: w2, Qty: 1, HasAmmo: true, ref: r.newCopy()})
	if !r.lootEquipPack(&owner, 0) || owner.Bag[0] != w2 || owner.pilotM2.pack.Items[0].Mods[0] != "silencer" {
		t.Fatalf("replaceBagWeapon lost mods: bag=%v pack=%+v", owner.Bag, owner.pilotM2.pack.Items)
	}
	if !r.lootEquipPack(&owner, 0) || owner.Bag[0] != w || owner.pilotM3.weaponMods[0] != "silencer" {
		t.Fatalf("equipPackWeapon did not restore mods: bag=%v mods=%v", owner.Bag, owner.pilotM3.weaponMods)
	}
	// Picking up an unmodded weapon into the next bag slot must not inherit extended_mag clip size.
	checkUnmoddedPickupNoClipLeak(t, w, w2)
	commitDrop(t, l, r, &owner, "owner", "runDrop")
	*owner.release = true
	if len(r.Caches) != 0 {
		t.Fatalf("modded weapon also dropped as loose cache: %+v", r.Caches)
	}
	modSlot := findModdedWeaponSlot(r.containers, w, "silencer")
	if modSlot < 0 {
		t.Fatalf("modded weapon missing from pilot_pack: %+v", r.containers)
	}
	checkRivalLootsModdedWeapon(t, l, r, w, modSlot)
}

func checkUnmoddedPickupNoClipLeak(t *testing.T, modded, plain int) {
	t.Helper()
	probe := modTestPilot(modded, 1, "extended_mag")
	probe.pack(plain, nil)
	if probe.Ammo[1].Loaded != tools[plain].Clip {
		t.Fatalf("unmodded pickup inherited extended_mag clip: got %d want %d", probe.Ammo[1].Loaded, tools[plain].Clip)
	}
}

func findModdedWeaponSlot(containers []lootContainer, toolID int, barrelMod string) int {
	if len(containers) != 1 || containers[0].Kind != "pilot_pack" {
		return -1
	}
	for i, it := range containers[0].Items {
		if it.ToolID == toolID && it.Mods[0] == barrelMod {
			return i
		}
	}
	return -1
}

func checkRivalLootsModdedWeapon(t *testing.T, l *ledger, r *Raid, w, modSlot int) {
	t.Helper()
	rivalProf := maxedModProfile()
	rivalIn := Input{Real: true, SectorID: "outer_ridge"}
	rival := deploy(rivalIn, rivalProf)
	rival.Point = Point{50, 50}
	r.Players["rival"] = &rival
	r.track(&rival, "runRival")
	beginEmpty(t, l, "rival", "runRival")
	if !r.lootTake(&rival, r.containers[0].ID, modSlot) || rival.pilotM2.pack.Items[0].Mods[0] != "silencer" {
		t.Fatalf("rival failed to loot modded weapon: %+v", rival.pilotM2.pack.Items)
	}
	if !r.lootEquipPack(&rival, 0) || rival.pilotM3.weaponMods[0] != "silencer" || rival.pilotM3.weaponMods[1] != "extended_mag" {
		t.Fatalf("rival failed to equip modded weapon: mods=%v", rival.pilotM3.weaponMods)
	}
	recordExtract(&rival)
	saved, _, err := l.settle("rival", "runRival", outcome{Report: *rival.Report, Moves: rival.transfers()})
	if err != nil || saved.Stash[w] != 1 {
		t.Fatalf("rival extract failed: stash=%d err=%v", saved.Stash[w], err)
	}
	if saved.Career.ModCopies[0].Kind != "weapon" || saved.Career.ModCopies[0].ItemID != w || saved.Career.ModCopies[0].Mods[0] != "silencer" {
		t.Fatalf("rival ModCopies missing looted weapon mods: %+v", saved.Career.ModCopies[0])
	}
	deadOwner, err := l.load("owner")
	if err != nil || deadOwner.Career.ModCopies[0].Kind != "" || deadOwner.Stash[w] != 0 {
		t.Fatalf("dead owner kept lost modded weapon: %+v stash=%d", deadOwner.Career.ModCopies[0], deadOwner.Stash[w])
	}
}

func verifyArmorLiningsCustody(t *testing.T) {
	t.Helper()
	stock := maxedModProfile()
	stock.Locker[0] = 1
	if !installArmorLining(&stock, 1, "cold") {
		t.Fatal("setup lining install failed")
	}
	l := testLedger(t)
	if err := l.create("owner", stock); err != nil {
		t.Fatal(err)
	}
	in := Input{Real: true, SectorID: "outer_ridge", Armor: outfit{1}}
	owner := deploy(in, stock)
	if owner.pilotM3.armorLinings[0] != "cold" {
		t.Fatalf("deploy missed cold lining: %v", owner.pilotM3.armorLinings)
	}
	items := makeReservation(in, stock, &owner)
	checkedOut, err := l.begin("owner", "aInt", stock, items)
	if err != nil || checkedOut.Career.ModCopies[0].Kind != "" {
		t.Fatalf("checkout did not pop lining: %+v err=%v", checkedOut.Career.ModCopies[0], err)
	}
	refunded, _, err := l.abandon("owner", "aInt")
	if err != nil || refunded.Career.ModCopies[0].Lining != "cold" {
		t.Fatalf("interrupted refund lost lining: %+v err=%v", refunded.Career.ModCopies[0], err)
	}
	checkLinedArmorDropAndLoot(t, l, refunded, in)
}

func checkLinedArmorDropAndLoot(t *testing.T, l *ledger, refunded Profile, in Input) {
	t.Helper()
	owner := deploy(in, refunded)
	items := makeReservation(in, refunded, &owner)
	if _, err := l.begin("owner", "aDrop", refunded, items); err != nil {
		t.Fatal(err)
	}
	r := gameRoom(11, false, true)
	r.SectorID = "outer_ridge"
	r.Caches, r.containers = nil, nil
	owner.Point, owner.release = Point{50, 50}, new(bool)
	r.Players["owner"] = &owner
	r.track(&owner, "aDrop")
	commitDrop(t, l, r, &owner, "owner", "aDrop")
	*owner.release = true
	if len(r.Caches) != 0 || len(r.containers) != 1 || r.containers[0].Items[0].Lining != "cold" {
		t.Fatalf("lined armor drop mismatch: caches=%+v containers=%+v", r.Caches, r.containers)
	}
	rival := deploy(Input{Real: true, SectorID: "outer_ridge"}, maxedModProfile())
	rival.Point = Point{50, 50}
	r.Players["rival"] = &rival
	r.track(&rival, "aRival")
	beginEmpty(t, l, "rival", "aRival")
	if !r.lootTake(&rival, r.containers[0].ID, 0) || rival.pilotM2.pack.Items[0].Lining != "cold" {
		t.Fatalf("rival failed to loot lined armor: %+v", rival.pilotM2.pack.Items)
	}
	recordExtract(&rival)
	saved, _, err := l.settle("rival", "aRival", outcome{Report: *rival.Report, Moves: rival.transfers()})
	if err != nil || saved.Locker[0] != 1 || saved.Career.ModCopies[0].Lining != "cold" {
		t.Fatalf("rival extract lost lined armor: locker=%d mod=%+v err=%v", saved.Locker[0], saved.Career.ModCopies[0], err)
	}
	checkOverflowLiningDeposit(t)
}

func checkOverflowLiningDeposit(t *testing.T) {
	t.Helper()
	prof := maxedModProfile()
	prof.Career.MatBank = [matCount]int{}
	prof.Career.Stations[stationArmory] = 1 // 40 slots
	prof.Locker[1] = 40
	rep := &RunReport{Outcome: "extracted", PackLoot: []packItem{{DefID: "armor", Category: "armor", ArmorID: 1, Qty: 1, Lining: "thermal"}}}
	settlePackLoot(&prof, rep)
	if prof.Locker[0] != 0 || prof.Career.ModCopies[0].Kind != "" || prof.Career.Overflow[0].Lining != "thermal" {
		t.Fatalf("expected lined armor queued in Overflow: locker=%d mod=%+v ov=%+v", prof.Locker[0], prof.Career.ModCopies[0], prof.Career.Overflow[0])
	}
	prof.Locker[1] = 39 // free 1 slot
	if !clearOverflow(&prof) || prof.Locker[0] != 1 || prof.Career.ModCopies[0].Lining != "thermal" {
		t.Fatalf("clearOverflow lost armor lining: locker=%d mod=%+v", prof.Locker[0], prof.Career.ModCopies[0])
	}
}
