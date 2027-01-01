// TDD tests for Field Truce offers, mutual accept, 3-pilot cap, and friendly-fire betrayal.
package main

import "testing"

func m4SectorRaid(ticks int) *Raid {
	r := standingTestRaid(true, false)
	r.SectorID = "outer_ridge"
	r.Ticks = ticks
	r.Gates = []Gate{{ID: 1, Point: Point{40, 20}, HP: 600, MaxHP: 600}}
	return r
}

func TestTruce(t *testing.T) {
	t.Run("OfferAcceptAndThreePilotCap", testTruceOfferAcceptCap)
	t.Run("OfferExpiryAcrossZeroAndOvertime", testTruceOfferExpiryClock)
	t.Run("FriendlyFireRollingBetrayal", testTruceRollingBetrayal)
	t.Run("BetrayalOnDownedLethalHit", testTruceBetrayalOnDowned)
	t.Run("CoopExtractAndScoreReal", testTruceCoopExtract)
	t.Run("SharedPactPingsAndKillCredit", testTrucePingsAndCredit)
	t.Run("CommandsAndModeGating", testTruceCommandsAndModes)
}

func testTruceOfferAcceptCap(t *testing.T) {
	r := m4SectorRaid(15000)
	pr := standingTestProfile(0, 0)
	p1 := standingTestPilot(&pr, Point{20, 20})
	p2 := standingTestPilot(&pr, Point{30, 20})
	p3 := standingTestPilot(&pr, Point{35, 20})
	p4 := standingTestPilot(&pr, Point{40, 20})
	p1.Name, p2.Name, p3.Name, p4.Name = "One", "Two", "Three", "Four"
	r.Players["p1"], r.Players["p2"], r.Players["p3"], r.Players["p4"] = p1, p2, p3, p4

	p1.input.Truce = true
	stepM4Pilot(r, p1)
	p1.input.Truce = false
	offers := hookTruceOffers(r, p2)
	if len(offers) != 1 || offers[0].FromID != "p1" || offers[0].FromName != "One" || offers[0].Sec != 12 {
		t.Fatalf("unexpected offers for p2: %+v", offers)
	}
	if p1.pilotM4.truceCooldown != truceCooldownTicks {
		t.Fatalf("cooldown=%d want %d", p1.pilotM4.truceCooldown, truceCooldownTicks)
	}

	p2.input.Truce = true
	stepM4Pilot(r, p2)
	if !hookInSamePact(r, "p1", "p2") || len(hookTruceOffers(r, p2)) != 0 {
		t.Fatal("expected p1 and p2 in same pact with offer cleared")
	}
	if pv := hookPilotPactView(r, p1); pv == nil || len(pv.Members) != 2 {
		t.Fatalf("unexpected pact view: %+v", pv)
	}

	p3.input.Truce = true
	stepM4Pilot(r, p3)
	p2.pilotM4.truceCooldown = 0
	p2.input.Truce = false
	stepM4Pilot(r, p2)
	p2.input.Truce = true
	stepM4Pilot(r, p2)
	if !hookInSamePact(r, "p1", "p3") || len(hookPilotPactView(r, p3).Members) != 3 {
		t.Fatal("expected 3-pilot pact with p3")
	}

	p4.input.Truce = true
	stepM4Pilot(r, p4)
	p3.pilotM4.truceCooldown = 0
	p3.input.Truce = false
	stepM4Pilot(r, p3)
	p3.input.Truce = true
	stepM4Pilot(r, p3)
	if hookInSamePact(r, "p1", "p4") {
		t.Fatal("4th pilot must not join full 3-pilot pact")
	}
}

func testTruceOfferExpiryClock(t *testing.T) {
	for _, start := range []int{15000, 0, -100} {
		r := m4SectorRaid(start)
		pr := standingTestProfile(0, 0)
		p1 := standingTestPilot(&pr, Point{20, 20})
		p2 := standingTestPilot(&pr, Point{46, 20})
		p3 := standingTestPilot(&pr, Point{50, 20})
		r.Players["p1"], r.Players["p2"], r.Players["p3"] = p1, p2, p3

		p1.input.Truce = true
		stepM4Pilot(r, p1)
		if len(hookTruceOffers(r, p3)) != 0 || len(hookTruceOffers(r, p2)) != 1 {
			t.Fatalf("start=%d: range check failed", start)
		}
		r.Ticks -= truceOfferTicks
		hookStepM4World(r)
		if len(hookTruceOffers(r, p2)) != 0 {
			t.Fatalf("start=%d: expired offer still active", start)
		}
		p2.input.Truce = true
		stepM4Pilot(r, p2)
		if hookInSamePact(r, "p1", "p2") {
			t.Fatalf("start=%d: accepted expired offer", start)
		}
	}
}

