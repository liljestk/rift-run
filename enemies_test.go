// Tests for varied enemy archetypes, zoned placement, hostile projectiles and pilot gore events.
package main

import (
	"testing"
)

func TestEnemyZones(t *testing.T) {
	w := buildWorld(7, false, false, 8)
	counts := make(map[string]int)
	for _, d := range w.Drones {
		counts[d.Kind]++
		for _, start := range w.Starts {
			if d.distance(start) < spawnSafeRadius-1 {
				t.Fatalf("enemy %s spawned inside safe zone at %v near %v", d.Kind, d.Point, start)
			}
		}
	}
	for _, kind := range []string{"mite", "scout", "striker", "sentry", "walker", "leaper", "digger", "turret", "sniper", "colossus", "drifter"} {
		if counts[kind] == 0 {
			t.Fatalf("missing enemy archetype %q in frontier world: %v", kind, counts)
		}
	}
	if !(specFor("mite").Radius < specFor("walker").Radius && specFor("walker").Radius < specFor("colossus").Radius) {
		t.Fatal("expected enemy hitbox sizes to scale from mite to walker to colossus")
	}
	if !(specFor("mite").SightRange < specFor("walker").SightRange && specFor("walker").SightRange < specFor("sniper").SightRange) {
		t.Fatal("expected sight ranges to vary from short-range mite to long-range sniper")
	}
}

func TestWalkerAndTurretShoot(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	for y := 40; y < 55; y++ {
		for x := 40; x < 90; x++ {
			r.Rows[y][x] = '.'
		}
	}
	for x := 40; x < 90; x++ {
		r.Rows[55][x] = '#'
	}
	p := &Pilot{Point: Point{65, 54}, Status: "live", HP: 100}
	r.Players["1"] = p
	r.Drones = append(r.Drones, spawnDrone(Point{50, 54}, "walker"), spawnDrone(Point{78, 54.2}, "turret"))
	for range 45 {
		r.step()
	}
	if p.HP >= 100 {
		t.Fatalf("expected walker or turret hostile shot to damage pilot, HP=%d", p.HP)
	}
	r.Rows[55][78] = '.'
	r.step()
	for _, d := range r.Drones {
		if d.Kind == "turret" {
			t.Fatal("undermined turret should detach and break")
		}
	}
}

func TestLeaperAndDigger(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	for y := 40; y < 55; y++ {
		for x := 40; x < 90; x++ {
			r.Rows[y][x] = '.'
		}
	}
	for x := 40; x < 90; x++ {
		r.Rows[55][x] = '#'
	}
	r.Rows[54][60] = '#'
	r.Rows[53][60] = '#'
	p := &Pilot{Point: Point{64, 54}, Status: "live", HP: 100}
	r.Players["1"] = p
	leaper := spawnDrone(Point{52, 54}, "leaper")
	digger := spawnDrone(Point{59, 54}, "digger")
	r.Drones = append(r.Drones, leaper, digger)
	leaped := false
	for range 20 {
		r.step()
		if len(r.Drones) > 0 && r.Drones[0].VY < -0.5 {
			leaped = true
		}
	}
	if !leaped {
		t.Fatal("expected leaper to launch upward")
	}
	if r.Rows[54][60] == '#' {
		t.Fatal("expected digger to burrow through rock wall")
	}
}

func TestGoreEventsAndEvade(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	p := &Pilot{Point: Point{20, 20}, Status: "live", HP: 30}
	r.Players["1"] = p
	p.Evade = 2
	r.spawnHostileShot(Point{18, 20}, 0, 2, 15, "turret")
	r.step()
	if p.HP != 30 {
		t.Fatalf("evading pilot should dodge hostile shot, HP=%d", p.HP)
	}
	r.inflict(p, 10, 1, 0, "walker bot", "", 0)
	if len(r.gore) != 1 || r.gore[0].Fatal {
		t.Fatalf("expected single non-fatal gore event, got %+v", r.gore)
	}
	r.inflict(p, 25, 1, 0, "walker bot", "", 0)
	if p.Status != "spectating" || len(r.gore) != 2 || !r.gore[1].Fatal {
		t.Fatalf("expected fatal gore event on kill, status=%s gore=%+v", p.Status, r.gore)
	}
	for range goreTTL + 2 {
		r.stepGore()
	}
	if len(r.gore) != 0 {
		t.Fatalf("expected gore events to expire, remaining=%d", len(r.gore))
	}
}

