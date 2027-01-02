package main

import "testing"

func TestFoothillsRoutes(t *testing.T) {
	for seed := range uint64(8) {
		r := gameRoom(seed, false, true)
		patrols := 0
		for _, d := range r.Drones {
			if d.zone == "approach" {
				patrols++
			} else if r.quietRoad(d.Point) {
				t.Fatal("unexpected patrol on starter road", seed, d.Kind, d.Point)
			}
		}
		if patrols != len(r.Chart) {
			t.Fatal("missing scout", seed, patrols)
		}
		for _, start := range r.Starts {
			checkStarterFind(t, r, start)
		}
		testMainExtraction(t, r)
	}
}

func checkStarterFind(t *testing.T, r *Raid, start Point) {
	t.Helper()
	found := false
	for _, c := range r.Caches {
		if start.distance(c.Point) >= 12 {
			continue
		}
		if c.Gear >= 0 {
			t.Fatal("unexpected free starter weapon near spawn", start, c.Gear)
		}
		if c.Parts.Scrap >= 1 && c.Amber >= 1 {
			found = true
		}
	}
	if !found {
		t.Fatal("no starter salvage crate", start)
	}
}

// Keep combat, gravity, enemy AI and the vulnerable hold active throughout.
func testMainExtraction(t *testing.T, r *Raid) {
	t.Helper()
	p := deploy(Input{Real: true}, Profile{})
	p.Point = r.Starts[0]
	p.input = Input{Right: true, Boost: true, Assist: true, Use: true}
	r.Players["new"] = &p
	for tick := 0; tick < hz*12 && p.Status == "live"; tick++ {
		r.step()
	}
	if p.Status != "secured" || p.HP != baseHP || p.Bonus != contracts[0].Bonus {
		t.Fatal("starter route", r.Seed, p.Status, p.HP, p.Bonus, p.Point)
	}
}

func TestRealApproachCombat(t *testing.T) {
	for _, size := range []int{4, 6, 8} {
		for _, seed := range []uint64{10, 44, 71} {
			testRealStarts(t, seed, size)
		}
	}
}

func testRealStarts(t *testing.T, seed uint64, size int) {
	t.Helper()
	for slot := range maxFrontierPilots {
		r := sizedRaid(seed, false, true, size)
		p := deploy(Input{Real: true}, Profile{})
		p.Point = r.Starts[slot]
		gate := r.escapeFor(p.Point)
		useLift := gate.Kind == emergencyLift
		p.input = Input{Right: p.X < gate.X, Left: p.X > gate.X, Boost: true, Assist: true, Use: true}
		r.Players["new"] = &p
		for tick := 0; tick < routeTicks && p.Status == "live"; tick++ {
			if useLift && p.distance(gate.Point) <= 2 {
				p.input.Left, p.input.Right = false, false
				p.input.Fire = p.Hunter != nil
				if p.Hunter != nil {
					p.input.Aim = p.Hunter.Point
				}
			}
			r.step()
		}
		if p.Status != "secured" || p.Bonus != contracts[0].Bonus {
			t.Errorf("layout %d/%d start %d stopped %v status %s HP %d", seed, size, slot, p.Point, p.Status, p.HP)
		}
	}
}

func TestPracticeShaft(t *testing.T) {
	r := gameRoom(10, false, true)
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{spawnX - practiceWest + 4.5, roadY - bodyHeight}
	p.Grounded = true
	p.input = Input{Down: true, Hook: true}
	for range 2 * hz {
		r.stepPilot(&p)
	}
	if !p.OnRope || p.HP != baseHP || p.Cargo == 0 || p.Y <= roadY+4 {
		t.Fatal("failed practice descent", p.Point, p.HP, p.Cargo)
	}
	p.input = Input{Up: true, Right: true, Hook: true}
	for range 3 * hz {
		r.stepPilot(&p)
	}
	if p.Y > roadY || p.X < spawnX-practiceWest+4 {
		t.Fatal("failed return from practice shaft", p.Point)
	}
}

func TestFirstCoreDelay(t *testing.T) {
	r := rig()
	r.Real = true
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{40, 50}
	r.Cores = []Point{p.Point}
	r.takeCores(&p)
	for range firstCoreDelay {
		r.stepPursuit(&p)
		if p.Hunter != nil {
			t.Fatal("hunter arrived during grace period")
		}
	}
	r.stepPursuit(&p)
	if p.Hunter == nil {
		t.Fatal("hunter missing")
	}
}

func TestScoutWarning(t *testing.T) {
	r := rig()
	p := &Pilot{Point: Point{40, 40}, Status: "live", HP: 100}
	r.Players = map[string]*Pilot{"p": p}
	d := spawnDrone(Point{41, 40}, "scout")
	for range scoutWindup - 1 {
		r.patrolScout(&d)
	}
	if p.HP != 100 || d.State != "windup" {
		t.Fatal("scout hit without warning")
	}
	r.patrolScout(&d)
	if p.HP != 95 {
		t.Fatal("unexpected scout damage", p.HP)
	}
	p.X -= scoutLeash + 1
	r.patrolScout(&d)
	if d.State != "patrol" {
		t.Fatal("scout chased into shelter")
	}
}
