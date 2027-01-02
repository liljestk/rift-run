// Scarcity and distribution bounds for Real Sector, Legacy Real, and Fast Frontier caches and ore.
package main

import "testing"

func TestSectorWorldLootScarcity(t *testing.T) {
	for _, sec := range content.Sectors.Entries {
		for seed := uint64(1); seed <= 4; seed++ {
			w, ok := buildSectorWorld(seed, sec.ID)
			if !ok {
				t.Fatalf("%s seed %d: buildSectorWorld failed", sec.ID, seed)
			}
			checkSectorLootBounds(t, sec, seed, w)
		}
	}
}

func checkSectorLootBounds(t *testing.T, sec sectorDef, seed uint64, w World) {
	t.Helper()
	starters, nonStarter, deepS4, recorders := 0, 0, 0, 0
	for _, c := range w.Caches {
		if w.isStarterCache(c) {
			starters++
			continue
		}
		nonStarter++
		if c.Y >= stratum4Y {
			deepS4++
		}
		if c.Recorder && c.buried {
			recorders++
		}
	}
	if starters != maxFrontierPilots {
		t.Fatalf("%s seed %d: starters=%d want %d", sec.ID, seed, starters, maxFrontierPilots)
	}
	if nonStarter > 26 {
		t.Fatalf("%s seed %d: non-starter caches=%d want <= 26", sec.ID, seed, nonStarter)
	}
	if len(w.Ore) > 52 {
		t.Fatalf("%s seed %d: ore=%d want <= 52", sec.ID, seed, len(w.Ore))
	}
	if recorders != 1 || deepS4 < 1 {
		t.Fatalf("%s seed %d: recorders=%d deepS4=%d want 1/>=1", sec.ID, seed, recorders, deepS4)
	}
}

func TestFastFrontierLootScarcity(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		w := generate(seed)
		buried := 0
		for _, c := range w.Caches {
			if c.buried {
				buried++
			}
		}
		if len(w.Caches) > 55 {
			t.Fatalf("fast seed %d: caches=%d want <= 55", seed, len(w.Caches))
		}
		if len(w.Ore) > 175 {
			t.Fatalf("fast seed %d: ore=%d want <= 175", seed, len(w.Ore))
		}
		if buried < 4 {
			t.Fatalf("fast seed %d: buried caches=%d want >= 4", seed, buried)
		}
		v := landscape(seed, true)
		weapons := 0
		for _, c := range v.Caches {
			if c.Gear >= 0 {
				weapons++
			}
		}
		if weapons < 2 {
			t.Fatalf("vault seed %d: central weapons=%d want >= 2", seed, weapons)
		}
	}
}
