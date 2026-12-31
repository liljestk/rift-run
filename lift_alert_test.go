package main

import "testing"

func firstLift(t *testing.T, r *Raid) *Gate {
	t.Helper()
	for i := range r.exits {
		if r.exits[i].Kind == emergencyLift {
			return &r.exits[i]
		}
	}
	t.Fatal("missing emergency lift")
	return nil
}

func setupLiftAlertArena(t *testing.T) (*Raid, *Gate) {
	t.Helper()
	r := newRaid(8)
	for i := range r.Biomes {
		r.Biomes[i] = biomeAlpine
	}
	lift := firstLift(t, r)
	cx := int(lift.X)
	r.clearBox(cx-100, cx+100, roadY-26, roadY-1)
	r.beam(cx-100, cx+100, roadY)

	near := spawnDrone(Point{lift.X - 28, float64(roadY) - 2}, "walker")
	near.Y = float64(roadY) - hullFor(&near).sole
	near.home = near.Point

	far := spawnDrone(Point{lift.X + 70, float64(roadY) - 2}, "walker")
	far.Y = float64(roadY) - hullFor(&far).sole
	far.home = far.Point
	far.Facing = 1

	drifter := spawnDrone(Point{lift.X - 18, float64(roadY) - 8}, "drifter")

	approach := spawnDrone(Point{lift.X + 18, float64(roadY) - 8}, "scout")
	approach.zone = "approach"

	boss := spawnDrone(Point{lift.X - 24, float64(roadY) - 12}, leviathan)

	r.Drones = []Drone{near, far, drifter, approach, boss}
	return r, lift
}

func assertUnaffectedDrones(t *testing.T, drones []Drone, stage string) {
	t.Helper()
	names := []string{"distant walker", "neutral drifter", "approach scout", "leviathan"}
	for i, name := range names {
		d := drones[i]
		if d.memory != 0 || d.lastSeen != (Point{}) {
			t.Fatalf("%s: %s should be unaffected, got memory=%d lastSeen=%v", stage, name, d.memory, d.lastSeen)
		}
	}
}

func TestLiftCallAlertsNearbyPatrols(t *testing.T) {
	r, lift := setupLiftAlertArena(t)
	p := operator(lift.Point)

	for range stationTicks {
		r.operate(p)
	}
	if lift.Wait != liftDelay {
		t.Fatalf("expected lift countdown %d, got %d", liftDelay, lift.Wait)
	}
	near := &r.Drones[0]
	if near.lastSeen != lift.Point || near.memory < liftAlertMemory {
		t.Fatalf("nearby walker not alerted: lastSeen=%v memory=%d", near.lastSeen, near.memory)
	}
	assertUnaffectedDrones(t, r.Drones[1:], "initial call")

	startDist := near.distance(lift.Point)
	for range 30 {
		r.hunt()
	}
	if near.State != "search" || near.distance(lift.Point) >= startDist {
		t.Fatalf("nearby walker did not move toward lift: state=%s start=%.2f now=%.2f", near.State, startDist, near.distance(lift.Point))
	}
	assertUnaffectedDrones(t, r.Drones[1:], "during pursuit")

	// Advance to one tick before the halfway re-pulse so memory decays below liftAlertMemory.
	for range liftDelay/2 - 1 {
		r.stepExits()
		r.hunt()
	}
	if lift.Wait != liftDelay/2+1 || near.memory >= liftAlertMemory {
		t.Fatalf("expected decayed memory before halfway pulse: wait=%d memory=%d", lift.Wait, near.memory)
	}

	// Halfway re-pulse at lift.Wait == liftDelay/2 refreshes memory.
	r.stepExits()
	if lift.Wait != liftDelay/2 {
		t.Fatalf("expected wait %d at halfway pulse, got %d", liftDelay/2, lift.Wait)
	}
	if near.lastSeen != lift.Point || near.memory < liftAlertMemory {
		t.Fatalf("halfway re-pulse did not refresh nearby walker: lastSeen=%v memory=%d", near.lastSeen, near.memory)
	}
	assertUnaffectedDrones(t, r.Drones[1:], "halfway re-pulse")
}

func TestLiftPromptIndicatesLoud(t *testing.T) {
	for _, real := range []bool{false, true} {
		r := gameRoom(8, false, real)
		lift := firstLift(t, r)
		p := operator(lift.Point)
		got := r.prompt(p)
		if got == nil {
			t.Fatalf("real=%v: expected lift prompt, got nil", real)
		}
		if got.Label != "Call lift (loud)" {
			t.Fatalf("real=%v: expected label %q, got %q", real, "Call lift (loud)", got.Label)
		}
	}
}

func TestLiftCallCavernEchoesExtendRadius(t *testing.T) {
	r, lift := setupLiftAlertArena(t)
	idx := int(lift.X) / district
	r.Biomes[idx] = biomeCavern
	echoWalker := spawnDrone(Point{lift.X + 68, float64(roadY) - 2}, "walker")
	echoWalker.Y = float64(roadY) - hullFor(&echoWalker).sole
	r.Drones = []Drone{echoWalker}
	r.alertLiftCall(lift.Point)
	if r.Drones[0].lastSeen != lift.Point || r.Drones[0].memory < liftAlertMemory {
		t.Fatalf("cavern echo did not carry lift alert to 68 tiles: %+v", r.Drones[0])
	}
}
