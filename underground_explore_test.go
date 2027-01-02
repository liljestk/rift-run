package main

import (
	"slices"
	"testing"
)

func bruteNearbyMatter(w World, x, y int) []strip {
	if w.matterField == nil {
		return nil
	}
	var out []strip
	for a, v := range w.volume {
		if a.x < x || a.y < y || a.x >= x+viewWidth || a.y >= y+viewHeight {
			continue
		}
		if a.x > x && w.volume[a.offset(-1, 0)] == v {
			continue
		}
		n := 1
		for a.x+n < x+viewWidth && w.volume[a.offset(n, 0)] == v {
			n++
		}
		out = append(out, strip{a.x, a.y, n, v.kind, max(0, v.expires-w.tick)})
	}
	slices.SortFunc(out, func(a, b strip) int { return (a.Y-b.Y)*w.W + a.X - b.X })
	return out
}

func countCarvedInBand(w World, y0, y1 int) int {
	air := 0
	for y := y0; y <= y1; y++ {
		for x := 1; x < w.W-1; x++ {
			if w.Rows[y][x] == '.' {
				air++
			}
		}
	}
	return air
}

func countFluidInBand(w World, y0, y1, kind int) int {
	n := 0
	for a, v := range w.volume {
		if a.y >= y0 && a.y <= y1 && v.kind == kind {
			n++
		}
	}
	return n
}

func assertGroundedEmitters(t *testing.T, w World, label string) {
	t.Helper()
	if len(w.emitters) == 0 {
		t.Fatalf("%s: expected emitters, got 0", label)
	}
	for i, e := range w.emitters {
		if w.solid(e.X, e.Y) {
			t.Fatalf("%s: emitter %d inside solid terrain: %+v", label, i, e)
		}
		if !w.solid(e.X, e.Y+1) {
			t.Fatalf("%s: emitter %d floating above floor: %+v", label, i, e)
		}
		if w.wet(e.Point) {
			t.Fatalf("%s: emitter %d submerged in fluid: %+v", label, i, e)
		}
	}
}

func assertDeepLifts(t *testing.T, w World, label string) {
	t.Helper()
	deepLifts := 0
	for _, g := range w.Gates {
		if g.ID >= 100 {
			t.Fatalf("%s: deep lift leaked into standard Gates: %+v", label, g)
		}
	}
	for _, g := range w.exits {
		if g.ID < 100 {
			continue
		}
		deepLifts++
		if g.Kind != emergencyLift || g.Y < 540 || g.Y > 620 {
			t.Fatalf("%s: invalid deep lift %+v", label, g)
		}
		if w.solid(g.X, g.Y) || !w.solid(g.X, g.Y+bodyHeight) {
			t.Fatalf("%s: deep lift not grounded %+v", label, g)
		}
	}
	if want := len(w.Chart) / 2; deepLifts != want {
		t.Fatalf("%s: deep lifts = %d, want %d", label, deepLifts, want)
	}
}

func TestFourStrataIntegrity(t *testing.T) {
	cases := []struct {
		name      string
		key       roomKey
		wantLava  bool
		wantAlloy bool
	}{
		{"fast", roomKey{false, false, 0, "", 0}, true, true},
		{"foothills", roomKey{true, false, foothills, "", 0}, false, false},
		{"mines", roomKey{true, false, mines, "", 0}, false, false},
		{"depths", roomKey{true, false, depths, "", 0}, true, true},
	}
	for _, tc := range cases {
		w := buildRegion(29, tc.key, defaultDistricts)
		if !w.validRoutes() || !w.validExits() {
			t.Fatalf("%s: failed validRoutes/validExits", tc.name)
		}
		assertGroundedEmitters(t, w, tc.name)
		assertDeepLifts(t, w, tc.name)
		checkStrataBands(t, w, tc.name, tc.wantLava, tc.wantAlloy)
	}
	checkVaultGroundedEmitters(t)
}

func checkStrataBands(t *testing.T, w World, name string, wantLava, wantAlloy bool) {
	t.Helper()
	if skyFluids := countFluidInBand(w, 0, roadY-5, water) + countFluidInBand(w, 0, roadY-5, lava); skyFluids != 0 {
		t.Fatalf("%s: found %d sky-floating fluid cells above roadY-5", name, skyFluids)
	}
	if countCarvedInBand(w, 262, 490) < 2000 || countCarvedInBand(w, 490, 700) < 4000 || countCarvedInBand(w, 700, 892) < 4000 {
		t.Fatalf("%s: insufficient carved space across strata 2..4", name)
	}
	if countFluidInBand(w, 262, 490, water) == 0 || countFluidInBand(w, 490, 700, water) == 0 {
		t.Fatalf("%s: missing underground water springs/lakes in strata 2..3", name)
	}
	lavaDeep := countFluidInBand(w, 700, 892, lava)
	lavaAll := countFluidInBand(w, 0, w.H-1, lava)
	if wantLava && lavaDeep == 0 {
		t.Fatalf("%s: expected magma core lava lakes in stratum 4", name)
	}
	if !wantLava && lavaAll != 0 {
		t.Fatalf("%s: expected zero lava, found %d cells", name, lavaAll)
	}
	checkStrataRewardsAndLayers(t, w, name, wantAlloy)
}

