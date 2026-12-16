// Contract tests for terrain, the simulation, and settlement across ticks.
package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestWorld(t *testing.T) {
	for seed := range uint64(100) {
		w := generate(seed)
		if !reflect.DeepEqual(w, generate(seed)) || w.solid(spawnX, spawnY) || w.solid(exitX, exitY) {
			t.Fatal(seed)
		}
		p := w.Ore[1]
		if !w.solid(p.X, p.Y) {
			t.Fatal("missing buried ore", seed)
		}
		w.dig(p)
		if w.solid(p.X, p.Y) {
			t.Fatal("dig failed")
		}
	}
}

func TestSettlement(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	p := &Pilot{Point: r.Gates[0].Point, Status: "live", HP: 100, Cargo: 3, input: Input{Use: true}}
	r.Players["1"] = p
	s := &session{path: filepath.Join(t.TempDir(), "pilot.json"), updates: make(chan []byte, 1)}
	h := hub{raid: r, clients: map[string]*session{"1": s}}
	for range holdTicks - 1 {
		h.tick()
	}
	if s.profile.Bank != 0 {
		t.Fatal("early payout")
	}
	h.tick()
	h.tick()
	saved, err := readProfile(s.path)
	if err != nil || saved != (Profile{Bank: 3, Runs: 1, Earned: 3}) || h.raid.Seed != 2 {
		t.Fatal(saved, err)
	}
}

func TestTimeout(t *testing.T) {
	r := newRaid(1)
	r.Ticks = 1
	p := &Pilot{Point: r.Ore[0], Status: "live", HP: 100}
	r.Players["1"] = p
	r.step()
	if p.Cargo != 0 || p.Status != "lost" {
		t.Fatal(p)
	}
}

func TestCombat(t *testing.T) {
	r := newRaid(1)
	p := &Pilot{Point: Point{10, 10}, Status: "live", HP: 100}
	target := &Pilot{Point: Point{20, 10}, Status: "live", HP: 10}
	r.Players["1"] = p
	r.Players["2"] = target
	p.input = Input{Fire: true, Aim: target.Point}
	r.step()
	if target.Status != "spectating" || target.Report == nil || target.Report.KillerID != "1" {
		t.Fatal(target)
	}
}
