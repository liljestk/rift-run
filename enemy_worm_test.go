// Tests for colossal vibration-sensing Dune wyrm: acoustic counterplay, permanent H4 basalt carving,
// protected zone avoidance, multi-segment hit & single-splash dedup, and apex rewards.
package main

import (
	"math"
	"testing"
)

func TestWyrmVibrationSensingAndQuietCounterplay(t *testing.T) {
	r := auditLab(240, 1000)
	r.Real = true
	for y := 350; y < 960; y++ {
		for x := 8; x < 232; x++ {
			r.Rows[y][x] = '#'
		}
	}
	// Carve a cavern chamber with masonry floor on one side and rock floor on the other.
	r.clearBox(60, 180, 620, 645)
	for x := 60; x <= 115; x++ {
		r.Rows[646][x] = 'b'
	}

	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{90, 644}
	p.Grounded = true
	p.vx = 0.45 // quiet walking speed on masonry
	r.Players["p"] = &p

	// Quiet walking on masonry emits zero vibrations.
	r.emitPilotStepVibration(&p)
	if len(r.vibrations) != 0 {
		t.Fatalf("quiet walking on masonry emitted %d vibrations, want 0", len(r.vibrations))
	}

	// Quiet walking on rock also emits zero vibrations.
	p.Point = Point{140, 644}
	r.emitPilotStepVibration(&p)
	if len(r.vibrations) != 0 {
		t.Fatalf("quiet walking on rock emitted %d vibrations, want 0", len(r.vibrations))
	}

	// Sprinting/boosting on rock emits vibration!
	p.vx = 1.1
	p.input.Boost = true
	r.emitPilotStepVibration(&p)
	if len(r.vibrations) == 0 {
		t.Fatal("sprinting/boosting on rock did not emit vibration")
	}

	// Wyrm reacts to vibration and steers toward the vibration point.
	w := spawnDrone(Point{100, 690}, "wyrm")
	w.ID, w.Faction = 1, factionFauna
	r.Drones = []Drone{w}
	startDist := r.Drones[0].distance(p.Point)
	for range 45 {
		r.wyrmStep(&r.Drones[0], &p, r.Drones[0].distance(p.Point))
	}
	if len(r.Drones[0].Segments) != 12 {
		t.Fatalf("expected 12 wyrm segments, got %d", len(r.Drones[0].Segments))
	}
	if r.Drones[0].distance(p.Point) >= startDist {
		t.Fatalf("wyrm did not steer toward vibration source: start=%.1f end=%.1f", startDist, r.Drones[0].distance(p.Point))
	}
}

func TestWyrmTunnelCarvingAndProtections(t *testing.T) {
	r := auditLab(240, 1000)
	r.Real = true
	for y := 350; y < 980; y++ {
		for x := 6; x < 234; x++ {
			r.Rows[y][x] = '#'
		}
	}
	// Place Stratum 4 H4 basalt (Y >= 880) AND a protected 'v' Vault Alloy wall right in the wyrm's path.
	for y := 910; y <= 930; y++ {
		for x := 128; x <= 142; x++ {
			r.Rows[y][x] = vaultAlloy
		}
	}
	// Place a protected spawn pad & fort anchor as well.
	r.Starts = []Point{{60, 920}}
	r.Sites = []Site{{Point: Point{180, 920}, Span: 12, Height: 12, Tier: 3}}

	// Verify players are still blocked from breaking H4 basalt at (100, 920) with Mk I cutter.
	if broken, bounced, _ := r.hitCell(100, 920, 1, false); broken || !bounced {
		t.Fatalf("player Mk I cutter broke H4 basalt: broken=%v bounced=%v", broken, bounced)
	}

	// Wyrm carves permanent 3-tile tunnel through Stratum 4 H4 basalt (# at Y >= 880).
	w := spawnDrone(Point{96, 920}, "wyrm")
	w.ID, w.Faction, w.Angle = 1, factionFauna, 0
	r.Drones = []Drone{w}
	r.emitVibration(Point{150, 920}, 3)
	for range 120 {
		r.wyrmStep(&r.Drones[0], nil, 0)
	}
	// At least several H4 basalt cells along the tunnel path must now be carved '.'
	carved := 0
	for x := 96; x < 126; x++ {
		if r.Rows[920][x] == '.' {
			carved++
		}
	}
	if carved < 8 {
		t.Fatalf("wyrm failed to carve permanent tunnel through Stratum 4 H4 basalt (carved=%d)", carved)
	}
	// Vault Alloy ('v') cells must remain 100% intact!
	for y := 910; y <= 930; y++ {
		for x := 128; x <= 142; x++ {
			if r.Rows[y][x] != vaultAlloy {
				t.Fatalf("wyrm illegally carved protected Vault Alloy cell at (%d,%d)", x, y)
			}
		}
	}
	// Spawn pad protection: wyrm carving directly near spawn (< 20 tiles) must refuse to carve.
	r.carveWyrmTunnel(Point{65, 920})
	if r.Rows[920][65] == '.' {
		t.Fatal("wyrm carved inside protected spawn radius (< 20 tiles)")
	}
}