func checkStrataRewardsAndLayers(t *testing.T, w World, name string, wantAlloy bool) {
	t.Helper()
	deepCaches, alloyCount := 0, 0
	for _, c := range w.Caches {
		if c.Y >= 700 {
			deepCaches++
		}
		alloyCount += c.Parts.Alloy
	}
	if deepCaches == 0 {
		t.Fatalf("%s: missing stratum 4 deep caches", name)
	}
	if wantAlloy && alloyCount == 0 {
		t.Fatalf("%s: expected alloy caches in stratum 4", name)
	}
	if !wantAlloy && alloyCount != 0 {
		t.Fatalf("%s: expected zero alloy, found %d", name, alloyCount)
	}
	if w.Real && len(w.layers) > 0 {
		if w.layers[0].Floor < roadY+160 || w.layers[0].Floor > roadY+190 {
			t.Fatalf("%s: unexpected level-1 gallery floor %d", name, w.layers[0].Floor)
		}
		if w.Tier == depths && w.layers[2].Floor < roadY+500 {
			t.Fatalf("%s: unexpected level-3 gallery floor %d", name, w.layers[2].Floor)
		}
	}
}

func checkVaultGroundedEmitters(t *testing.T) {
	t.Helper()
	assertGroundedEmitters(t, buildRegion(17, roomKey{false, true, 0, "", 0}, defaultDistricts), "fast vault")
	assertGroundedEmitters(t, buildRegion(17, roomKey{true, true, depths, "", 0}, defaultDistricts), "real vault")
}

func assertBucketConsistency(t *testing.T, w World) {
	t.Helper()
	total := 0
	for key, bucket := range w.buckets {
		for a := range bucket {
			if (cell{a.x >> 5, a.y >> 5}) != key {
				t.Fatalf("cell %v in wrong bucket %v", a, key)
			}
			if w.volume[a].kind == 0 {
				t.Fatalf("stale cell %v in bucket %v", a, key)
			}
			total++
		}
	}
	if total != len(w.volume) {
		t.Fatalf("bucket count %d != volume len %d", total, len(w.volume))
	}
}

func TestFluidSpatialIndexAndHeadroom(t *testing.T) {
	if maxVolume != 48000 {
		t.Fatalf("maxVolume = %d, want 48000", maxVolume)
	}
	w := buildRegion(31, roomKey{true, false, depths, "", 0}, 8)
	if len(w.layers) > 24 {
		t.Fatalf("layers %d exceeds 24-bit Explored budget", len(w.layers))
	}
	if len(w.volume) == 0 || len(w.volume) > 20000 {
		t.Fatalf("8-district depths volume = %d, want in (0, 20000] for >=28000 headroom", len(w.volume))
	}
	assertBucketConsistency(t, w)
	for i := range 24 {
		vx := (i * 211) % max(1, w.W-viewWidth)
		vy := (i * 137) % max(1, w.H-viewHeight)
		got := w.nearbyMatter(vx, vy)
		want := bruteNearbyMatter(w, vx, vy)
		if !slices.Equal(got, want) {
			t.Fatalf("nearbyMatter(%d,%d) mismatch: got %d strips, want %d", vx, vy, len(got), len(want))
		}
	}
	testFlowLeveling(t)
}

func testFlowLeveling(t *testing.T) {
	t.Helper()
	r := lab()
	for x := 25; x <= 45; x++ {
		r.Rows[60][x] = '#'
	}
	// Spawn a 2-tile-high water column on a flat open floor.
	for x := 34; x <= 36; x++ {
		r.change(cell{x, 59}, water, 0)
		r.change(cell{x, 58}, water, 0)
	}
	for range 30 {
		r.react()
	}
	assertBucketConsistency(t, r.World)
	for x := 25; x <= 45; x++ {
		if r.substance(cell{x, 58}) != 0 {
			t.Fatalf("2-tile water column failed to level flat: cell (%d,58) still wet", x)
		}
	}
	if len(r.volume) != 6 {
		t.Fatalf("water volume not conserved during leveling: %d", len(r.volume))
	}
}

func TestStratumAwareNearestExit(t *testing.T) {
	for _, key := range []roomKey{{false, false, 0, "", 0}, {true, false, depths, "", 0}} {
		w := buildRegion(19, key, defaultDistricts)
		var deep Gate
		for _, g := range w.exits {
			if g.ID >= 100 {
				deep = g
				break
			}
		}
		if deep.ID == 0 {
			t.Fatalf("key %+v: missing deep lift", key)
		}
		surfacePilot := Point{deep.X, spawnY}
		if got := w.nearest(surfacePilot); got.ID == 0 || got.Y >= 380 {
			t.Fatalf("key %+v: surface pilot routed underground to %+v", key, got)
		}
		deepPilot := Point{deep.X + 8, deep.Y}
		if got := w.nearest(deepPilot); got.ID != deep.ID {
			t.Fatalf("key %+v: deep pilot routed to %+v, want deep lift %+v", key, got, deep)
		}
		checkDeepLiftExtraction(t, w, deep)
	}
}

func checkDeepLiftExtraction(t *testing.T, w World, deep Gate) {
	t.Helper()
	r := &Raid{World: w, Players: map[string]*Pilot{}, Ticks: 100 * hz}
	r.Drones = nil
	r.exits = slices.Clone(w.exits)
	p := operator(deep.Point)
	p.Cargo = 2
	r.Players["p"] = p
	for range stationTicks {
		r.step()
	}
	for range liftDelay + holdTicks {
		r.step()
	}
	if p.Status != "secured" {
		t.Fatalf("deep lift extraction failed: status=%s", p.Status)
	}
}
