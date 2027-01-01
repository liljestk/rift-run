package main

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

const skillEps = 1e-9

func near(a, b float64) bool { return math.Abs(a-b) <= skillEps }

func maxSkillProfile() Profile {
	p := qualified(Profile{Bank: 20})
	p.Career.RealXP = workshop.Thresholds[maxLevel-1]
	for i := range p.Career.Skills {
		p.Career.Skills[i] = 3
	}
	for i := range p.Locker {
		p.Locker[i] = 2
	}
	for i := loanerWeapons; i < inventorySize; i++ {
		p.Stash[i] = 1
	}
	return p
}

func TestSkillAllocationCapRespecAndIdempotency(t *testing.T) {
	want := []int{0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4}
	for lv, pts := range want {
		if got := skillPoints(lv); got != pts {
			t.Fatalf("skillPoints(%d)=%d want %d", lv, got, pts)
		}
	}
	testSkillLowLevels(t)
	testSkillCapAndReset(t)
	testSkillIdempotencyAndValidation(t)
}

func testSkillLowLevels(t *testing.T) {
	t.Helper()
	for _, xp := range []int{0, workshop.Thresholds[1]} {
		p := Profile{Career: career{RealXP: xp}}
		l := fundedLedger(t, p)
		if _, err := l.shop("test", order("skill", "0", "low")); !errors.Is(err, errUnavailable) {
			t.Fatalf("xp=%d allocated without points: %v", xp, err)
		}
		if saved, err := l.load("test"); err != nil || spentSkillPoints(saved.Career.Skills) != 0 {
			t.Fatalf("xp=%d mutated skills: %+v err=%v", xp, saved.Career.Skills, err)
		}
	}
}

func testSkillCapAndReset(t *testing.T) {
	t.Helper()
	l := fundedLedger(t, Profile{Bank: 15, Career: career{RealXP: workshop.Thresholds[maxLevel-1]}})
	for i := range 3 {
		got, err := l.shop("test", order("skill", "0", "c"+strconv.Itoa(i)))
		if err != nil || got.Career.Skills[0] != uint8(i+1) {
			t.Fatalf("rank %d on node 0 failed: %+v err=%v", i+1, got.Career.Skills, err)
		}
	}
	if _, err := l.shop("test", order("skill", "0", "over-rank")); !errors.Is(err, errUnavailable) {
		t.Fatalf("accepted rank > 3: %v", err)
	}
	for i, target := range []string{"3", "3", "3", "8", "8", "1", "1", "1", "4", "4", "4", "7", "7", "7", "9", "9", "9", "10", "10", "10", "14"} {
		if _, err := l.shop("test", order("skill", target, "pt"+strconv.Itoa(i))); err != nil {
			t.Fatalf("point %d target=%s failed: %v", i, target, err)
		}
	}
	if _, err := l.shop("test", order("skill", "14", "twentyfifth")); !errors.Is(err, errUnavailable) {
		t.Fatalf("accepted 25th skill point at level 50: %v", err)
	}
	reset0, err := l.shop("test", order("skill", "reset", "paid-reset-0"))
	if err != nil || spentSkillPoints(reset0.Career.Skills) != 0 || reset0.Bank != 0 {
		t.Fatalf("paid reset at rank 50 failed: skills=%+v bank=%d err=%v", reset0.Career.Skills, reset0.Bank, err)
	}
	if _, err := l.shop("test", order("skill", "reset", "empty-reset-0")); !errors.Is(err, errUnavailable) {
		t.Fatalf("accepted reset with 0 spent: %v", err)
	}
	checkPaidSkillRespec(t)
}

