// TDD tests for Ruling M4-3 20s Downed bleedout, execute, and stabilize/revive.
package main

import (
	"math"
	"testing"
)

func TestDowned(t *testing.T) {
	t.Run("GatedByRulingM4_3", testDownedGating)
	t.Run("EnterStateClampAndBleedout", testDownedEnterClampBleedout)
	t.Run("HostileExecuteAndReviveDisrupt", testDownedExecuteAndDisrupt)
	t.Run("StabilizeBaseAndAntiFarm", testDownedBaseAndAntiFarm)
	t.Run("StabilizeMedkitAndDisrupt", testDownedMedkitAndDisrupt)
}

func testDownedGating(t *testing.T) {
	cases := []struct {
		name          string
		real, compact bool
		sector        string
		wantDowned    bool
	}{
		{"fast", false, false, "", false},
		{"real_vault", true, true, "outer_ridge", false},
		{"real_no_sector", true, false, "", false},
		{"real_sector", true, false, "outer_ridge", true},
	}
	for _, tc := range cases {
		r := standingTestRaid(tc.real, tc.compact)
		r.SectorID = tc.sector
		pr := standingTestProfile(0, 0)
		v := standingTestPilot(&pr, Point{20, 20})
		k := standingTestPilot(&pr, Point{24, 20})
		r.Players["v"], r.Players["k"] = v, k
		r.inflict(v, 200, 0, 0, "pilot", "k", 0)
		if (v.pilotM4.downedTicks > 0) != tc.wantDowned {
			t.Fatalf("%s: downedTicks=%d wantDowned=%v", tc.name, v.pilotM4.downedTicks, tc.wantDowned)
		}
	}
}

func testDownedEnterClampBleedout(t *testing.T) {
	r := m4SectorRaid(15000)
	pr := standingTestProfile(0, 0)
	v := standingTestPilot(&pr, Point{40, 20})
	k := standingTestPilot(&pr, Point{45, 20})
	v.Cargo, v.Anchor, v.OnRope, v.vx, v.vy = 3, &Point{40, 10}, true, 2, -1
	r.Players["v"], r.Players["k"] = v, k

	r.inflict(v, 200, 0, 0, "pilot", "k", 2)
	assertDownedEntry(t, v)
	v.input = Input{Fire: true, Dig: true, Hook: true, Use: true, Jump: true, Boost: true, Truce: true, Signal: 1, LootAction: "take"}
	hookStepM4World(r)
	if r.exitID(v) != 0 || anyDownedInputSet(v.input) {
		t.Fatalf("downed controls not clamped: %+v", v.input)
	}
	r.containers = []lootContainer{{ID: 1, Kind: "toolbox", Point: v.Point, Items: []packItem{{DefID: "scrap", Category: "material", Qty: 1}}}}
	v.pilotM2.pack = packState{Capacity: 10, Items: []packItem{{DefID: "scrap", Category: "material", Qty: 1}}}
	for _, act := range []string{"take", "stow", "drop"} {
		if hookHandleLootAction(r, v, Input{LootAction: act, LootContainer: 1, LootSlot: 0, PackSlot: 0}) {
			t.Fatalf("downed pilot must not execute loot action %q", act)
		}
	}
	for range downedDurationTicks {
		stepDowned(r, v)
	}
	if v.Status != "spectating" || v.Report == nil || v.Report.KillerID != "k" {
		t.Fatalf("bad bleedout outcome: status=%s rep=%+v", v.Status, v.Report)
	}
}

func assertDownedEntry(t *testing.T, v *Pilot) {
	t.Helper()
	if v.Status != "live" || v.HP != 1 || v.pilotM4.downedTicks != downedDurationTicks || v.pilotM4.downedHP != downedExecuteHP {
		t.Fatalf("bad downed entry: status=%s hp=%d ticks=%d dhp=%d", v.Status, v.HP, v.pilotM4.downedTicks, v.pilotM4.downedHP)
	}
	if v.OnRope || v.Anchor != nil || v.vx != 0 || v.vy != 0 {
		t.Fatal("downed pilot must drop rope and stop velocity")
	}
	if dv := hookPilotDownedView(v); dv == nil || dv.BleedSec != 20 || dv.RevivePct != 0 {
		t.Fatalf("bad downed view: %+v", dv)
	}
}

func anyDownedInputSet(in Input) bool {
	return in.Fire || in.Dig || in.Hook || in.Use || in.Jump || in.Boost || in.Truce || in.Signal != 0 || in.LootAction != ""
}

