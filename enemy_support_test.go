// Tests for Shield Carrier directional barrier and Repair Drone healing/LOS behavior.
package main

import (
	"bytes"
	"testing"
)

func supportArena() *Raid {
	r := &Raid{World: World{W: 160, H: 80, Compact: true}, Players: map[string]*Pilot{}, Ticks: 600, Hz: hz}
	for y := 0; y < r.H; y++ {
		tile := byte('.')
		if y >= 60 {
			tile = '#'
		}
		r.Rows = append(r.Rows, bytes.Repeat([]byte{tile}, r.W))
	}
	return r
}

func TestShieldCarrierFrontAbsorptionAndBreak(t *testing.T) {
	r := supportArena()
	sc := spawnDrone(Point{60, 58}, "shield_carrier")
	sc.Facing = 1
	sc.ShieldAngle = 0
	sc.Y = 60 - hullFor(&sc).sole
	if sc.ShieldMax != 80 || sc.ShieldHP != 80 {
		t.Fatalf("expected ShieldMax/ShieldHP=80 on spawn, got %d/%d", sc.ShieldHP, sc.ShieldMax)
	}
	r.Drones = []Drone{sc}
	front := &Pilot{Point: Point{80, 58}, Status: "live", HP: 100}
	r.Players["p"] = front

	r.damageDrone(0, 30, front)
	if r.Drones[0].ShieldHP != 50 || r.Drones[0].HP != sc.MaxHP {
		t.Fatalf("front hit did not absorb into shield: shield=%d hp=%d", r.Drones[0].ShieldHP, r.Drones[0].HP)
	}
	if r.Drones[0].attacker != front {
		t.Fatal("shielded front hit should still provoke shield carrier")
	}
	// Break shield with remaining 50 damage.
	r.damageDrone(0, 50, front)
	if r.Drones[0].ShieldHP != 0 || r.Drones[0].shieldDown != 5*hz {
		t.Fatalf("expected broken shield with 5s downtime, got hp=%d down=%d", r.Drones[0].ShieldHP, r.Drones[0].shieldDown)
	}
	// Hit while shield is down damages HP directly.
	r.damageDrone(0, 15, front)
	if r.Drones[0].HP != sc.MaxHP-15 {
		t.Fatalf("hit while shield down did not hurt HP: got %d want %d", r.Drones[0].HP, sc.MaxHP-15)
	}
	// Recover full shield after 5 * hz ticks.
	r.Players = map[string]*Pilot{}
	r.Drones[0].attacker = nil
	for range 5 * hz {
		r.Ticks--
		r.hunt()
	}
	if r.Drones[0].shieldDown != 0 || r.Drones[0].ShieldHP != 80 {
		t.Fatalf("shield did not recover after 5s: down=%d hp=%d", r.Drones[0].shieldDown, r.Drones[0].ShieldHP)
	}
}

func TestShieldCarrierBackArcAndPierce(t *testing.T) {
	r := supportArena()
	sc := spawnDrone(Point{60, 58}, "shield_carrier")
	sc.Facing = 1
	sc.ShieldAngle = 0
	r.Drones = []Drone{sc}
	back := &Pilot{Point: Point{40, 58}, Status: "live", HP: 100}
	front := &Pilot{Point: Point{80, 58}, Status: "live", HP: 100}
	r.Players["back"] = back
	r.Players["front"] = front

	prevHook := hookSkillWeakPoint
	hookSkillWeakPoint = func(*Pilot) float64 { return 1.5 }
	defer func() { hookSkillWeakPoint = prevHook }()

	r.damageDrone(0, 20, back)
	if r.Drones[0].ShieldHP != 80 || r.Drones[0].HP != sc.MaxHP-30 {
		t.Fatalf("back-arc hit should bypass shield and scale by weak-point hook: shield=%d hp=%d", r.Drones[0].ShieldHP, r.Drones[0].HP)
	}
	// Piercing damage (collapse chunks) bypasses shield even from the front.
	hpBefore := r.Drones[0].HP
	r.damageDroneDirect(0, 12, 0, 0, front, true, true)
	if r.Drones[0].ShieldHP != 80 || r.Drones[0].HP != hpBefore-12 {
		t.Fatalf("pierce hit should bypass shield from front: shield=%d hp=%d", r.Drones[0].ShieldHP, r.Drones[0].HP)
	}
}

