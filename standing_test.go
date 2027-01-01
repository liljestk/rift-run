// Tests for persistent Standing tiers, pricing, lift speed, self-defense and kills.
package main

import "testing"

func standingTestProfile(score, bank int) Profile {
	p := qualified(Profile{Bank: bank, Earned: bank})
	p.Career.Standing = score
	return p
}

func standingTestPilot(prof *Profile, at Point) *Pilot {
	c := prof.Career
	p := deploy(Input{}, *prof)
	p.permit = &c
	p.Status = "live"
	p.Point = at
	p.HP = 100
	return &p
}

func standingTestRaid(real, compact bool) *Raid {
	r := &Raid{
		World:   World{W: 120, H: 80, Rows: make([][]byte, 80), Starts: []Point{{20, 20}}, Real: real, Compact: compact},
		Players: make(map[string]*Pilot),
		Ticks:   15000,
		Hz:      hz,
	}
	for y := range r.Rows {
		r.Rows[y] = make([]byte, r.W)
		for x := range r.Rows[y] {
			r.Rows[y][x] = '.'
		}
	}
	return r
}

func TestStandingTierBounds(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{-100, "marked"},
		{-90, "marked"},
		{-80, "marked"},
		{-79, "renegade"},
		{-50, "renegade"},
		{-49, "suspicious"},
		{-20, "suspicious"},
		{-19, "neutral"},
		{0, "neutral"},
		{39, "neutral"},
		{40, "trusted"},
		{100, "trusted"},
	}
	for _, tc := range cases {
		if got := standingTier(tc.score); got != tc.want {
			t.Errorf("standingTier(%d) = %q, want %q", tc.score, got, tc.want)
		}
	}
}

func TestStandingSupplyPricing(t *testing.T) {
	cases := []struct {
		base, standing, want int
	}{
		{0, 50, 0},
		{-5, -80, -5},
		{10, 40, 9},
		{10, 100, 9},
		{1, 100, 1},
		{10, 0, 10},
		{10, -19, 10},
		{10, -20, 12},
		{10, -49, 12},
		{10, -50, 14},
		{10, -80, 14},
	}
	for _, tc := range cases {
		if got := standingSupplyPrice(tc.base, tc.standing); got != tc.want {
			t.Errorf("standingSupplyPrice(%d, %d) = %d, want %d", tc.base, tc.standing, got, tc.want)
		}
	}
	basePrice := workshop.Supply["w2"]
	trusted := standingTestProfile(50, 100)
	if !trusted.buyStock("w2") || trusted.Bank != 100-standingSupplyPrice(basePrice, 50) {
		t.Fatalf("trusted buyStock bank=%d want=%d", trusted.Bank, 100-standingSupplyPrice(basePrice, 50))
	}
	renegade := standingTestProfile(-60, 100)
	if !renegade.buyStock("w2") || renegade.Bank != 100-standingSupplyPrice(basePrice, -60) {
		t.Fatalf("renegade buyStock bank=%d want=%d", renegade.Bank, 100-standingSupplyPrice(basePrice, -60))
	}
	neutral := standingTestProfile(0, 100)
	if !neutral.buyStock("w2") || neutral.Bank != 100-basePrice {
		t.Fatalf("neutral buyStock bank=%d want=%d", neutral.Bank, 100-basePrice)
	}
}

func TestStandingTrustedLiftDelay(t *testing.T) {
	trustedProf := standingTestProfile(40, 0)
	neutralProf := standingTestProfile(0, 0)
	renegadeProf := standingTestProfile(-55, 0)
	trusted := standingTestPilot(&trustedProf, Point{20, 20})
	neutral := standingTestPilot(&neutralProf, Point{20, 20})
	renegade := standingTestPilot(&renegadeProf, Point{20, 20})
	if got := trustedLiftDelay(trusted, liftDelay); got != 7*hz {
		t.Fatalf("trusted lift wait = %d, want %d", got, 7*hz)
	}
	if got := trustedLiftDelay(trusted, 2*hz); got != hz {
		t.Fatalf("trusted short lift clamp = %d, want %d", got, hz)
	}
	if got := trustedLiftDelay(neutral, liftDelay); got != liftDelay {
		t.Fatalf("neutral lift wait = %d, want %d", got, liftDelay)
	}
	if got := trustedLiftDelay(renegade, liftDelay); got != liftDelay {
		t.Fatalf("renegade lift wait = %d, want %d", got, liftDelay)
	}

	r := gameRoom(8, false, true)
	lift := firstLift(t, r)
	op := operator(lift.Point)
	c := trustedProf.Career
	op.permit = &c
	for range stationTicks {
		r.operate(op)
	}
	if lift.Wait != 7*hz {
		t.Fatalf("real trusted lift operate wait = %d, want %d", lift.Wait, 7*hz)
	}

	// Vault Run (Compact) must never receive the Trusted lift discount.
	vc := gameRoom(8, false, true)
	vc.Compact = true
	vlift := firstLift(t, vc)
	vop := operator(vlift.Point)
	vop.permit = &c
	for range stationTicks {
		vc.operate(vop)
	}
	if vlift.Wait != liftDelay {
		t.Fatalf("compact lift operate wait = %d, want %d", vlift.Wait, liftDelay)
	}
}

