package main

import "testing"

func TestExpandedWorldBaseline(t *testing.T) {
	fast := gameRoom(3, false, false)
	real := gameRoom(3, false, true)
	if fast.Ticks != 720*hz || real.Ticks != 1500*hz {
		t.Fatalf("unexpected Frontier clocks: fast=%d real=%d", fast.Ticks, real.Ticks)
	}
	if fast.W != 6*district || fast.H != 900 || real.W != 6*district || real.H != 900 {
		t.Fatalf("unexpected Frontier dimensions: fast=%dx%d real=%dx%d", fast.W, fast.H, real.W, real.H)
	}
	if gameRoom(4, true, false).Ticks != 90*hz || gameRoom(4, true, true).Ticks != 90*hz {
		t.Fatal("Vault default clock changed")
	}
	for i := range fast.Biomes {
		x := float64(i*district + 320)
		if !fast.solid(x, 600) && !fast.solid(x, 700) {
			t.Fatalf("district %d (%s) dropped bedrock floor into chasm", i, fast.Biomes[i])
		}
		if !fast.solid(x, 895) {
			t.Fatalf("district %d (%s) missing deep bedrock at y=895", i, fast.Biomes[i])
		}
	}
}

func TestRaidClocks(t *testing.T) {
	for _, tc := range []struct {
		real  bool
		ticks int
	}{{false, 720 * hz}, {true, 1500 * hz}} {
		r := gameRoom(3, false, tc.real)
		if r.Ticks != tc.ticks || r.W != 6*district {
			t.Fatal("Frontier default", tc.real, r.Ticks, r.W)
		}
		if gameRoom(4, true, tc.real).Ticks != 90*hz {
			t.Fatal("Vault default")
		}
	}
	old := content.Formats[0]
	defer func() {
		content.Formats[0] = old
		frontierOverridden = false
	}()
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
	if r.Ticks != 180*hz || formats[0].Seconds != 180 || formats[0].AdmitSeconds != 135 || formats[1].Seconds != 90 {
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
