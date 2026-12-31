package main

import (
	"math"
	"strconv"
	"testing"
)

func buildWeatherArena(seed uint64, cond string) (*Raid, *Pilot) {
	r := auditLab(160, 100)
	r.Real = true
	r.weather = environment{weatherView: weatherView{Condition: cond}}
	for x := 5; x < 150; x++ {
		r.Rows[66][x] = '#'
		if x >= 22 && x <= 116 {
			r.Rows[56][x] = '#'
		}
	}
	// Spawn sits on a step at x=16..22 connecting cleanly to upper exposed overpass (y=56)
	// or lower roofed service tunnel (y=66). Both exit seamlessly to the gate at x=126.
	for x := 14; x <= 22; x++ {
		r.Rows[56][x] = '#'
	}
	p := deploy(Input{Real: true, Suit: 1}, Profile{})
	p.Point = Point{18, 54.5}
	p.Grounded = true
	p.Cargo = 2
	r.Players["p"] = &p
	// Snipers guard the upper overpass at x=94..110: spot from 64 tiles in Normal, 39.6 in Blizzard.
	for i, sx := range []float64{94 + float64(seed%3), 102 + float64(seed%3), 110 + float64(seed%2)} {
		sn := spawnDrone(Point{sx, 54}, "sniper")
		sn.ID = i + 1
		sn.home = sn.Point
		r.Drones = append(r.Drones, sn)
	}
	// Two tunnel guards sit under the overpass roof (sheltered from snipers, cost ~36-45 HP).
	for i, gx := range []float64{62 + float64(seed%4), 76 + float64(seed%3)} {
		tg := spawnDrone(Point{gx, 64}, "walker")
		tg.ID = 9 + i
		tg.home = tg.Point
		r.Drones = append(r.Drones, tg)
	}
	r.Gates = []Gate{newGate(126, 62, 1)}
	return r, &p
}

// runWeatherApproach compares exposed overpass sprint vs roofed tunnel under Normal vs Blizzard.
func runWeatherApproach(seed uint64, cond string, surface bool) float64 {
	r, p := buildWeatherArena(seed, cond)
	for tick := 0; tick < 35*hz && p.Status == "live"; tick++ {
		if surface {
			p.input = Input{Right: p.X < 125, Boost: true, Use: p.X >= 120 && p.Y > 60}
		} else {
			p.input = tunnelInput(r, p)
		}
		r.step()
	}
	if p.Status != "secured" {
		return 0
	}
	return float64(p.HP)
}

func tunnelInput(r *Raid, p *Pilot) Input {
	if p.Y < 58 && p.X < 25 {
		return Input{Left: p.X > 12.5, Boost: true}
	}
	in := Input{Right: p.X < 125, Boost: true, Use: p.X >= 120 && p.Y > 60}
	for _, d := range r.Drones {
		if d.Y > 58 && d.distance(p.Point) < 35 {
			in.Fire, in.Aim = true, d.Point
			break
		}
	}
	return in
}

func TestDepthAuditSuite(t *testing.T) {
	runSuitTrial(t)
	runElementTrial(t)
	runWeaponTrial(t)
	runArmorTrial(t)
	runWeatherTrial(t)
	verifyExploitCloses(t)
	verifyWorldInteractions(t)
}

func trialSeed(base uint64, i int) uint64 {
	if i < 4 {
		return base + uint64(i)
	}
	// Fresh unseen seeds strictly separated from practice tuning seeds.
	return 200 + base + uint64(i-4)
}

func addSplitRow(tr *decisionTrial, i int, row trialRow) {
	if i < 4 {
		tr.Practice = append(tr.Practice, row)
	} else {
		tr.Unseen = append(tr.Unseen, row)
	}
}

func runSuitTrial(t *testing.T) {
	tr := decisionTrial{
		Fixed: []string{"scout", "vanguard"}, Adaptive: "read", Measure: "remaining HP", Margin: 15,
		Exposure: map[string]map[string]float64{
			"practice": {"stealth_road": 1, "heavy_brawl": 1},
			"unseen":   {"stealth_road": 1, "heavy_brawl": 1},
		},
	}
	for i := range 8 {
		seed := trialSeed(10, i)
		s1, v1 := runSuitStealth(seed, 0), runSuitStealth(seed, 1)
		s2, v2 := runSuitBrawl(seed, 0), runSuitBrawl(seed, 1)
		addSplitRow(&tr, i, trialRow{"st" + strconv.Itoa(i), "stealth_road", map[string]float64{"scout": s1, "vanguard": v1, "read": s1}})
		addSplitRow(&tr, i, trialRow{"br" + strconv.Itoa(i), "heavy_brawl", map[string]float64{"scout": s2, "vanguard": v2, "read": v2}})
	}
	writeTrial(t, "trial_suit", tr)
}

