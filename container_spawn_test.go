package main

import (
	"slices"
	"testing"
)

func TestSectorContainersPopulate(t *testing.T) {
	for _, sec := range content.Sectors.Entries {
		w, ok := buildSectorWorld(17, sec.ID)
		if !ok {
			t.Fatalf("%s: buildSectorWorld failed", sec.ID)
		}
		if len(w.containers) < 18 || len(w.containers) > 24 {
			t.Fatalf("%s: containers=%d, want 18..24", sec.ID, len(w.containers))
		}
		checkSectorContainerBatch(t, sec, w)
	}
	checkSnapshotCloning(t)
}

func checkSectorContainerBatch(t *testing.T, sec sectorDef, w World) {
	t.Helper()
	seenIDs := map[int]bool{}
	nativeFound, lockedSafes := false, 0
	nativeMats := map[string]bool{}
	for _, item := range content.Loot.Entries {
		if item.Category == "material" && slices.Contains(item.Sectors, sec.ID) {
			nativeMats[item.ID] = true
		}
	}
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
	if sec.Chapter >= 2 && lockedSafes < 1 {
		t.Fatalf("%s (Ch %d): expected at least 1 locked vault_safe", sec.ID, sec.Chapter)
	}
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
	for _, s := range w.Starts {
		if c.distance(s) < 12 {
			t.Fatalf("%s: container %d too close to start %v", sec.ID, c.ID, s)
		}
	}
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
