package main

import (
	"slices"
	"testing"
)

func TestNamedLastAvalanche(t *testing.T) {
	r := openTestRaid(21, false)
	p := deploy(Input{}, fastLoaners())
	p.Point = Point{70, 103}
	p.pack(lastAvalancheID, nil)
	p.input.Aim = Point{110, 103}
	r.Players["p1"] = &p

	// Launching Last Avalanche must fire 1 shot and never panic on family lookup.
	r.launch(&p, tools[lastAvalancheID])
	if len(r.shots) != 1 || r.shots[0].Gear != lastAvalancheID {
		t.Fatalf("expected 1 Last Avalanche shot, got %d", len(r.shots))
	}

	// Place loose snow column and an unanchored floating rock shelf above impact.
	for y := 90; y <= 98; y++ {
		r.Rows[y][90] = 's'
	}
	for y := 93; y <= 95; y++ {
		for x := 88; x <= 92; x++ {
			r.Rows[y][x] = '#'
		}
	}
	r.settling = nil
	r.rubble = nil
	s := &Shot{Point: Point{90, 102}, Gear: lastAvalancheID, owner: &p}
	r.detonate(s)
	if len(r.settling) == 0 {
		t.Fatal("Last Avalanche did not wake overhead snow/sand")
	}
	if len(r.rubble) == 0 {
		t.Fatal("Last Avalanche did not detach overhead rock shelf")
	}
}

func TestNamedLandlord(t *testing.T) {
	if hookNamedStructScale(landlordID) != 2.0 {
		t.Fatalf("expected 2.0 structScale for Landlord, got %v", hookNamedStructScale(landlordID))
	}
	if hookNamedStructScale(lastAvalancheID) != 1.0 || hookNamedStructScale(dinnerBellID) != 1.0 {
		t.Fatal("non-Landlord weapon received wrong structScale")
	}

	r := openTestRaid(23, false)
	p := deploy(Input{}, fastLoaners())
	p.Point = Point{70, 103}
	p.pack(landlordID, nil)
	p.input.Aim = Point{110, 103}
	r.Players["p1"] = &p

	r.launch(&p, tools[landlordID])
	if len(r.shots) != 1 || r.shots[0].Gear != landlordID {
		t.Fatalf("expected 1 Landlord shot, got %d", len(r.shots))
	}

	// Place a Base (threshold 9) and two gates to verify 2x structural scale & debris.
	r.Sites = []Site{{Point: Point{100, 105}, Base: true}}
	for x := 74; x <= 126; x++ {
		r.Rows[105][x] = 'b'
		r.Rows[106][x] = '#'
	}
	r.Gates = []Gate{newGate(100, 101, 1), newGate(140, 101, 2)}
	hpBefore := r.Gates[0].HP
	r.rubble = nil
	r.detonate(&Shot{Point: Point{100, 102}, Gear: landlordID, owner: &p})
	if len(r.Sites) != 0 {
		t.Fatal("Landlord Blast 8 x 2.0 failed to collapse threshold-9 base")
	}
	if len(r.rubble) < 4 || len(r.rubble) > chunkLimit {
		t.Fatalf("unexpected demolition debris count: %d", len(r.rubble))
	}
	// Normal Blast 8 at 42 dmg deals ~22 to gate; 2x scale deals ~64.
	if hpBefore-r.Gates[0].HP < 50 {
		t.Fatalf("expected 2x gate damage, lost only %d HP", hpBefore-r.Gates[0].HP)
	}
}

