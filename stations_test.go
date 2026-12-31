package main

import (
	"encoding/json"
	"testing"
)

func stationByID(t *testing.T, r *Raid, id string) landmark {
	t.Helper()
	for _, area := range r.Chart {
		for _, s := range area.Sites {
			if s.ID == id {
				return s
			}
		}
	}
	t.Fatal("missing", id)
	return landmark{}
}

func operator(at Point) *Pilot {
	p := deploy(Input{}, Profile{})
	p.Point = at
	p.input = Input{Use: true}
	return &p
}

func TestStationHolds(t *testing.T) {
	for _, real := range []bool{false, true} {
		r := sizedRaid(94, false, real, 8)
		var used uint16
		for _, area := range r.Chart {
			for _, s := range area.Sites {
				if used&s.Bit != 0 || s.Bit == 0 {
					t.Fatal("overlapping objectives")
				}
				used |= s.Bit
				checkPanel(t, r, s, used)
			}
		}
		raw, err := json.Marshal(r.snapshot("1"))
		var got struct{ CompletedSites uint16 }
		if err != nil || json.Unmarshal(raw, &got) != nil || got.CompletedSites != used {
			t.Fatal("missing survey status")
		}
	}
}

func checkPanel(t *testing.T, r *Raid, s landmark, used uint16) {
	t.Helper()
	p := operator(s.Panel)
	r.Players["1"] = p
	for range stationTicks - 1 {
		r.stepPilot(p)
	}
	msg := r.snapshot("1")
	if p.Cargo != 0 || msg.Action == nil || msg.Action.Ticks != stationTicks-1 || msg.Action.Label != s.Action {
		t.Fatalf("%s partial hold %+v at %v", s.ID, msg.Action, p.Point)
	}
	r.stepPilot(p)
	r.stepPilot(p)
	if p.Cargo != stationAmber || p.Hold != 0 || r.prompt(p) != nil || r.stations.CompletedSites != used {
		t.Fatalf("%s reward %d, hold %d", s.ID, p.Cargo, p.Hold)
	}
	if s.ID == "research_bunker" && r.solid(s.X-9, roadY+2) {
		t.Fatal("hatch stuck")
	}
}

func TestStationInterruptions(t *testing.T) {
	r := newRaid(7)
	s := stationByID(t, r, "relay_station")
	p := operator(s.Panel)
	for range stationTicks - 1 {
		r.operate(p)
	}
	p.input.Use = false
	r.operate(p)
	p.input.Use = true
	r.operate(p)
	if r.prompt(p).Ticks != 1 {
		t.Fatal("retained progress after release")
	}
	p.X += 5
	r.operate(p)
	if r.prompt(p) != nil || p.work.ticks != 0 {
		t.Fatal("retained progress out of range")
	}
	p.Point = s.Panel
	p.X -= 3
	r.Rows[int(p.Y)][int(p.X)+1] = 'b'
	if r.prompt(p) != nil {
		t.Fatal("reached through wall")
	}
	p.Point = s.Panel
	r.operate(p)
	p.Point = *s.Backup
	r.operate(p)
	if r.prompt(p).Ticks != 1 {
		t.Fatal("progress crossed terminals")
	}
	p.Cargo = 1
	r.Gates[0].Point = p.Point
	r.collect(p)
	if r.prompt(p) != nil || p.work.ticks != 0 || p.Hold != 1 {
		t.Fatal("gate should take priority")
	}
	p.Status = "spectating"
	p.Point = s.Panel
	if r.prompt(p) != nil {
		t.Fatal("spectator interaction")
	}
}

func TestStationRace(t *testing.T) {
	r := newRaid(8)
	s := stationByID(t, r, "relay_station")
	a, b := operator(s.Panel), operator(*s.Backup)
	r.Players["a"], r.Players["b"] = a, b
	r.Drones = nil
	for range stationTicks + 1 {
		r.step()
	}
	if a.Cargo+b.Cargo != stationAmber || r.stations.CompletedSites != s.Bit {
		t.Fatal("racing relay reward", a.Cargo, b.Cargo)
	}
	if r.snapshot("b").Action != nil || r.snapshot("a").Action != nil {
		t.Fatal("claimed action remains")
	}
	winner := a
	if b.Cargo > 0 {
		winner = b
	}
	r.drop(winner)
	if r.Caches[len(r.Caches)-1].Amber != stationAmber || winner.Cargo != 0 {
		t.Fatal("reward escaped drop")
	}
	if r.prompt(operator(s.Panel)) != nil || newRaid(8).prompt(operator(s.Panel)) == nil {
		t.Fatal("wrong room lifetime")
	}
}

func TestSuspendedStations(t *testing.T) {
	for _, id := range []string{"freight_bridge", "machine_depot"} {
		r := newRaid(19)
		s := stationByID(t, r, id)
		p := operator(*s.Backup)
		r.dig(s.Cuts[0])
		if r.prompt(p) != nil || !r.suspended(s) {
			t.Fatal("one cut dropped", id)
		}
		r.dig(s.Cuts[1])
		if r.prompt(p) == nil || r.prompt(operator(s.Panel)) != nil || r.stations.FallenSites != s.Bit {
			t.Fatal("wrong panel after collapse", id)
		}
		for range stationTicks {
			r.loose()
			r.operate(p)
		}
		if p.Cargo != stationAmber {
			t.Fatal("missing ground reward", id)
		}
		r.pickup(p)
		if p.Finds != 1 {
			t.Fatal("cargo did not fall", id)
		}
	}
}

func TestUndergroundStations(t *testing.T) {
	for _, id := range []string{"relay_station", "mining_camp", "research_bunker"} {
		r := gameRoom(4, false, true)
		s := stationByID(t, r, id)
		p := operator(Point{s.X, roadY - 1.5})
		if !r.solid(s.X, roadY+3) {
			t.Fatal("unsealed chamber", id)
		}
		// Breach the roof with the terrain-only Real starter action.
		p.input = Input{Dig: true, Aim: Point{s.X, roadY + 15}}
		for step := 0; step < 3*hz; step++ {
			r.stepPilot(p)
			if !r.solid(s.X, roadY+3) {
				p.input = Input{Use: true}
			}
		}
		if p.HP < 70 || p.Cargo != stationAmber || p.distance(*s.Backup) > stationRange {
			t.Fatalf("%s descent %v hp %d amber %d", id, p.Point, p.HP, p.Cargo)
		}
	}
}

func TestPitServiceTunnel(t *testing.T) {
	r := gameRoom(27, false, true)
	s := stationByID(t, r, "excavation_pit")
	p := operator(Point{s.X + pitShaft, roadY - bodyHeight})
	p.input = Input{Dig: true, Aim: Point{p.X, s.Y}}
	for range 2 * hz {
		r.stepPilot(p)
		if !r.solid(p.X, roadY+3) {
			p.input = Input{}
		}
	}
	if !p.Grounded || p.distance(Point{s.X + pitShaft, s.Y}) > 1 {
		t.Fatal("missed service passage", p.Point)
	}
	p.input = Input{Dig: true, Aim: s.Point}
	for range 2 * digInterval {
		r.stepPilot(p)
	}
	p.input = Input{Left: true, Boost: true}
	for range 4 * hz {
		r.stepPilot(p)
		if p.distance(s.Point) < 2 {
			p.input = Input{Use: true}
		}
	}
	if p.Cargo != stationAmber || p.HP <= 0 {
		t.Fatal("could not reach drill via service passage", p.Point, p.Cargo, p.HP)
	}
}
