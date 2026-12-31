package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type trialRow struct {
	ID      string             `json:"id"`
	Context string             `json:"context"`
	Scores  map[string]float64 `json:"scores"`
}

type decisionTrial struct {
	Fixed    []string                      `json:"fixed"`
	Adaptive string                        `json:"adaptive"`
	Measure  string                        `json:"measure"`
	Margin   float64                       `json:"margin"`
	Exposure map[string]map[string]float64 `json:"exposure"`
	Practice []trialRow                    `json:"practice"`
	Unseen   []trialRow                    `json:"unseen"`
}

func auditLab(w, h int) *Raid {
	rows := make([][]byte, h)
	for y := range h {
		rows[y] = bytes.Repeat([]byte("."), w)
	}
	return &Raid{
		World:   World{W: w, H: h, Rows: rows, anchors: map[cell]bool{}, matterField: newMatter()},
		Players: map[string]*Pilot{},
		Ticks:   120 * hz, HoldTicks: holdTicks, Hz: hz,
	}
}

func writeTrial(t *testing.T, name string, tr decisionTrial) {
	t.Helper()
	dir := os.Getenv("DEPTH_AUDIT_OUT")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(tr, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// runSuitStealth tests slipping under elevated strikers on a Real road.
func runSuitStealth(seed uint64, suit int) float64 {
	r := auditLab(150, 100)
	r.Real = true
	for x := 5; x < 140; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{Real: true, Suit: suit}, Profile{})
	p.Point = Point{18, 58.5}
	p.Grounded = true
	p.Cargo = 2
	r.Players["p"] = &p
	// Strikers hover 40 tiles above the road: spot Vanguard (46), miss Scout (36.8).
	for i, gx := range []float64{48 + float64(seed%4), 76 + float64(seed%3)} {
		g := spawnDrone(Point{gx, 18.5}, "striker")
		g.ID = i + 1
		g.home = g.Point
		r.Drones = append(r.Drones, g)
	}
	r.Gates = []Gate{newGate(112, 56, 1)}
	for tick := 0; tick < 18*hz && p.Status == "live"; tick++ {
		p.input = Input{Right: p.X < 110, Boost: true, Use: p.X >= 106}
		r.step()
	}
	if p.Status != "secured" {
		return 0
	}
	return float64(p.HP)
}

// runSuitBrawl tests a forced close-range firefight against alerted walkers in Real.
func runSuitBrawl(seed uint64, suit int) float64 {
	r := auditLab(140, 100)
	r.Real = true
	for x := 5; x < 130; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{Real: true, Suit: suit}, Profile{})
	p.Point = Point{30, 58.5}
	p.Grounded = true
	p.Cores = 1
	p.Jammed = true
	r.Players["p"] = &p
	for i, dx := range []float64{18, 25} {
		d := spawnDrone(Point{30 + dx + float64(seed%3), 58}, "walker")
		d.ID = i + 1
		d.home = d.Point
		r.Drones = append(r.Drones, d)
	}
	for tick := 0; tick < 12*hz && p.Status == "live" && len(r.Drones) > 0; tick++ {
		p.input = Input{Fire: true, Aim: r.Drones[0].Point}
		r.step()
	}
	if p.Status != "live" || len(r.Drones) > 0 {
		return 0
	}
	return float64(p.HP)
}

func elementInput(arena, useElements bool, tick int, tgt Point) Input {
	if !useElements {
		return Input{Fire: true, Aim: tgt}
	}
	if !arena {
		return Input{Fire: true, Element: flame, Aim: tgt}
	}
	if tick < 6 {
		return Input{Fire: true, Element: flame, Aim: tgt}
	}
	if tick >= 28 && tick < 34 {
		return Input{Fire: true, Element: gust, Aim: tgt}
	}
	if tick >= 52 && tick < 58 {
		return Input{Fire: true, Element: frost, Aim: tgt}
	}
	return Input{Fire: true, Aim: tgt}
}

