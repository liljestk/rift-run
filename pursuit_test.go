// Check persistent Hunter durability, flank loop, LOS suppressive bolts, Option B no-respawn, and Downed hold.
package main

import "testing"

func TestCore(t *testing.T) {
	r := newRaid(5)
	p := deploy(Input{Mission: 2}, Profile{})
	p.Point = r.Cores[0]
	r.collect(&p)
	r.collect(&p)
	if p.Cores != 1 || p.Bonus != contracts[2].Bonus || p.Cargo != coreValue {
		t.Fatal(p)
	}
	r.stepPursuit(&p)
	r.Players["1"] = &p
	p.Dash = 30
	assertInitialHunter(t, r, &p)
	assertNoTimerRespawnAndRearm(t, r, &p)
}

func assertInitialHunter(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	if p.Hunter == nil || p.Hunter.HP != hunterBaseHP || p.Hunter.MaxHP != hunterBaseHP {
		t.Fatalf("expected %d/%d hunter, got %+v", hunterBaseHP, hunterBaseHP, p.Hunter)
	}
	if !r.intercept(p, p.Hunter.Point) || p.Hunter == nil || p.Hunter.HP != hunterBaseHP-tools[p.Gear].Damage {
		t.Fatalf("single pulse hit broke hunter HP: %+v", p.Hunter)
	}
	oreBefore := len(r.Ore)
	for p.Hunter != nil {
		r.intercept(p, p.Hunter.Point)
	}
	if !p.HunterCleared || !p.record.HunterKill || p.Dash != 0 || p.Kills != 1 || len(r.Ore) != oreBefore+3 {
		t.Fatalf("hunter kill state mismatch: cleared=%v rec=%+v dash=%d kills=%d ore=%d/%d",
			p.HunterCleared, p.record, p.Dash, p.Kills, len(r.Ore), oreBefore+3)
	}
}

func assertNoTimerRespawnAndRearm(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	for range 30 * hz {
		r.stepPursuit(p)
		if p.Hunter != nil {
			t.Fatal("destroyed hunter respawned without new Core pickup")
		}
	}
	p.receiveCores(1, false)
	if p.HunterCleared {
		t.Fatal("new Core did not clear HunterCleared")
	}
	for range pursuitDelay {
		r.stepPursuit(p)
		if p.Hunter != nil {
			t.Fatal("rearmed Fast hunter spawned before grace delay")
		}
	}
	r.stepPursuit(p)
	wantHP := hunterBaseHP + hunterCoreHP + hunterStepHP
	if p.Hunter == nil || p.Hunter.HP != wantHP || p.Hunter.MaxHP != wantHP {
		t.Fatalf("rearmed hunter HP mismatch: got %+v want %d", p.Hunter, wantHP)
	}
}

func TestDive(t *testing.T) {
	for _, dodge := range []bool{false, true} {
		checkHunterDiveCycle(t, dodge)
	}
}

func checkHunterDiveCycle(t *testing.T, dodge bool) {
	t.Helper()
	r := auditLab(180, 120)
	p := deploy(Input{}, Profile{})
	p.Point = Point{80, 60}
	p.Cores = 1
	r.Players["p"] = &p
	r.stepPursuit(&p)
	p.Hunter.HP -= 30
	startSide := p.Hunter.side
	for range chargeTicks {
		r.stepPursuit(&p)
	}
	if p.Hunter.Dive != diveTicks {
		t.Fatal("missing dive")
	}
	if dodge {
		p.Evade = diveTicks
	}
	for range diveTicks {
		if p.Hunter.Dive == 0 {
			break
		}
		r.stepPursuit(&p)
	}
	if (p.HP == baseHP) != dodge {
		t.Fatalf("dodge=%v unexpected hp=%d", dodge, p.HP)
	}
	if p.Hunter == nil || p.Hunter.HP != hunterBaseHP-30 || p.Hunter.Flank != flankTicks || p.Hunter.side == startSide {
		t.Fatalf("post-dive flank persistence wrong: %+v", p.Hunter)
	}
	for range flankTicks {
		r.stepPursuit(&p)
	}
	if p.Hunter == nil || p.Hunter.Charge != chargeTicks {
		t.Fatalf("hunter did not return to Charge after Flank: %+v", p.Hunter)
	}
}

func TestHunterSuppressiveBoltLOS(t *testing.T) {
	r := auditLab(180, 120)
	p := deploy(Input{}, Profile{})
	p.Point = Point{80, 60}
	p.Cores = 1
	r.Players["p"] = &p
	r.stepPursuit(&p)
	for range chargeTicks {
		r.stepPursuit(&p)
	}
	if len(r.shots) != 1 || !r.shots[0].Hostile || r.shots[0].cause != "hunter" || r.shots[0].damage != hunterBoltDamage {
		t.Fatalf("open-air charge should fire 1 hunter bolt, got %+v", r.shots)
	}
	checkMultiCoreAndWallLOS(t)
}

func checkMultiCoreAndWallLOS(t *testing.T) {
	t.Helper()
	r2 := auditLab(180, 120)
	p2 := deploy(Input{}, Profile{})
	p2.Point, p2.Cores = Point{80, 60}, 2
	r2.Players["p"] = &p2
	r2.stepPursuit(&p2)
	for range p2.Hunter.Charge {
		r2.stepPursuit(&p2)
	}
	if len(r2.shots) != 2 {
		t.Fatalf("2-core charge should fire 2 bolts, got %d", len(r2.shots))
	}
	r3 := auditLab(180, 120)
	p3 := deploy(Input{}, Profile{})
	p3.Point, p3.Cores = Point{80, 60}, 1
	r3.Players["p"] = &p3
	r3.stepPursuit(&p3)
	wallX := int((p3.X + p3.Hunter.X) / 2)
	for y := 20; y < 90; y++ {
		r3.Rows[y][wallX] = '#'
	}
	for range chargeTicks {
		r3.stepPursuit(&p3)
	}
	if len(r3.shots) != 0 {
		t.Fatalf("wall did not block hunter bolt: %+v", r3.shots)
	}
	for range diveTicks {
		r3.stepPursuit(&p3)
	}
	if p3.HP != baseHP-hunterDamage {
		t.Fatalf("dive did not phase through wall: hp=%d want %d", p3.HP, baseHP-hunterDamage)
	}
}

