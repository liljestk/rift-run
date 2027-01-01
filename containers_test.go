package main

import "testing"

func newContainerTestRaid(sectorID string) *Raid {
	w, ok := buildSectorWorld(11, sectorID)
	if !ok {
		panic("buildSectorWorld failed for " + sectorID)
	}
	return &Raid{
		World:   w,
		Players: make(map[string]*Pilot),
		Ticks:   realFrontierSeconds * hz,
		Hz:      hz,
	}
}

func newRealTestPilot(pt Point) *Pilot {
	p := deploy(Input{Real: true}, Profile{})
	p.Point = pt
	return &p
}

func TestContainerConcurrentTakeAndSwap(t *testing.T) {
	r := newContainerTestRaid("outer_ridge")
	spot := r.Starts[0]
	a := newRealTestPilot(spot)
	b := newRealTestPilot(spot)
	r.Players["a"], r.Players["b"] = a, b
	r.containers = []lootContainer{{
		ID: 77, Kind: "toolbox", Point: Point{spot.X + 1, spot.Y},
		Items: []packItem{{DefID: "scrap_steel", Category: "material", Qty: 3}},
	}}
	cmdTake := Input{LootAction: "take", LootContainer: 77, LootSlot: 0}
	okA := hookHandleLootAction(r, a, cmdTake)
	okB := hookHandleLootAction(r, b, cmdTake)
	if !okA || okB || len(r.containers) != 0 || len(a.pilotM2.pack.Items) != 1 || len(b.pilotM2.pack.Items) != 0 {
		t.Fatalf("atomic take failed: okA=%v okB=%v cont=%d a=%+v b=%+v",
			okA, okB, len(r.containers), a.pilotM2.pack.Items, b.pilotM2.pack.Items)
	}
	checkFullPackSwapAndDrop(t, r, a, spot)
	checkEquipPackAndCommandValidation(t, r, a)
}

func checkFullPackSwapAndDrop(t *testing.T, r *Raid, a *Pilot, spot Point) {
	t.Helper()
	a.pilotM2.pack.Capacity = 1
	a.pilotM2.pack.Items = []packItem{{DefID: "schematic_pistol", Category: "schematic", Qty: 1}}
	a.pilotM2.pack.StowTicks, a.pilotM2.pack.StowIdx = 30, 0
	r.containers = []lootContainer{{
		ID: 78, Kind: "medical_pouch", Point: Point{spot.X + 1, spot.Y},
		Items: []packItem{{DefID: "medkit", Category: "consumable", Qty: 1}},
	}}
	if !hookHandleLootAction(r, a, Input{LootAction: "swap", LootContainer: 78, LootSlot: 0, PackSlot: 0}) {
		t.Fatal("expected full-pack swap to succeed")
	}
	if a.pilotM2.pack.Items[0].DefID != "medkit" || r.containers[0].Items[0].DefID != "schematic_pistol" || a.pilotM2.pack.StowTicks != 0 {
		t.Fatalf("unexpected swap result: pack=%+v cont=%+v stow=%d",
			a.pilotM2.pack.Items, r.containers[0].Items, a.pilotM2.pack.StowTicks)
	}
	if !hookHandleLootAction(r, a, Input{LootAction: "drop", PackSlot: 0}) {
		t.Fatal("expected drop to succeed")
	}
	if len(a.pilotM2.pack.Items) != 0 || len(r.containers) != 2 || r.containers[1].Kind != "pilot_pack" {
		t.Fatalf("expected new pilot_pack on drop, got pack=%d conts=%+v", len(a.pilotM2.pack.Items), r.containers)
	}
	a.pilotM2.pack.Items = []packItem{{DefID: "chem_flare", Category: "consumable", Qty: 1}}
	if !hookHandleLootAction(r, a, Input{LootAction: "drop", PackSlot: 0}) || len(r.containers) != 2 || len(r.containers[1].Items) != 2 {
		t.Fatalf("expected second drop to merge into nearby pilot_pack, got %+v", r.containers)
	}
}

func checkEquipPackAndCommandValidation(t *testing.T, r *Raid, a *Pilot) {
	t.Helper()
	a.pilotM2.pack.Capacity = 4
	a.pilotM2.pack.Items = []packItem{
		{DefID: "weapon", Category: "weapon", ToolID: 20, Qty: 1},
		{DefID: "medkit", Category: "consumable", Qty: 1},
	}
	if !hookHandleLootAction(r, a, Input{LootAction: "equip_pack", PackSlot: 0}) || a.Gear != 20 {
		t.Fatalf("expected weapon equip_pack to equip tool 20, got gear=%d", a.Gear)
	}
	if !hookHandleLootAction(r, a, Input{LootAction: "equip_pack", PackSlot: 0}) || a.pilotM2.pack.Belt[0].DefID != "medkit" {
		t.Fatalf("expected consumable equip_pack into belt[0], got %+v", a.pilotM2.pack.Belt)
	}
	a.Bag = []int{1, 2, 3, 4, 5, 6, 7, 8}
	a.Ammo = make([]Magazine, bagLimit)
	a.Slot = 1
	a.pilotM2.pack.Items = []packItem{{DefID: "weapon", Category: "weapon", ToolID: 21, Qty: 1}}
	if !hookHandleLootAction(r, a, Input{LootAction: "equip_pack", PackSlot: 0}) || a.Gear != 21 || a.pilotM2.pack.Items[0].ToolID != 1 {
		t.Fatalf("expected full-bag equip_pack swap, got gear=%d pack=%+v", a.Gear, a.pilotM2.pack.Items)
	}
	checkLootCommandBounds(t)
}

