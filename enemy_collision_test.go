package main

import (
	"math"
	"testing"
)

func collisionRoom() *Raid {
	r := &Raid{World: World{W: 40, H: 40}}
	for y := range 40 {
		row := make([]byte, 40)
		for x := range row {
			row[x] = '.'
			if y == 24 {
				row[x] = '#'
			}
		}
		r.Rows = append(r.Rows, row)
	}
	return r
}

func TestEnemySoleContact(t *testing.T) {
	for _, kind := range []string{"walker", "sniper", "leaper", "colossus"} {
		r := collisionRoom()
		b := spawnDrone(Point{20, 12}, kind)
		h := hullFor(&b)
		b.Y = 23.9 - h.sole
		b.VY = 1.8
		for range 10 {
			r.groundPhysics(&b)
			if !b.Grounded || math.Abs(b.Y+h.sole-24) > contactEpsilon {
				t.Fatalf("%s missed platform: %+v", kind, b)
			}
		}
		for x := 15; x <= 25; x++ {
			r.Rows[24][x] = '.'
		}
		r.groundPhysics(&b)
		if b.Grounded || b.VY <= 0 {
			t.Fatalf("%s remained suspended", kind)
		}
	}
}

func TestEnemyStepAndWall(t *testing.T) {
	r := collisionRoom()
	b := spawnDrone(Point{20, 23.2}, "walker")
	if !r.placeEnemy(&b) {
		t.Fatal("spawn rejected")
	}
	r.Rows[23][21] = '#'
	b.VX = .4
	r.groundPhysics(&b)
	if math.Abs(b.Y+hullFor(&b).sole-23) > contactEpsilon {
		t.Fatal("failed to step up")
	}
	for y := 12; y < 24; y++ {
		r.Rows[y][24] = '#'
	}
	b.VX = 6
	r.groundPhysics(&b)
	if b.X+hullFor(&b).half > 24 || b.VX != 0 {
		t.Fatal("passed through wall")
	}
}

func TestFlyerAndMountClearance(t *testing.T) {
	r := collisionRoom()
	b := spawnDrone(Point{20, 22.7}, "scout")
	b.VY = .5
	r.applyFlightStep(&b)
	if b.VY >= 0 || b.Y+hullFor(&b).sole > 24 {
		t.Fatal("flyer crossed surface")
	}
	for _, y := range []float64{23.2, 25.8} {
		mount := spawnDrone(Point{20, y}, "turret")
		if !r.turretStep(&mount, nil, 0) || mount.Ceiling != (y > 24) {
			t.Fatal("invalid mount")
		}
		edge := mount.Y + hullFor(&mount).sole
		if mount.Ceiling {
			edge = mount.Y - hullFor(&mount).sole - 1
		}
		if math.Abs(edge-24) > contactEpsilon {
			t.Fatal("mount not flush")
		}
	}
}

func TestStalkerGroundedAndUsesLeaperHull(t *testing.T) {
	r := collisionRoom()
	st := spawnDrone(Point{20, 12}, "stalker")
	lp := spawnDrone(Point{20, 12}, "leaper")
	lp.Scale = st.Scale
	if hullFor(&st) != hullFor(&lp) {
		t.Fatalf("stalker hull %+v != leaper hull %+v", hullFor(&st), hullFor(&lp))
	}
	st.Y = 23.2
	if !r.placeEnemy(&st) || !st.Grounded {
		t.Fatalf("stalker failed to ground via placeEnemy: %+v", st)
	}
	h := hullFor(&st)
	if math.Abs(st.Y+h.sole-24) > contactEpsilon {
		t.Fatalf("stalker sole missed floor: y=%v sole=%v", st.Y, h.sole)
	}
	target := &Pilot{Point: Point{30, 22}, Status: "live", HP: 100}
	st.attacker = target
	if got := st.combatSpec(10, true).AttackRange; got != specFor("stalker").AttackRange {
		t.Fatalf("stalker retaliation AttackRange=%v want %v", got, specFor("stalker").AttackRange)
	}
	sw := spawnDrone(Point{20, 12}, "sweeper")
	sw.attacker = target
	if got := sw.combatSpec(10, true).AttackRange; got != specFor("sweeper").AttackRange {
		t.Fatalf("sweeper retaliation AttackRange=%v want %v", got, specFor("sweeper").AttackRange)
	}
	r.stepEnemy(&st, target, 10)
	if st.windup != 2 || st.State != "windup" {
		t.Fatalf("expected stalker to route through leaperStep pounce windup, got %+v", st)
	}
	for x := 15; x <= 25; x++ {
		r.Rows[24][x] = '.'
	}
	r.groundPhysics(&st)
	if st.Grounded || st.VY <= 0 {
		t.Fatalf("stalker remained suspended without floor: %+v", st)
	}
}
