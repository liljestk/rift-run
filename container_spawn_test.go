package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSectorContainersPopulate(t *testing.T) {
	for _, sec := range content.Sectors.Entries {
		for _, seed := range []uint64{7, 17, 42} {
			w, ok := buildSectorWorld(seed, sec.ID)
			if !ok {
				t.Fatalf("%s seed %d: buildSectorWorld failed", sec.ID, seed)
			}
			if len(w.containers) < 12 || len(w.containers) > 15 {
				t.Fatalf("%s seed %d: containers=%d, want 12..15", sec.ID, seed, len(w.containers))
			}
			checkSectorContainerBatch(t, sec, w)
			checkStrataDistribution(t, sec, w)
			checkContainerSpacing(t, sec, w)
		}
	}
	checkSnapshotCloning(t)
	checkEnsureVaultKeycard(t)
	checkNativeMatSkipsLockedSafe(t)
}

func checkStrataDistribution(t *testing.T, sec sectorDef, w World) {
	t.Helper()
	var s1, s2, s3, s4 int
	for _, c := range w.containers {
		switch {
		case c.Y < stratum2Y:
			s1++
		case c.Y < stratum3Y:
			s2++
		case c.Y < stratum4Y:
			s3++
		default:
			s4++
		}
	}
	minS4 := 1
	if sec.Chapter >= 2 {
		minS4 = 2
	}
	if s1 < 2 || s2 < 2 || s3 < 2 || s4 < minS4 {
		t.Fatalf("%s: poor stratum spread s1=%d s2=%d s3=%d s4=%d (want >=2/2/2/%d)", sec.ID, s1, s2, s3, s4, minS4)
	}
}

func checkContainerSpacing(t *testing.T, sec sectorDef, w World) {
	t.Helper()
	wide := 0
	for i, a := range w.containers {
		best := 1e9
		for j, b := range w.containers {
			if i == j {
				continue
			}
			if d := a.distance(b.Point); d < best {
				best = d
			}
		}
		if best < 16.0 {
			t.Fatalf("%s: containers clumped at %.1f tiles (< 16)", sec.ID, best)
		}
		if best >= 24.0 {
			wide++
		}
	}
	if wide*4 < len(w.containers)*3 {
		t.Fatalf("%s: only %d/%d containers spaced >= 24 tiles", sec.ID, wide, len(w.containers))
	}
}

func TestPOIContainerThemes(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 22))
	cases := map[string][]string{
		"sunken_armory":    {"armory_case"},
		"viaduct_fortress": {"armory_case"},
		"signal_bunker":    {"server_rack"},
		"radar_array":      {"server_rack"},
		"relay_station":    {"server_rack"},
		"mycology_lab":     {"medical_pouch"},
		"timber_lodge":     {"medical_pouch"},
		"rail_checkpoint":  {"ammo_tin", "toolbox"},
		"machine_depot":    {"ammo_tin", "toolbox"},
		"smelter_ruins":    {"toolbox", "ore_seam"},
		"excavation_pit":   {"toolbox", "ore_seam"},
	}
	for poi, want := range cases {
		for range 8 {
			got := poiContainerKind(poi, rng)
			if !slices.Contains(want, got) {
				t.Fatalf("poi %s rolled %q want one of %v", poi, got, want)
			}
		}
	}
}

func TestDeepContainersHaveGuards(t *testing.T) {
	for _, sec := range content.Sectors.Entries {
		w, ok := buildSectorWorld(17, sec.ID)
		if !ok {
			t.Fatalf("%s: buildSectorWorld failed", sec.ID)
		}
		deep, guarded := 0, 0
		for _, c := range w.containers {
			if c.Y < stratum2Y || w.nearSpawn(c.Point) {
				continue
			}
			deep++
			if w.nearDrone(c.Point, 58) {
				guarded++
			}
		}
		if deep == 0 || guarded*2 < deep {
			t.Fatalf("%s: deep containers under-guarded: %d/%d", sec.ID, guarded, deep)
		}
	}
}

