// Tests for subterranean skitter packs and Predator-cloak wraith ambushers and counterplay.
package main

import "testing"

func TestSkitterPackBehaviorAndParity(t *testing.T) {
	for _, kind := range []string{"skitter", "wraith", "wyrm"} {
		if _, ok := enemySpecs[kind]; !ok {
			t.Fatalf("missing content/enemies.json entry for %q", kind)
		}
	}
	r := auditLab(160, 120)
	for x := 10; x < 150; x++ {
		r.Rows[80][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{80, 77}
	r.Players["p"] = &p

	// Lone wounded skitter flees instead of charging headlong.
	lone := spawnDrone(Point{68, 77}, "skitter")
	lone.ID, lone.Faction, lone.Grounded = 1, factionFauna, true
	lone.HP = lone.MaxHP / 2
	r.Drones = []Drone{lone}
	r.skitterStep(&r.Drones[0], &p, r.Drones[0].distance(p.Point))
	if r.Drones[0].State != "flee" {
		t.Fatalf("expected isolated wounded skitter to flee, got state=%q", r.Drones[0].State)
	}

	// Healthy pack rushes aggressively (alert state).
	s1 := spawnDrone(Point{68, 77}, "skitter")
	s1.ID, s1.Faction, s1.squadID, s1.Grounded = 2, factionFauna, 10, true
	s2 := spawnDrone(Point{71, 77}, "skitter")
	s2.ID, s2.Faction, s2.squadID, s2.Grounded = 3, factionFauna, 10, true
	r.Drones = []Drone{s1, s2}
	r.skitterStep(&r.Drones[0], &p, r.Drones[0].distance(p.Point))
	if r.Drones[0].State != "alert" {
		t.Fatalf("expected healthy skitter pack to rush (alert), got state=%q", r.Drones[0].State)
	}

	// Ch 1 outer_ridge spawns skitter packs; Ch 2 red_mesa spawns wraith ambushers.
	ch1, _ := buildSectorWorld(7, "outer_ridge")
	ch2, _ := buildSectorWorld(7, "red_mesa")
	skitters, wraiths := 0, 0
	for _, d := range ch1.Drones {
		if d.Kind == "skitter" {
			skitters++
		}
	}
	for _, d := range ch2.Drones {
		if d.Kind == "wraith" {
			wraiths++
		}
	}
	if skitters == 0 {
		t.Fatal("Ch 1 outer_ridge spawned 0 subterranean skitters")
	}
	if wraiths == 0 {
		t.Fatal("Ch 2 red_mesa spawned 0 subterranean wraiths")
	}
}

func TestWraithPredatorCloakAndCounterplay(t *testing.T) {
	r := auditLab(160, 420)
	for x := 10; x < 150; x++ {
		r.Rows[370][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{110, 367}
	r.Players["p"] = &p

	wr := spawnDrone(Point{80, 367}, "wraith")
	wr.ID, wr.Faction, wr.Grounded = 1, factionFauna, true
	r.Drones = []Drone{wr}

	// Stalking in dark cave builds high optical cloak (>= 80).
	for range 20 {
		r.wraithStep(&r.Drones[0], &p, r.Drones[0].distance(p.Point))
	}
	if r.Drones[0].Cloak < 80 {
		t.Fatalf("expected stalking wraith in dark cave to hold Cloak >= 80, got %d", r.Drones[0].Cloak)
	}

	// Attack windup drops Cloak to 0.
	r.Drones[0].windup = 4
	r.updateWraithCloak(&r.Drones[0])
	if r.Drones[0].Cloak != 0 {
		t.Fatalf("expected attack windup to break cloak to 0, got %d", r.Drones[0].Cloak)
	}
	r.Drones[0].windup = 0

	// Damage drops Cloak to 0 and holds cloakBreak for 3s, then recloaks.
	r.Drones[0].Cloak = 85
	r.damageDrone(0, 5, &p)
	if r.Drones[0].Cloak != 0 || r.Drones[0].cloakBreak < 3*hz {
		t.Fatalf("damage did not break wraith cloak for 3s: cloak=%d break=%d", r.Drones[0].Cloak, r.Drones[0].cloakBreak)
	}
	for range 3*hz + 25 {
		r.updateWraithCloak(&r.Drones[0])
	}
	if r.Drones[0].Cloak < 80 {
		t.Fatalf("wraith did not recloak after 3s recovery, got %d", r.Drones[0].Cloak)
	}
}

func TestWraithLightAndElementalCounterplay(t *testing.T) {
	r := auditLab(160, 420)
	for x := 10; x < 150; x++ {
		r.Rows[370][x] = '#'
	}
	wr := spawnDrone(Point{80, 367}, "wraith")
	wr.ID, wr.Faction, wr.Grounded, wr.Cloak = 1, factionFauna, true, 90
	r.Drones = []Drone{wr}

	// Wet or Burn breaks cloak <= 15.
	r.Drones[0].Wet = 30
	r.updateWraithCloak(&r.Drones[0])
	if r.Drones[0].Cloak > 15 {
		t.Fatalf("wet wraith cloak should drop <= 15, got %d", r.Drones[0].Cloak)
	}
	r.Drones[0].Wet = 0
	r.Drones[0].Burn = 30
	r.updateWraithCloak(&r.Drones[0])
	if r.Drones[0].Cloak > 15 {
		t.Fatalf("burning wraith cloak should drop <= 15, got %d", r.Drones[0].Cloak)
	}
	r.Drones[0].Burn = 0

	// ChemFlare within 14 tiles degrades cloak <= 35.
	r.Drones[0].Cloak = 90
	r.flares = []activeFlare{{Point: Point{r.Drones[0].X + 8, r.Drones[0].Y}, Ticks: 100}}
	r.updateWraithCloak(&r.Drones[0])
	if r.Drones[0].Cloak > 35 {
		t.Fatalf("ChemFlare within 14 tiles did not degrade wraith cloak <= 35: got %d", r.Drones[0].Cloak)
	}
	r.flares = nil

	// Torchlight within 8 tiles degrades cloak <= 35.
	r.Drones[0].Cloak = 90
	r.Torches = []Point{{r.Drones[0].X + 5, r.Drones[0].Y}}
	r.updateWraithCloak(&r.Drones[0])
	if r.Drones[0].Cloak > 35 {
		t.Fatalf("torchlight within 8 tiles did not degrade wraith cloak <= 35: got %d", r.Drones[0].Cloak)
	}
}
