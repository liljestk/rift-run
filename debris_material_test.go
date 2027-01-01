// Verify authoritative material tagging for craters, collapses, enemy wrecks, gates and barrels.
package main

import (
	"bytes"
	"testing"
)

func emptyRig() *Raid {
	r := &Raid{World: World{W: 80, H: 80, anchors: map[cell]bool{{40, 75}: true}}}
	for range r.H {
		r.Rows = append(r.Rows, bytes.Repeat([]byte("."), r.W))
	}
	return r
}

func fillBlock(r *Raid, x0, y0, x1, y1 int, m byte) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			r.Rows[y][x] = m
		}
	}
}

func blastShot(at Point, radius int) *Shot {
	gear := 0
	for i, t := range tools {
		if t.Blast == radius && t.Kind == "rocket" {
			gear = i
			break
		}
	}
	if gear == 0 {
		for i, t := range tools {
			if t.Blast >= radius {
				gear = i
				break
			}
		}
	}
	return &Shot{Point: at, Gear: gear, ID: 77}
}

func assertAllChunkKind(t *testing.T, chunks []Chunk, want string) {
	t.Helper()
	if len(chunks) == 0 {
		t.Fatalf("expected ejected %q chunks, got none", want)
	}
	for _, c := range chunks {
		if c.Kind != want {
			t.Fatalf("expected chunk kind %q, got %q", want, c.Kind)
		}
	}
}

func assertHasBlastMaterial(t *testing.T, blasts []Blast, want string) Blast {
	t.Helper()
	for _, b := range blasts {
		if b.Material == want {
			return b
		}
	}
	t.Fatalf("expected blast with Material=%q, got %+v", want, blasts)
	return Blast{}
}

func TestBlastMaterialClassification(t *testing.T) {
	cases := []struct {
		name string
		cell byte
		want string
	}{
		{"snow", 's', "snow"},
		{"sand", 'a', "sand"},
		{"brick", 'b', "brick"},
		{"rock", '#', "rock"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := emptyRig()
			fillBlock(r, 30, 40, 50, 55, tc.cell)
			s := blastShot(Point{40, 45}, 5)
			r.detonate(s)
			assertHasBlastMaterial(t, r.blasts, tc.want)
			assertAllChunkKind(t, r.rubble, tc.want)
		})
	}
	t.Run("ice", func(t *testing.T) {
		r := emptyRig()
		r.matterField = newMatter()
		for y := 40; y <= 50; y++ {
			for x := 34; x <= 46; x++ {
				r.change(cell{x, y}, frost, 120)
			}
		}
		s := blastShot(Point{40, 45}, 5)
		r.detonate(s)
		assertHasBlastMaterial(t, r.blasts, "ice")
		assertAllChunkKind(t, r.rubble, "ice")
	})
	t.Run("dominant_tally", func(t *testing.T) {
		if got := dominantBlastMaterial(materialTally{snow: 9, rock: 3}); got != "snow" {
			t.Fatalf("expected snow, got %q", got)
		}
		if got := dominantBlastMaterial(materialTally{sand: 7, brick: 4}); got != "sand" {
			t.Fatalf("expected sand, got %q", got)
		}
		if got := dominantBlastMaterial(materialTally{brick: 6}); got != "brick" {
			t.Fatalf("expected brick, got %q", got)
		}
		if got := dominantBlastMaterial(materialTally{ice: 8, snow: 2}); got != "ice" {
			t.Fatalf("expected ice, got %q", got)
		}
	})
}

func TestBreakTreesAndSiteCollapseMaterials(t *testing.T) {
	r := rig()
	r.pines = map[int][]Pine{14: {{Point{14.5, 60}, 9}}}
	r.breakTrees(Point{14.5, 53}, 5)
	b := assertHasBlastMaterial(t, r.blasts, "wood")
	if b.Radius < 1 || b.Radius > 3 {
		t.Fatalf("expected small wood blast radius 1..3, got %d", b.Radius)
	}
	assertAllChunkKind(t, r.rubble, "wood")

	shelter := rig()
	shelter.build(40, 60, false)
	for i := 25; i <= 55; i++ {
		shelter.Rows[60][i] = 'b'
	}
	shelter.demolishBy(Point{40, 50}, 6, nil)
	assertHasBlastMaterial(t, shelter.blasts, "wood")

	base := rig()
	base.build(40, 60, true)
	for i := 14; i <= 66; i++ {
		base.Rows[60][i] = 'b'
	}
	base.demolishBy(Point{40, 48}, 10, nil)
	assertHasBlastMaterial(t, base.blasts, "brick")
}