func checkLootCommandBounds(t *testing.T) {
	t.Helper()
	valid := []byte(`{"V":2,"Type":"loot","LootAction":"take","LootContainer":1,"LootSlot":0}`)
	if _, err := decodeCommand(valid); err != nil {
		t.Fatalf("expected valid loot command, got %v", err)
	}
	bad := [][]byte{
		[]byte(`{"V":2,"Type":"loot","LootAction":"steal","LootContainer":1}`),
		[]byte(`{"V":2,"Type":"loot","LootAction":"take","LootContainer":-1}`),
		[]byte(`{"V":2,"Type":"loot","LootAction":"take","LootContainer":1,"Fire":true}`),
		[]byte(`{"V":2,"Type":"loot","LootAction":"stow","PackSlot":999}`),
	}
	for _, raw := range bad {
		if _, err := decodeCommand(raw); err == nil {
			t.Fatalf("expected invalid loot command rejection for %s", raw)
		}
	}
}

func TestSecureCaseWhitelistAndStowChannel(t *testing.T) {
	r := newContainerTestRaid("outer_ridge")
	p := newRealTestPilot(r.Starts[0])
	r.Players["p"] = p
	rejected := []packItem{
		{DefID: "weapon", Category: "weapon", ToolID: 20, Qty: 1},
		{DefID: "armor", Category: "armor", ArmorID: 1, Qty: 1},
		{DefID: "ammo_kinetic", Category: "ammo", Qty: 1},
		{DefID: "scrap_steel", Category: "material", Qty: 1},
		{DefID: "medkit", Category: "consumable", Qty: 1},
		{DefID: "relic_compass", Category: "relic", Qty: 1},
		{DefID: "vault_keycard", Category: "keycard", ToolID: -1, Qty: 1},
		{DefID: "vault_keycard", Category: "keycard", ArmorID: -1, Qty: 1},
		{DefID: "vault_keycard", Category: "keycard", Qty: 0},
	}
	for _, it := range rejected {
		p.pilotM2.pack.Items = []packItem{it}
		if hookHandleLootAction(r, p, Input{LootAction: "stow", PackSlot: 0}) || p.pilotM2.pack.StowTicks != 0 {
			t.Fatalf("secure stow accepted invalid item %+v", it)
		}
	}
	checkStowCancel(t, r, p)
	checkStowComplete(t, r, p)
	checkRemoveSlotReconcilesStow(t)
}

func checkStowCancel(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	p.pilotM2.pack.Items = []packItem{{DefID: "schematic_pistol", Category: "schematic", Qty: 1}}
	for _, cause := range []string{"damage", "fire", "sprint", "dash", "cancel"} {
		if !hookHandleLootAction(r, p, Input{LootAction: "stow", PackSlot: 0}) || p.pilotM2.pack.StowTicks != 45 {
			t.Fatalf("stow failed to start 45-tick channel for %s: %+v", cause, p.pilotM2.pack)
		}
		hp, fired, from := p.HP, p.Fired, p.Point
		interruptStowForTest(r, p, cause)
		hookStepM2Pilot(r, p, from, hp, fired)
		p.input.Boost, p.input.Dash = false, false
		if p.pilotM2.pack.StowTicks != 0 || p.pilotM2.pack.StowIdx != -1 || len(p.pilotM2.pack.Secure) != 0 {
			t.Fatalf("stow not cancelled on %s: %+v", cause, p.pilotM2.pack)
		}
	}
}

func interruptStowForTest(r *Raid, p *Pilot, cause string) {
	switch cause {
	case "damage":
		p.HP -= 5
	case "fire":
		p.Fired++
	case "sprint":
		p.input.Boost = true
		p.Point.X += 0.5
	case "dash":
		p.input.Dash = true
	case "cancel":
		hookHandleLootAction(r, p, Input{LootAction: "cancel_stow"})
	}
}

func checkStowComplete(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	p.pilotM2.pack.Items = []packItem{{DefID: "schematic_pistol", Category: "schematic", Qty: 1}}
	if !hookHandleLootAction(r, p, Input{LootAction: "stow", PackSlot: 0}) {
		t.Fatal("failed to restart stow")
	}
	for range 45 {
		hookStepM2Pilot(r, p, p.Point, p.HP, p.Fired)
	}
	if len(p.pilotM2.pack.Secure) != 1 || p.pilotM2.pack.Secure[0].DefID != "schematic_pistol" || len(p.pilotM2.pack.Items) != 0 {
		t.Fatalf("expected schematic stowed after 45 quiet ticks, got %+v", p.pilotM2.pack)
	}
}