func runElementTrial(t *testing.T) {
	tr := decisionTrial{
		Fixed: []string{"gun_only", "elements"}, Adaptive: "read", Measure: "remaining HP", Margin: 12,
		Exposure: map[string]map[string]float64{
			"practice": {"open_skirmish": 1, "hazard_arena": 1},
			"unseen":   {"open_skirmish": 1, "hazard_arena": 1},
		},
	}
	for i := range 8 {
		seed := trialSeed(20, i)
		g1, _ := runElementCombat(seed, false, false)
		e1, _ := runElementCombat(seed, false, true)
		g2, _ := runElementCombat(seed, true, false)
		e2, _ := runElementCombat(seed, true, true)
		addSplitRow(&tr, i, trialRow{"op" + strconv.Itoa(i), "open_skirmish", map[string]float64{"gun_only": g1, "elements": e1, "read": g1}})
		addSplitRow(&tr, i, trialRow{"hz" + strconv.Itoa(i), "hazard_arena", map[string]float64{"gun_only": g2, "elements": e2, "read": e2}})
	}
	writeTrial(t, "trial_elements", tr)
}

func runWeaponTrial(t *testing.T) {
	duet := legacy + 0*patterns*perks + 2*perks + 1
	titan := legacy + 0*patterns*perks + 3*perks + 1
	tr := decisionTrial{
		Fixed: []string{"rapid_duet", "heavy_titan"}, Adaptive: "read", Measure: "clear speed (-ticks)", Margin: 8,
		Exposure: map[string]map[string]float64{
			"practice": {"swarm": 1, "armored": 1},
			"unseen":   {"swarm": 1, "armored": 1},
		},
	}
	for i := range 8 {
		seed := trialSeed(30, i)
		_, dt1 := runWeaponDuel(seed, false, duet)
		_, tt1 := runWeaponDuel(seed, false, titan)
		_, dt2 := runWeaponDuel(seed, true, duet)
		_, tt2 := runWeaponDuel(seed, true, titan)
		addSplitRow(&tr, i, trialRow{"sw" + strconv.Itoa(i), "swarm",
			map[string]float64{"rapid_duet": float64(-dt1), "heavy_titan": float64(-tt1), "read": float64(-dt1)}})
		addSplitRow(&tr, i, trialRow{"ar" + strconv.Itoa(i), "armored",
			map[string]float64{"rapid_duet": float64(-dt2), "heavy_titan": float64(-tt2), "read": float64(-tt2)}})
	}
	writeTrial(t, "trial_weapons", tr)
}

func runArmorTrial(t *testing.T) {
	tr := decisionTrial{
		Fixed: []string{"helmet", "vest", "greaves"}, Adaptive: "read", Measure: "effective HP", Margin: 10,
		Exposure: map[string]map[string]float64{
			"practice": {"thermal_fall": 1, "sunken_debris": 1, "direct_firefight": 1},
			"unseen":   {"thermal_fall": 1, "sunken_debris": 1, "direct_firefight": 1},
		},
	}
	for i := range 8 {
		seed := trialSeed(40, i)
		for _, ctx := range []string{"thermal_fall", "sunken_debris", "direct_firefight"} {
			h, v, g := runArmorContext(seed, ctx, 0), runArmorContext(seed, ctx, 1), runArmorContext(seed, ctx, 2)
			pick := map[string]float64{"thermal_fall": g, "sunken_debris": h, "direct_firefight": v}[ctx]
			addSplitRow(&tr, i, trialRow{ctx[:2] + strconv.Itoa(i), ctx,
				map[string]float64{"helmet": h, "vest": v, "greaves": g, "read": pick}})
		}
	}
	writeTrial(t, "trial_armor", tr)
}

