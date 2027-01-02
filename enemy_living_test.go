// Tests for faction ecosystem rules, active-bubble gating, wide territory roaming,
// per-unit scale/variant variety, and Real Sector roaming patrol budgets.
package main

import (
	"math"
	"testing"
)

func TestFactionHostilityAndExclusions(t *testing.T) {
	if !factionsHostile(factionSyndicate, factionRemnant) || !factionsHostile(factionRemnant, factionReclaimers) {
		t.Fatal("surface factions 1..3 must be mutually hostile")
	}
	if factionsHostile(factionSyndicate, factionSyndicate) {
		t.Fatal("same faction must not be hostile")
	}
	if !factionsHostile(factionFauna, factionSyndicate) || !factionsHostile(factionSyndicate, factionFauna) {
		t.Fatal("fauna must be mutually hostile with factions 1..3")
	}
	for _, f := range []uint8{factionNone, factionNeutral, factionHub} {
		if factionsHostile(f, factionSyndicate) || factionsHostile(factionSyndicate, f) {
			t.Fatalf("faction %d must not fight faction 1", f)
		}
	}
	// Protected units never participate in NPC-vs-NPC combat.
	for _, d := range []Drone{
		{Kind: warden, Faction: factionSyndicate},
		{Kind: "walker", Faction: factionSyndicate, Elite: "Frostjaw"},
		{Kind: "sweeper", Faction: factionReclaimers, zone: "surge"},
		{Kind: outpostTurretKind, Faction: factionHub},
		{Kind: "scout", Faction: factionNone},
	} {
		if !isFactionProtected(&d) {
			t.Fatalf("expected protected NPC: %+v", d)
		}
	}
	// NPC-vs-NPC kill (source == nil) must drop zero passive wreck loot.
	r := auditLab(120, 80)
	r.Real, r.Tier = true, mines
	c := spawnDrone(Point{60, 50}, "colossus")
	c.Faction = factionSyndicate
	c.HP = 5
	r.Drones = []Drone{c}
	r.Caches, r.Ore = nil, nil
	r.damageDroneNPC(0, 30, 0, 0)
	if len(r.Drones) != 0 || len(r.Caches) != 0 || len(r.Ore) != 0 {
		t.Fatalf("NPC kill leaked passive loot: drones=%d caches=%d ore=%d", len(r.Drones), len(r.Caches), len(r.Ore))
	}
}

func TestWideTerritoryRoamingAndSafety(t *testing.T) {
	r := auditLab(320, 120)
	for x := 10; x < 310; x++ {
		r.Rows[70][x] = '#'
	}
	r.Real = true
	r.Starts = []Point{{24, 66}}
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{200, 30}
	r.Players["p"] = &p

	sc := spawnDrone(Point{160, 50}, "scout")
	sc.Faction = factionRemnant
	sc.zone = "patrol"
	sc.roamCenter = sc.Point
	sc.roamRadius = 100
	dr := spawnDrone(Point{180, 44}, "drifter")
	dr.Faction = factionNeutral
	dr.roamCenter = dr.Point
	dr.roamRadius = 130
	r.Drones = []Drone{sc, dr}

	maxScoutDrift, sawPause := 0.0, false
	for range 16 * hz {
		r.hunt()
		if d := r.Drones[0].distance(Point{160, 50}); d > maxScoutDrift {
			maxScoutDrift = d
		}
		if r.Drones[0].pauseTicks > 0 || r.Drones[1].pauseTicks > 0 {
			sawPause = true
		}
		if r.Drones[0].distance(r.Starts[0]) < spawnSafeRadius-1 {
			t.Fatalf("roaming hostile violated spawnSafeRadius: %v", r.Drones[0].Point)
		}
	}
	if maxScoutDrift < 30 {
		t.Fatalf("roaming scout stayed stuck near spawn: maxDrift=%.1f", maxScoutDrift)
	}
	if !sawPause {
		t.Fatal("roaming NPCs never paused to scan at waypoints")
	}
}

func TestActiveBubbleAndVariety(t *testing.T) {
	r := auditLab(600, 120)
	p := deploy(Input{}, Profile{})
	p.Point = Point{60, 60}
	r.Players["p"] = &p
	if !r.inActiveBubble(Point{260, 60}) || r.inActiveBubble(Point{320, 60}) {
		t.Fatal("active bubble threshold mismatch")
	}
	// Deterministic scale & variant variety must preserve fitsEnemy.
	w, ok := buildSectorWorld(17, "outer_ridge")
	if !ok {
		t.Fatal("buildSectorWorld failed")
	}
	variants := map[uint8]bool{}
	scales := map[int]bool{}
	for _, d := range w.Drones {
		if d.Kind == outpostTurretKind || isGuardian(d.Kind) || d.zone == "approach" {
			continue
		}
		variants[d.Variant] = true
		scales[int(math.Round(d.Scale*100))] = true
		if d.Kind != "digger" && !w.fitsEnemy(hullFor(&d), d.X, d.Y) {
			t.Fatalf("scale-varied %s wedged in terrain at %v (scale=%.2f)", d.Kind, d.Point, d.Scale)
		}
	}
	if len(variants) < 3 || len(scales) < 3 {
		t.Fatalf("insufficient visual/scale variety: variants=%d scales=%d", len(variants), len(scales))
	}
}

func TestSectorRoamersAndCh1Cap(t *testing.T) {
	for _, sec := range content.Sectors.Entries {
		w, ok := buildSectorWorld(19, sec.ID)
		if !ok {
			t.Fatalf("%s: buildSectorWorld failed", sec.ID)
		}
		roamers, drifters, surfHostiles := 0, 0, 0
		for _, d := range w.Drones {
			if d.zone == "patrol" || d.zone == "wander" {
				roamers++
			}
			if d.Kind == "drifter" {
				drifters++
			}
			if !d.Neutral && d.zone != "approach" && d.Y < stratum2Y {
				surfHostiles++
			}
		}
		if roamers < 4 {
			t.Fatalf("%s: expected >= 4 roaming hostiles, got %d", sec.ID, roamers)
		}
		if drifters < 2 {
			t.Fatalf("%s: expected >= 2 ambient drifters, got %d", sec.ID, drifters)
		}
		if sec.Chapter == 1 && surfHostiles > 14 {
			t.Fatalf("%s: Ch 1 surface hostiles=%d exceeds cap 14", sec.ID, surfHostiles)
		}
	}
}