func testTruceRollingBetrayal(t *testing.T) {
	r := m4SectorRaid(15000)
	pr := standingTestProfile(0, 0)
	a := standingTestPilot(&pr, Point{20, 20})
	b := standingTestPilot(&pr, Point{22, 20})
	c := standingTestPilot(&pr, Point{24, 20})
	r.Players["a"], r.Players["b"], r.Players["c"] = a, b, c
	r.raidM4.pacts = map[string]int{"a": 1, "b": 1, "c": 1}

	r.inflict(b, 10, 0, 0, "pilot", "a", 0)
	r.inflict(b, 8, 0, 0, "pilot", "a", 0)
	if !hookInSamePact(r, "a", "b") || a.pilotM4.standingDelta != 0 {
		t.Fatalf("18 dmg shattered pact: delta=%d", a.pilotM4.standingDelta)
	}
	r.inflict(b, 1, 0, 0, "pilot", "a", 0)
	if hookInSamePact(r, "a", "b") || !hookInSamePact(r, "b", "c") {
		t.Fatal("expected only betrayer removed from 3-pilot pact")
	}
	if a.pilotM4.standingDelta != standingBetrayalPenalty || a.pilotM4.pvpKills != 1 {
		t.Fatalf("betrayal delta=%d pvp=%d", a.pilotM4.standingDelta, a.pilotM4.pvpKills)
	}
	if !r.isAggressorAgainst("a", "b") || !r.isAggressorAgainst("a", "c") {
		t.Fatal("expected aggressor flags for both remaining pact allies")
	}
	r.inflict(b, 200, 0, 0, "pilot", "a", 0)
	r.inflict(b, 200, 0, 0, "pilot", "a", 0)
	if a.pilotM4.standingDelta != standingBetrayalPenalty {
		t.Fatalf("double-charged betrayal: delta=%d want %d", a.pilotM4.standingDelta, standingBetrayalPenalty)
	}
	testTruceRollingReset(t, pr)
}

func testTruceRollingReset(t *testing.T, pr Profile) {
	for _, start := range []int{15000, 0, -100} {
		rt := m4SectorRaid(start)
		x := standingTestPilot(&pr, Point{20, 20})
		y := standingTestPilot(&pr, Point{22, 20})
		rt.Players["x"], rt.Players["y"] = x, y
		rt.raidM4.pacts = map[string]int{"x": 2, "y": 2}
		rt.inflict(y, 12, 0, 0, "pilot", "x", 0)
		rt.Ticks -= betrayalWindowTicks
		rt.inflict(y, 12, 0, 0, "pilot", "x", 0)
		if !hookInSamePact(rt, "x", "y") {
			t.Fatalf("start=%d: expired 4s rolling dmg should have reset", start)
		}
		rt.inflict(y, 7, 0, 0, "pilot", "x", 0)
		if hookInSamePact(rt, "x", "y") || hookPilotPactView(rt, y) != nil {
			t.Fatalf("start=%d: 2-pilot betrayal did not dissolve pact", start)
		}
	}
}

func testTruceBetrayalOnDowned(t *testing.T) {
	r := m4SectorRaid(15000)
	pr := standingTestProfile(0, 0)
	a := standingTestPilot(&pr, Point{20, 20})
	b := standingTestPilot(&pr, Point{22, 20})
	b.HP = 5
	r.Players["a"], r.Players["b"] = a, b
	r.raidM4.pacts = map[string]int{"a": 1, "b": 1}

	r.inflict(b, 10, 0, 0, "pilot", "a", 0)
	if b.pilotM4.downedTicks <= 0 || hookInSamePact(r, "a", "b") {
		t.Fatalf("expected downed=%d and shattered pact", b.pilotM4.downedTicks)
	}
	if a.pilotM4.standingDelta != standingBetrayalPenalty {
		t.Fatalf("downing betrayal delta=%d want %d", a.pilotM4.standingDelta, standingBetrayalPenalty)
	}
	r.Ticks -= downedDurationTicks
	b.pilotM4.downedTicks = 1
	stepDowned(r, b)
	if a.pilotM4.standingDelta != standingBetrayalPenalty {
		t.Fatalf("bleedout double-charged betrayal: delta=%d", a.pilotM4.standingDelta)
	}
}
