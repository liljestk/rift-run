package main

import (
	"bytes"
	"testing"
)

func retaliationArena(kind string) (*Raid, *Pilot) {
	r := &Raid{World: World{W: 360, H: 100, Compact: true}}
	for y := 0; y < r.H; y++ {
		tile := byte('.')
		if y >= 70 {
			tile = '#'
		}
		r.Rows = append(r.Rows, bytes.Repeat([]byte{tile}, r.W))
	}
	p := &Pilot{Point: Point{125, 68}, Status: "live", HP: 100}
	r.Players = map[string]*Pilot{"shooter": p}
	b := spawnDrone(Point{45, 60}, kind)
	if kind == leviathan {
		b.Y = 45
	} else {
		b.Y = 70 - hullFor(&b).sole
	}
	b.home = b.Point
	r.Drones = []Drone{b}
	return r, p
}

func TestRetaliation(t *testing.T) {
	for kind, spec := range enemySpecs {
		if spec.Neutral || kind == outpostTurretKind {
			continue
		}
		t.Run(kind, func(t *testing.T) {
			r, p := retaliationArena(kind)
			if kind == leviathan {
				p.X = 140
			}
			r.damageDrone(0, 1, p)
			for range retaliationTicks {
				r.Ticks--
				r.hunt()
				if len(r.shots) > 0 || p.HP < 100 {
					return
				}
			}
			t.Fatalf("no attack after distant hit: %+v", r.Drones[0])
		})
	}
}

func TestRetaliationChase(t *testing.T) {
	for _, kind := range []string{"mite", "scout", "leaper", "digger"} {
		r, p := retaliationArena(kind)
		p.X = 90
		p.vx = 1.02
		r.damageDrone(0, 1, p)
		for range 60 {
			p.X += p.vx
			r.hunt()
		}
		if r.Drones[0].distance(p.Point) >= 45 {
			t.Errorf("%s failed to gain on runner: %+v", kind, r.Drones[0])
		}
	}
}

func TestRetaliationFocus(t *testing.T) {
	r, p := retaliationArena("walker")
	b := &r.Drones[0]
	other := &Pilot{Point: Point{60, 68}, Status: "live", HP: 100}
	r.Players["other"] = other
	r.splash(&Shot{Point: b.Point, owner: p}, 4, Tool{Damage: 12})
	r.hunt()
	if b.lastSeen != p.Point {
		t.Fatal("splash attacker lost to nearer pilot")
	}
	for range retaliationTicks {
		r.updateAttacker(b)
	}
	if b.attacker != nil {
		t.Fatal("focus outlived damage timer")
	}
	r.damageDrone(0, 1, p)
	delete(r.Players, "shooter")
	r.hunt()
	if b.attacker != nil || b.lastSeen != other.Point {
		t.Fatal("disconnected attacker retained")
	}
}

func TestTurretTracksThroughCoverWithoutFiring(t *testing.T) {
	r, p := retaliationArena("turret")
	for y := range r.Rows {
		r.Rows[y][75] = '#'
	}
	r.damageDrone(0, 1, p)
	for range 45 {
		r.hunt()
	}
	if len(r.shots) != 0 || r.Drones[0].State != "search" {
		t.Fatal("turret should track without firing into cover")
	}
}

func TestRetaliationLimits(t *testing.T) {
	r, p := retaliationArena(leviathan)
	b := &r.Drones[0]
	r.Compact = false
	b.home = Point{1, 60}
	b.X = 180
	p.X = 240
	r.damageDrone(0, 1, p)
	r.hunt()
	if b.attacker != nil || b.State != "patrol" {
		t.Fatal("damage bypassed boss leash")
	}
	r, p = retaliationArena("drifter")
	r.damageDrone(0, 1, p)
	r.hunt()
	if r.Drones[0].attacker != nil || r.Drones[0].State != "flee" {
		t.Fatal("neutral drifter should flee")
	}
}
