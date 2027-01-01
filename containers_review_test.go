package main

import "testing"

func TestLockedSafeAtomicValidation(t *testing.T) {
	r := newContainerTestRaid("red_mesa")
	spot := r.Starts[0]
	p := newRealTestPilot(spot)
	r.Players["p"] = p
	checkTakeInvalidSlotKeepsKey(t, r, p, spot)
	checkTakeFullPackKeepsKey(t, r, p, spot)
	checkSwapKeyAtOrBeforePackSlot(t, r, p, spot)
	checkCorpseReleaseAndDropNoMerge(t, r, p, spot)
}

func checkTakeInvalidSlotKeepsKey(t *testing.T, r *Raid, p *Pilot, spot Point) {
	t.Helper()
	p.pilotM2.pack.Items = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	r.containers = []lootContainer{{
		ID: 90, Kind: "vault_safe", Point: Point{spot.X + 1, spot.Y}, Locked: true, KeyID: "vault_keycard",
		Items: []packItem{{DefID: "relic_radar_core", Category: "relic", Qty: 1}},
	}}
	if hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: 90, LootSlot: 5}) {
		t.Fatal("expected take with invalid slot on locked safe to fail")
	}
	if !r.containers[0].Locked || len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].DefID != "vault_keycard" {
		t.Fatalf("keycard prematurely consumed or safe unlocked: safe=%+v pack=%+v", r.containers[0], p.pilotM2.pack.Items)
	}
}

func checkTakeFullPackKeepsKey(t *testing.T, r *Raid, p *Pilot, spot Point) {
	t.Helper()
	p.pilotM2.pack.Capacity = 1
	p.pilotM2.pack.Items = []packItem{{DefID: "scrap_steel", Category: "material", Qty: 1}}
	p.pilotM2.pack.Secure = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	r.containers = []lootContainer{{
		ID: 91, Kind: "vault_safe", Point: Point{spot.X + 1, spot.Y}, Locked: true, KeyID: "vault_keycard",
		Items: []packItem{{DefID: "relic_radar_core", Category: "relic", Qty: 1}},
	}}
	if hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: 91, LootSlot: 0}) {
		t.Fatal("expected take with full pack and secure keycard to fail")
	}
	if !r.containers[0].Locked || len(p.pilotM2.pack.Secure) != 1 {
		t.Fatalf("secure keycard prematurely consumed: safe=%+v secure=%+v", r.containers[0], p.pilotM2.pack.Secure)
	}
	p.pilotM2.pack.Items = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	p.pilotM2.pack.Secure = nil
	if !hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: 91, LootSlot: 0}) {
		t.Fatal("expected take to succeed when consuming keycard from full pack frees the slot")
	}
	if len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].DefID != "relic_radar_core" {
		t.Fatalf("unexpected pack items after full-pack keycard unlock: %+v", p.pilotM2.pack.Items)
	}
}

func checkSwapKeyAtOrBeforePackSlot(t *testing.T, r *Raid, p *Pilot, spot Point) {
	t.Helper()
	p.pilotM2.pack.Capacity = 3
	p.pilotM2.pack.Secure = nil
	p.pilotM2.pack.Items = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	r.containers = []lootContainer{{
		ID: 92, Kind: "vault_safe", Point: Point{spot.X + 1, spot.Y}, Locked: true, KeyID: "vault_keycard",
		Items: []packItem{{DefID: "relic_radar_core", Category: "relic", Qty: 1}},
	}}
	if hookHandleLootAction(r, p, Input{LootAction: "swap", LootContainer: 92, LootSlot: 0, PackSlot: 0}) {
		t.Fatal("expected swap using pilot's only keycard at PackSlot to be rejected")
	}
	if !r.containers[0].Locked || len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].DefID != "vault_keycard" {
		t.Fatalf("swap mutated locked safe or keycard: safe=%+v pack=%+v", r.containers[0], p.pilotM2.pack.Items)
	}
	p.pilotM2.pack.Items = []packItem{
		{DefID: "vault_keycard", Category: "keycard", Qty: 1},
		{DefID: "scrap_steel", Category: "material", Qty: 2},
	}
	if !hookHandleLootAction(r, p, Input{LootAction: "swap", LootContainer: 92, LootSlot: 0, PackSlot: 1}) {
		t.Fatal("expected swap with keycard before PackSlot to succeed after index adjustment")
	}
	if len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].DefID != "relic_radar_core" || r.containers[0].Items[0].DefID != "scrap_steel" {
		t.Fatalf("unexpected swap index shift result: pack=%+v safe=%+v", p.pilotM2.pack.Items, r.containers[0].Items)
	}
}

