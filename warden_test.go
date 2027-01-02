package main

import (
	"math"
	"testing"
)

func guardianIndices(drones []Drone) []int {
	var out []int
	for i := range drones {
		if isGuardian(drones[i].Kind) {
			out = append(out, i)
		}
	}
	return out
}

func firstDepot(t *testing.T, w World) landmark {
	t.Helper()
	for _, area := range w.Chart {
		for _, s := range area.Sites {
			if s.ID == "machine_depot" {
				return s
			}
		}
	}
	t.Fatal("missing machine_depot landmark")
	return landmark{}
}

func TestGuardianFormatAndTierRouting(t *testing.T) {
	fastFrontier := room(32, false)
	idx := guardianIndices(fastFrontier.Drones)
	if len(idx) != 1 {
		t.Fatalf("expected 1 Frontier Fast guardian, got %d", len(idx))
	}
	w := &fastFrontier.Drones[idx[0]]
	depot := firstDepot(t, fastFrontier.World)
	if w.Kind != warden || w.HP != 900 || w.MaxHP != 900 {
		t.Fatalf("bad Frontier Fast warden: %+v", w)
	}
	if w.distance(depot.Panel) > 25 || !fastFrontier.fitsEnemy(hullFor(w), w.X, w.Y) {
		t.Fatalf("warden not anchored cleanly at depot: pos=%v panel=%v", w.Point, depot.Panel)
	}
	depthsFrontier := regionalRaid(32, roomKey{true, false, depths, "", 0}, 4)
	dIdx := guardianIndices(depthsFrontier.Drones)
	if len(dIdx) != 1 || depthsFrontier.Drones[dIdx[0]].Kind != warden || depthsFrontier.quietRoad(depthsFrontier.Drones[dIdx[0]].Point) {
		t.Fatalf("expected Frontier Real Depths warden off quiet road, got %v", dIdx)
	}
	for _, vault := range []*Raid{room(32, true), regionalRaid(32, roomKey{true, true, depths, "", 0}, 4)} {
		if vIdx := guardianIndices(vault.Drones); len(vIdx) != 1 || vault.Drones[vIdx[0]].Kind != leviathan || vault.Drones[vIdx[0]].HP != 750 {
			t.Fatalf("expected Vault leviathan 750 HP, got %v", vIdx)
		}
	}
	checkNoEarlyTierGuardians(t)
	checkWardenFallbackSpawn(t)
}

func checkNoEarlyTierGuardians(t *testing.T) {
	t.Helper()
	for _, tier := range []int{foothills, mines} {
		for _, compact := range []bool{false, true} {
			r := regionalRaid(32, roomKey{true, compact, tier, "", 0}, 4)
			if ids := guardianIndices(r.Drones); len(ids) != 0 {
				t.Fatalf("tier %d compact=%v should have 0 guardians, got %d", tier, compact, len(ids))
			}
			r.Players["p"] = &Pilot{Point: r.Starts[0], Status: "live", HP: 100}
			if r.snapshot("p").Boss != nil {
				t.Fatalf("tier %d compact=%v exposed Boss HUD", tier, compact)
			}
		}
	}
}

func checkWardenFallbackSpawn(t *testing.T) {
	t.Helper()
	w := generate(32)
	w.Chart, w.Drones = nil, nil
	hookSpawnGuardian(&w)
	ids := guardianIndices(w.Drones)
	want := Point{float64(district + baseX), float64(spawnY - 28)}
	if len(ids) != 1 || w.Drones[ids[0]].Kind != warden || w.Drones[ids[0]].distance(want) > 8 {
		t.Fatalf("fallback spawn wrong: ids=%v drones=%+v", ids, w.Drones)
	}
}

func TestWardenParticipantScalingAndCollapseResilience(t *testing.T) {
	r := newRaid(32)
	r.Drones = []Drone{r.Drones[guardianIndices(r.Drones)[0]]}
	b := &r.Drones[0]
	p1 := &Pilot{Point: Point{b.X - 18, b.Y}, Status: "live", HP: 100}
	r.Players = map[string]*Pilot{
		"p1":   p1,
		"p2":   {Point: Point{b.X + 25, b.Y}, Status: "live", HP: 100},
		"p3":   {Point: Point{b.X + 75, b.Y}, Status: "live", HP: 100},
		"far":  {Point: Point{b.X + 120, b.Y}, Status: "live", HP: 100},
		"dead": {Point: Point{b.X + 6, b.Y}, Status: "lost", HP: 0},
	}
	r.damageDrone(0, 20, p1)
	if !b.scaled || b.MaxHP != 1620 || b.HP != 1600 {
		t.Fatalf("3-pilot scaling mismatch: scaled=%v hp=%d/%d", b.scaled, b.HP, b.MaxHP)
	}
	p4 := &Pilot{Point: Point{b.X - 10, b.Y}, Status: "live", HP: 100}
	r.Players["p4"] = p4
	r.damageDrone(0, 20, p4)
	if b.MaxHP != 1620 || b.HP != 1580 {
		t.Fatalf("late arrival rescaled warden: hp=%d/%d", b.HP, b.MaxHP)
	}
	checkWardenFourPilotCap(t)
	checkWardenCollapseResilience(t, r, p1)
}

