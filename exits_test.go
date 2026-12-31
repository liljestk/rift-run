package main

import (
	"slices"
	"testing"
)

func TestEmergencyLift(t *testing.T) {
	r := gameRoom(8, false, true)
	r.Drones = nil
	lift := &r.exits[0]
	a, b := operator(lift.Point), operator(lift.Point)
	a.Cargo, b.Cargo = 1, 1
	r.Players["1"] = a
	r.Players["2"] = b
	if r.prompt(a) == nil || r.prompt(a).Amber != 0 || r.atGate(a) {
		t.Fatal("invalid idle lift")
	}
	for range stationTicks - 1 {
		r.step()
	}
	a.input.Use = false
	b.input.Use = false
	r.step()
	if lift.Wait != inactive || a.work.ticks != 0 {
		t.Fatal("lift activated early")
	}
	a.input.Use = true
	for range stationTicks {
		r.step()
	}
	if lift.Wait != 10*hz || r.prompt(b) != nil {
		t.Fatal("missing countdown", lift.Wait)
	}
	checkLiftArrival(t, r, lift, a, b)
}

func checkLiftArrival(t *testing.T, r *Raid, lift *Gate, a, b *Pilot) {
	t.Helper()
	a.Point = r.Starts[0]
	b.input.Use = true
	for range liftDelay - 1 {
		r.step()
	}
	if lift.Wait != 1 || b.Hold != 0 || r.snapshot("2").CanExtract {
		t.Fatal("left before lift arrived")
	}
	for range holdTicks - 1 {
		r.step()
	}
	if b.Hold != holdTicks-1 || b.Status != "live" || !r.snapshot("2").CanExtract {
		t.Fatal("hold time", b.Hold, b.Status)
	}
	r.step()
	if b.Status != "secured" || a.Cargo != 1 {
		t.Fatal("shared lift settlement", b.Status)
	}
}

func TestMaintenanceExit(t *testing.T) {
	r := newRaid(9)
	r.Real = true
	r.Drones = nil
	hatch := &r.exits[1]
	p := operator(r.Starts[0])
	p.Cargo = 2
	r.Players["1"] = p
	if slices.ContainsFunc(r.snapshot("1").Gates, func(g Gate) bool { return g.Kind == maintenanceExit }) {
		t.Fatal("undiscovered exit leaked")
	}
	p.Point = Point{hatch.X, roadY - bodyHeight}
	r.step()
	if hatch.hidden || hatch.Wait != inactive || r.nearest(p.Point).Kind == maintenanceExit {
		t.Fatal("not discovered and sealed")
	}
	p.input = Input{Fire: true, Aim: hatch.Point}
	r.step()
	if r.atGate(p) || hatch.Wait != inactive {
		t.Fatal("one partial cut opened hatch")
	}
	for range 2 * hz {
		if !r.solid(hatch.X, roadY+3) {
			p.input = Input{}
		}
		r.step()
	}
	if hatch.Wait != 0 || !r.atGate(p) || p.HP <= 0 {
		t.Fatal("could not enter maintenance exit", p.Point)
	}
	checkHatchHold(t, r, hatch, p)
}

func checkHatchHold(t *testing.T, r *Raid, hatch *Gate, p *Pilot) {
	t.Helper()
	p.input = Input{Use: true}
	for range holdTicks - 1 {
		r.step()
	}
	r.Rows[roadY+2][int(hatch.X)] = 's'
	r.step()
	if p.Status != "live" || p.Hold != 0 || hatch.Wait != inactive {
		t.Fatal("extracted through reburial")
	}
	r.Rows[roadY+2][int(hatch.X)] = '.'
	for range holdTicks {
		r.step()
	}
	if p.Status != "secured" {
		t.Fatal("no maintenance extraction")
	}
}

func TestRecoveryRoute(t *testing.T) {
	r := gameRoom(10, false, true)
	r.Drones = nil
	p := operator(r.Starts[0])
	p.Cargo = 3
	r.Players["1"] = p
	initial := len(r.exits)
	for i, g := range r.Gates {
		r.checkRecovery()
		if len(r.exits) != initial {
			t.Fatal("unnecessary recovery exit")
		}
		if i%2 == 0 {
			r.strut(int(g.X)-22, roadY-16, roadY)
		} else {
			r.Rows[int(g.Y)][int(g.X)] = '#'
		}
	}
	r.Ticks = 400*hz + 1
	r.step()
	snap := r.snapshot("1")
	if snap.Exit.Kind != recoveryExit || !r.safePad(snap.Exit.Point) || !snap.CanExtract {
		t.Fatal("missing recovery", snap.Exit)
	}
	original := snap.Exit
	r.Rows[int(original.Y)][int(original.X)] = '#'
	r.checkRecovery()
	replacement := r.snapshot("1").Exit
	if replacement.Kind != recoveryExit || !r.safePad(replacement.Point) || replacement.Point == original.Point {
		t.Fatal("buried fallback", replacement)
	}
	p.Point = replacement.Point
	for range holdTicks {
		r.step()
	}
	if p.Status != "secured" {
		t.Fatal("stranded pilot", p.Status)
	}
}

func TestExitHoldAndMission(t *testing.T) {
	r := newRaid(15)
	g := r.Gates[0]
	p := operator(g.Point)
	if r.atGate(p) {
		t.Fatal("empty exit")
	}
	p.Mission = 1
	p.Kills = contracts[1].Target
	r.equipment(p)
	if !r.atGate(p) || p.Cargo != 0 || p.Bonus == 0 {
		t.Fatal("contract token ignored")
	}
	for range holdTicks - 1 {
		r.holdExit(p)
	}
	p.Point = r.Gates[1].Point
	r.holdExit(p)
	if p.Hold != 1 {
		t.Fatal("hold carried between gates")
	}
	p.input.Use = false
	r.holdExit(p)
	if p.Hold != 0 {
		t.Fatal("cancel failed")
	}
	if len(room(3, true).exits) != 0 {
		t.Fatal("Frontier exits leaked to Vault")
	}
}

func TestAuxiliaryExitsPreserveLastGate(t *testing.T) {
	r := newRaid(17)
	r.Gates = r.Gates[:1]
	r.exits[0].Wait = 0
	r.blastGates(r.Gates[0].Point, 16, 5000, true)
	if len(r.Gates) != 1 || r.Gates[0].HP != 1 {
		t.Fatal("lift disabled last gate protection")
	}
}