func TestNamedDinnerBell(t *testing.T) {
	r := openTestRaid(27, false)
	r.Ticks = 5000
	p := deploy(Input{}, fastLoaners())
	p.Point = Point{80, 103}
	p.pack(dinnerBellID, nil)
	r.Players["p1"] = &p

	// Single kill starts 6s window without spawning chickens.
	r.killEffect(&p, Point{90, 100}, tools[dinnerBellID].Effect)
	if len(r.shots) != 0 || p.feastCount != 1 {
		t.Fatalf("first kill spawned early: shots=%d count=%d", len(r.shots), p.feastCount)
	}

	// Second kill within 6s spawns 2 mini explosive mechanical chickens and resets count.
	r.Ticks -= 3 * hz
	r.killEffect(&p, Point{92, 100}, tools[dinnerBellID].Effect)
	if len(r.shots) != 2 || p.feastCount != 0 {
		t.Fatalf("second kill did not spawn 2 chickens: shots=%d count=%d", len(r.shots), p.feastCount)
	}
	for _, s := range r.shots {
		if !s.Mini || s.Gear != dinnerBellID {
			t.Fatalf("unexpected chicken shot: %+v", s)
		}
	}

	// Expired window (> 6s) resets counter instead of spawning.
	r.shots = nil
	r.killEffect(&p, Point{90, 100}, tools[dinnerBellID].Effect)
	r.Ticks -= 6*hz + 5
	r.killEffect(&p, Point{92, 100}, tools[dinnerBellID].Effect)
	if len(r.shots) != 0 || p.feastCount != 1 {
		t.Fatalf("expired feast window still triggered: shots=%d count=%d", len(r.shots), p.feastCount)
	}

	// Obeys shotLimit = 360.
	r.shots = make([]Shot, shotLimit-1)
	r.killEffect(&p, Point{92, 100}, tools[dinnerBellID].Effect)
	if len(r.shots) != shotLimit {
		t.Fatalf("exceeded shotLimit: %d", len(r.shots))
	}
	// Mini chickens must not recursively spawn another generation on kill.
	r.shots = nil
	p.feastCount = 0
	r.Drones = []Drone{
		{ID: 1, Kind: "mite", Point: Point{95, 103}, HP: 1, MaxHP: 10, Radius: 1.5},
		{ID: 2, Kind: "mite", Point: Point{96, 103}, HP: 1, MaxHP: 10, Radius: 1.5},
	}
	r.detonateShot(&Shot{Point: Point{95.5, 103}, Gear: dinnerBellID, owner: &p, Mini: true})
	if len(r.shots) != 0 {
		t.Fatalf("mini chicken spawned second generation: %d", len(r.shots))
	}
}

func TestNamedCachePlacement(t *testing.T) {
	landlordHits, dinnerHits := 0, 0
	for seed := uint64(1); seed <= 60; seed++ {
		w := regionLayout(seed, false, false, defaultDistricts, 0)
		w2 := regionLayout(seed, false, false, defaultDistricts, 0)
		l, d := countNamedSiteHits(t, w, w2)
		landlordHits += l
		dinnerHits += d
	}
	if landlordHits < 8 || landlordHits > 36 || dinnerHits < 8 || dinnerHits > 36 {
		t.Fatalf("unexpected 35%% hit rates over 60 seeds: landlord=%d dinnerBell=%d", landlordHits, dinnerHits)
	}
	testNamedCacheTierGates(t)
}

func countNamedSiteHits(t *testing.T, w, w2 World) (landlordHits, dinnerHits int) {
	t.Helper()
	for _, area := range w.Chart {
		for _, site := range area.Sites {
			if site.ID == "machine_depot" && hasGearAt(w.Caches, site.Point, landlordID) {
				landlordHits++
				if !hasGearAt(w2.Caches, site.Point, landlordID) {
					t.Fatalf("non-deterministic Landlord cache at seed %d", w.Seed)
				}
			}
			if site.ID == "research_bunker" && hasGearAt(w.Caches, site.Point, dinnerBellID) {
				dinnerHits++
				if !hasGearAt(w2.Caches, site.Point, dinnerBellID) {
					t.Fatalf("non-deterministic Dinner Bell cache at seed %d", w.Seed)
				}
			}
		}
	}
	return landlordHits, dinnerHits
}

func testNamedCacheTierGates(t *testing.T) {
	t.Helper()
	depthsFound := false
	for seed := uint64(1); seed <= 20; seed++ {
		for _, tier := range []int{foothills, mines} {
			w := regionLayout(seed, false, true, defaultDistricts, tier)
			if slices.ContainsFunc(w.Caches, func(c Cache) bool { return c.Gear >= namedStart }) {
				t.Fatalf("named cache leaked into tier %d seed %d", tier, seed)
			}
		}
		wd := regionLayout(seed, false, true, defaultDistricts, depths)
		if slices.ContainsFunc(wd.Caches, func(c Cache) bool { return c.Gear == landlordID || c.Gear == dinnerBellID }) {
			depthsFound = true
		}
	}
	if !depthsFound {
		t.Fatal("expected named caches in Real Depths across 20 seeds")
	}
	vault := regionLayout(3, true, false, defaultDistricts, 0)
	if slices.ContainsFunc(vault.Caches, func(c Cache) bool { return c.Gear >= namedStart }) {
		t.Fatal("named cache leaked into Vault Run")
	}
}

func hasGearAt(caches []Cache, at Point, gear int) bool {
	return slices.ContainsFunc(caches, func(c Cache) bool { return c.Point == at && c.Gear == gear })
}
