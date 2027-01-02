// Check Hunter lock, evasion window, interception, Option B no-respawn, and dash reset.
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
	p.Point, p.Cores = Point{80, 60}, 1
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
	assertPostDiveState(t, r, &p, dodge, startSide)
}

func assertPostDiveState(t *testing.T, r *Raid, p *Pilot, dodge bool, startSide float64) {
	t.Helper()
	if (p.HP == baseHP) != dodge {
		t.Fatalf("dodge=%v unexpected hp=%d", dodge, p.HP)
	}
	if !dodge && (p.vx == 0 || p.vy >= 0) {
		t.Fatalf("hunter dive failed to apply knockback: vx=%.2f vy=%.2f", p.vx, p.vy)
	}
	if p.Hunter == nil || p.Hunter.HP != hunterBaseHP-30 || p.Hunter.Flank != flankTicks || p.Hunter.side == startSide {
		t.Fatalf("post-dive flank persistence wrong: %+v", p.Hunter)
	}
	for range flankTicks {
		r.stepPursuit(p)
	}
	if p.Hunter == nil || p.Hunter.Charge != chargeTicks {
		t.Fatalf("hunter did not return to Charge after Flank: %+v", p.Hunter)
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