func checkSectorContainerBatch(t *testing.T, sec sectorDef, w World) {
	t.Helper()
	seenIDs := map[int]bool{}
	nativeFound, lockedSafes := false, 0
	nativeMats := sectorNativeMatSet(sec.ID)
	for _, c := range w.containers {
		checkOneContainer(t, sec, w, c, seenIDs)
		if c.Kind == "vault_safe" && c.Locked && c.KeyID == "vault_keycard" {
			lockedSafes++
		}
		for _, it := range c.Items {
			if nativeMats[it.DefID] {
				nativeFound = true
			}
		}
	}
	if !nativeFound {
		t.Fatalf("%s: no container holds native sector materials", sec.ID)
	}
	if sec.Chapter >= 2 && (lockedSafes < 1 || !hasUnlockedVaultKeycard(w.containers)) {
		t.Fatalf("%s (Ch %d): expected locked vault_safe (%d) and unlocked vault_keycard (%v)",
			sec.ID, sec.Chapter, lockedSafes, hasUnlockedVaultKeycard(w.containers))
	}
}

func sectorNativeMatSet(sectorID string) map[string]bool {
	out := map[string]bool{}
	for _, item := range content.Loot.Entries {
		if item.Category == "material" && slices.Contains(item.Sectors, sectorID) {
			out[item.ID] = true
		}
	}
	return out
}

func checkOneContainer(t *testing.T, sec sectorDef, w World, c lootContainer, seen map[int]bool) {
	t.Helper()
	if c.ID <= 0 || seen[c.ID] {
		t.Fatalf("%s: invalid or duplicate container id %d", sec.ID, c.ID)
	}
	seen[c.ID] = true
	if len(c.Items) < 1 || len(c.Items) > 4 {
		t.Fatalf("%s: container %d (%s) has %d items, want 1..4", sec.ID, c.ID, c.Kind, len(c.Items))
	}
	if w.solid(c.X, c.Y) || !w.solid(c.X, c.Y+1) || w.quietRoad(c.Point) {
		t.Fatalf("%s: container %d (%s) bad placement at %v (solid=%v floor=%v quiet=%v)",
			sec.ID, c.ID, c.Kind, c.Point, w.solid(c.X, c.Y), w.solid(c.X, c.Y+1), w.quietRoad(c.Point))
	}
	if c.Kind != "vault_safe" && w.Rows[int(c.Y+1)][int(c.X)] == vaultAlloy {
		t.Fatalf("%s: non-vault container %d (%s) spawned inside Vault Alloy chamber at %v", sec.ID, c.ID, c.Kind, c.Point)
	}
	for _, s := range w.Starts {
		if c.distance(s) < 12 {
			t.Fatalf("%s: container %d too close to start %v", sec.ID, c.ID, s)
		}
	}
	checkContainerItems(t, sec, c)
}

func checkContainerItems(t *testing.T, sec sectorDef, c lootContainer) {
	t.Helper()
	for _, it := range c.Items {
		if it.Qty <= 0 {
			t.Fatalf("%s: container %d has non-positive item %+v", sec.ID, c.ID, it)
		}
		if it.ToolID == 0 {
			if _, ok := lootByID(it.DefID); !ok {
				t.Fatalf("%s: container %d has unknown loot id %q", sec.ID, c.ID, it.DefID)
			}
		}
	}
}

