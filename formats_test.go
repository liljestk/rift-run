package main

import "testing"

func TestRaidClocks(t *testing.T) {
	for _, real := range []bool{false, true} {
		r := gameRoom(3, false, real)
		if r.Ticks != 420*hz || r.W != 4*district {
			t.Fatal("Frontier default", r.Ticks, r.W)
		}
		if gameRoom(4, true, real).Ticks != 90*hz {
			t.Fatal("Vault default")
		}
	}
	old := content.Formats[0]
	defer func() { content.Formats[0] = old }()
	for _, bad := range []string{"-1", "59", "3600", "NaN", "1.5"} {
		if configureFrontier(bad) == nil || content.Formats[0] != old {
			t.Fatal("invalid override", bad)
		}
	}
	if err := configureFrontier("180"); err != nil {
		t.Fatal(err)
	}
	r := newRaid(3)
	r.Players["p"] = &Pilot{Status: "ready"}
	formats := gameCatalog().Formats
	if r.Ticks != 180*hz || formats[0].Seconds != 180 || formats[0].AdmitSeconds != 129 || formats[1].Seconds != 90 {
		t.Fatal("wrong override", formats)
	}
}

func TestFrontierSpawns(t *testing.T) {
	for _, n := range []int{4, 6, 8} {
		for seed := range uint64(6) {
			w := buildWorld(seed, false, seed%2 == 0, n)
			if len(w.Starts) != maxFrontierPilots || w.W != n*district || len(w.Biomes) != n || len(w.Gates) != n/(1+w.Tier) {
				t.Fatal("wrong world size")
			}
			checkStarts(t, w)
		}
	}
}

func checkStarts(t *testing.T, w World) {
	t.Helper()
	for i, p := range w.Starts {
		if w.solid(p.X, p.Y) || !w.solid(p.X, p.Y+4) {
			t.Fatal("invalid spawn", p)
		}
		for _, q := range w.Starts[:i] {
			if p.distance(q) < 190 {
				t.Fatal("spawn overlap", p, q)
			}
		}
	}
}

func testRooms(r *Raid) roomPool {
	pool := newRooms(r.Seed)
	pool.active = []*Raid{r}
	return pool
}
