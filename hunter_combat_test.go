// Hunter combat regressions: LOS bolts, mid-chase Core escalation, third-party kills,
// Real Sector Downed hold, single gore emission, Handgun swap isolation, and farm cap.
package main

import "testing"

func TestHunterSuppressiveBoltLOS(t *testing.T) {
	r := auditLab(180, 120)
	p := deploy(Input{}, Profile{})
	p.Point, p.Cores = Point{80, 60}, 1
	r.Players["p"] = &p
	r.stepPursuit(&p)
	for range chargeTicks {
		r.stepPursuit(&p)
	}
	if len(r.shots) != 1 || !r.shots[0].Hostile || r.shots[0].cause != "hunter" || r.shots[0].damage != hunterBoltDamage {
		t.Fatalf("open-air charge should fire 1 hunter bolt, got %+v", r.shots)
	}
	checkMultiCoreAndWallLOS(t)
	checkRockEdgeNoBolt(t)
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

func checkRockEdgeNoBolt(t *testing.T) {
	t.Helper()
	r := auditLab(180, 120)
	p := deploy(Input{}, Profile{})
	p.Point, p.Cores = Point{80, 60}, 1
	r.Players["p"] = &p
	r.stepPursuit(&p)
	r.Rows[int(p.Hunter.Y)][int(p.Hunter.X)] = '#'
	for range chargeTicks {
		r.stepPursuit(&p)
	}
	if len(r.shots) != 0 {
		t.Fatalf("hunter fired bolt from inside solid rock: %+v", r.shots)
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
	victim.Hunter.MaxHP, victim.Hunter.HP = 150, 110
	victim.receiveCores(1, false)
	if victim.Hunter.MaxHP != hunterMaxHP || victim.Hunter.HP != 120 {
		t.Fatalf("clamped mid-chase Core healed hunter: got %d/%d want 120/%d", victim.Hunter.HP, victim.Hunter.MaxHP, hunterMaxHP)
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

func TestHunterSingleGoreAndHandgunSwap(t *testing.T) {
	r := auditLab(180, 120)
	for x := 40; x <= 120; x++ {
		r.Rows[65][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point, p.Grounded, p.Cores = Point{80, 62.5}, true, 1
	r.Players["p"] = &p
	r.stepPursuit(&p)
	p.Hunter.Charge, p.Hunter.Target = 1, p.Point
	r.stepPursuit(&p)
	r.gore = nil
	for range diveTicks {
		r.step()
		if p.HP < baseHP {
			break
		}
	}
	if len(r.gore) != 1 {
		t.Fatalf("expected 1 GoreEvent on hunter dive hit, got %d", len(r.gore))
	}
	p.Gear = 1
	hpBefore := p.Hunter.HP
	r.strike(&p, p.Hunter.Point, handgunID)
	if p.Hunter.HP != hpBefore-tools[handgunID].Damage {
		t.Fatalf("handgun strike inherited swapped weapon damage: hp=%d want %d", p.Hunter.HP, hpBefore-tools[handgunID].Damage)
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
