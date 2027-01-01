package main

import (
	"slices"
	"testing"
)

func TestLootCatalogValid(t *testing.T) {
	lc := content.Loot
	if lc.Version != 1 || len(lc.Entries) != 46 {
		t.Fatalf("loot version=%d entries=%d, want 1 and 46", lc.Version, len(lc.Entries))
	}
	counts := checkLootEntries(t, lc.Entries)
	checkLootCounts(t, counts)
	checkToolCalibers(t)
	checkLootIndexes(t)
	checkLootBits(t)
	checkInvalidLoot(t)
}

func checkLootEntries(t *testing.T, items []lootItemDef) map[string]int {
	t.Helper()
	counts := map[string]int{}
	seen := map[string]bool{}
	validSectors := map[string]bool{}
	for _, s := range content.Sectors.Entries {
		validSectors[s.ID] = true
	}
	for _, item := range items {
		if seen[item.ID] {
			t.Fatalf("duplicate loot id %q", item.ID)
		}
		seen[item.ID] = true
		counts[item.Category]++
		checkLootItemSectors(t, item, validSectors)
		wantSecure := slices.Contains([]string{"schematic", "intel", "keycard"}, item.Category)
		if item.SecureAllowed != wantSecure {
			t.Fatalf("loot %q category=%q SecureAllowed=%v, want %v", item.ID, item.Category, item.SecureAllowed, wantSecure)
		}
	}
	return counts
}

func checkLootItemSectors(t *testing.T, item lootItemDef, validSectors map[string]bool) {
	t.Helper()
	for _, sec := range item.Sectors {
		if !validSectors[sec] {
			t.Fatalf("loot %q references unknown sector %q", item.ID, sec)
		}
	}
}

func checkLootCounts(t *testing.T, counts map[string]int) {
	t.Helper()
	want := map[string]int{"material": 8, "ammo": 4, "tool": 8, "consumable": 5, "relic": 14}
	for cat, n := range want {
		if counts[cat] != n {
			t.Fatalf("category %s count=%d, want %d", cat, counts[cat], n)
		}
	}
	if counts["schematic"]+counts["intel"]+counts["keycard"] != 7 {
		t.Fatalf("unexpected schematic/intel/keycard count: %+v", counts)
	}
}

func checkToolCalibers(t *testing.T) {
	t.Helper()
	for id := range tools {
		cal := toolCaliber(id)
		if ammoIndex(cal) < 0 || ammoDefForCaliber(cal) == "" {
			t.Fatalf("tool %d (%s, kind=%q) mapped to invalid caliber %q", id, tools[id].Name, tools[id].Kind, cal)
		}
	}
}

func checkLootIndexes(t *testing.T) {
	t.Helper()
	for i := range matCount {
		if matIndex(matIDByIndex(i)) != i {
			t.Fatalf("material index mismatch for %d", i)
		}
	}
	for i := range consumableCount {
		if consumableIndex(consumableIDByIndex(i)) != i {
			t.Fatalf("consumable index mismatch for %d", i)
		}
	}
	if matIndex("unknown") != -1 || consumableIndex("unknown") != -1 || ammoIndex("plasma") != -1 {
		t.Fatal("expected -1 for unknown loot indexes")
	}
	if _, ok := lootByID("rift_shards"); !ok {
		t.Fatal("expected rift_shards in loot catalog")
	}
}

func checkLootBits(t *testing.T) {
	t.Helper()
	var relicBits, schemBits uint32
	for _, item := range content.Loot.Entries {
		if item.Category == "relic" {
			b := relicBit(item.ID)
			if b == 0 || relicBits&b != 0 {
				t.Fatalf("invalid or duplicate relic bit for %q", item.ID)
			}
			relicBits |= b
		}
		if item.Category == "schematic" || item.Category == "intel" {
			b := schematicBit(item.ID)
			if b == 0 || schemBits&b != 0 {
				t.Fatalf("invalid or duplicate schematic bit for %q", item.ID)
			}
			schemBits |= b
		}
	}
	if schematicBit("vault_keycard") != 0 || relicBit("scrap_steel") != 0 {
		t.Fatal("non-matching category returned nonzero bit")
	}
}

