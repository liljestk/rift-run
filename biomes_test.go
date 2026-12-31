// Verify seeded biome distribution, non-island terrain features and spawn safety.
package main

import (
	"slices"
	"testing"
)

func TestBiomeVariety(t *testing.T) {
	w := buildWorld(42, false, false, 8)
	if len(w.Biomes) != w.W/district {
		t.Fatalf("expected %d biomes, got %d", w.W/district, len(w.Biomes))
	}
	for _, want := range allBiomes {
		if !slices.Contains(w.Biomes, want) {
			t.Fatalf("missing biome %s in frontier", want)
		}
	}
	for i := 1; i < len(w.Biomes); i++ {
		if w.Biomes[i] == w.Biomes[i-1] {
			t.Fatalf("adjacent districts share biome %s at %d", w.Biomes[i], i)
		}
	}
	for _, s := range w.Starts {
		if w.solid(s.X, s.Y) {
			t.Fatalf("blocked start %v", s)
		}
	}
	for _, g := range w.Gates {
		if w.solid(g.X, g.Y) {
			t.Fatalf("blocked gate %v", g.Point)
		}
	}
}

func TestCavernHasCeilingAndVaultVaries(t *testing.T) {
	w := buildWorld(7, false, false, 8)
	cavernIdx := slices.Index(w.Biomes, biomeCavern)
	if cavernIdx < 0 {
		t.Fatal("missing cavern district")
	}
	solidTop := 0
	start := cavernIdx * district
	for x := start + 20; x < start+district-20; x += 8 {
		if w.solid(float64(x), 12) {
			solidTop++
		}
	}
	if solidTop < 40 {
		t.Fatalf("expected cavern ceiling rock, got %d samples", solidTop)
	}
	seen := map[string]bool{}
	for seed := range uint64(30) {
		v := landscape(seed, true)
		if len(v.Biomes) != 1 {
			t.Fatalf("vault seed %d biomes=%v", seed, v.Biomes)
		}
		seen[v.Biomes[0]] = true
		for _, g := range v.Gates {
			if v.solid(g.X, g.Y) {
				t.Fatalf("vault seed %d blocked gate %v", seed, g.Point)
			}
		}
	}
	if len(seen) < 4 {
		t.Fatalf("expected varied vault biomes, saw %v", seen)
	}
}