func TestStandingSelfDefenseAndAggressorWindow(t *testing.T) {
	r := standingTestRaid(true, false)
	pa, pb, pc := standingTestProfile(0, 0), standingTestProfile(0, 0), standingTestProfile(0, 0)
	a := standingTestPilot(&pa, Point{20, 20})
	b := standingTestPilot(&pb, Point{24, 20})
	c := standingTestPilot(&pc, Point{26, 20})
	r.Players["a"], r.Players["b"], r.Players["c"] = a, b, c
	r.raidM4.pacts = map[string]int{"b": 1, "c": 1}

	r.inflict(b, 4, 0, 0, "pilot", "a", 0)
	r.inflict(b, 4, 0, 0, "pilot", "a", 0)
	if r.isAggressorAgainst("a", "b") {
		t.Fatal("8 cumulative damage must not trigger aggressor flag")
	}
	r.inflict(b, 1, 0, 0, "pilot", "a", 0)
	if !r.isAggressorAgainst("a", "b") || !r.isAggressorAgainst("a", "c") {
		t.Fatal("expected aggressor flag for victim and pact ally after > 8 dmg")
	}
	r.inflict(a, 200, 0, 0, "pilot", "c", 0)
	if c.pilotM4.standingDelta != 0 || c.pilotM4.pvpKills != 0 {
		t.Fatalf("self-defense kill penalized: delta=%d pvp=%d", c.pilotM4.standingDelta, c.pilotM4.pvpKills)
	}

	for _, startTick := range []int{15000, 0, -100} {
		rt := standingTestRaid(true, false)
		rt.Ticks = startTick
		p1, p2 := standingTestProfile(0, 0), standingTestProfile(0, 0)
		u1, u2 := standingTestPilot(&p1, Point{20, 20}), standingTestPilot(&p2, Point{24, 20})
		rt.Players["u1"], rt.Players["u2"] = u1, u2
		rt.inflict(u2, 5, 0, 0, "pilot", "u1", 0)
		rt.Ticks -= aggressorWindowTicks
		rt.inflict(u2, 5, 0, 0, "pilot", "u1", 0)
		if rt.isAggressorAgainst("u1", "u2") {
			t.Fatalf("startTick=%d: expired rolling damage should have reset", startTick)
		}
		rt.inflict(u2, 5, 0, 0, "pilot", "u1", 0)
		if !rt.isAggressorAgainst("u1", "u2") {
			t.Fatalf("startTick=%d: expected fresh aggressor flag", startTick)
		}
		rt.Ticks -= aggressorWindowTicks
		if rt.isAggressorAgainst("u1", "u2") {
			t.Fatalf("startTick=%d: expected aggressor flag to expire at window end", startTick)
		}
	}
}