func checkRemoveSlotReconcilesStow(t *testing.T) {
	t.Helper()
	ps := packState{
		Capacity: 5, StowTicks: 20, StowIdx: 2,
		Items: []packItem{
			{DefID: "scrap_steel", Category: "material", Qty: 1},
			{DefID: "medkit", Category: "consumable", Qty: 1},
			{DefID: "vault_keycard", Category: "keycard", Qty: 1},
			{DefID: "chem_flare", Category: "consumable", Qty: 1},
		},
	}
	ps.removeSlot(3)
	if ps.StowIdx != 2 || ps.StowTicks != 20 {
		t.Fatalf("expected deleting slot after StowIdx to preserve stow, got idx=%d ticks=%d", ps.StowIdx, ps.StowTicks)
	}
	ps.removeSlot(0)
	if ps.StowIdx != 1 || ps.StowTicks != 20 {
		t.Fatalf("expected StowIdx decremented to 1, got idx=%d ticks=%d", ps.StowIdx, ps.StowTicks)
	}
	ps.removeSlot(1)
	if ps.StowIdx != -1 || ps.StowTicks != 0 {
		t.Fatalf("expected stow cancelled on deleting stowed slot, got idx=%d ticks=%d", ps.StowIdx, ps.StowTicks)
	}
}

func TestVaultSafeKeycardAndCorpsePackDrop(t *testing.T) {
	r := newContainerTestRaid("red_mesa")
	spot := r.Starts[0]
	p := newRealTestPilot(spot)
	r.Players["p"] = p
	r.containers = []lootContainer{{
		ID: 88, Kind: "vault_safe", Point: Point{spot.X + 1, spot.Y}, Locked: true, KeyID: "vault_keycard",
		Items: []packItem{{DefID: "relic_radar_core", Category: "relic", Qty: 1}},
	}}
	if hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: 88, LootSlot: 0}) {
		t.Fatal("locked vault_safe allowed take without keycard")
	}
	if p.DigHint != "Locked · Vault Keycard required" {
		t.Fatalf("unexpected DigHint: %q", p.DigHint)
	}
	p.pilotM2.pack.Secure = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	if !hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: 88, LootSlot: 0}) {
		t.Fatal("expected vault_safe unlock+take using keycard from Secure Case")
	}
	if len(p.pilotM2.pack.Secure) != 0 || len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].DefID != "relic_radar_core" {
		t.Fatalf("unexpected post-unlock state: items=%+v secure=%+v", p.pilotM2.pack.Items, p.pilotM2.pack.Secure)
	}
	checkItemsKeycardCancelsStow(t, r, p, spot)
	checkCorpsePackDrop(t, r, p)
}

func checkItemsKeycardCancelsStow(t *testing.T, r *Raid, p *Pilot, spot Point) {
	t.Helper()
	p.pilotM2.pack.Items = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	p.pilotM2.pack.StowTicks, p.pilotM2.pack.StowIdx = 40, 0
	r.containers = []lootContainer{{
		ID: 89, Kind: "vault_safe", Point: Point{spot.X + 1, spot.Y}, Locked: true, KeyID: "vault_keycard",
		Items: []packItem{{DefID: "basalt_ore", Category: "material", Qty: 2}},
	}}
	if !hookHandleLootAction(r, p, Input{LootAction: "take", LootContainer: 89, LootSlot: 0}) {
		t.Fatal("expected vault_safe unlock+take using keycard from Items")
	}
	if p.pilotM2.pack.StowTicks != 0 || p.pilotM2.pack.StowIdx != -1 {
		t.Fatalf("expected stow cancelled after consuming keycard, got %+v", p.pilotM2.pack)
	}
}

func checkCorpsePackDrop(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	p.pilotM2.pack.Capacity = 12
	p.pilotM2.pack.Headlamp = true
	p.pilotM2.pack.Belt[0] = packItem{DefID: "o2_canister", Category: "consumable", Qty: 1}
	p.pilotM2.pack.Items = nil
	for range 10 {
		p.pilotM2.pack.Items = append(p.pilotM2.pack.Items, packItem{DefID: "scrap_steel", Category: "material", Qty: 1})
	}
	p.pilotM2.pack.Secure = []packItem{{DefID: "encrypted_drive", Category: "intel", Qty: 1}}
	r.containers = nil
	r.drop(p)
	if len(r.containers) != 1 || r.containers[0].Kind != "pilot_pack" || !r.containers[0].Corpse {
		t.Fatalf("expected 1 corpse pilot_pack container, got %+v", r.containers)
	}
	if len(r.containers[0].Items) != 12 {
		t.Fatalf("expected 10 pack + 1 belt + 1 headlamp items in corpse pack, got %d", len(r.containers[0].Items))
	}
	if len(p.pilotM2.pack.Secure) != 1 || p.pilotM2.pack.Secure[0].DefID != "encrypted_drive" {
		t.Fatalf("expected Secure Case intact after death, got %+v", p.pilotM2.pack.Secure)
	}
}
