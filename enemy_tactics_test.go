// Tests for Tier 0/1/2 tactical AI: hazard avoidance, safe ledge drop-down,
// sniper patrol/relocation, crossfire flanking, velocity search, and NPC-vs-NPC combat.
package main

import (
	"math"
	"testing"
)

func TestHazardAvoidanceAndLedgeDrop(t *testing.T) {
	r := auditLab(160, 100)
	r.matterField = newMatter()
	for x := 10; x < 150; x++ {
		r.Rows[60][x] = '#'
	}
	for x := 52; x <= 58; x++ {
		r.seedFluid(cell{x, 59}, lava)
	}
	w := spawnDrone(Point{48, 57}, "walker")
	w.Grounded = true
	w.Facing = 1
	r.Drones = []Drone{w}
	if !r.hazardAhead(&r.Drones[0], 1) {
		t.Fatal("walker failed to detect lava directly ahead")
	}
	// Ledge drop-down: ledge at y=50 ending at x=60 with safe floor at y=56.
	r2 := auditLab(160, 100)
	r2.matterField = newMatter()
	for x := 10; x <= 60; x++ {
		r2.Rows[50][x] = '#'
	}
	for x := 10; x < 140; x++ {
		r2.Rows[56][x] = '#'
	}
	w2 := spawnDrone(Point{59.2, 47.2}, "walker")
	w2.Grounded = true
	w2.Facing = 1
	if !r2.canDropLedge(&w2, 1) {
		t.Fatal("walker refused safe 6-tile ledge drop")
	}
	// Filling the lower landing with lava must block the ledge drop.
	for x := 60; x <= 66; x++ {
		r2.seedFluid(cell{x, 55}, lava)
	}
	if r2.canDropLedge(&w2, 1) {
		t.Fatal("walker dropped off ledge straight into lava")
	}
}

func TestSniperPatrolHighGroundAndRelocate(t *testing.T) {
	r := auditLab(200, 100)
	for x := 10; x < 190; x++ {
		r.Rows[60][x] = '#'
	}
	sn := spawnDrone(Point{80, 57}, "sniper")
	sn.Grounded = true
	sn.roamCenter = sn.Point
	sn.roamRadius = 40
	r.Drones = []Drone{sn}
	startX := sn.X
	moved := false
	for range 3 * hz {
		r.sniperStep(&r.Drones[0], nil, 0)
		if math.Abs(r.Drones[0].X-startX) > 2.5 {
			moved = true
			break
		}
	}
	if !moved {
		t.Fatalf("idle sniper remained frozen at x=%.1f", r.Drones[0].X)
	}
	// Firing triggers relocateCool so the sniper repositions instead of camping one pixel.
	p := deploy(Input{}, Profile{})
	p.Point = Point{118, 57}
	r.Players["p"] = &p
	r.Drones[0].cool = 1
	r.Drones[0].relocateCool = 0
	r.sniperStep(&r.Drones[0], &p, r.Drones[0].distance(p.Point))
	if r.Drones[0].relocateCool <= 0 {
		t.Fatal("sniper did not trigger post-shot relocation cooldown")
	}
}

func TestCrossfireFlankingAndActiveSearch(t *testing.T) {
	r := auditLab(200, 100)
	a := spawnDrone(Point{60, 50}, "walker")
	a.ID, a.Faction = 1, factionRemnant
	b := spawnDrone(Point{72, 50}, "striker")
	b.ID, b.Faction, b.intelTier = 2, factionRemnant, intelTactical
	r.Drones = []Drone{a, b}
	target := Point{80, 50}
	// Ally a is to the left (-1) of target; flanker b should choose right (+1) for crossfire.
	if side := r.flankSideFor(&r.Drones[1], target); side <= 0 {
		t.Fatalf("expected right-side crossfire flank (+1), got %.1f", side)
	}
	// Active search extrapolates past lastSeen along target velocity.
	b.lastSeen = Point{80, 50}
	b.lastVel = Point{0.8, 0}
	b.memory = 60
	goal := r.searchGoal(&b)
	if goal.X <= 82 {
		t.Fatalf("active search did not project along target velocity: goal=%v", goal)
	}
}

func TestNPCvsNPCCombatDamageScale(t *testing.T) {
	r := auditLab(200, 100)
	for x := 10; x < 190; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{90, 20}
	r.Players["p"] = &p

	a := spawnDrone(Point{70, 57}, "walker")
	a.ID, a.Faction, a.Grounded = 1, factionSyndicate, true
	b := spawnDrone(Point{88, 57}, "walker")
	b.ID, b.Faction, b.Grounded = 2, factionReclaimers, true
	r.Drones = []Drone{a, b}

	for range 4 * hz {
		r.hunt()
		r.advanceShots()
		if len(r.Drones) < 2 || r.Drones[0].HP < r.Drones[0].MaxHP || r.Drones[1].HP < r.Drones[1].MaxHP {
			break
		}
	}
	if len(r.Drones) == 2 && r.Drones[0].HP == r.Drones[0].MaxHP && r.Drones[1].HP == r.Drones[1].MaxHP {
		t.Fatalf("rival faction walkers did not fight inside active bubble: a=%d b=%d", r.Drones[0].HP, r.Drones[1].HP)
	}
	// Verify 0.65x NPC-vs-NPC damage scaling on the first landed hit (9 * 0.65 = 6 instead of 9).
	if len(r.Drones) == 2 {
		lost := (r.Drones[0].MaxHP - r.Drones[0].HP) + (r.Drones[1].MaxHP - r.Drones[1].HP)
		if lost != 6 && lost != 12 {
			t.Fatalf("expected 0.65x scaled walker shot damage (6 or 12), got total lost=%d", lost)
		}
	}
}
