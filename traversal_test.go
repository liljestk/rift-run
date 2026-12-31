package main

import (
	"slices"
	"testing"
)

// Run the same sprint, collision, pickup and extraction checks that pilots
// use. Combat and subsequent damage to the route are intentionally excluded.
func checkApproaches(t *testing.T, w World) {
	t.Helper()
	for _, start := range w.Starts {
		gate := w.escapeFor(start)
		p := deploy(Input{Real: w.Real}, Profile{})
		p.Point = start
		p.input = Input{Boost: true, Right: start.X < gate.X, Left: start.X > gate.X, Use: true, Assist: true}
		r := Raid{World: w}
		r.enableRouteLifts()
		r.Caches = slices.Clone(w.Caches)
		for step := 0; step < 40*hz && !r.extracting(&p); step++ {
			p.move(w)
			if p.Finds == 0 {
				r.equipment(&p)
			}
			if p.Y > roadY+24 {
				break
			}
		}
		if !r.extracting(&p) || p.Bonus == 0 || p.HP != 100 {
			t.Fatalf("seed %d start %.0f gate %.0f stopped %.1f,%.1f HP %d finds %d", w.Seed, start.X, gate.X, p.X, p.Y, p.HP, p.Finds)
		}
	}
}

func TestFastApproaches(t *testing.T) {
	for seed := range uint64(50) {
		w := buildWorld(seed, false, false, 4)
		if w.Seed != seed {
			t.Fatal("unexpected Fast retry", seed, w.Seed)
		}
		checkApproaches(t, w)
	}
}

func TestRouteRetries(t *testing.T) {
	var attempts []uint64
	try := func(seed uint64, compact, real bool, n int) World {
		attempts = append(attempts, seed)
		if len(attempts) <= 2 {
			return World{}
		}
		return generateLayout(seed, compact, real, n)
	}
	first := checkedFrontier(431, true, 6, try)
	original := slices.Clone(attempts)
	attempts = nil
	again := checkedFrontier(431, true, 6, try)
	if !slices.Equal(original, attempts) || len(attempts) != 3 || first.Seed != again.Seed || first.Seed != attempts[2] || first.Seed == attempts[0] {
		t.Fatal("bad retry sequence", original, attempts)
	}
}

func TestFallbackLayouts(t *testing.T) {
	count := 0
	fail := func(uint64, bool, bool, int) World {
		count++
		return World{}
	}
	for _, real := range []bool{false, true} {
		for _, n := range []int{4, 6, 8} {
			count = 0
			w := checkedFrontier(432, real, n, fail)
			if count != 9 || w.Seed != fallbackSeed || w.Real != real || len(w.Chart) != n || !w.validRoutes() {
				t.Fatalf("invalid fallback for size %d Real=%v after %d attempts", n, real, count)
			}
		}
	}
}

func TestInvalidRoutes(t *testing.T) {
	for name, breakRoute := range map[string]func(*World){
		"missing weapon": func(w *World) { w.Caches = nil },
		"missing gate":   func(w *World) { w.Gates = nil },
		"gap":            func(w *World) { w.clearBox(spawnX+15, spawnX+36, roadY, roadY+40) },
		"interior wall":  func(w *World) { w.strut(exitX+52, roadY-12, roadY) },
		"hostile":        func(w *World) { w.Drones[0].Point = w.Starts[0] },
		"buried start":   func(w *World) { w.beam(spawnX-2, spawnX+2, spawnY-1) },
		"no grapple":     func(w *World) { w.clearBox(spawnX-25, spawnX+25, spawnY-25, spawnY-1) },
		"sealed control room": func(w *World) {
			s := stationByID(t, &Raid{World: *w}, "relay_station")
			w.strut(int(s.X), roadY, roadY+7)
		},
	} {
		w := generateLayout(12, false, true, 4)
		breakRoute(&w)
		if w.validRoutes() {
			t.Error("accepted", name)
		}
	}
}

func TestProbePreservesWorld(t *testing.T) {
	w := generateLayout(13, false, true, 8)
	caches := slices.Clone(w.Caches)
	rows := make([]string, w.H)
	for i, row := range w.Rows {
		rows[i] = string(row)
	}
	if !w.validRoutes() || !slices.Equal(caches, w.Caches) {
		t.Fatal("probe changed loot")
	}
	for i, row := range w.Rows {
		if string(row) != rows[i] {
			t.Fatalf("probe changed terrain row %d", i)
		}
	}
}