func TestEnemyWreckDebris(t *testing.T) {
	cases := []struct {
		kind             string
		minRad, maxRad   int
		minBody, maxBody int
	}{
		{"mite", 2, 2, 2, 2},
		{"sentry", 2, 4, 2, 4},
		{"colossus", 4, 6, 4, 6},
		{leviathan, 6, 6, 6, 6},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			r := rig()
			r.Drones = []Drone{spawnDrone(Point{40, 52}, tc.kind)}
			if !r.damageDroneDirect(0, 9999, 0, 0, nil, false, true) {
				t.Fatalf("%s survived fatal damage", tc.kind)
			}
			b := assertHasBlastMaterial(t, r.blasts, "metal")
			if b.Radius < tc.minRad || b.Radius > tc.maxRad {
				t.Fatalf("%s metal blast radius=%d, want %d..%d", tc.kind, b.Radius, tc.minRad, tc.maxRad)
			}
			if len(r.rubble) < tc.minBody || len(r.rubble) > tc.maxBody {
				t.Fatalf("%s wreck chunks=%d, want %d..%d", tc.kind, len(r.rubble), tc.minBody, tc.maxBody)
			}
			for _, c := range r.rubble {
				if c.Kind != "scrap" && c.Kind != "panel" {
					t.Fatalf("%s unexpected wreck chunk kind %q", tc.kind, c.Kind)
				}
			}
		})
	}
}

func TestGateAndChunkImpactMaterials(t *testing.T) {
	r := rig()
	r.Gates = []Gate{newGate(40, 20, 1), newGate(20, 56, 2)}
	for range 55 {
		r.updateGates()
	}
	assertHasBlastMaterial(t, r.blasts, "brick")

	r.blasts = nil
	r.rubble = nil
	r.destroyGate(0)
	assertHasBlastMaterial(t, r.blasts, "metal")
	hasScrap := false
	for _, c := range r.rubble {
		if c.Kind == "scrap" {
			hasScrap = true
		}
	}
	if !hasScrap {
		t.Fatalf("gate destruction did not emit scrap chunks: %+v", r.rubble)
	}

	for _, kind := range []string{"brick", "scrap"} {
		t.Run("heavy_"+kind, func(t *testing.T) {
			cr := rig()
			cr.fragment(Point{40, 42}, Point{0, .8}, kind, 2.4)
			shattered := false
			for range 30 {
				cr.debris()
				if len(cr.rubble) >= 2 && cr.rubble[0].Size < 2 {
					shattered = true
					break
				}
			}
			if !shattered {
				t.Fatalf("heavy %s chunk did not shatter on impact", kind)
			}
			assertHasBlastMaterial(t, cr.blasts, kind)
		})
	}
}

func TestBarrelBlastMaterials(t *testing.T) {
	if barrelBlastMaterial(water) != "barrel_water" ||
		barrelBlastMaterial(frost) != "barrel_frost" ||
		barrelBlastMaterial(flame) != "barrel_fire" ||
		barrelBlastMaterial(gust) != "barrel_gust" {
		t.Fatal("unexpected barrel blast material mapping")
	}
	r := rig()
	hookBlastMaterial(r, Point{40, 54}, 3, barrelBlastMaterial(flame), nil)
	assertHasBlastMaterial(t, r.blasts, "barrel_fire")
	if len(r.rubble) < 2 || len(r.rubble) > 3 {
		t.Fatalf("expected 2..3 barrel scrap chunks, got %d", len(r.rubble))
	}
	assertAllChunkKind(t, r.rubble, "scrap")

	air := emptyRig()
	air.detonate(blastShot(Point{40, 20}, 5))
	if len(air.blasts) != 1 || air.blasts[0].Material != "" || len(air.rubble) != 0 {
		t.Fatalf("airburst stamped terrain material or ejected chunks: blasts=%+v rubble=%+v", air.blasts, air.rubble)
	}
}