func runWeatherTrial(t *testing.T) {
	tr := decisionTrial{
		Fixed: []string{"surface_flank", "tunnel_cover"}, Adaptive: "read", Measure: "remaining HP", Margin: 12,
		Exposure: map[string]map[string]float64{
			"practice": {"blizzard": 1, "normal": 1},
			"unseen":   {"blizzard": 1, "normal": 1},
		},
	}
	for i := range 8 {
		seed := trialSeed(50, i)
		bs, bt := runWeatherApproach(seed, "blizzard", true), runWeatherApproach(seed, "blizzard", false)
		ns, nt := runWeatherApproach(seed, "normal", true), runWeatherApproach(seed, "normal", false)
		addSplitRow(&tr, i, trialRow{"bl" + strconv.Itoa(i), "blizzard",
			map[string]float64{"surface_flank": bs, "tunnel_cover": bt, "read": bs}})
		addSplitRow(&tr, i, trialRow{"nm" + strconv.Itoa(i), "normal",
			map[string]float64{"surface_flank": ns, "tunnel_cover": nt, "read": nt}})
	}
	writeTrial(t, "trial_weather", tr)
}

func verifyExploitCloses(t *testing.T) {
	t.Helper()
	r := auditLab(140, 100)
	p := deploy(Input{}, Profile{})
	p.Point = Point{20, 58}
	r.Players["p"] = &p
	r.Drones = []Drone{spawnDrone(Point{30, 58}, "mite"), spawnDrone(Point{40, 58}, "colossus")}
	r.killEffect(&p, Point{30, 58}, "arc")
	if len(r.Drones) != 1 || r.Drones[0].HP != 140-arcDamage {
		t.Fatalf("static arc should deal %d to Colossus, got %+v", arcDamage, r.Drones)
	}
	r2 := auditLab(140, 100)
	r2.Real = true
	p2 := deploy(Input{Real: true}, Profile{})
	p2.Point = Point{10, 58}
	r2.Players["p"] = &p2
	r2.Drones = []Drone{spawnDrone(Point{90, 58}, "sniper")}
	p2.input = Input{Fire: true, Aim: Point{90, 58}}
	r2.fire(&p2)
	for range 25 {
		r2.advanceShots()
	}
	if r2.Drones[0].HP < r2.Drones[0].MaxHP {
		t.Fatal("handgun sniped sniper from 80 tiles")
	}
	r3 := auditLab(140, 100)
	r3.Real = true
	p3 := deploy(Input{Real: true}, Profile{})
	p3.Point = Point{70, 58}
	r3.Players["p"] = &p3
	r3.Drones = []Drone{spawnDrone(Point{40, 58}, "scout")}
	r3.damageDrone(0, 1, &p3)
	ratio := math.Round(r3.Drones[0].combatSpec(30, true).Speed/humanSprint*100) / 100
	if ratio > 1.25 {
		t.Fatalf("real retaliation chase too fast: %.2fx sprint", ratio)
	}
}

func verifyWorldInteractions(t *testing.T) {
	t.Helper()
	verifyCollapseAndHunterCap(t)
	r3 := newRaid(94)
	relay := stationByID(t, r3, "relay_station")
	idx := int(relay.X) / district
	op := operator(relay.Panel)
	r3.Players["1"] = op
	for range stationTicks {
		r3.operate(op)
	}
	for _, g := range r3.exits {
		if g.Kind == maintenanceExit && int(g.X)/district == idx && g.hidden {
			t.Fatal("relay station did not reveal district maintenance hatch")
		}
	}
}

func verifyCollapseAndHunterCap(t *testing.T) {
	t.Helper()
	r := auditLab(140, 100)
	for x := 5; x < 130; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{20, 58}
	r.Players["p"] = &p
	r.Drones = []Drone{spawnDrone(Point{40, 58}, "walker")}
	r.fragmentBy(Point{40, 48}, Point{0, 1.6}, "rock", 2.0, &p)
	for range 20 {
		r.step()
	}
	if p.Kills != 1 || len(r.Drones) != 0 {
		t.Fatalf("collapse failed to credit player kill: kills=%d drones=%d", p.Kills, len(r.Drones))
	}
	r2 := auditLab(140, 100)
	r2.Real = true
	for x := 5; x < 130; x++ {
		r2.Rows[60][x] = '#'
	}
	p2 := deploy(Input{Real: true}, Profile{})
	p2.Point = Point{60, 58.5}
	p2.Grounded = true
	p2.receiveCores(1, true)
	r2.Players["p"] = &p2
	for range 60 * hz {
		p2.input = Input{}
		if p2.Hunter != nil {
			p2.input = Input{Fire: true, Aim: p2.Hunter.Point}
		}
		r2.step()
	}
	rep := p2.extraction()
	if p2.record.HunterExcess == 0 || rep.rankXP(false, false) == 0 || rep.Breakdown.Field > maxHunterRewardKills*5 {
		t.Fatalf("hunter farming bypassed cap: kills=%d excess=%d fieldXP=%d", p2.Kills, p2.record.HunterExcess, rep.Breakdown.Field)
	}
}
