// Verify death attribution, spectating focus, cycling, exit and run reports.
package main

import (
	"path/filepath"
	"testing"
)

func TestHumanKillSpectate(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	killer := &Pilot{Point: Point{10, 10}, Status: "live", HP: 100, kit: kit{Gear: 1}}
	victim := &Pilot{Point: Point{20, 10}, Status: "live", HP: 10, Cargo: 7}
	victim.pack(4, nil)
	victim.Armor = outfit{1, 0, 0}
	victim.Plates = outfit{12, 0, 0}
	r.Players["1"] = killer
	r.Players["2"] = victim
	killer.input = Input{Fire: true, Aim: victim.Point}
	r.step()

	if victim.Status != "spectating" || victim.WatchID != "1" {
		t.Fatalf("expected spectating killer 1, got status=%q watch=%q", victim.Status, victim.WatchID)
	}
	rep := victim.Report
	if rep == nil || rep.Outcome != "lost" || rep.Cause != "pilot" || rep.KillerID != "1" {
		t.Fatalf("unexpected kill report: %+v", rep)
	}
	if rep.KillerGear != 1 || rep.Amber != 7 || len(rep.Weapons) != 1 || rep.Armor[0] != 1 {
		t.Fatalf("expected lost haul in report, got %+v", rep)
	}
	if r.snapshot("2", Profile{}).Players["1"] == nil {
		t.Fatal("spectator snapshot missing watched killer")
	}
}

func TestSpectateExitGuards(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	victim := &Pilot{Point: Point{20, 10}, Status: "spectating", WatchID: ""}
	r.Players["2"] = victim
	s2 := &session{id: "2", path: filepath.Join(t.TempDir(), "p2.json"), profile: Profile{Bank: 50}}
	h := hub{raid: r, clients: map[string]*session{"2": s2}}
	h.command(s2, Input{Buy: 2})
	if s2.profile.Bank != 50 {
		t.Fatal("spectator should not buy while in world")
	}
	h.command(s2, Input{Leave: true})
	if victim.Status != "lost" || victim.WatchID != "" || r.Ticks != 0 {
		t.Fatalf("expected lost and room reset, got status=%q ticks=%d", victim.Status, r.Ticks)
	}
}

func TestSpectateCycleAndTimeout(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	r.Players["1"] = &Pilot{Point: Point{10, 10}, Status: "live", HP: 100}
	r.Players["2"] = &Pilot{Point: Point{40, 10}, Status: "live", HP: 100}
	spec := &Pilot{Point: Point{80, 10}, Status: "spectating", WatchID: "1"}
	r.Players["3"] = spec

	r.cycleWatch(spec, 1)
	if spec.WatchID != "2" {
		t.Fatalf("expected watch 2, got %q", spec.WatchID)
	}
	r.cycleWatch(spec, -1)
	if spec.WatchID != "1" {
		t.Fatalf("expected watch 1, got %q", spec.WatchID)
	}
	if finished(r) {
		t.Fatal("room should remain active while pilots or spectators exist")
	}
	r.Ticks = 1
	r.step()
	if spec.Status != "lost" || spec.WatchID != "" {
		t.Fatalf("expected timeout to end spectating, got status=%q", spec.Status)
	}
}

func TestExtractReport(t *testing.T) {
	r := newRaid(1)
	r.Drones = nil
	p := &Pilot{Point: r.Gates[0].Point, Status: "live", HP: 100, Cargo: 6, kit: kit{Bonus: 3}, input: Input{Use: true}}
	p.pack(5, nil)
	p.Armor = outfit{1, 6, 0}
	p.Plates = outfit{12, 14, 0}
	r.Players["1"] = p
	s := &session{id: "1", path: filepath.Join(t.TempDir(), "p1.json"), updates: make(chan []byte, 1)}
	h := hub{raid: r, clients: map[string]*session{"1": s}}
	for range holdTicks {
		h.tick()
	}
	if p.Status != "banked" || p.Report == nil {
		t.Fatalf("expected banked report, got status=%q report=%+v", p.Status, p.Report)
	}
	if p.Report.Outcome != "extracted" || p.Report.Amber != 6 || p.Report.Bonus != 3 || len(p.Report.Weapons) != 1 {
		t.Fatalf("unexpected extract report: %+v", p.Report)
	}
}