func checkCorpseReleaseAndDropNoMerge(t *testing.T, r *Raid, p *Pilot, spot Point) {
	t.Helper()
	released := false
	victim := newRealTestPilot(spot)
	victim.release = &released
	victim.pilotM2.pack.Items = []packItem{{DefID: "scrap_steel", Category: "material", Qty: 1}}
	r.containers = nil
	r.drop(victim)
	if len(r.containers) != 1 || !r.containers[0].Corpse {
		t.Fatalf("expected 1 corpse container, got %+v", r.containers)
	}
	corpseID := r.containers[0].ID
	if hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: corpseID, LootSlot: 0}) {
		t.Fatal("unreleased corpse container allowed loot take")
	}
	if len(hookVisibleContainers(r, spot)) != 0 {
		t.Fatal("unreleased corpse container leaked into visibleContainers snapshot")
	}
	released = true
	p.pilotM2.pack.Items = []packItem{{DefID: "chem_flare", Category: "consumable", Qty: 1}}
	if !hookHandleLootAction(r, p, Input{LootAction: "drop", PackSlot: 0}) {
		t.Fatal("expected live pilot drop to succeed")
	}
	if len(r.containers) != 2 || len(r.containers[0].Items) != 1 || r.containers[1].Corpse {
		t.Fatalf("live pilot drop merged into corpse container: %+v", r.containers)
	}
	if !hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: corpseID, LootSlot: 0}) {
		t.Fatal("released corpse container should allow loot take")
	}
}

func TestEquipPackWeaponAmmoAndCustody(t *testing.T) {
	r := newContainerTestRaid("outer_ridge")
	p := newRealTestPilot(r.Starts[0])
	r.copyPrefix = "run/loot/"
	p.copies = startBookFull("run", 20, outfit{}, 0)
	p.Bag = []int{20, 21, 22, 23, 24, 25, 26, 27}
	p.Ammo = make([]Magazine, bagLimit)
	for i := range p.Ammo {
		p.Ammo[i] = Magazine{Loaded: 1, Reserve: 2}
	}
	p.Slot = 1
	p.Gear = 20
	p.copies.weapons[0] = copyRef{Token: "tokA", Source: "checkout"}
	p.pilotM2.pack.Capacity = 2
	p.pilotM2.pack.Items = []packItem{{
		DefID: "weapon", Category: "weapon", ToolID: 30, Qty: 1,
		Loaded: 3, Reserve: 5, HasAmmo: true, ref: copyRef{Token: "tokB", Source: "world"},
	}}
	if !hookHandleLootAction(r, p, Input{LootAction: "equip_pack", PackSlot: 0}) {
		t.Fatal("expected first weapon swap to succeed")
	}
	if p.Gear != 30 || p.Ammo[0] != (Magazine{Loaded: 3, Reserve: 5}) || p.copies.weapons[0].Token != "tokB" {
		t.Fatalf("first swap failed ammo/ref preservation: gear=%d ammo=%+v ref=%+v", p.Gear, p.Ammo[0], p.copies.weapons[0])
	}
	packed := p.pilotM2.pack.Items[0]
	if packed.ToolID != 20 || !packed.HasAmmo || packed.Loaded != 1 || packed.Reserve != 2 || packed.ref.Token != "tokA" {
		t.Fatalf("replaced weapon lost ammo/ref in pack: %+v", packed)
	}
	if !hookHandleLootAction(r, p, Input{LootAction: "equip_pack", PackSlot: 0}) {
		t.Fatal("expected second weapon swap back to succeed")
	}
	if p.Gear != 20 || p.Ammo[0] != (Magazine{Loaded: 1, Reserve: 2}) || p.copies.weapons[0].Token != "tokA" {
		t.Fatalf("second swap granted free ammo or lost ref: gear=%d ammo=%+v ref=%+v", p.Gear, p.Ammo[0], p.copies.weapons[0])
	}
	checkFullBagEquipZeroCapacity(t, r, p)
}

func checkFullBagEquipZeroCapacity(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	p.pilotM2.pack.Capacity = 0
	p.pilotM2.pack.Items = []packItem{{DefID: "weapon", Category: "weapon", ToolID: 31, Qty: 1, HasAmmo: true, Loaded: 2, Reserve: 0}}
	if hookHandleLootAction(r, p, Input{LootAction: "equip_pack", PackSlot: 0}) {
		t.Fatal("expected equip_pack with zero pack capacity to fail without losing replaced weapon")
	}
	if p.Gear != 20 || p.Bag[0] != 20 || len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].ToolID != 31 {
		t.Fatalf("zero-capacity equip_pack mutated state: gear=%d bag0=%d pack=%+v", p.Gear, p.Bag[0], p.pilotM2.pack.Items)
	}
}