// runElementCombat compares gun-only vs fire+fuel+gust+frost combo in Fast mode.
func runElementCombat(seed uint64, arena, useElements bool) (float64, int) {
	r := auditLab(150, 100)
	for x := 5; x < 140; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{20, 58.5}
	p.Grounded = true
	r.Players["p"] = &p
	if arena {
		for col := 46; col <= 76; col++ {
			r.fuel[cell{col, 59}] = true
		}
		r.Drones = []Drone{
			spawnDrone(Point{54 + float64(seed%3), 56}, "colossus"),
			spawnDrone(Point{60 + float64(seed%2), 58}, "walker"),
			spawnDrone(Point{66 + float64(seed%2), 58}, "walker"),
		}
	} else {
		r.Drones = []Drone{
			spawnDrone(Point{44 + float64(seed%4), 48}, "scout"),
			spawnDrone(Point{54 + float64(seed%3), 44}, "striker"),
			spawnDrone(Point{62 + float64(seed%3), 49}, "striker"),
		}
	}
	ticks := 0
	for tick := 0; tick < 20*hz && p.Status == "live" && len(r.Drones) > 0; tick++ {
		ticks = tick + 1
		p.input = elementInput(arena, useElements, tick, r.Drones[0].Point)
		r.step()
	}
	if p.Status != "live" || len(r.Drones) > 0 {
		return 0, ticks
	}
	return float64(p.HP), ticks
}

// runWeaponDuel compares Rare Duet Pocket Riot vs Epic Titan Pocket Riot (Popcorn perk).
func runWeaponDuel(seed uint64, armored bool, gearID int) (float64, int) {
	r := auditLab(150, 100)
	for x := 5; x < 140; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{20, 58.5}
	p.Grounded = true
	p.pack(gearID, nil)
	r.Players["p"] = &p
	if armored {
		col := spawnDrone(Point{46 + float64(seed%3), 56}, "colossus")
		tur := spawnDrone(Point{56 + float64(seed%2), 58}, "turret")
		r.Drones = []Drone{col, tur}
	} else {
		// Eight spread-out agile flyers force heavy low-clip ordnance to reload.
		for i, pos := range []Point{{36, 46}, {46, 54}, {56, 43}, {66, 53}, {76, 45}, {86, 54}, {96, 44}, {104, 52}} {
			m := spawnDrone(Point{pos.X + float64(seed%3), pos.Y}, "scout")
			m.ID = i + 1
			r.Drones = append(r.Drones, m)
		}
	}
	ticks := 0
	for tick := 0; tick < 20*hz && p.Status == "live" && len(r.Drones) > 0; tick++ {
		ticks = tick + 1
		d := r.Drones[0]
		t := p.distance(d.Point) / families[0].Speed
		aim := Point{d.X + d.VX*t, d.Y + d.VY*t}
		p.input = Input{Fire: true, Aim: aim}
		r.step()
	}
	if p.Status != "live" || len(r.Drones) > 0 {
		return 0, ticks
	}
	return float64(p.HP), ticks
}

// runArmorContext compares Grade 2 Helmet, Vest and Greaves across three hazards.
func runArmorContext(seed uint64, ctx string, slot int) float64 {
	r := auditLab(140, 100)
	r.Real = true
	for x := 5; x < 130; x++ {
		r.Rows[60][x] = '#'
	}
	id := armorID(slot, 2)
	prof := qualified(Profile{})
	prof.Locker[id-1] = 1
	var out outfit
	out[slot] = id
	p := deploy(Input{Real: true, Armor: out}, prof)
	p.Point = Point{30, 58.5}
	p.Grounded = true
	r.Players["p"] = &p
	stepArmorContext(r, &p, seed, ctx)
	if p.Status != "live" {
		return 0
	}
	return float64(p.HP + p.Plates[slot])
}

func stepArmorContext(r *Raid, p *Pilot, seed uint64, ctx string) {
	switch ctx {
	case "thermal_fall":
		p.Point = Point{30, 44}
		p.Grounded = false
		p.vy = 1.15 + float64(seed%3)*0.05
		r.basin(34, 60, 12, 2, lava)
		for range 4 * hz {
			p.input = Input{Right: p.X < 46, Boost: true}
			r.step()
		}
	case "sunken_debris":
		r.basin(30, 50, 20, 10, water)
		p.Point = Point{30, 57}
		for range airTicks + 45 {
			r.step()
		}
		r.fragment(Point{30, 45}, Point{0, 1.4}, "rock", 1.8)
		for range 20 {
			r.step()
		}
	case "direct_firefight":
		r.Drones = []Drone{
			spawnDrone(Point{50 + float64(seed%2), 58}, "walker"),
			spawnDrone(Point{58 + float64(seed%2), 58}, "walker"),
			spawnDrone(Point{56, 46}, "striker"),
		}
		for tick := 0; tick < 12*hz && p.Status == "live" && len(r.Drones) > 0; tick++ {
			p.input = Input{Fire: true, Aim: r.Drones[0].Point}
			r.step()
		}
	}
}
