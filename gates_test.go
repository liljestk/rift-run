// Verify physics motion, heavy armor, destruction, and last-gate protection for extraction gates.
package main

import "testing"

func TestGatePhysicsAndFall(t *testing.T) {
	r := rig()
	r.Gates = []Gate{newGate(40, 56, 1), newGate(20, 56, 2)}
	for range 10 {
		r.updateGates()
	}
	if r.Gates[0].Y != 56 {
		t.Fatalf("resting gate drifted: %+v", r.Gates[0])
	}
	// Drop a gate from high above onto the floor at y=60 (rests at y=56).
	r.Gates[0].Y = 20
	r.Drones = []Drone{spawnDrone(Point{40, 44}, "scout")}
	for range 55 {
		r.updateGates()
	}
	g := r.Gates[0]
	if g.Y < 55.5 || g.Y > 56.5 {
		t.Fatalf("falling gate did not settle on floor: y=%.2f", g.Y)
	}
	if g.HP >= gateMaxHP {
		t.Fatalf("high-speed fall should deal minor impact damage: hp=%d", g.HP)
	}
	if len(r.Drones) != 0 {
		t.Fatal("falling gate did not crush drone underneath")
	}
	// Blast impulse should shove and tilt the gate.
	beforeX := r.Gates[0].X
	r.impulses = append(r.impulses, shock{Point: Point{beforeX - 4, 56}, reach: 14})
	r.updateGates()
	if r.Gates[0].X <= beforeX || r.Gates[0].Angle == 0 {
		t.Fatalf("gate did not react to blast impulse: %+v", r.Gates[0])
	}
}

func TestGateDurabilityAndLastGateProtection(t *testing.T) {
	r := rig()
	r.Gates = []Gate{newGate(40, 56, 1), newGate(20, 56, 2)}
	// Light weapons glance off armor.
	r.hitGate(Point{40, 56}, 18, false)
	if r.Gates[0].HP != gateMaxHP {
		t.Fatalf("light hit bypassed gate armor: hp=%d", r.Gates[0].HP)
	}
	// Single heavy blast only chips a fraction of HP.
	r.blastGates(Point{40, 56}, 12, 92, true)
	if r.Gates[0].HP >= gateMaxHP || r.Gates[0].HP < gateMaxHP-100 {
		t.Fatalf("unexpected heavy blast damage: hp=%d", r.Gates[0].HP)
	}
	// Sustained heavy bombardment destroys the first gate and spawns debris.
	for range 20 {
		r.blastGates(Point{40, 56}, 12, 92, true)
	}
	if len(r.Gates) != 1 || r.Gates[0].ID != 2 || len(r.rubble) == 0 {
		t.Fatalf("gate destruction failed: gates=%+v rubble=%d", r.Gates, len(r.rubble))
	}
	// Last remaining gate cannot be destroyed below 1 HP.
	for range 30 {
		r.blastGates(Point{20, 56}, 12, 92, true)
	}
	if len(r.Gates) != 1 || r.Gates[0].HP != 1 {
		t.Fatalf("last gate was not protected: %+v", r.Gates)
	}
}
