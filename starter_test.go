package main

import (
	"math"
	"testing"
)

func TestRealStarter(t *testing.T) {
	for _, id := range []int{-1, 0, 1, 2, inventorySize - 1, handgunID, handgunID + 1} {
		p := deploy(Input{Real: true, Gear: id}, Profile{})
		if p.Gear != handgunID || p.Backup != handgunID || len(p.Bag) != 0 || p.primary() != 0 {
			t.Fatalf("selection %d did not fall back to free handgun", id)
		}
		r := rig()
		r.track(&p, "run")
		r.Gates = []Gate{newGate(p.X, p.Y, 1)}
		if r.atGate(&p) {
			t.Fatal("starter counted as cargo")
		}
		r.drop(&p)
		if len(r.Caches) != 0 || len(p.transfers()) != 0 {
			t.Fatal("starter entered custody")
		}
	}
	stock := qualified(Profile{})
	stock.Stash[2]++
	p := deploy(Input{Real: true, Gear: 2}, stock)
	if p.Gear != 2 || p.primary() != 2 || len(p.Bag) != 1 {
		t.Fatal("owned primary unavailable")
	}
	p.input.Select = 1
	p.selectSlot()
	if p.Gear != handgunID || p.Slot != 0 {
		t.Fatal("switching to backup restored a beam")
	}
}

func TestOfflineRealStarter(t *testing.T) {
	h := newP2PHub(102)
	if err := h.addPeer("p", "Scout"); err != nil {
		t.Fatal(err)
	}
	h.submit("p", Input{Join: true, Real: true, Gear: 1})
	h.step()
	if p := h.pool.locate("p").Players["p"]; p.Gear != handgunID || len(p.Bag) != 0 {
		t.Fatal("offline Real kit", p)
	}
}

func TestHandgunFlight(t *testing.T) {
	r := rig()
	r.Real = true
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{15, 20}
	target := &Pilot{Point: Point{40, 20}, Status: "live", HP: 100}
	r.Players = map[string]*Pilot{"p": &p, "target": target}
	p.input = Input{Fire: true, Aim: target.Point}
	r.fire(&p)
	if p.Beam != nil || len(r.shots) != 1 || r.shots[0].Gear != handgunID {
		t.Fatal("expected a single pistol round")
	}
	r.advanceShots()
	if target.HP != 100 {
		t.Fatal("instant hit")
	}
	p.pack(3, nil)
	for range 10 {
		r.advanceShots()
	}
	if target.HP != 100-handgunDamage || len(r.shots)+len(r.blasts) != 0 {
		t.Fatal("wrong impact after switching weapons", target.HP)
	}
	r.Rows[20][25] = '#'
	p.input.Select = 1
	for range handgunInterval * 100 {
		r.fire(&p)
		r.advanceShots()
	}
	if p.Fired != 101 || target.HP != 100-handgunDamage || !r.solid(25, 20) {
		t.Fatal("handgun cadence, ammunition or penetration", p.Fired, target.HP)
	}
}

func TestDiggingIsSeparate(t *testing.T) {
	r := rig()
	r.Real = true
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{30, 55}
	p.input = Input{Fire: true, Dig: true, Aim: Point{30, 61}}
	other := &Pilot{HP: 100, Status: "live", Point: Point{30, 57}}
	r.Players = map[string]*Pilot{"miner": &p, "other": other}
	r.fire(&p)
	if r.solid(30, 60) || p.Beam == nil || p.Fired != 0 || len(r.shots) > 0 || other.HP != 100 {
		t.Fatal("dig must only affect terrain")
	}
	p.Point = Point{50, 50}
	p.cooling = 0
	p.input.Aim = Point{50, 60}
	r.fire(&p)
	if !r.solid(50, 60) {
		t.Fatal("dug beyond reach")
	}
	r.Real = false
	p.input.Fire = false
	p.cooling = 0
	p.Point = Point{50, 55}
	r.fire(&p)
	if !r.solid(50, 60) {
		t.Fatal("Real tool in Fast room")
	}
}

func TestRealWalkingSpeed(t *testing.T) {
	r := rig()
	r.Real = true
	p := Pilot{Point: Point{15, 58.5}, HP: 100, Grounded: true, input: Input{Right: true}}
	for range hz {
		p.move(r.World)
	}
	if math.Abs(p.vx-humanWalk) > .001 {
		t.Fatal("walk", p.vx)
	}
	p.input.Boost = true
	for range hz {
		p.move(r.World)
	}
	if math.Abs(p.vx-humanSprint) > .001 {
		t.Fatal("sprint", p.vx)
	}
}
