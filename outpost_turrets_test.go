// Tests for Outpost Turret specs, safe-hub spawning, and Standing Friend-or-Foe targeting.
package main

import "testing"

func TestOutpostTurret(t *testing.T) {
	t.Run("SpecAndPlacement", testOutpostTurretSpecAndPlacement)
	t.Run("FriendOrFoeAndLOS", testOutpostTurretTargeting)
	t.Run("PeacefulProvokeAndModes", testOutpostTurretPeacefulAndModes)
}

func checkOutpostTurretSpec(t *testing.T) {
	t.Helper()
	idxStalker, idxTurret := -1, -1
	for i, e := range content.Enemies.Entries {
		if e.ID == "stalker" {
			idxStalker = i
		}
		if e.ID == "outpost_turret" {
			idxTurret = i
		}
	}
	if idxStalker < 0 || idxTurret != idxStalker+1 {
		t.Fatalf("outpost_turret must follow stalker: stalker=%d turret=%d", idxStalker, idxTurret)
	}
	want := enemySpec{
		HP: 140, Radius: 1.3, Scale: 1.15, Mass: 2.0,
		SightRange: 38, AttackRange: 34, MinRange: 0,
		Speed: 0, Accel: 0, LeadFactor: 0.75, MemoryTicks: 120, AlertRadius: 28,
	}
	if got := specFor("outpost_turret"); got != want {
		t.Fatalf("unexpected outpost_turret spec: got=%+v want=%+v", got, want)
	}
	if isGuardian("outpost_turret") {
		t.Fatal("outpost_turret must not be a guardian")
	}
}

func checkSectorOutpostTurrets(t *testing.T, sec sectorDef) {
	t.Helper()
	w, ok := buildSectorWorld(3, sec.ID)
	if !ok {
		t.Fatalf("%s build failed", sec.ID)
	}
	count := 0
	for i := range w.Drones {
		d := &w.Drones[i]
		if d.Kind != "outpost_turret" {
			continue
		}
		count++
		if d.zone != "outpost" || d.Neutral || !w.solid(d.X, d.Y+hullFor(d).sole+contactEpsilon) {
			t.Fatalf("%s bad outpost turret: %+v", sec.ID, *d)
		}
		for _, st := range w.Starts {
			if d.distance(st) < spawnSafeRadius {
				t.Fatalf("%s outpost turret too close to start %v: %v", sec.ID, st, d.Point)
			}
		}
	}
	if count < 2 || count > 3 {
		t.Fatalf("%s outpost turrets=%d want 2..3", sec.ID, count)
	}
}

func testOutpostTurretSpecAndPlacement(t *testing.T) {
	checkOutpostTurretSpec(t)
	for _, sec := range content.Sectors.Entries {
		checkSectorOutpostTurrets(t, sec)
	}
}

func outpostArena() (*Raid, Drone) {
	r := standingTestRaid(true, false)
	r.SectorID = "outer_ridge"
	for x := 0; x < r.W; x++ {
		r.Rows[40][x] = '#'
	}
	d := spawnDrone(Point{50, 39}, "outpost_turret")
	d.zone = "outpost"
	r.placeEnemy(&d)
	r.Drones = []Drone{d}
	return r, d
}

func testOutpostTurretTargeting(t *testing.T) {
	r, d := outpostArena()
	pTrust, pNeut, pSusp := standingTestProfile(50, 0), standingTestProfile(0, 0), standingTestProfile(-20, 0)
	pRen, pMark := standingTestProfile(-50, 0), standingTestProfile(-90, 0)
	trust := standingTestPilot(&pTrust, Point{56, 39})
	neut := standingTestPilot(&pNeut, Point{58, 39})
	susp := standingTestPilot(&pSusp, Point{60, 39})
	r.Players["t"], r.Players["n"], r.Players["s"] = trust, neut, susp
	if got := hookTurretTarget(r, &d); got != nil {
		t.Fatalf("turret targeted peaceful pilot: %+v", got.Point)
	}
	r.hunt()
	if len(r.shots) != 0 {
		t.Fatalf("turret fired on peaceful pilots: shots=%d", len(r.shots))
	}

	mark := standingTestPilot(&pMark, Point{62, 39})
	ren := standingTestPilot(&pRen, Point{66, 39})
	r.Players["m"], r.Players["r"] = mark, ren
	if got := hookTurretTarget(r, &d); got != mark {
		t.Fatalf("expected nearest marked outlaw, got %v", got)
	}
	mark.pilotM4.downedTicks = 100
	if got := hookTurretTarget(r, &d); got != ren {
		t.Fatalf("expected downed outlaw skipped in favor of renegade, got %v", got)
	}
	checkOutpostWallAndDefense(t, r, d, trust, neut)
}