func TestHunterMidChaseEscalationAndThirdPartyKill(t *testing.T) {
	r := auditLab(180, 120)
	victim, ally := deploy(Input{}, Profile{}), deploy(Input{}, Profile{})
	victim.Point, ally.Point = Point{70, 60}, Point{80, 60}
	victim.Cores, ally.Cores = 1, 1
	r.Players["v"], r.Players["a"] = &victim, &ally
	r.stepPursuit(&victim)
	r.stepPursuit(&ally)
	victim.Hunter.HP -= 30
	victim.receiveCores(1, false)
	if victim.Hunter == nil || victim.Hunter.MaxHP != hunterBaseHP+hunterCoreHP || victim.Hunter.HP != hunterBaseHP-30+hunterCoreHP {
		t.Fatalf("mid-chase Core escalation wrong: %+v", victim.Hunter)
	}
	r.hitHunter(&ally, &victim, 500, victim.Hunter.Point, "")
	if victim.Hunter != nil || !victim.HunterCleared {
		t.Fatalf("third-party kill did not clear victim pursuit: %+v cleared=%v", victim.Hunter, victim.HunterCleared)
	}
	if !ally.record.HunterKill || ally.Hunter == nil || ally.HunterCleared {
		t.Fatalf("third-party kill corrupted ally state: rec=%+v hunter=%+v cleared=%v", ally.record, ally.Hunter, ally.HunterCleared)
	}
}

func TestHunterDownedBleedoutAndHold(t *testing.T) {
	r := m4SectorRaid(15000)
	pv, pr := standingTestProfile(0, 0), standingTestProfile(0, 0)
	v, rev := standingTestPilot(&pv, Point{60, 40}), standingTestPilot(&pr, Point{63, 40})
	v.HP, v.Cores = 10, 1
	r.Players["v"], r.Players["rev"] = v, rev
	r.stepPursuit(v)
	v.Hunter.Charge, v.Hunter.Target = 1, v.Point
	r.stepPursuit(v)
	for range diveTicks {
		r.stepPursuit(v)
	}
	if v.Status != "live" || v.pilotM4.downedTicks != downedDurationTicks || v.HP != 1 {
		t.Fatalf("lethal hunter dive bypassed Real Sector downed bleedout: status=%s dt=%d hp=%d", v.Status, v.pilotM4.downedTicks, v.HP)
	}
	r.shots = nil
	rev.input.Use = true
	for range reviveBaseTicks {
		r.stepPursuit(v)
		stepDowned(r, v)
		if len(r.shots) != 0 || (v.Hunter != nil && (v.Hunter.Dive > 0 || v.Hunter.Charge > 0)) {
			t.Fatalf("hunter attacked downed pilot: shots=%d hunter=%+v", len(r.shots), v.Hunter)
		}
	}
	if v.pilotM4.downedTicks != 0 || v.HP != downedReviveHP {
		t.Fatalf("revive failed under hunter hold: dt=%d hp=%d", v.pilotM4.downedTicks, v.HP)
	}
	for range flankTicks + 2 {
		r.stepPursuit(v)
	}
	if v.Hunter == nil || v.Hunter.Charge == 0 {
		t.Fatalf("hunter failed to resume after revive: %+v", v.Hunter)
	}
}

func verifyHunterFarmCap(t *testing.T) {
	t.Helper()
	r2 := auditLab(140, 100)
	r2.Real = true
	for x := 5; x < 130; x++ {
		r2.Rows[60][x] = '#'
	}
	p2 := deploy(Input{Real: true}, Profile{})
	p2.Point, p2.Grounded = Point{60, 58.5}, true
	p2.receiveCores(1, true)
	r2.Players["p"] = &p2
	for range 30 * hz {
		p2.input = Input{}
		if p2.Hunter != nil {
			p2.input = Input{Fire: true, Aim: p2.Hunter.Point}
		}
		r2.step()
	}
	if p2.Kills != 1 || !p2.HunterCleared {
		t.Fatalf("single core spawned extra hunters: kills=%d cleared=%v", p2.Kills, p2.HunterCleared)
	}
	for range maxHunterRewardKills + 1 {
		p2.receiveCores(1, true)
		p2.delay = 0
		r2.stepPursuit(&p2)
		if p2.Hunter != nil {
			r2.hitHunter(&p2, &p2, 500, p2.Hunter.Point, "")
		}
	}
	rep := p2.extraction()
	if p2.record.HunterExcess == 0 || rep.rankXP(false, false) == 0 || rep.Breakdown.Field > maxHunterRewardKills*5 {
		t.Fatalf("hunter farming bypassed cap: kills=%d excess=%d fieldXP=%d", p2.Kills, p2.record.HunterExcess, rep.Breakdown.Field)
	}
}

func TestDash(t *testing.T) {
	p := deploy(Input{}, Profile{})
	p.input.Dash = true
	p.input.Aim = Point{spawnX + 10, spawnY}
	p.dash()
	if p.vx != maxSpeed || p.Evade != dashTicks {
		t.Fatal(p)
	}
	left := p.Dash
	p.dash()
	if p.Dash != left-1 {
		t.Fatal("dash repeated")
	}
}
