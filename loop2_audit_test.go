package main

import "testing"

func TestLoop2CoreHardening(t *testing.T) {
	verifyNoBossSlamCheese(t)
	verifyPinwheelAndNova(t)
	verifyMinesGuardsAndTierAmber(t)
	verifyDepthsProgression(t)
}

func verifyNoBossSlamCheese(t *testing.T) {
	t.Helper()
	r := room(5, true)
	b := r.Drones[len(r.Drones)-1]
	r.Drones = []Drone{b}
	p := deploy(Input{}, Profile{})
	p.Point = Point{b.X + 12.5, b.Y}
	r.Players["cheese"] = &p
	for range 6 * hz {
		if len(r.Drones) == 0 || p.HP <= 0 {
			break
		}
		boss := &r.Drones[0]
		p.Point = Point{boss.X + 12.5, boss.Y}
		p.vx, p.vy = 0, 0
		p.input = Input{Fire: true, Aim: boss.Point}
		r.step()
	}
	if p.HP >= 100 {
		t.Fatalf("boss slam dead-zone cheese survived: pilot HP=%d", p.HP)
	}
}

func verifyPinwheelAndNova(t *testing.T) {
	t.Helper()
	// Pinwheel (family 13, spiral) must fly along aim instead of diving into the floor.
	pinwheel := legacy + 13*patterns*perks + 0*perks + 1
	if ttk := simFamily(pinwheel, false); ttk >= 120 {
		t.Fatalf("Pinwheel failed to clear 2 walkers cleanly: ttk=%d", ttk)
	}
	// Titan Bad Forecast (family 8, hail) must keep bounded flak blast; Solar Whale <= 18.
	titanHail := legacy + 8*patterns*perks + 3*perks + 1
	titanWhale := legacy + 9*patterns*perks + 3*perks + 1
	if tools[titanHail].Blast > 5 || tools[titanWhale].Blast > 18 {
		t.Fatalf("unbounded Titan blasts: hail=%d whale=%d", tools[titanHail].Blast, tools[titanWhale].Blast)
	}
	// Nova beam impact on rock must splash adjacent enemies.
	r := auditLab(120, 90)
	for x := 5; x < 110; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{30, 58.5}
	p.Gear, p.Backup = 3, 3
	r.Players["p"] = &p
	r.Drones = []Drone{spawnDrone(Point{42, 58}, "walker")}
	p.input = Input{Fire: true, Aim: Point{40, 60.5}}
	r.fire(&p)
	if len(r.Drones) > 0 && r.Drones[0].HP == r.Drones[0].MaxHP {
		t.Fatal("Nova excavation blast did not splash nearby enemy")
	}
}

func simFamily(id int, armored bool) int {
	r := auditLab(150, 100)
	for x := 5; x < 140; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{20, 58.5}
	p.Grounded = true
	if id >= loanerWeapons {
		p.pack(id, nil)
	} else {
		p.Gear, p.Backup = id, id
	}
	r.Players["p"] = &p
	if armored {
		r.Drones = []Drone{spawnDrone(Point{52, 56}, "colossus")}
	} else {
		r.Drones = []Drone{spawnDrone(Point{46, 58}, "walker"), spawnDrone(Point{54, 58}, "walker")}
	}
	for tick := 1; tick <= 15*hz; tick++ {
		if len(r.Drones) == 0 {
			return tick
		}
		if p.HP <= 0 {
			return 999
		}
		p.input = Input{Fire: true, Aim: r.Drones[0].Point}
		r.step()
	}
	return 999
}

func countGuardedGalleries(w World) int {
	guarded := 0
	for _, c := range w.Caches {
		if !c.gallery {
			continue
		}
		for _, d := range w.Drones {
			if !d.Neutral && d.distance(c.Point) < 35 {
				guarded++
				break
			}
		}
	}
	return guarded
}

func verifyMinesGuardsAndTierAmber(t *testing.T) {
	t.Helper()
	guarded := 0
	for seed := range uint64(5) {
		guarded += countGuardedGalleries(buildRegion(seed, roomKey{true, false, mines, "", 0}, 4))
	}
	if guarded == 0 {
		t.Fatal("Mines strata galleries have zero guards")
	}
	foot := buildRegion(7, roomKey{true, false, foothills, "", 0}, 4)
	mine := buildRegion(7, roomKey{true, false, mines, "", 0}, 4)
	deep := buildRegion(7, roomKey{true, false, depths, "", 0}, 4)
	if sumCacheAmber(mine) <= sumCacheAmber(foot) || sumCacheAmber(deep) <= sumCacheAmber(mine) {
		t.Fatalf("tier amber did not scale: foothills=%d mines=%d depths=%d",
			sumCacheAmber(foot), sumCacheAmber(mine), sumCacheAmber(deep))
	}
}

func sumCacheAmber(w World) int {
	total := 0
	for _, c := range w.Caches {
		total += c.Amber
	}
	return total
}

func verifyDepthsProgression(t *testing.T) {
	t.Helper()
	bareWin, kitWin := 0, 0
	for seed := range uint64(6) {
		if runDepthsBaseAssault(seed, false) > 0 {
			bareWin++
		}
		if runDepthsBaseAssault(seed, true) > 0 {
			kitWin++
		}
	}
	if bareWin >= kitWin || kitWin < 5 {
		t.Fatalf("Depths progression inverted: bare=%d/6 kit=%d/6", bareWin, kitWin)
	}
}

func runDepthsBaseAssault(seed uint64, equipped bool) int {
	r := auditLab(150, 100)
	r.Real = true
	for x := 5; x < 140; x++ {
		r.Rows[60][x] = '#'
	}
	prof := qualified(Profile{})
	in := Input{Real: true, Suit: 1}
	if equipped {
		wID := legacy + 2*patterns*perks + 3*perks + 0
		prof.Stash[wID] = 1
		in.Gear = wID
		in.Armor = outfit{armorID(0, 2), armorID(1, 2), armorID(2, 2)}
		for _, a := range in.Armor {
			prof.Locker[a-1] = 1
		}
	}
	p := deploy(in, prof)
	p.Point = Point{18, 58.5}
	p.Grounded = true
	r.Players["p"] = &p
	r.Drones = []Drone{
		spawnDrone(Point{54 + float64(seed%3), 56}, "colossus"),
		spawnDrone(Point{62 + float64(seed%2), 58}, "turret"),
		spawnDrone(Point{68 + float64(seed%3), 46}, "striker"),
		spawnDrone(Point{76 + float64(seed%2), 58}, "sniper"),
	}
	for tick := 0; tick < 20*hz && p.Status == "live" && len(r.Drones) > 0; tick++ {
		tgt := r.Drones[0].Point
		moveRight := p.distance(tgt) > 36
		p.input = Input{Right: moveRight, Boost: moveRight, Fire: true, Aim: tgt}
		r.step()
	}
	if p.Status != "live" || len(r.Drones) > 0 {
		return 0
	}
	return p.HP
}