func TestEnemyIntelAndArchetypes(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	for y := 35; y < 56; y++ {
		for x := 30; x < 120; x++ {
			r.Rows[y][x] = '.'
		}
	}
	for x := 30; x < 120; x++ {
		r.Rows[56][x] = '#'
	}
	p := &Pilot{Point: Point{95, 55}, Status: "live", HP: 100}
	p.vx = 0.5
	r.Players["1"] = p
	lead := leadPoint(Point{45, 55}, p, 2.0, 0.8)
	if lead.X <= p.X {
		t.Fatalf("expected leadPoint to predict ahead of moving pilot, got %v vs %v", lead, p.Point)
	}
	sniper := spawnDrone(Point{45, 55}, "sniper")
	colossus := spawnDrone(Point{60, 55}, "colossus")
	drifter := spawnDrone(Point{88, 50}, "drifter")
	r.Drones = append(r.Drones, sniper, colossus, drifter)
	sawSniper, sawMortar := false, false
	for range 85 {
		r.step()
		for _, s := range r.shots {
			if s.Hostile && s.Style == "sniper" {
				sawSniper = true
			}
			if s.Hostile && s.Style == "mortar" {
				sawMortar = true
			}
		}
	}
	if !sawSniper || !sawMortar {
		t.Fatalf("expected sniper (%v) and colossus mortar (%v) hostile shots", sawSniper, sawMortar)
	}
	r.Drones = []Drone{spawnDrone(Point{50, 50}, "drifter")}
	oreBefore := len(r.Ore)
	r.damageDrone(0, 100, p)
	if len(r.Ore) <= oreBefore || p.Kills != 0 {
		t.Fatalf("drifter should drop ore without counting as hostile kill: ore=%d->%d kills=%d", oreBefore, len(r.Ore), p.Kills)
	}
}

func TestSquadCalloutAndGapJump(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	r.Gates = nil
	for y := 40; y < 56; y++ {
		for x := 35; x < 85; x++ {
			r.Rows[y][x] = '.'
		}
	}
	for x := 35; x < 85; x++ {
		r.Rows[56][x] = '#'
	}
	for y := 56; y < 60; y++ {
		r.Rows[y][53] = '.'
		r.Rows[y][54] = '.'
	}
	p := &Pilot{Point: Point{74, 55}, Status: "live", HP: 100}
	r.Players["1"] = p
	walker := spawnDrone(Point{50, 55}, "walker")
	ally := spawnDrone(Point{42, 48}, "scout")
	r.Drones = append(r.Drones, walker, ally)
	r.alertNearby(Point{50, 55}, p.Point, 30)
	if r.Drones[1].memory == 0 {
		t.Fatal("expected nearby scout ally to receive squad alert memory")
	}
	jumped := false
	for range 30 {
		r.step()
		if len(r.Drones) > 0 && r.Drones[0].VY < -0.4 {
			jumped = true
			break
		}
	}
	if !jumped {
		t.Fatalf("expected walker to jump across 2-tile floor gap: drones=%+v", r.Drones)
	}
}

func TestEnemyEnvironmentInteractions(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	r.Gates = nil
	r.Ore = nil
	r.Caches = nil
	for y := 38; y < 56; y++ {
		for x := 35; x < 90; x++ {
			r.Rows[y][x] = '.'
		}
	}
	for x := 35; x < 90; x++ {
		r.Rows[56][x] = '#'
	}
	r.Ore = append(r.Ore, Point{60, 55})
	drifter := spawnDrone(Point{60, 51}, "drifter")
	scout := spawnDrone(Point{48, 48}, "scout")
	r.Drones = append(r.Drones, drifter, scout)
	for range 8 {
		r.step()
	}
	if r.Drones[0].State != "scan" {
		t.Fatalf("expected drifter hovering over ore to enter scan state, got %q", r.Drones[0].State)
	}
	r.blasts = append(r.blasts, Blast{Point: Point{56, 52}, Radius: 5, ID: 999, Age: 1})
	r.reactToBlasts()
	if r.Drones[1].memory == 0 {
		t.Fatal("expected nearby hostile scout to investigate loud explosion")
	}
	if r.Drones[0].provoked == 0 {
		t.Fatal("expected nearby neutral drifter to be startled by explosion")
	}
	r.Rows[55][70] = '#'
	r.Rows[54][70] = '#'
	r.Drones = []Drone{spawnDrone(Point{66.5, 55}, "colossus")}
	r.Drones[0].Facing = 1
	for range 25 {
		r.colossusCrushEnv(&r.Drones[0], 1)
		r.Ticks--
	}
	if r.Rows[55][70] == '#' {
		t.Fatal("expected colossus to breach thin 1-tile wall blocking its path")
	}
}