func checkInvalidLoot(t *testing.T) {
	t.Helper()
	for name, edit := range map[string]func(*lootCatalog){
		"bad version": func(lc *lootCatalog) { lc.Version = 2 },
		"bad sector":  func(lc *lootCatalog) { lc.Entries[0].Sectors = []string{"nowhere"} },
		"secure mat":  func(lc *lootCatalog) { lc.Entries[0].SecureAllowed = true },
		"dup id":      func(lc *lootCatalog) { lc.Entries[1].ID = lc.Entries[0].ID },
		"bad cat":     func(lc *lootCatalog) { lc.Entries[0].Category = "trinket" },
	} {
		lc := content.Loot
		lc.Entries = slices.Clone(lc.Entries)
		edit(&lc)
		if validateLoot(lc, content.Sectors.Entries) == nil {
			t.Errorf("accepted invalid loot case %q", name)
		}
	}
}

func TestProfileComparableAndPackOps(t *testing.T) {
	var a, b Profile
	if a != b {
		t.Fatal("zero Profiles must compare equal")
	}
	a.Career.MatBank[0] = 5
	a.Career.PackTier = 2
	a.Career.ModCopies[0] = moddedCopy{UID: "u1", Kind: "weapon", ItemID: 20, Mods: [4]string{"silencer"}}
	a.Career.Overflow[0] = packItem{DefID: "scrap_steel", Category: "material", Qty: 3}
	if a == b {
		t.Fatal("mutated Profile must differ")
	}
	checkCapacityCurves(t)
	testPackStackingAndFull(t)
	testSecureWhitelistAndDeathDrop(t)
}

func checkCapacityCurves(t *testing.T) {
	t.Helper()
	packWant := [6]int{10, 10, 14, 17, 20, 20}
	for tier, want := range packWant {
		if got := packCapacityFor(uint8(tier)); got != want {
			t.Fatalf("packCapacityFor(%d)=%d, want %d", tier, got, want)
		}
	}
	if secureCapacityFor(0) != 1 || secureCapacityFor(1) != 1 || secureCapacityFor(2) != 2 || secureCapacityFor(5) != 2 {
		t.Fatal("unexpected secure capacity curve")
	}
	stashWant := [6]int{40, 40, 65, 95, 130, 180}
	for lv, want := range stashWant {
		if got := stashCapFor(lv); got != want {
			t.Fatalf("stashCapFor(%d)=%d, want %d", lv, got, want)
		}
	}
}

func testPackStackingAndFull(t *testing.T) {
	t.Helper()
	var c career
	c.PackTier = 1
	ps := initPilotPack(c, true, [3]packItem{{DefID: "medkit", Category: "consumable", Qty: 1}}, []packItem{
		{DefID: "ammo_kinetic", Category: "ammo", Qty: 1},
	})
	ps.Capacity = 2
	if ps.CutterTier != 1 || !ps.Headlamp || len(ps.Items) != 1 {
		t.Fatalf("unexpected init pack state: %+v", ps)
	}
	assertAdd(&ps, t, packItem{DefID: "ammo_kinetic", Qty: 1}, 1, true)
	if len(ps.Items) != 1 || ps.Items[0].Qty != 2 {
		t.Fatalf("expected ammo merge into slot 0, got %+v", ps.Items)
	}
	assertAdd(&ps, t, packItem{DefID: "scrap_steel", Qty: 6}, 6, true)
	assertAdd(&ps, t, packItem{DefID: "scrap_steel", Qty: 5}, 2, true)
	if ps.Items[1].Qty != 8 {
		t.Fatalf("expected capped scrap stack of 8, got %+v", ps.Items[1])
	}
	assertAdd(&ps, t, packItem{DefID: "copper_wiring", Qty: 1}, 0, false)
	if _, ok := ps.removeSlot(99); ok {
		t.Fatal("expected out-of-bounds removeSlot failure")
	}
	removed, ok := ps.removeSlot(1)
	if !ok || removed.DefID != "scrap_steel" || len(ps.Items) != 1 {
		t.Fatalf("unexpected removeSlot result: %+v ok=%v", removed, ok)
	}
	testPartialAmmoNoMerge(t)
}

