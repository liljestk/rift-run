package main

import (
	"slices"
	"testing"
)

func TestWeatherSelection(t *testing.T) {
	seen := map[string]bool{}
	for seed := range uint64(100) {
		a := newEnvironment(seed, false, 420*hz)
		b := newEnvironment(seed, false, 60*hz)
		if a.Condition != b.Condition || a.Condition == "" {
			t.Fatal("unstable condition", seed)
		}
		seen[a.Condition] = true
	}
	if len(seen) != 3 || newEnvironment(11, true, 90*hz).Condition != "" {
		t.Fatal("weather distribution", seen)
	}
	r := gameRoom(4, false, true)
	r.Players["1"] = operator(r.Starts[0])
	if r.snapshot("1").Condition != newEnvironment(4, false, 420*hz).Condition {
		t.Fatal("condition missing on entry")
	}
}

func TestSeismicClock(t *testing.T) {
	var env environment
	for seed := range uint64(100) {
		env = newEnvironment(seed, false, 100*hz)
		if env.Condition == "seismic" {
			break
		}
	}
	r := Raid{weather: env, Ticks: 100 * hz}
	warnings, shakes := 0, 0
	for r.Ticks > 0 {
		r.Ticks--
		r.stepWeather()
		v := r.weather.Tremor
		if v > 0 {
			warnings++
			if r.Ticks-v <= 0 || v > 5*hz {
				t.Fatal("false warning", r.Ticks, v)
			}
		}
		if v < 0 {
			shakes++
			if v == -hz && r.Ticks != 55*hz && r.Ticks != 10*hz {
				t.Fatal("wrong impact time")
			}
		}
	}
	if warnings != 10*hz || shakes != 2*hz {
		t.Fatal("missing signal", warnings, shakes)
	}
}

func TestTremorTerrain(t *testing.T) {
	r := rig()
	r.Rows[30][39] = '#'
	r.Rows[30][34] = '#'
	r.anchors[cell{34, 30}] = true
	r.Rows[28][32] = 's'
	r.Rows[27][70] = 'a'
	r.Players = map[string]*Pilot{"1": operator(Point{40, 56})}
	r.Ticks = 100
	r.weather = environment{weatherView: weatherView{Condition: "seismic"}, next: 100, interval: 45 * hz}
	r.Gates = []Gate{newGate(40, 56, 1)}
	r.Gates[0].HP = 1
	r.stepWeather()
	if r.solid(39, 30) || !r.solid(34, 30) || len(r.rubble) == 0 || len(r.settling) != 1 {
		t.Fatal("wrong support, range or disturbance")
	}
	r.settle()
	if !r.solid(32, 29) || !r.solid(70, 27) {
		t.Fatal("sediment")
	}
	for range 60 {
		r.debris()
		r.updateGates()
	}
	if len(r.Gates) != 1 || r.Gates[0].HP < 1 {
		t.Fatal("lost last exit")
	}
}

func TestTremorBounds(t *testing.T) {
	r := rig()
	r.Players = map[string]*Pilot{"c": operator(Point{52, 55}), "b": operator(Point{21, 54}), "a": operator(Point{20, 55}), "d": {Status: "lost"}}
	r.queueTremor()
	if !slices.Equal(r.weather.pending, []Point{{20, 55}, {52, 55}}) {
		t.Fatal("unstable epicenters")
	}
	r.rubble = make([]Chunk, chunkLimit)
	r.settling = make([]cell, queueLimit)
	r.Rows[22][20] = 'a'
	r.Rows[30][21] = '#'
	r.disturb(Point{20, 54})
	if len(r.rubble) > chunkLimit || len(r.settling) > queueLimit {
		t.Fatal("over budget")
	}
}