func TestShieldCarrierProtectsAllies(t *testing.T) {
	r := supportArena()
	sc := spawnDrone(Point{60, 58}, "shield_carrier")
	sc.ID = 10
	sc.Facing = 1
	sc.ShieldAngle = 0
	sheltered := spawnDrone(Point{54, 58}, "walker")
	sheltered.ID = 11
	tooFar := spawnDrone(Point{45, 58}, "walker")
	tooFar.ID = 12
	inFront := spawnDrone(Point{66, 58}, "walker")
	inFront.ID = 13
	r.Drones = []Drone{sc, sheltered, tooFar, inFront}
	front := &Pilot{Point: Point{85, 58}, Status: "live", HP: 100}
	flank := &Pilot{Point: Point{35, 58}, Status: "live", HP: 100}
	r.Players["front"] = front
	r.Players["flank"] = flank

	r.damageDrone(1, 20, front)
	if r.Drones[1].HP != sheltered.MaxHP || r.Drones[0].ShieldHP != 60 {
		t.Fatalf("carrier did not protect ally behind barrier: allyHP=%d shield=%d", r.Drones[1].HP, r.Drones[0].ShieldHP)
	}
	// Flank attack from behind bypasses carrier shield on ally.
	r.damageDrone(1, 10, flank)
	if r.Drones[1].HP != sheltered.MaxHP-10 || r.Drones[0].ShieldHP != 60 {
		t.Fatalf("flank attack should hit sheltered ally: allyHP=%d shield=%d", r.Drones[1].HP, r.Drones[0].ShieldHP)
	}
	// Ally > 10 tiles behind or standing in front is not shielded.
	r.damageDrone(2, 10, front)
	r.damageDrone(3, 10, front)
	if r.Drones[2].HP != tooFar.MaxHP-10 || r.Drones[3].HP != inFront.MaxHP-10 {
		t.Fatalf("out-of-range or front ally should not be shielded: far=%d front=%d", r.Drones[2].HP, r.Drones[3].HP)
	}
}

func TestRepairDroneHealingAndLOS(t *testing.T) {
	r := supportArena()
	rd := spawnDrone(Point{50, 48}, "repair_drone")
	rd.ID = 1
	hurtHigh := spawnDrone(Point{60, 58}, "walker")
	hurtHigh.ID = 2
	hurtHigh.HP = 34 // ~81%
	hurtLow := spawnDrone(Point{64, 58}, "walker")
	hurtLow.ID = 3
	hurtLow.HP = 20 // ~48%
	drifter := spawnDrone(Point{52, 50}, "drifter")
	drifter.ID = 4
	drifter.HP = 5
	boss := spawnDrone(Point{55, 45}, leviathan)
	boss.ID = 5
	boss.HP = 200
	otherRD := spawnDrone(Point{48, 48}, "repair_drone")
	otherRD.ID = 6
	otherRD.HP = 10
	r.Drones = []Drone{rd, hurtHigh, hurtLow, drifter, boss, otherRD}

	for range 30 {
		r.Ticks--
		r.stepSupportDrone(&r.Drones[0], nil, 0)
	}
	if r.Drones[0].RepairTarget != hurtLow.ID {
		t.Fatalf("expected repair drone to pick lowest HP ratio ally (%d), got %d", hurtLow.ID, r.Drones[0].RepairTarget)
	}
	if r.Drones[2].HP != 23 {
		t.Fatalf("expected +3 HP over 30 ticks (3 HP/s), got %d", r.Drones[2].HP)
	}
	if r.Drones[3].HP != 5 || r.Drones[4].HP != 200 || r.Drones[5].HP != 10 {
		t.Fatalf("repair drone healed excluded target: drifter=%d boss=%d otherRD=%d", r.Drones[3].HP, r.Drones[4].HP, r.Drones[5].HP)
	}
	// Block LOS with solid rock wall and verify RepairTarget clears immediately.
	wallX := int((r.Drones[0].X + r.Drones[2].X) / 2)
	for y := 35; y < 60; y++ {
		r.Rows[y][wallX] = '#'
	}
	r.Drones[1].HP = r.Drones[1].MaxHP
	r.stepSupportDrone(&r.Drones[0], nil, 0)
	if r.Drones[0].RepairTarget != 0 {
		t.Fatalf("expected LOS break to clear RepairTarget, got %d", r.Drones[0].RepairTarget)
	}
	// Clear wall, re-acquire, then delete target ally -> RepairTarget clears.
	for y := 35; y < 60; y++ {
		r.Rows[y][wallX] = '.'
	}
	r.stepSupportDrone(&r.Drones[0], nil, 0)
	if r.Drones[0].RepairTarget != hurtLow.ID {
		t.Fatalf("expected re-acquire after wall cleared, got %d", r.Drones[0].RepairTarget)
	}
	r.Drones = []Drone{r.Drones[0]}
	r.stepSupportDrone(&r.Drones[0], nil, 0)
	if r.Drones[0].RepairTarget != 0 {
		t.Fatalf("expected dead/missing target to clear RepairTarget, got %d", r.Drones[0].RepairTarget)
	}
}
