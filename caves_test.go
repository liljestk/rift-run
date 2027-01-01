// Caves stay in their configured band, cabins are enclosed rooms with loot and
// torches, pocket torches sit in carved air, and generation is deterministic.
package main

import (
	"slices"
	"testing"
)

func copyRows(rows [][]byte) [][]byte {
	out := make([][]byte, len(rows))
	for i, r := range rows {
		out[i] = slices.Clone(r)
	}
	return out
}

func TestCavesStayInBand(t *testing.T) {
	cfg := content.Caves
	line := cfg.cavernLine()
	for _, seed := range []uint64{3, 44, 94, 1201} {
		w := buildWorld(seed, false, true, 4)
		before := copyRows(w.Rows)
		w.Caches = slices.Clone(w.Caches)
		w.caves()
		maxY := w.upperCaveMaxY(cfg)
		for y, row := range w.Rows {
			if (y < line || y > maxY) && !slices.Equal(row, before[y]) {
				t.Fatalf("seed %d carved row %d outside Stratum 2 cave band [%d..%d]", seed, y, line, maxY)
			}
		}
	}
}

func TestCabinsAndTorches(t *testing.T) {
	cfg := content.Caves
	line := cfg.cavernLine()
	cabins, torches := 0, 0
	for seed := uint64(1); seed <= 12; seed++ {
		w := buildWorld(seed, false, true, 4)
		torches += len(w.Torches)
		for _, torch := range w.Torches {
			if (torch.Y < float64(line) && int(torch.X)%district > 180) || w.solid(torch.X, torch.Y) {
				t.Fatal("torch outside carved cave interior", seed, torch)
			}
		}
		for _, c := range w.Caches {
			if c.Amber == cfg.Cabin.Amber && c.Gear == -1 && c.Y > float64(line) {
				if w.solid(c.X, c.Y) || w.Rows[int(c.Y)+1][int(c.X)] != 'b' {
					t.Fatal("cabin cache is not on the cabin floor", seed, c.Point)
				}
				cabins++
			}
		}
	}
	if cabins < 12 || torches <= cabins*2 {
		t.Fatal("expected cabins plus pocket torches", cabins, torches)
	}
}

func TestCavesDeterministic(t *testing.T) {
	a := buildWorld(77, false, false, 6)
	b := buildWorld(77, false, false, 6)
	if !slices.EqualFunc(a.Rows, b.Rows, slices.Equal) || !slices.Equal(a.Torches, b.Torches) {
		t.Fatal("cave generation is not deterministic")
	}
	if v := buildWorld(77, true, false, 4); len(v.Torches) != 0 {
		t.Fatal("Vault Run should have no caves")
	}
	r := sizedRaid(94, false, true, 4)
	torch := r.Torches[0]
	r.Players["1"] = &Pilot{Point: torch, Status: "live"}
	if !slices.Contains(r.snapshot("1").Torches, torch) {
		t.Fatal("visible torch missing from snapshot")
	}
	depth := gameCatalog().Depth
	if depth.CavernLine != content.Caves.cavernLine() || len(depth.Biomes) != len(content.Biomes) {
		t.Fatal("catalog depth config mismatch", depth)
	}
}