func checkPaidSkillRespec(t *testing.T) {
	t.Helper()
	lBroke := fundedLedger(t, Profile{Bank: 14, Career: career{RealXP: workshop.Thresholds[maxLevel-1], Skills: [skillCount]uint8{0: 1}}})
	if _, err := lBroke.shop("test", order("skill", "reset", "broke-reset")); !errors.Is(err, errUnavailable) {
		t.Fatalf("accepted reset past rank 15 without amber: %v", err)
	}
	l2 := fundedLedger(t, Profile{Bank: 20, Career: career{RealXP: workshop.Thresholds[maxLevel-1], Skills: [skillCount]uint8{0: 1}}})
	reset, err := l2.shop("test", order("skill", "reset", "paid-reset"))
	if err != nil || spentSkillPoints(reset.Career.Skills) != 0 || reset.Bank != 5 {
		t.Fatalf("paid reset failed: skills=%+v bank=%d err=%v", reset.Career.Skills, reset.Bank, err)
	}
	if _, err := l2.shop("test", order("skill", "reset", "empty-reset")); !errors.Is(err, errUnavailable) {
		t.Fatalf("accepted reset with 0 spent: %v", err)
	}
}

func testSkillIdempotencyAndValidation(t *testing.T) {
	t.Helper()
	for _, raw := range []string{
		`{"V":2,"Type":"workshop","Work":"skill","Target":"15","Request":"b1"}`,
		`{"V":2,"Type":"workshop","Work":"skill","Target":"-1","Request":"b2"}`,
		`{"V":2,"Type":"workshop","Work":"skill","Target":"00","Request":"b3"}`,
		`{"V":2,"Type":"workshop","Work":"skill","Target":"01","Request":"b4"}`,
		`{"V":2,"Type":"workshop","Work":"skill","Target":"all","Request":"b5"}`,
		`{"V":2,"Type":"workshop","Work":"skill","Target":"0"}`,
	} {
		if _, err := decodeCommand([]byte(raw)); err == nil {
			t.Fatalf("accepted invalid skill command: %s", raw)
		}
	}
	l := fundedLedger(t, Profile{Career: career{RealXP: workshop.Thresholds[maxLevel-1]}})
	req := order("skill", "2", "idem-1")
	first, err := l.shop("test", req)
	if err != nil || first.Career.Skills[2] != 1 {
		t.Fatalf("first allocation failed: %+v err=%v", first.Career.Skills, err)
	}
	if replay, err := l.shop("test", req); err != nil || replay != first {
		t.Fatalf("duplicate request did not replay idempotently: err=%v", err)
	}
	if _, err := l.shop("test", order("skill", "3", "idem-1")); !errors.Is(err, errUnavailable) {
		t.Fatalf("mismatched target on duplicate request accepted: %v", err)
	}
	if _, err := l.shop("test", order("skill", "2", "idem-2")); err != nil {
		t.Fatalf("second distinct request failed: %v", err)
	}
	if latest, err := l.shop("test", req); err != nil || latest.Career.Skills[2] != 2 {
		t.Fatalf("replay overwrote later state: %+v err=%v", latest.Career.Skills, err)
	}
}

func TestAllNineSkillEffectsAndFastIsolation(t *testing.T) {
	testExcavatorSkills(t)
	testRangerSkills(t)
	testEnforcerSkills(t)
	testFastAndNilIsolation(t)
}

func realPilotWith(idx int, rank uint8) Pilot {
	p := qualified(Profile{})
	p.Career.RealXP = workshop.Thresholds[maxLevel-1]
	p.Career.Skills[idx] = rank
	return deploy(Input{Real: true, Suit: vanguardSuit}, p)
}

func testExcavatorSkills(t *testing.T) {
	t.Helper()
	wantDig, wantBlast, wantDemo := []int{8, 7, 6, 5}, []int{100, 95, 90, 85}, []float64{1.0, 1.1, 1.2, 1.3}
	for r := uint8(0); r <= 3; r++ {
		p := realPilotWith(0, r)
		raid := rig()
		raid.Real = true
		p.Point, p.input.Aim = Point{30, 55}, Point{30, 61}
		raid.excavate(&p)
		if hookSkillDigInterval(&p) != wantDig[r] || p.cooling != wantDig[r] {
			t.Fatalf("cutting_edge rank %d: hook=%d cool=%d want %d", r, hookSkillDigInterval(&p), p.cooling, wantDig[r])
		}
		bp := realPilotWith(1, r)
		if hookSkillBlastMitigation(&bp, 100) != wantBlast[r] || hookSkillBlastMitigation(&bp, 1) != 1 {
			t.Fatalf("reinforced_suit rank %d mismatch", r)
		}
		dp := realPilotWith(2, r)
		if !near(hookSkillDemolition(&dp), wantDemo[r]) {
			t.Fatalf("demolition rank %d: got %v want %v", r, hookSkillDemolition(&dp), wantDemo[r])
		}
	}
	testDemolitionAndBlastLive(t)
}

