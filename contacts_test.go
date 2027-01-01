// TDD tests for co-op extraction, shared pact pings/credits, truce commands, and close-scan reveal.
package main

import "testing"

func testTruceCoopExtract(t *testing.T) {
	r := m4SectorRaid(-100)
	pa, pb := Profile{}, Profile{}
	a := standingTestPilot(&pa, Point{40, 20})
	b := standingTestPilot(&pb, Point{55, 20})
	a.Cargo, b.Cargo = 2, 2
	a.record.ActiveTicks, b.record.ActiveTicks = standingMinActiveTicks, standingMinActiveTicks
	r.Players["a"], r.Players["b"] = a, b
	r.raidM4.pacts = map[string]int{"a": 1, "b": 1}

	a.holdingID, a.Hold, a.input.Use = 1, holdTicks, true
	if !r.stillExtracting(a) {
		t.Fatal("expected stillExtracting to succeed at exit 1")
	}
	a.Status = "secured"
	if a.pilotM4.coopXPBonus <= 0 || a.pilotM4.standingGain != 10 {
		t.Fatalf("first partner missing coop bonus: xp=%d gain=%d", a.pilotM4.coopXPBonus, a.pilotM4.standingGain)
	}
	r.Ticks -= 10 * hz
	hookRecordPactExtract(r, b, 1)
	if b.pilotM4.coopXPBonus <= 0 || b.pilotM4.standingGain != 10 {
		t.Fatalf("second partner missing coop bonus: xp=%d gain=%d", b.pilotM4.coopXPBonus, b.pilotM4.standingGain)
	}
	baseRep := RunReport{Real: true, Outcome: "extracted", Amber: 2, Cores: 1}
	baseRep.ActiveTicks = standingMinActiveTicks
	paBase := pa
	paBase.scoreReal(&baseRep, contracts[0].ID, 0, false, nil)
	coopRep := baseRep
	coopRep.CoopXPBonus = 5
	pa.scoreReal(&coopRep, contracts[0].ID, 0, false, nil)
	if coopRep.XP != baseRep.XP+5 {
		t.Fatalf("scoreReal coop XP=%d want %d", coopRep.XP, baseRep.XP+5)
	}
	maxProf := standingTestProfile(0, 0)
	maxRep := coopRep
	maxProf.scoreReal(&maxRep, contracts[0].ID, 0, false, nil)
	if maxRep.XP != 0 {
		t.Fatalf("max-level coop XP not capped: %d", maxRep.XP)
	}
	testTruceCoopExpired(t, pa, pb)
}

func testTruceCoopExpired(t *testing.T, pa, pb Profile) {
	r2 := m4SectorRaid(15000)
	a2 := standingTestPilot(&pa, Point{40, 20})
	b2 := standingTestPilot(&pb, Point{90, 20})
	r2.Players["a2"], r2.Players["b2"] = a2, b2
	r2.raidM4.pacts = map[string]int{"a2": 1, "b2": 1}
	hookRecordPactExtract(r2, a2, 1)
	a2.Status = "secured"
	if a2.pilotM4.coopXPBonus != 0 || a2.pilotM4.standingGain != 0 {
		t.Fatalf("far partner falsely awarded first extractor: %+v", a2.pilotM4)
	}
	b3 := standingTestPilot(&pb, Point{90, 20})
	r2.Players["b3"] = b3
	r2.raidM4.pacts["b3"] = 1
	hookRecordPactExtract(r2, b3, 2)
	if b3.pilotM4.coopXPBonus != 0 || b3.pilotM4.standingGain != 0 {
		t.Fatalf("different exit falsely awarded partner: %+v", b3.pilotM4)
	}
	r2.Ticks -= coopExtractWindowTicks
	hookRecordPactExtract(r2, b2, 1)
	if b2.pilotM4.coopXPBonus != 0 || b2.pilotM4.standingGain != 0 {
		t.Fatalf("expired window falsely awarded second extractor: %+v", b2.pilotM4)
	}
}

func testTrucePingsAndCredit(t *testing.T) {
	r := m4SectorRaid(15000)
	r.W = 400
	for y := range r.Rows {
		r.Rows[y] = make([]byte, r.W)
		for x := range r.Rows[y] {
			r.Rows[y][x] = '.'
		}
	}
	pr := standingTestProfile(0, 0)
	a := standingTestPilot(&pr, Point{20, 20})
	b := standingTestPilot(&pr, Point{320, 20})
	c := standingTestPilot(&pr, Point{320, 20})
	r.Players["a"], r.Players["b"], r.Players["c"] = a, b, c
	r.raidM4.pacts = map[string]int{"a": 1, "b": 1}

	r.emitSignal(SignalPing{ID: "a", Name: "A", Kind: signalHelp, Point: a.Point, Ticks: signalDuration})
	bPings := visibleSignalsFor(r, "b", b.Point)
	if len(bPings) != 1 || !bPings[0].Pact {
		t.Fatalf("pact partner missing far cyan ping: %+v", bPings)
	}
	if len(visibleSignalsFor(r, "c", c.Point)) != 0 {
		t.Fatal("non-pact rival must not see far ping")
	}

	b.Point = Point{55, 20}
	far := standingTestPilot(&pr, Point{100, 20})
	r.Players["far"] = far
	r.raidM4.pacts["far"] = 1
	r.creditBoss(a, 100)
	r.bossWreckKind(Point{25, 20}, warden)
	if !b.credits.guardian || far.credits.guardian {
		t.Fatalf("guardian pact credit: near=%v far=%v", b.credits.guardian, far.credits.guardian)
	}
	r.creditElite(Point{25, 20}, a)
	if !b.credits.elite || b.record.EliteKills != 1 || b.Kills != 1 || far.credits.elite {
		t.Fatalf("elite pact credit: near=%v/%d/%d far=%v", b.credits.elite, b.record.EliteKills, b.Kills, far.credits.elite)
	}
}