func TestWyrmMultiSegmentHitBlastDedupAndRewards(t *testing.T) {
	r := auditLab(240, 1000)
	r.Real, r.Tier = true, depths
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{90, 620}
	r.Players["p"] = &p

	w := spawnDrone(Point{110, 620}, "wyrm")
	w.ID, w.Faction, w.State = 1, factionFauna, "patrol"
	initWyrmSegments(&w)
	r.Drones = []Drone{w}

	// Shooting a tail segment (far from head) hits the wyrm!
	tail := r.Drones[0].Segments[9]
	if tail.distance(r.Drones[0].Point) < 10 {
		t.Fatalf("expected wyrm tail far from head, got head=%v tail=%v", r.Drones[0].Point, tail)
	}
	hpBefore := r.Drones[0].HP
	if !r.strike(&p, tail, handgunID) {
		t.Fatal("handgun shot on wyrm tail segment missed")
	}
	bodyDmg := hpBefore - r.Drones[0].HP
	if bodyDmg <= 0 {
		t.Fatalf("body segment hit dealt no damage: %d", bodyDmg)
	}

	// Open-jaw breach head weak point deals 1.5x damage (and bypasses armor).
	r.Drones[0].State = "breach"
	hpBefore = r.Drones[0].HP
	r.strike(&p, r.Drones[0].Point, handgunID)
	headDmg := hpBefore - r.Drones[0].HP
	if headDmg <= bodyDmg {
		t.Fatalf("expected open-jaw head weak point (%d) to exceed armored body hit (%d)", headDmg, bodyDmg)
	}

	// Single blast overlapping multiple segments damages wyrm exactly ONCE.
	r.Drones[0].State = "patrol"
	hpBefore = r.Drones[0].HP
	mid := r.Drones[0].Segments[3]
	s := &Shot{Point: mid, Gear: 2, owner: &p, damage: 30}
	r.splashDrones(s, 10, tools[2])
	blastDmg := hpBefore - r.Drones[0].HP
	if blastDmg <= 0 || blastDmg > 35 {
		t.Fatalf("blast overlapping multiple segments should hit once (<= 35), got %d", blastDmg)
	}

	// Pilot kill drops 6 amber + alloy cache and credits WyrmKills apex XP (+30).
	r.Caches, r.Ore = nil, nil
	r.Drones[0].HP = 5
	r.damageDroneDirect(0, 50, 0, 0, &p, true, true)
	if len(r.Drones) != 0 || len(r.Ore) != 6 || len(r.Caches) != 1 || p.record.WyrmKills != 1 {
		t.Fatalf("wyrm pilot kill rewards mismatch: drones=%d ore=%d caches=%d wyrmKills=%d",
			len(r.Drones), len(r.Ore), len(r.Caches), p.record.WyrmKills)
	}
	rep := RunReport{Real: true, Outcome: "extracted", Kills: 1, fieldRecord: fieldRecord{WyrmKills: 1}}
	xp := rep.rankXP(false, false)
	if math.Abs(float64(rep.Breakdown.Field-30)) > 1 {
		t.Fatalf("expected +30 apex XP in Field breakdown for wyrm kill, got %+v (total=%d)", rep.Breakdown, xp)
	}
}