func testDemolitionAndBlastLive(t *testing.T) {
	t.Helper()
	base, boosted := rig(), rig()
	base.Real, boosted.Real = true, true
	base.Gates = []Gate{newGate(30, 55, 1), newGate(80, 55, 2)}
	boosted.Gates = []Gate{newGate(30, 55, 1), newGate(80, 55, 2)}
	p0, p3 := realPilotWith(2, 0), realPilotWith(2, 3)
	v0, v3 := realPilotWith(1, 0), realPilotWith(1, 3)
	v0.Point, v3.Point = Point{31, 55}, Point{31, 55}
	base.Players = map[string]*Pilot{"v": &v0}
	boosted.Players = map[string]*Pilot{"v": &v3}
	base.splashScaled(&Shot{Point: Point{30, 55}, Gear: 20, owner: &p0}, 8, Tool{Damage: 60, Blast: 6}, hookSkillDemolition(&p0))
	boosted.splashScaled(&Shot{Point: Point{30, 55}, Gear: 20, owner: &p3}, 8, Tool{Damage: 60, Blast: 6}, hookSkillDemolition(&p3))
	if boosted.Gates[0].HP >= base.Gates[0].HP || v3.HP <= v0.HP {
		t.Fatalf("live demolition/mitigation failed: gates=%d/%d hp=%d/%d", base.Gates[0].HP, boosted.Gates[0].HP, v0.HP, v3.HP)
	}
}

func testRangerSkills(t *testing.T) {
	t.Helper()
	wantRope, wantFall, wantClimb := []float64{1.0, 1.08, 1.16, 1.24}, []float64{1.0, 1.05, 1.10, 1.15}, []float64{1.0, 1.08, 1.16, 1.24}
	for r := uint8(0); r <= 3; r++ {
		rp, fp, ap := realPilotWith(3, r), realPilotWith(4, r), realPilotWith(5, r)
		if !near(rp.ropeSpeedScale(), wantRope[r]) || !near(fp.fallBonusScale(), wantFall[r]) ||
			!near(fp.fallLimit(World{Real: true}), humanImpact*wantFall[r]) || !near(ap.climbSpeedScale(), wantClimb[r]) {
			t.Fatalf("ranger skill rank %d mismatch", r)
		}
	}
	w := rig().World
	w.Real = true
	w.Rows[36][30] = '#'
	throwTicks := func(rank uint8) int {
		p := realPilotWith(3, rank)
		p.Point, p.input = Point{30, 58}, Input{Hook: true, Aim: Point{30.5, 36.5}}
		for tick := 1; tick <= 40; tick++ {
			p.realRope(w)
			if p.Anchor != nil {
				return tick
			}
		}
		return 99
	}
	if t0, t3 := throwTicks(0), throwTicks(3); t3 >= t0 {
		t.Fatalf("rope_handling did not speed throw: rank0=%d rank3=%d", t0, t3)
	}
	p0, p3 := realPilotWith(3, 0), realPilotWith(3, 3)
	for _, p := range []*Pilot{&p0, &p3} {
		p.Anchor, p.Tail = &Point{30, 36.5}, &Point{30, 37.1}
		p.payOut(w)
	}
	if !near(p3.Tail.Y-37.1, throwSpeed*1.24) || !near(p0.Tail.Y-37.1, throwSpeed) {
		t.Fatalf("payOut mismatch: rank0=%v rank3=%v", p0.Tail.Y-37.1, p3.Tail.Y-37.1)
	}
	scoutProf := qualified(Profile{})
	scoutProf.Career.Skills[5] = 3
	scout := deploy(Input{Real: true, Suit: 0}, scoutProf)
	scout.Anchor, scout.Tail, scout.OnRope, scout.Point, scout.input.Up = &Point{30, 30}, &Point{30, 50}, true, Point{30, 40}, true
	scout.descend()
	if !near(scout.vy, -climbSpeed*1.24*scoutClimbFactor) {
		t.Fatalf("ascender + scout climb mismatch: got %v", scout.vy)
	}
}