func testPartialAmmoNoMerge(t *testing.T) {
	t.Helper()
	ps := packState{
		Capacity: 3,
		Items:    []packItem{{DefID: "ammo_kinetic", Category: "ammo", Qty: 1, Loaded: 5}},
	}
	assertAdd(&ps, t, packItem{DefID: "ammo_kinetic", Qty: 1, Loaded: 0}, 1, true)
	if len(ps.Items) != 2 || ps.Items[0].Loaded != 5 || ps.Items[0].Qty != 1 || ps.Items[1].Loaded != 0 || ps.Items[1].Qty != 1 {
		t.Fatalf("full ammo box merged into partial slot: %+v", ps.Items)
	}
	assertAdd(&ps, t, packItem{DefID: "ammo_kinetic", Qty: 1, Loaded: 3}, 1, true)
	if len(ps.Items) != 3 || ps.Items[1].Qty != 1 || ps.Items[2].Loaded != 3 {
		t.Fatalf("partial ammo box merged into full slot: %+v", ps.Items)
	}
}

func assertAdd(ps *packState, t *testing.T, item packItem, wantAdded int, wantOK bool) {
	t.Helper()
	added, ok := ps.addItem(item)
	if added != wantAdded || ok != wantOK {
		t.Fatalf("addItem(%+v) = (%d, %v), want (%d, %v)", item, added, ok, wantAdded, wantOK)
	}
}

func testSecureWhitelistAndDeathDrop(t *testing.T) {
	t.Helper()
	var c career
	c.SecureTier = 2
	ps := initPilotPack(c, true, [3]packItem{{DefID: "chem_flare", Category: "consumable", Qty: 2}}, nil)
	rejected := []packItem{
		{DefID: "weapon", Category: "weapon", ToolID: 20, Qty: 1},
		{DefID: "armor", Category: "armor", ArmorID: 1, Qty: 1},
		{DefID: "ammo_kinetic", Category: "ammo", Qty: 1},
		{DefID: "scrap_steel", Category: "material", Qty: 2},
		{DefID: "medkit", Category: "consumable", Qty: 1},
		{DefID: "relic_compass", Category: "relic", Qty: 1},
		{DefID: "rift_core", Category: "core", Qty: 1},
		{DefID: "schematic_pistol", Category: "schematic", ToolID: 20, Qty: 1},
	}
	for _, it := range rejected {
		ps.Items = []packItem{it}
		if ok, reason := ps.canStowSecure(0); ok || reason == "" {
			t.Fatalf("secure case accepted forbidden item %+v", it)
		}
	}
	allowed := []packItem{
		{DefID: "schematic_pistol", Category: "schematic", Qty: 1},
		{DefID: "encrypted_drive", Category: "intel", Qty: 1},
		{DefID: "vault_keycard", Category: "keycard", Qty: 1},
	}
	ps.Items = slices.Clone(allowed)
	for i := range allowed {
		if ok, _ := ps.canStowSecure(i); !ok {
			t.Fatalf("secure case rejected allowed item %+v", allowed[i])
		}
	}
	ps.Secure = append(ps.Secure, allowed[0], allowed[1])
	if ok, _ := ps.canStowSecure(2); ok {
		t.Fatal("secure case accepted item past SecureCap")
	}
	checkDropOnDeath(t, &ps)
}

func checkDropOnDeath(t *testing.T, ps *packState) {
	t.Helper()
	dropped, kept := ps.dropOnDeath()
	if len(kept) != 2 || len(ps.Secure) != 2 {
		t.Fatalf("expected 2 kept secure items, got kept=%+v ps.Secure=%+v", kept, ps.Secure)
	}
	if len(dropped) != 5 || len(ps.Items) != 0 || ps.Headlamp || ps.Belt[0].Qty != 0 {
		t.Fatalf("expected 3 pack + 1 belt + 1 headlamp dropped, got dropped=%+v ps=%+v", dropped, ps)
	}
	if dropped[len(dropped)-1].DefID != "headlamp" {
		t.Fatalf("expected headlamp in dropped items, got %+v", dropped)
	}
}