func checkOutpostWallAndDefense(t *testing.T, r *Raid, d Drone, trust, neut *Pilot) {
	t.Helper()
	for y := 35; y <= 40; y++ {
		r.Rows[y][55] = '#'
	}
	if got := hookTurretTarget(r, &d); got != nil {
		t.Fatalf("turret ignored wall blocking LOS: %v", got)
	}
	for y := 35; y <= 39; y++ {
		r.Rows[y][55] = '.'
	}
	delete(r.Players, "m")
	delete(r.Players, "r")

	r.inflict(trust, 10, 0, 0, "pilot", "n", 0)
	if got := hookTurretTarget(r, &d); got != neut {
		t.Fatalf("turret failed to defend Trusted pilot at dist=%.1f", d.distance(trust.Point))
	}
	trust.Point = Point{d.X + 46, 39}
	if got := hookTurretTarget(r, &d); got != nil {
		t.Fatalf("turret defended Trusted pilot beyond 44 tiles: dist=%.1f", d.distance(trust.Point))
	}
	r.inflict(neut, 10, 0, 0, "pilot", "s", 0)
	if got := hookTurretTarget(r, &d); got != nil {
		t.Fatalf("turret defended non-Trusted Neutral pilot: %v", got)
	}
}

func testOutpostTurretPeacefulAndModes(t *testing.T) {
	r, _ := outpostArena()
	r.Drones = append(r.Drones, spawnDrone(Point{42, 36}, "scout"))
	pNeut := standingTestProfile(0, 0)
	neut := standingTestPilot(&pNeut, Point{56, 39})
	r.Players["n"] = neut
	r.damageDrone(0, 5, neut)
	if r.Drones[0].memory != 0 || r.Drones[0].retaliation != 0 || r.Drones[1].memory != 0 {
		t.Fatalf("hitting outpost turret tracked peaceful pilot or alerted ally: turret=%+v ally=%+v",
			r.Drones[0], r.Drones[1])
	}
	r.Drones = r.Drones[:1]
	for range 40 {
		r.hunt()
	}
	if r.Drones[0].attacker != nil || r.Drones[0].memory != 0 || r.Drones[0].State != "patrol" || len(r.shots) != 0 {
		t.Fatalf("turret retaliated or searched peaceful pilot: turret=%+v shots=%d", r.Drones[0], len(r.shots))
	}
	pMark := standingTestProfile(-95, 0)
	r.Players["m"] = standingTestPilot(&pMark, Point{56, 39})
	r.Compact = true
	if got := hookTurretTarget(r, &r.Drones[0]); got != nil {
		t.Fatalf("vault run turret targeted pilot: %v", got)
	}
	r.Compact, r.Real = false, false
	if got := hookTurretTarget(r, &r.Drones[0]); got != nil {
		t.Fatalf("fast raid turret targeted pilot: %v", got)
	}
	checkOutpostTurretNoRewards(t, r, neut)
}

func checkOutpostTurretNoRewards(t *testing.T, r *Raid, neut *Pilot) {
	t.Helper()
	r.Real, r.Tier = true, mines
	r.Caches, r.Ore = nil, nil
	neut.Kills, neut.Progress, neut.Dash, neut.HP, neut.Gear = 0, 0, 15, 60, 0
	r.damageDrone(0, 500, neut)
	if len(r.Caches) != 0 || len(r.Ore) != 0 || neut.Kills != 0 || neut.Progress != 0 || neut.Dash != 15 || neut.HP != 60 {
		t.Fatalf("outpost turret granted kill rewards at Mines tier: caches=%+v ore=%d kills=%d prog=%d dash=%d hp=%d",
			r.Caches, len(r.Ore), neut.Kills, neut.Progress, neut.Dash, neut.HP)
	}
}
