package main

import (
	"slices"
	"testing"
)

func TestAllSevenSectorsGenerateAndValidate(t *testing.T) {
	if len(content.Sectors.Entries) != 7 {
		t.Fatalf("expected 7 sectors, got %d", len(content.Sectors.Entries))
	}
	for _, sec := range content.Sectors.Entries {
		for seed := uint64(1); seed <= 5; seed++ {
			w, ok := buildSectorWorld(seed, sec.ID)
			if !ok {
				t.Fatalf("%s seed %d: buildSectorWorld returned !ok", sec.ID, seed)
			}
			checkSectorBoundsAndSpawns(t, sec, seed, w)
			checkSectorPOIsAndExits(t, sec, seed, w)
			checkSectorEntryways(t, sec, seed, w)
			checkSectorStrataAndThreat(t, sec, seed, w)
			if !w.validRoutes() {
				t.Fatalf("%s seed %d: validRoutes=false stations=%v exits=%v entryways=%v starts=%d gates=%d",
					sec.ID, seed, w.validStations(), w.validExits(), w.validSectorEntryways(), len(w.Starts), len(w.Gates))
			}
		}
	}
}

func checkSectorBoundsAndSpawns(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	if w.W != 4480 || w.H != 1200 || w.SectorID != sec.ID {
		t.Fatalf("%s seed %d: bad dims/id %dx%d %q", sec.ID, seed, w.W, w.H, w.SectorID)
	}
	if len(w.Starts) != 10 {
		t.Fatalf("%s seed %d: starts=%d want 10", sec.ID, seed, len(w.Starts))
	}
	for i, s := range w.Starts {
		if !w.hasHandhold(s) || w.solid(s.X, s.Y) || !w.solid(s.X, s.Y+4) {
			t.Fatalf("%s seed %d: start %d invalid ground/handhold at %v", sec.ID, seed, i, s)
		}
		for j, other := range w.Starts[:i] {
			if s.distance(other) < 320 {
				t.Fatalf("%s seed %d: starts %d (%v) and %d (%v) spacing=%.1f < 320",
					sec.ID, seed, i, s, j, other, s.distance(other))
			}
		}
		for _, d := range w.Drones {
			if d.distance(s) < spawnSafeRadius {
				t.Fatalf("%s seed %d: drone %s spawned within spawnSafeRadius of start %d (%v): %v",
					sec.ID, seed, d.Kind, i, s, d.Point)
			}
		}
	}
}

func checkSectorPOIsAndExits(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	if len(w.Chart) != sectorZones {
		t.Fatalf("%s seed %d: chart zones=%d want %d", sec.ID, seed, len(w.Chart), sectorZones)
	}
	seen := map[string]bool{}
	totalPOIs := 0
	for zi, area := range w.Chart {
		for _, site := range area.Sites {
			if seen[site.Name] {
				t.Fatalf("%s seed %d: duplicate POI name %q", sec.ID, seed, site.Name)
			}
			seen[site.Name] = true
			totalPOIs++
			if int(site.Panel.X)/district != zi {
				t.Fatalf("%s seed %d: POI %s panel x=%.1f outside zone %d", sec.ID, seed, site.ID, site.Panel.X, zi)
			}
		}
	}
	if totalPOIs < 8 || totalPOIs > 10 {
		t.Fatalf("%s seed %d: unique POIs=%d want 8..10", sec.ID, seed, totalPOIs)
	}
	totalExits := len(w.Gates) + len(w.exits)
	if totalExits < 7 || totalExits > 10 {
		t.Fatalf("%s seed %d: total exits=%d want 7..10", sec.ID, seed, totalExits)
	}
	deepLifts := 0
	for _, g := range w.exits {
		if g.ID >= deepLiftBaseID && g.Kind == emergencyLift && g.Y >= 640 {
			deepLifts++
		}
	}
	if deepLifts < 1 {
		t.Fatalf("%s seed %d: missing Stratum 3 deep lift (Y >= 640)", sec.ID, seed)
	}
}

func checkSectorEntryways(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	if len(w.Entryways) < 3 || len(w.Entryways) > 4 {
		t.Fatalf("%s seed %d: entryways=%d want 3..4", sec.ID, seed, len(w.Entryways))
	}
	validPaths := 0
	for _, e := range w.Entryways {
		if e.BottomY < stratum3Y {
			t.Fatalf("%s seed %d: entryway %+v does not reach stratum3Y (%d)", sec.ID, seed, e, stratum3Y)
		}
		if w.hasNaturalEntrywayPath(e) {
			validPaths++
		}
	}
	if validPaths < 2 {
		t.Fatalf("%s seed %d: valid natural entryway paths=%d want >= 2", sec.ID, seed, validPaths)
	}
}

func checkSectorStrataAndThreat(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	checkCh1SurfaceDensity(t, sec, seed, w)
	checkVaultAlloyPresence(t, sec, seed, w)
	checkWardenPresence(t, sec, seed, w)
	for x := 100; x < w.W-100; x += 640 {
		if !w.solid(float64(x), float64(w.H-3)) {
			t.Fatalf("%s seed %d: missing bottom bedrock at x=%d", sec.ID, seed, x)
		}
	}
}

func checkCh1SurfaceDensity(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	if sec.Chapter != 1 {
		return
	}
	surfHostiles := 0
	for _, d := range w.Drones {
		if !d.Neutral && d.zone != "approach" && d.Y < stratum2Y {
			surfHostiles++
		}
	}
	if surfHostiles > 14 {
		t.Fatalf("%s seed %d: Ch 1 surface hostiles=%d want <= 14", sec.ID, seed, surfHostiles)
	}
}

func checkVaultAlloyPresence(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	if sec.ID != "blackout_citadel" && sec.ID != "cinder_caldera" {
		return
	}
	for y := stratum4Y; y < w.H; y++ {
		for x := 0; x < w.W; x++ {
			if w.Rows[y][x] == vaultAlloy {
				return
			}
		}
	}
	t.Fatalf("%s seed %d: missing 'v' Vault Alloy cells at Y >= %d", sec.ID, seed, stratum4Y)
}

func checkWardenPresence(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	hasWarden := false
	for _, d := range w.Drones {
		if d.Kind == warden {
			hasWarden = true
		}
	}
	if hasWarden != sec.HasGuardian {
		t.Fatalf("%s seed %d: hasWarden=%v want %v", sec.ID, seed, hasWarden, sec.HasGuardian)
	}
}

func BenchmarkSectorStep(b *testing.B) {
	w, ok := buildSectorWorld(42, "blackout_citadel")
	if !ok {
		b.Fatal("buildSectorWorld failed")
	}
	r := &Raid{
		World:     w,
		weather:   newEnvironment(w.Seed, false, realFrontierSeconds*hz),
		Players:   make(map[string]*Pilot),
		Ticks:     realFrontierSeconds * hz,
		HoldTicks: holdTicks,
		Hz:        hz,
	}
	r.exits = slices.Clone(w.exits)
	for i := range 6 {
		p := deploy(Input{Real: true}, Profile{})
		p.Point = w.Starts[i]
		p.input = Input{Right: true, Boost: true, Assist: true}
		r.Players[string(rune('a'+i))] = &p
	}
	b.ResetTimer()
	for range b.N {
		r.step()
	}
}