func TestStandingWildKillBetrayalFreeFireAndBounty(t *testing.T) {
	r := standingTestRaid(true, false)
	pk, pv := standingTestProfile(0, 0), standingTestProfile(0, 0)
	killer := standingTestPilot(&pk, Point{20, 20})
	victim := standingTestPilot(&pv, Point{24, 20})
	r.Players["k"], r.Players["v"] = killer, victim

	r.splashScaled(&Shot{Point: victim.Point, owner: killer, Gear: 2}, 4, Tool{Damage: 200, Blast: 2}, 1)
	if killer.pilotM4.standingDelta != standingWildKillPenalty || killer.pilotM4.pvpKills != 1 {
		t.Fatalf("wild blast kill got delta=%d pvp=%d", killer.pilotM4.standingDelta, killer.pilotM4.pvpKills)
	}

	renProf := standingTestProfile(-50, 0)
	ren := standingTestPilot(&renProf, Point{24, 20})
	r.Players["ren"] = ren
	killer.pilotM4 = pilotM4{}
	r.inflict(ren, 200, 0, 0, "pilot", "k", 0)
	if killer.pilotM4.standingDelta != 0 || killer.pilotM4.pvpKills != 0 {
		t.Fatalf("renegade free-fire penalized: %+v", killer.pilotM4)
	}

	for _, tc := range []struct{ score, bounty int }{{-80, 25}, {-89, 25}, {-90, 40}, {-100, 40}} {
		mp := standingTestProfile(tc.score, 0)
		m := standingTestPilot(&mp, Point{24, 20})
		r.Players["m"] = m
		killer.pilotM4 = pilotM4{}
		r.inflict(m, 200, 0, 0, "pilot", "k", 0)
		if killer.pilotM4.bountyAmber != tc.bounty || killer.pilotM4.standingGain != standingMarkedKillReward {
			t.Fatalf("marked(%d) bounty=%d gain=%d", tc.score, killer.pilotM4.bountyAmber, killer.pilotM4.standingGain)
		}
	}

	oldPact := hookInSamePact
	hookInSamePact = func(_ *Raid, a, b string) bool { return a == "k" && b == "ally" }
	defer func() { hookInSamePact = oldPact }()
	ap := standingTestProfile(-60, 0)
	ally := standingTestPilot(&ap, Point{24, 20})
	r.Players["ally"] = ally
	killer.pilotM4 = pilotM4{}
	r.inflict(ally, 200, 0, 0, "pilot", "k", 0)
	if killer.pilotM4.standingDelta != standingBetrayalPenalty {
		t.Fatalf("betrayal delta=%d want %d", killer.pilotM4.standingDelta, standingBetrayalPenalty)
	}
}

func TestStandingFireBarrelBurnAttribution(t *testing.T) {
	r := standingTestRaid(true, false)
	r.matterField = newMatter()
	pk, pv := standingTestProfile(0, 0), standingTestProfile(0, 0)
	killer := standingTestPilot(&pk, Point{20, 20})
	victim := standingTestPilot(&pv, Point{24, 20})
	victim.HP = 4
	r.Players["k"], r.Players["v"] = killer, victim

	r.splashElement(impact{at: tile(victim.Point), kind: flame, owner: killer}, elementTool{Radius: 4, Volume: 1})
	if victim.pilotM4.burnSource != killer {
		t.Fatal("expected fire-barrel splash to record burnSource")
	}
	r.tick = 15
	r.exposure(victim)
	if victim.HP > 0 || victim.lastCause != "fire" || victim.killerID != "k" {
		t.Fatalf("fire kill not attributed: hp=%d cause=%q killer=%q", victim.HP, victim.lastCause, victim.killerID)
	}
	if killer.pilotM4.standingDelta != standingWildKillPenalty || killer.pilotM4.pvpKills != 1 {
		t.Fatalf("fire-barrel kill standing delta=%d pvp=%d", killer.pilotM4.standingDelta, killer.pilotM4.pvpKills)
	}

	// Water splash clears burnSource so later environmental fire is unattributed.
	victim2 := standingTestPilot(&pv, Point{24, 20})
	victim2.HP = 4
	r.Players["v2"] = victim2
	r.splashElement(impact{at: tile(victim2.Point), kind: flame, owner: killer}, elementTool{Radius: 4, Volume: 1})
	r.splashElement(impact{at: tile(victim2.Point), kind: water, owner: killer}, elementTool{Radius: 4, Volume: 1})
	if victim2.pilotM4.burnSource != nil {
		t.Fatal("expected water splash to clear burnSource")
	}
	victim2.Burn = hz * 2
	killer.pilotM4 = pilotM4{}
	r.tick = 15
	r.exposure(victim2)
	if victim2.killerID != "" || killer.pilotM4.standingDelta != 0 {
		t.Fatalf("unattributed fire penalized killer: killerID=%q delta=%d", victim2.killerID, killer.pilotM4.standingDelta)
	}
}