func checkWardenFourPilotCap(t *testing.T) {
	t.Helper()
	r := newRaid(32)
	r.Drones = []Drone{r.Drones[guardianIndices(r.Drones)[0]]}
	b := &r.Drones[0]
	for i := range 5 {
		r.Players[string(rune('a'+i))] = &Pilot{Point: Point{b.X + float64(i*6-12), b.Y}, Status: "live", HP: 100}
	}
	r.damageDrone(0, 10, r.Players["a"])
	if b.MaxHP != 1980 || b.HP != 1970 {
		t.Fatalf("4-pilot cap mismatch: hp=%d/%d", b.HP, b.MaxHP)
	}
}

func checkWardenCollapseResilience(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	b := &r.Drones[0]
	homeY := b.home.Y
	r.clearBox(int(b.X)-24, int(b.X)+24, int(b.Y)-2, r.H-2)
	r.fragment(Point{b.X, b.Y - 1}, Point{0, 2.5}, "rock", 3.2)
	r.killEffect(p, b.Point, "arc")
	r.crushUnderGate(Gate{Point: Point{b.X, b.Y - gateBaseY + 0.5}}, map[*Pilot]bool{})
	for range 90 {
		r.Ticks--
		r.debris()
		r.hunt()
	}
	if len(r.Drones) != 1 || r.Drones[0].Kind != warden || r.Drones[0].HP <= 0 {
		t.Fatalf("warden did not survive floor collapse: %+v", r.Drones)
	}
	if r.Drones[0].Y >= float64(r.H-10) || r.Drones[0].Y > homeY+24 {
		t.Fatalf("warden fell off-world or failed hover recovery: y=%.2f homeY=%.2f", r.Drones[0].Y, homeY)
	}
}

func TestWardenPhasesWeakPointsAndLastAvalancheDrop(t *testing.T) {
	r := newRaid(32)
	r.Drones = []Drone{r.Drones[guardianIndices(r.Drones)[0]]}
	r.Caches, r.Ore, r.Cores = nil, nil, nil
	p1 := &Pilot{Point: Point{r.Drones[0].X - 24, r.Drones[0].Y}, Status: "live", HP: 100}
	r.Players = map[string]*Pilot{"p1": p1}
	checkWardenPhase1WeakPoints(t, r, p1)
	checkWardenBurstAndStomp(t, r, p1)
	checkWardenBreachAndBarrage(t, r, p1)
	checkWardenReactorVent(t, r, p1)
	checkWardenKillAndWreck(t, r, p1)
}

func checkWardenPhase1WeakPoints(t *testing.T, r *Raid, p1 *Pilot) {
	t.Helper()
	b := &r.Drones[0]
	b.cool = 0
	r.hunt()
	if b.State != "windup" || b.windup != 24 || b.weakKind != "legs" || b.weakPoint == nil {
		t.Fatalf("phase 1 burst wrong: state=%s windup=%d kind=%s", b.State, b.windup, b.weakKind)
	}
	if math.Abs(b.weakPoint.Y-(b.Y+2.2)) > 0.05 {
		t.Fatalf("leg weak point offset mismatch: wp=%v body=%v", b.weakPoint, b.Point)
	}
	hud := hookGuardianHUD(r)
	if hud == nil || hud.Kind != warden || hud.Name != "The Warden" || hud.WeakKind != "legs" || hud.Phase != 1 {
		t.Fatalf("unexpected phase 1 HUD: %+v", hud)
	}
	before := b.HP
	p1.input.Aim = Point{b.X, b.Y - 2.2}
	r.damageDrone(0, 40, p1)
	if before-b.HP != 40 {
		t.Fatalf("torso hit scaled unexpectedly: delta=%d", before-b.HP)
	}
	before = b.HP
	p1.input.Aim = *b.weakPoint
	r.damageDrone(0, 40, p1)
	if before-b.HP != 60 {
		t.Fatalf("leg weakpoint expected 1.5x (60), got %d", before-b.HP)
	}
	if direct := hookWardenWeakPoint(r, b, Point{b.weakPoint.X + 2.0, b.weakPoint.Y}, 40, &Pilot{}); direct != 60 {
		t.Fatalf("direct weakpoint hit within 2.4 tiles expected 60, got %d", direct)
	}
}