func checkSnapshotCloning(t *testing.T) {
	t.Helper()
	r := newContainerTestRaid("outer_ridge")
	p := newRealTestPilot(Point{200, 200})
	if p.pilotM2.pack.Capacity != 10 || p.pilotM2.pack.SecureCap != 1 || p.pilotM2.pack.CutterTier != 1 || p.pilotM2.pack.StowIdx != -1 {
		t.Fatalf("unexpected deploy Real pack init: %+v", p.pilotM2.pack)
	}
	p.pilotM2.pack.Items = []packItem{{DefID: "scrap_steel", Category: "material", Qty: 2}}
	p.pilotM2.pack.Secure = []packItem{{DefID: "vault_keycard", Category: "keycard", Qty: 1}}
	r.containers = []lootContainer{{
		ID: 99, Kind: "toolbox", Point: Point{202, 200},
		Items: []packItem{{DefID: "copper_wiring", Category: "material", Qty: 1}},
	}}
	pv := hookPackView(p)
	if pv == nil {
		t.Fatal("expected packView for Real pilot")
	}
	pv.Items[0].Qty, pv.Secure[0].Qty = 99, 99
	if p.pilotM2.pack.Items[0].Qty != 2 || p.pilotM2.pack.Secure[0].Qty != 1 {
		t.Fatal("packView aliased live pilot pack slices")
	}
	cv := hookVisibleContainers(r, p.Point)
	if len(cv) != 1 {
		t.Fatalf("expected 1 visible container, got %d", len(cv))
	}
	cv[0].Items[0].Qty = 99
	if r.containers[0].Items[0].Qty != 1 {
		t.Fatal("containerView aliased live container slices")
	}
	fast := deploy(Input{Real: false}, Profile{})
	if hookPackView(&fast) != nil {
		t.Fatal("expected nil packView for Fast pilot")
	}
}

func checkEnsureVaultKeycard(t *testing.T) {
	t.Helper()
	w := World{containers: []lootContainer{
		{ID: 1, Kind: "vault_safe", Locked: true, KeyID: "vault_keycard", Items: []packItem{makeLootPackItem("basalt_ore", 1)}},
		{ID: 2, Kind: "toolbox", Items: []packItem{makeLootPackItem("scrap_steel", 1)}},
		{ID: 3, Kind: "server_rack", Items: []packItem{makeLootPackItem("copper_wiring", 1)}},
	}}
	w.ensureVaultKeycard()
	if !hasUnlockedVaultKeycard(w.containers) || w.containers[2].Items[1].DefID != "vault_keycard" {
		t.Fatalf("expected keycard added to unlocked server_rack, got %+v", w.containers)
	}
	full := make([]packItem, containerMaxItems)
	for i := range full {
		full[i] = makeLootPackItem("scrap_steel", 1)
	}
	w2 := World{containers: []lootContainer{
		{ID: 1, Kind: "vault_safe", Locked: true, KeyID: "vault_keycard", Items: []packItem{makeLootPackItem("basalt_ore", 1)}},
		{ID: 2, Kind: "toolbox", Items: full},
	}}
	w2.ensureVaultKeycard()
	if !hasUnlockedVaultKeycard(w2.containers) || len(w2.containers[1].Items) != containerMaxItems {
		t.Fatalf("expected full-container keycard fallback within max items, got %+v", w2.containers)
	}
}

func checkNativeMatSkipsLockedSafe(t *testing.T) {
	t.Helper()
	sec, ok := sectorByID("blackout_citadel")
	if !ok {
		t.Fatal("missing blackout_citadel")
	}
	w := World{containers: []lootContainer{
		{ID: 1, Kind: "vault_safe", Locked: true, KeyID: "vault_keycard", Items: []packItem{makeLootPackItem("rift_shards", 1)}},
		{ID: 2, Kind: "medical_pouch", Items: []packItem{makeLootPackItem("medkit", 1)}},
	}}
	w.ensureNativeSectorMaterial(rand.New(rand.NewPCG(1, 2)), sec)
	mats := sectorNativeMatSet(sec.ID)
	found := false
	for _, it := range w.containers[1].Items {
		if mats[it.DefID] {
			found = true
		}
	}
	if !found {
		t.Fatalf("ensureNativeSectorMaterial counted locked vault_safe instead of unlocked containers: %+v", w.containers[1].Items)
	}
}