func testEnforcerSkills(t *testing.T) {
	t.Helper()
	wantReload, wantPlate, wantWeak := []int{40, 38, 36, 34}, []int{20, 21, 22, 23}, []float64{1.0, 1.05, 1.10, 1.15}
	for r := uint8(0); r <= 3; r++ {
		qp, pp, tp := realPilotWith(6, r), realPilotWith(7, r), realPilotWith(8, r)
		qp.pack(20, &Magazine{Loaded: 0, Reserve: 6})
		qp.charge(Tool{Clip: 6, Reload: 40})
		if qp.reloadTicks(40) != wantReload[r] || qp.Ammo[0].Wait != wantReload[r] ||
			pp.plateStrength(20) != wantPlate[r] || !near(hookSkillWeakPoint(&tp), wantWeak[r]) {
			t.Fatalf("enforcer skill rank %d mismatch", r)
		}
	}
	armored := deploy(Input{Real: true, Armor: outfit{1, 7, 11}, Suit: vanguardSuit}, maxSkillProfile())
	if armored.Plates != (outfit{14, 23, 19}) || armored.Capacity != 56 {
		t.Fatalf("reinforced fit mismatch: plates=%+v cap=%d", armored.Plates, armored.Capacity)
	}
}

func testFastAndNilIsolation(t *testing.T) {
	t.Helper()
	prof := maxSkillProfile()
	fast := deploy(Input{Real: false, Armor: outfit{1, 7, 11}, Suit: vanguardSuit}, prof)
	if fast.permit != nil || spentSkillPoints(fast.skills) != 0 {
		t.Fatalf("fast pilot leaked Real skills: skills=%+v", fast.skills)
	}
	if fast.Plates != (outfit{12, 20, 16}) || fast.Capacity != 48 {
		t.Fatalf("fast pilot received armor boost: plates=%+v cap=%d", fast.Plates, fast.Capacity)
	}
	if !near(fast.fallLimit(World{Real: false}), safeImpact*greavesFallFactor) {
		t.Fatalf("fast pilot received fall bonus: %v", fast.fallLimit(World{Real: false}))
	}
	// Even with forged in-memory skill ranks, nil permit must return neutral baselines.
	fast.skills = prof.Career.Skills
	assertNeutralSkills(t, nil)
	assertNeutralSkills(t, &fast)
	h := newP2PHub(77)
	if err := h.addPeer("p", "Local"); err != nil {
		t.Fatal(err)
	}
	h.submit("p", Input{Join: true, Real: true})
	h.step()
	assertNeutralSkills(t, h.pool.locate("p").Players["p"])
}

func assertNeutralSkills(t *testing.T, p *Pilot) {
	t.Helper()
	if hookSkillDigInterval(p) != digInterval || hookSkillBlastMitigation(p, 100) != 100 {
		t.Fatalf("excavator hook non-neutral")
	}
	if !near(hookSkillDemolition(p), 1) || !near(hookSkillWeakPoint(p), 1) {
		t.Fatalf("demolition or targeting hook non-neutral")
	}
	if !near(p.ropeSpeedScale(), 1) || !near(p.fallBonusScale(), 1) || !near(p.climbSpeedScale(), 1) {
		t.Fatalf("ranger skill non-neutral")
	}
	if p.reloadTicks(40) != 40 || p.plateStrength(20) != 20 {
		t.Fatalf("enforcer skill non-neutral")
	}
}