func testDownedExecuteAndDisrupt(t *testing.T) {
	r := m4SectorRaid(15000)
	pr := standingTestProfile(0, 0)
	v := standingTestPilot(&pr, Point{20, 20})
	rev := standingTestPilot(&pr, Point{22, 20})
	exec := standingTestPilot(&pr, Point{26, 20})
	r.Players["v"], r.Players["rev"], r.Players["exec"] = v, rev, exec

	r.inflict(v, 200, 0, 0, "pilot", "exec", 0)
	rev.input.Use = true
	for range 20 {
		stepDowned(r, v)
	}
	if v.pilotM4.reviveTicks != 20 || v.pilotM4.downedTicks != downedDurationTicks {
		t.Fatalf("expected paused bleedout and 20 revive ticks: %+v", v.pilotM4)
	}
	r.inflict(v, 20, 0, 0, "pilot", "exec", 0)
	if v.Status != "live" || v.pilotM4.downedHP != 20 || v.pilotM4.reviveTicks != 0 {
		t.Fatalf("bad partial execute: status=%s dhp=%d rt=%d", v.Status, v.pilotM4.downedHP, v.pilotM4.reviveTicks)
	}
	r.inflict(v, 20, 0, 0, "pilot", "exec", 3)
	if v.Status != "spectating" || v.pilotM4.downedTicks != 0 || v.Report == nil || v.Report.KillerID != "exec" {
		t.Fatalf("bad execute outcome: status=%s rep=%+v", v.Status, v.Report)
	}
}

func testDownedBaseAndAntiFarm(t *testing.T) {
	r := m4SectorRaid(15000)
	pv, pr := standingTestProfile(0, 0), standingTestProfile(0, 0)
	v := standingTestPilot(&pv, Point{20, 20})
	rev := standingTestPilot(&pr, Point{23, 20})
	r.Players["v"], r.Players["rev"] = v, rev

	r.inflict(v, 200, 0, 0, "drone", "", 0)
	rev.input.Use = true
	for range reviveBaseTicks {
		stepDowned(r, v)
	}
	if v.pilotM4.downedTicks != 0 || v.HP != downedReviveHP {
		t.Fatalf("revive failed: dt=%d hp=%d", v.pilotM4.downedTicks, v.HP)
	}
	if rev.pilotM4.standingGain != standingReviveReward || rev.pilotM4.revives != 1 {
		t.Fatalf("revive reward=%d revives=%d", rev.pilotM4.standingGain, rev.pilotM4.revives)
	}
	r.inflict(v, 200, 0, 0, "drone", "", 0)
	for range reviveBaseTicks {
		stepDowned(r, v)
	}
	if rev.pilotM4.standingGain != standingReviveReward || rev.pilotM4.revives != 2 {
		t.Fatalf("anti-farm violated: gain=%d revives=%d", rev.pilotM4.standingGain, rev.pilotM4.revives)
	}
	for _, tc := range []struct {
		standing, wantGain int
	}{{-50, 0}, {standingSuspicious, 0}, {standingSuspicious + 1, standingReviveReward}} {
		tp := standingTestProfile(tc.standing, 0)
		target := standingTestPilot(&tp, Point{23, 20})
		r.Players["target"] = target
		r.inflict(target, 200, 0, 0, "drone", "", 0)
		rev.pilotM4.standingGain = 0
		for range reviveBaseTicks {
			stepDowned(r, target)
		}
		if rev.pilotM4.standingGain != tc.wantGain {
			t.Fatalf("revive standing(%d) granted %d want %d", tc.standing, rev.pilotM4.standingGain, tc.wantGain)
		}
		delete(rev.pilotM4.revived, "target")
	}
}

func testDownedMedkitAndDisrupt(t *testing.T) {
	r := m4SectorRaid(15000)
	pv, pr := standingTestProfile(0, 0), standingTestProfile(0, 0)
	rev := standingTestPilot(&pr, Point{23, 20})
	rev.input.Use = true
	v2 := standingTestPilot(&pv, Point{22, 20})
	r.Players["rev"], r.Players["v2"] = rev, v2
	r.inflict(v2, 200, 0, 0, "pilot", "rev", 0)
	for range reviveBaseTicks {
		stepDowned(r, v2)
	}
	if v2.pilotM4.downedTicks == 0 {
		t.Fatal("aggressor must not revive their victim")
	}

	v3 := standingTestPilot(&pv, Point{22, 20})
	r.Players["v3"] = v3
	rev.pilotM2.pack.Belt[0] = packItem{DefID: "medkit", Category: "consumable", Qty: 2}
	rev.skills[skillFieldMedic] = 3
	r.inflict(v3, 200, 0, 0, "drone", "", 0)
	wantTicks := max(15, int(math.Round(float64(reviveMedkitTicks)/rev.reviveSpeedScale())))
	for range wantTicks - 1 {
		stepDowned(r, v3)
	}
	if v3.pilotM4.downedTicks == 0 {
		t.Fatalf("medkit+medic revive finished early before %d ticks", wantTicks)
	}
	stepDowned(r, v3)
	if v3.pilotM4.downedTicks != 0 || rev.pilotM2.pack.Belt[0].Qty != 1 {
		t.Fatalf("medkit revive failed: dt=%d qty=%d", v3.pilotM4.downedTicks, rev.pilotM2.pack.Belt[0].Qty)
	}

	v4 := standingTestPilot(&pv, Point{22, 20})
	r.Players["v4"] = v4
	r.inflict(v4, 200, 0, 0, "drone", "", 0)
	for range 10 {
		stepDowned(r, v4)
	}
	r.inflict(rev, 5, 0, 0, "drone", "", 0)
	if v4.pilotM4.reviveTicks != 0 {
		t.Fatalf("reviver damage did not cancel reviveTicks: %d", v4.pilotM4.reviveTicks)
	}
}
