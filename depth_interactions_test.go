package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestElementAndWeaponSynergies(t *testing.T) {
	// 1. Water + Static chain-lightning deals amplified wet damage (42 vs 28).
	r := auditLab(120, 90)
	p := deploy(Input{}, Profile{})
	p.Point = Point{20, 58}
	r.Players["p"] = &p
	dry := spawnDrone(Point{36, 58}, "colossus")
	wet := spawnDrone(Point{42, 58}, "colossus")
	wet.Wet = hz * 2
	r.Drones = []Drone{dry, wet}
	r.killEffect(&p, Point{38, 58}, "arc")
	if r.Drones[0].HP != 140-arcDamage || r.Drones[1].HP != 140-arcWetDamage {
		t.Fatalf("unexpected static dry/wet damage: %d, %d", r.Drones[0].HP, r.Drones[1].HP)
	}
	// 2. Water + Frost triggers Flash Freeze shatter + extended 5s Chill.
	r.hitElementBy(cell{42, 58}, frost, 1, &p)
	r.react()
	if r.Drones[1].Chill < hz*4 || r.Drones[1].HP != 140-arcWetDamage-enemyFreezeDamage {
		t.Fatalf("missing wet freeze combo: chill=%d hp=%d", r.Drones[1].Chill, r.Drones[1].HP)
	}
	// 3. Fire + Gust triggers Flare Burst + enemy stagger.
	r.Drones[0].Burn = hz * 2
	hpBefore := r.Drones[0].HP
	r.hitElementBy(cell{36, 58}, gust, 1, &p)
	r.react()
	if r.Drones[0].HP != hpBefore-enemyFlareDamage || r.Drones[0].cool < 20 {
		t.Fatalf("missing fire+gust flare burst: hp=%d->%d cool=%d", hpBefore, r.Drones[0].HP, r.Drones[0].cool)
	}
}

func TestRicochetAndWeatherEffects(t *testing.T) {
	// 1. Banked Skipper shot deals +25% ricochet damage.
	r := auditLab(120, 90)
	p := deploy(Input{}, Profile{})
	r.Players["p"] = &p
	skipper := legacy + 0*patterns*perks + 1*perks + 1
	r.Drones = []Drone{spawnDrone(Point{40, 58}, "colossus"), spawnDrone(Point{80, 58}, "colossus")}
	direct := Shot{Point: Point{40, 58}, Gear: skipper, owner: &p}
	banked := Shot{Point: Point{80, 58}, Gear: skipper, owner: &p, bounced: true}
	r.splash(&direct, 4, tools[skipper])
	r.splash(&banked, 4, tools[skipper])
	if r.Drones[1].HP >= r.Drones[0].HP {
		t.Fatalf("banked Skipper did not deal bonus damage: direct=%d banked=%d", r.Drones[0].HP, r.Drones[1].HP)
	}
	// 2. Blizzard quenches surface flame faster than normal weather.
	normal, storm := auditLab(120, 90), auditLab(120, 90)
	storm.weather = environment{weatherView: weatherView{Condition: "blizzard"}}
	for _, sim := range []*Raid{normal, storm} {
		sim.change(cell{30, 58}, flame, 20)
	}
	for range 12 {
		normal.react()
		storm.react()
	}
	if normal.substance(cell{30, 58}) != flame || storm.substance(cell{30, 58}) != 0 {
		t.Fatalf("blizzard failed to quench surface fire faster")
	}
	// 3. Seismic tremor staggers nearby enemy and cracks buried cache cover.
	r.Rows[57][50] = '#'
	r.Rows[58][50] = '#'
	r.Caches = []Cache{{Point: Point{50.5, 58.5}, buried: true}}
	r.Drones = []Drone{spawnDrone(Point{55, 56}, "walker")}
	r.tremorEffects(Point{50, 58})
	if r.Drones[0].cool < 18 || r.solid(50, 57) {
		t.Fatalf("seismic tremor failed to rattle enemy or crack cover: cool=%d solid=%v", r.Drones[0].cool, r.solid(50, 57))
	}
}

func TestBreachAndContractRewards(t *testing.T) {
	// 1. Mining camp buried store awards +2 Scrap in Foothills without changing stationAmber.
	r := gameRoom(94, false, true)
	camp := stationByID(t, r, "mining_camp")
	p := operator(*camp.Backup)
	r.Players["1"] = p
	for range stationTicks {
		r.operate(p)
	}
	if p.Cargo != stationAmber || p.Parts.Scrap != 2 {
		t.Fatalf("mining camp breach reward mismatch: cargo=%d scrap=%d", p.Cargo, p.Parts.Scrap)
	}
	// 2. High Voltage delivery in Mines awards a Circuit and opens the bunker hatch.
	rm := regionalRaid(94, roomKey{true, false, mines, "", 0}, 4)
	courier := missionPilot(t, rm, "1", "high_voltage", rm.power.Cell)
	rm.stepMissions()
	courier.Point = rm.power.Receiver
	rm.stepMissions()
	if !courier.credits.delivered || courier.Parts.Circuits != 1 || rm.solid(rm.power.Receiver.X+4, roadY+2) {
		t.Fatalf("high voltage delivery bonus failed: delivered=%v circuits=%d", courier.credits.delivered, courier.Parts.Circuits)
	}
}

func TestCompareRunsTraceExport(t *testing.T) {
	dir := os.Getenv("DEPTH_AUDIT_OUT")
	if dir == "" {
		return
	}
	type runTrace struct {
		Policy  string `json:"policy"`
		Series  []int  `json:"series"`
		Outcome string `json:"outcome"`
	}
	trace := func(label string, useElem bool) runTrace {
		r := auditLab(150, 100)
		for x := 5; x < 140; x++ {
			r.Rows[60][x] = '#'
		}
		for col := 46; col <= 76; col++ {
			r.fuel[cell{col, 59}] = true
		}
		p := deploy(Input{}, Profile{})
		p.Point = Point{20, 58.5}
		p.Grounded = true
		r.Players["p"] = &p
		r.Drones = []Drone{
			spawnDrone(Point{54, 56}, "colossus"),
			spawnDrone(Point{60, 58}, "walker"),
			spawnDrone(Point{66, 58}, "walker"),
		}
		var series []int
		for tick := 0; tick < 8*hz && p.Status == "live" && len(r.Drones) > 0; tick++ {
			p.input = elementInput(true, useElem, tick, r.Drones[0].Point)
			r.step()
			if tick%15 == 14 {
				series = append(series, (p.HP/10)*10)
			}
		}
		outcome := "high_hp"
		if p.HP < 60 {
			outcome = "battered"
		}
		return runTrace{Policy: label, Series: series, Outcome: outcome}
	}
	rows := []runTrace{trace("gun_only", false), trace("elements_combo", true)}
	raw, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "compare_elements.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