func testTruceCommandsAndModes(t *testing.T) {
	in, err := decodeCommand([]byte(`{"V":2,"Type":"move","Truce":true}`))
	if err != nil || !in.Truce {
		t.Fatalf("decode Truce command failed: in=%+v err=%v", in, err)
	}
	if !dropsPulse(Input{Truce: true}, Input{}) {
		t.Fatal("dropsPulse must preserve Truce edge")
	}
	for _, tc := range []struct {
		name          string
		real, compact bool
	}{{"fast", false, false}, {"vault", true, true}} {
		r := standingTestRaid(tc.real, tc.compact)
		pr := standingTestProfile(0, 0)
		p1 := standingTestPilot(&pr, Point{20, 20})
		p2 := standingTestPilot(&pr, Point{24, 20})
		r.Players["p1"], r.Players["p2"] = p1, p2
		p1.input.Truce = true
		handleTrucePress(r, p1)
		if len(hookTruceOffers(r, p2)) != 0 {
			t.Fatalf("%s must ignore truce offers", tc.name)
		}
	}
}

func TestContactScan(t *testing.T) {
	t.Run("UnscannedAndLOSReveal", testContactScanLOSReveal)
	t.Run("HostileFlashAndPactPriority", testContactScanHostileAndPact)
}

func testContactScanLOSReveal(t *testing.T) {
	r := m4SectorRaid(0)
	pm, pt, pr := standingTestProfile(0, 0), standingTestProfile(60, 0), standingTestProfile(-60, 0)
	me := standingTestPilot(&pm, Point{20, 20})
	trusted := standingTestPilot(&pt, Point{35, 20})
	ren := standingTestPilot(&pr, Point{40, 20})
	r.Players["me"], r.Players["t"], r.Players["r"] = me, trusted, ren

	views := hookVisibleContacts(r, me)
	if len(views) != 2 || views[0].Tier != "" || views[0].Visor != "unknown" {
		t.Fatalf("unscanned leaked tier: %+v", views)
	}
	r.Rows[20][28] = '#'
	for range contactScanTicks + 5 {
		stepM4Pilot(r, me)
	}
	if me.pilotM4.scanTicks["t"] != 0 {
		t.Fatalf("scan progressed through wall: %d", me.pilotM4.scanTicks["t"])
	}
	r.Rows[20][28] = '.'
	for range contactScanTicks - 1 {
		stepM4Pilot(r, me)
	}
	if c := findContact(hookVisibleContacts(r, me), "t"); c == nil || c.Scanned || c.Tier != "" {
		t.Fatalf("revealed before 45 ticks: %+v", c)
	}
	stepM4Pilot(r, me)
	if c := findContact(hookVisibleContacts(r, me), "t"); c == nil || !c.Scanned || c.Tier != "trusted" || c.Visor != "trusted" {
		t.Fatalf("expected trusted reveal at 45 ticks: %+v", c)
	}
}

func testContactScanHostileAndPact(t *testing.T) {
	r := m4SectorRaid(0)
	pm, pr := standingTestProfile(0, 0), standingTestProfile(-60, 0)
	me := standingTestPilot(&pm, Point{20, 20})
	ren := standingTestPilot(&pr, Point{40, 20})
	r.Players["me"], r.Players["r"] = me, ren

	r.inflict(me, 5, 0, 0, "pilot", "r", 0)
	if c := findContact(hookVisibleContacts(r, me), "r"); c == nil || !c.Hostile || c.Visor != "hostile" || c.Tier != "" {
		t.Fatalf("expected hostile flash without tier leak: %+v", c)
	}
	r.Ticks -= hostileFlashTicks
	if c := findContact(hookVisibleContacts(r, me), "r"); c == nil || c.Hostile {
		t.Fatalf("expected hostile flash expired: %+v", c)
	}
	r.raidM4.pacts = map[string]int{"me": 1, "r": 1}
	if c := findContact(hookVisibleContacts(r, me), "r"); c == nil || !c.Pact || !c.Scanned || c.Visor != "pact" || c.Tier != "renegade" {
		t.Fatalf("expected pact contact view: %+v", c)
	}
}

func findContact(views []contactView, id string) *contactView {
	for i := range views {
		if views[i].ID == id {
			return &views[i]
		}
	}
	return nil
}