func checkWardenBurstAndStomp(t *testing.T, r *Raid, p1 *Pilot) {
	t.Helper()
	b := &r.Drones[0]
	oldSkill := hookSkillWeakPoint
	hookSkillWeakPoint = func(*Pilot) float64 { return 1.15 }
	before := b.HP
	r.damageDrone(0, 40, p1)
	hookSkillWeakPoint = oldSkill
	if before-b.HP != 69 {
		t.Fatalf("skill weakpoint bonus expected 69, got %d", before-b.HP)
	}
	r.shots = nil
	for range 45 {
		r.hunt()
	}
	if len(r.shots) != 4 {
		t.Fatalf("expected 4 kinetic burst shots, got %d", len(r.shots))
	}
	p1.Point = Point{b.X - 9, b.Y}
	p1.HP, p1.vx, b.cool, b.windup, b.burst, b.phase = 100, 0, 0, 0, 0, 0
	for range 22 {
		r.hunt()
	}
	if p1.HP >= 100 || p1.vx >= 0 {
		t.Fatalf("seismic stomp failed: hp=%d vx=%.2f", p1.HP, p1.vx)
	}
}

func checkWardenBreachAndBarrage(t *testing.T, r *Raid, p1 *Pilot) {
	t.Helper()
	b := &r.Drones[0]
	r.Gates = []Gate{{Point: Point{b.X + 4, b.Y}, HP: 1, MaxHP: gateMaxHP, ID: 1}}
	p1.Point, p1.HP = Point{b.X - 28, b.Y}, 100
	b.HP = b.MaxHP/2 - 1
	b.cool, b.windup, b.burst, b.State = 0, 0, 0, "patrol"
	r.shots = nil
	r.hunt()
	if len(r.Gates) != 1 || r.Gates[0].HP != 1 {
		t.Fatalf("phase 2 breach violated final-gate protection: %+v", r.Gates)
	}
	if b.State != "barrage" {
		t.Fatalf("expected phase 2 barrage windup, got %s", b.State)
	}
	for range 30 {
		r.hunt()
		if b.State == "vent" {
			break
		}
	}
	if len(r.shots) != 5 || r.shots[0].Style != "siege" {
		t.Fatalf("expected 5 siege barrage shells, got %d", len(r.shots))
	}
}

func checkWardenReactorVent(t *testing.T, r *Raid, p1 *Pilot) {
	t.Helper()
	b := &r.Drones[0]
	if b.State != "vent" || b.windup != 75 || b.weakKind != "reactor" || b.weakPoint == nil {
		t.Fatalf("expected 75-tick reactor vent: state=%s windup=%d kind=%s", b.State, b.windup, b.weakKind)
	}
	hud := hookGuardianHUD(r)
	if hud == nil || hud.Phase != 2 || hud.WeakKind != "reactor" || hud.State != "vent" {
		t.Fatalf("unexpected phase 2 HUD: %+v", hud)
	}
	before := b.HP
	p1.input.Aim = *b.weakPoint
	r.damageDrone(0, 40, p1)
	if before-b.HP != 70 {
		t.Fatalf("reactor weakpoint expected 1.75x (70), got %d", before-b.HP)
	}
}

func checkWardenKillAndWreck(t *testing.T, r *Raid, p1 *Pilot) {
	t.Helper()
	b := &r.Drones[0]
	p2 := &Pilot{Point: Point{b.X + 20, b.Y}, Status: "live", HP: 100}
	r.Players["p2"] = p2
	r.damageDrone(0, 120, p2)
	r.damageDrone(0, b.HP+100, p1)
	r.hunt()
	if r.snapshot("p1").Boss != nil || !p1.credits.guardian || !p2.credits.guardian {
		t.Fatalf("warden kill credit failed: p1=%v p2=%v", p1.credits.guardian, p2.credits.guardian)
	}
	foundAvalanche := false
	for _, c := range r.Caches {
		if c.Gear == lastAvalancheID {
			foundAvalanche = true
		}
	}
	if !foundAvalanche {
		t.Fatalf("warden wreck missing Last Avalanche (%d): %+v", lastAvalancheID, r.Caches)
	}
	cargo1, cores1, kills1 := p1.Cargo, p1.Cores, p1.Kills
	r.hunt()
	if r.bossDamage != nil || p1.Cargo != cargo1 || p1.Cores != cores1 || p1.Kills != kills1 {
		t.Fatalf("duplicate payout after warden death")
	}
}
