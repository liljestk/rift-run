package main

import (
	"math"
	"testing"
)

func TestFiveSurvivalConsumablesAndHeadlamp(t *testing.T) {
	verifyMedkitAndO2(t)
	verifyMedkitCancelModes(t)
	verifyBeltFallbackNoHeadlampOnNonEmpty(t)
	verifyBreachingCharge(t)
	verifyFlareAndSmoke(t)
	verifyGroundedFlareLaunches(t)
	verifyHeadlampScanAndLoss(t)
}

func verifyMedkitCancelModes(t *testing.T) {
	t.Helper()
	cases := []struct {
		name  string
		setup func(*Pilot)
	}{
		{"fire", func(p *Pilot) { p.Fired++ }},
		{"sprint", func(p *Pilot) { p.input.Boost = true; p.Point.X += 1 }},
		{"dash", func(p *Pilot) { p.input.Dash = true }},
	}
	for _, tc := range cases {
		p := newRealTestPilot(Point{80, 103})
		p.HP = 40
		p.pilotM2.pack.Belt[0] = makeLootPackItem("medkit", 2)
		if !startMedkitChannel(p, 0) {
			t.Fatalf("%s: failed to start medkit channel", tc.name)
		}
		from, hpBefore, firedBefore := p.Point, p.HP, p.Fired
		tc.setup(p)
		stepMedkitChannel(p, from, hpBefore, firedBefore)
		if p.pilotM2.pack.MedTicks != 0 || p.pilotM2.pack.Belt[0].Qty != 2 {
			t.Fatalf("%s did not cancel medkit: ticks=%d qty=%d", tc.name, p.pilotM2.pack.MedTicks, p.pilotM2.pack.Belt[0].Qty)
		}
	}
}

func verifyBeltFallbackNoHeadlampOnNonEmpty(t *testing.T) {
	t.Helper()
	r := openTestRaid(29, true)
	p := newRealTestPilot(Point{80, 103})
	p.pilotM2.pack.Headlamp = true
	p.pilotM2.pack.Belt[0] = makeLootPackItem("medkit", 1) // full HP -> unusable
	r.Players["p1"] = p
	p.input.UseGadget = true
	r.stepPilot(p)
	if p.scanUntil != 0 {
		t.Fatal("UseGadget triggered headlamp scan while Belt was non-empty")
	}
	p.input.UseGadget = false
	r.stepPilot(p)
	p.pilotM2.pack.Belt[1] = makeLootPackItem("o2_canister", 1)
	p.AirUsed = p.breathLimit() - 5
	p.input.UseGadget = true
	r.stepPilot(p)
	if p.AirUsed != 0 || p.pilotM2.pack.Belt[1].Qty != 0 || p.scanUntil != 0 {
		t.Fatalf("UseGadget failed to skip unusable Belt[0] to Belt[1]: air=%d belt1=%+v scan=%d", p.AirUsed, p.pilotM2.pack.Belt[1], p.scanUntil)
	}
}

func verifyMedkitAndO2(t *testing.T) {
	t.Helper()
	r := openTestRaid(21, true)
	p := newRealTestPilot(Point{80, 103})
	p.pilotM2.pack.Belt[0] = makeLootPackItem("medkit", 2)
	p.pilotM2.pack.Belt[1] = makeLootPackItem("o2_canister", 1)
	r.Players["p1"] = p

	// Medkit refuses at full HP.
	p.input.BeltSlot = 1
	r.stepPilot(p)
	if p.pilotM2.pack.MedTicks != 0 || p.pilotM2.pack.Belt[0].Qty != 2 {
		t.Fatalf("medkit started at full HP: ticks=%d qty=%d", p.pilotM2.pack.MedTicks, p.pilotM2.pack.Belt[0].Qty)
	}
	p.input.BeltSlot = 0
	r.stepPilot(p)

	// Start 75-tick channel, cancel on damage without consuming.
	p.HP = 40
	p.input.BeltSlot = 1
	r.stepPilot(p)
	if p.pilotM2.pack.MedTicks != 74 {
		t.Fatalf("expected medkit channel started (74 rem after tick), got %d", p.pilotM2.pack.MedTicks)
	}
	p.input.BeltSlot = 0
	p.HP = 35
	r.stepPilot(p)
	if p.pilotM2.pack.MedTicks != 0 || p.pilotM2.pack.Belt[0].Qty != 2 {
		t.Fatalf("damage did not cancel medkit: ticks=%d qty=%d", p.pilotM2.pack.MedTicks, p.pilotM2.pack.Belt[0].Qty)
	}
	// Complete full channel -> +45 HP, -1 qty.
	p.HP = 40
	p.input.BeltSlot = 1
	r.stepPilot(p)
	p.input.BeltSlot = 0
	for range 75 {
		r.stepPilot(p)
	}
	if p.HP != 85 || p.pilotM2.pack.Belt[0].Qty != 1 {
		t.Fatalf("medkit completion mismatch: hp=%d qty=%d", p.HP, p.pilotM2.pack.Belt[0].Qty)
	}

	// O2 Canister restores AirUsed to 0 instantly.
	p.AirUsed = p.breathLimit() - 5
	p.input.BeltSlot = 2
	r.stepPilot(p)
	if p.AirUsed != 0 || p.pilotM2.pack.Belt[1].Qty != 0 {
		t.Fatalf("o2_canister failed: airUsed=%d belt=%+v", p.AirUsed, p.pilotM2.pack.Belt[1])
	}
}

func verifyBreachingCharge(t *testing.T) {
	t.Helper()
	r := openTestRaid(23, true)
	r.SectorID = "cinder_caldera"
	for y := 98; y <= 106; y++ {
		r.Rows[y][86] = vaultAlloy
	}
	patrol := Drone{Kind: "scout", Point: Point{89, 103}, HP: 60}
	r.Drones = []Drone{patrol}
	p := newRealTestPilot(Point{80, 103})
	p.pilotM2.pack.Belt[0] = makeLootPackItem("breaching_charge", 1)
	p.input.Aim = Point{92, 103}
	p.input.BeltSlot = 1
	r.Players["p1"] = p
	r.stepPilot(p)
	if len(r.charges2) != 1 || r.charges2[0].Ticks != 90 || p.pilotM2.pack.Belt[0].Qty != 0 {
		t.Fatalf("breach charge throw failed: charges=%+v belt=%+v", r.charges2, p.pilotM2.pack.Belt[0])
	}
	if r.Drones[0].memory <= 0 {
		t.Fatal("breaching charge throw did not alert nearby patrol within 32 tiles")
	}
	p.input.BeltSlot = 0
	for range 90 {
		hookStepM2World(r)
	}
	if len(r.charges2) != 0 || r.Rows[103][86] != '.' {
		t.Fatalf("breaching charge failed to breach vault seal: charges=%d cell=%c", len(r.charges2), r.Rows[103][86])
	}
	if r.Drones[0].HP >= 60 {
		t.Fatalf("expected breaching charge splash damage on nearby drone, got HP=%d", r.Drones[0].HP)
	}
}

func verifyFlareAndSmoke(t *testing.T) {
	t.Helper()
	r := openTestRaid(25, true)
	r.Torches = nil
	darkY := float64(content.Caves.cavernLine() + 40)
	r.clearBox(60, 120, int(darkY)-10, int(darkY)+10)
	r.Rows[int(darkY)+3][80] = '#'
	p := newRealTestPilot(Point{80, darkY})
	p.pilotM2.pack.Belt[0] = makeLootPackItem("chem_flare", 1)
	p.pilotM2.pack.Belt[1] = makeLootPackItem("smoke_dampener", 1)
	p.input.Aim = Point{84, darkY}
	r.Players["p1"] = p

	// Before flare: dark underground.
	if r.darknessSightScale(p) != darkSightScale {
		t.Fatalf("expected dark sight scale before flare, got %v", r.darknessSightScale(p))
	}
	p.input.BeltSlot = 1
	r.stepPilot(p)
	if len(r.flares) != 1 || r.flares[0].Ticks != 900 || !r.pilotIlluminated(p) {
		t.Fatalf("chem flare failed: flares=%+v lit=%v", r.flares, r.pilotIlluminated(p))
	}
	if r.darknessSightScale(p) != 1.0 {
		t.Fatalf("chem flare did not illuminate pilot in cave: %v", r.darknessSightScale(p))
	}
	// Smoke dampener cuts sightReach by 0.35x for 180 ticks.
	p.input.BeltSlot = 2
	r.stepPilot(p)
	if len(r.smokes) != 1 || r.smokes[0].Ticks != 180 {
		t.Fatalf("smoke dampener failed: smokes=%+v", r.smokes)
	}
	walker := Drone{Kind: "scout"}
	litReach := r.sightReach(&walker, p, 40)
	want := 40 * scoutSightScale * 0.35
	if math.Abs(litReach-want) > 0.01 {
		t.Fatalf("expected smoke sightReach %.2f, got %.2f", want, litReach)
	}
	for range 180 {
		hookStepM2World(r)
	}
	if len(r.smokes) != 0 || len(r.flares) != 1 {
		t.Fatalf("expected smoke expired and flare active: smokes=%d flares=%d", len(r.smokes), len(r.flares))
	}
	for range 720 {
		hookStepM2World(r)
	}
	if len(r.flares) != 0 || r.darknessSightScale(p) != darkSightScale {
		t.Fatalf("expected flare expired after 900 ticks: flares=%d scale=%v", len(r.flares), r.darknessSightScale(p))
	}
}

func verifyGroundedFlareLaunches(t *testing.T) {
	t.Helper()
	r := openTestRaid(31, true)
	y := content.Caves.cavernLine() + 40
	r.clearBox(60, 120, y-10, y+10)
	for x := 72; x <= 110; x++ {
		r.Rows[y+1][x] = '#'
	}
	p := newRealTestPilot(Point{80, float64(y)})
	p.pilotM2.pack.Belt[0] = makeLootPackItem("chem_flare", 1)
	p.input.Aim = Point{88, float64(y)}
	r.Players["p1"] = p
	p.input.BeltSlot = 1
	r.stepPilot(p)
	if len(r.flares) != 1 {
		t.Fatalf("expected flare spawned, got %d", len(r.flares))
	}
	start := p.Point
	hookStepM2World(r)
	f := r.flares[0]
	if f.Point == start || f.X <= start.X || f.Y >= start.Y {
		t.Fatalf("grounded flare froze or failed to launch on tick 1: start=%v flare=%+v", start, f)
	}
	for range 20 {
		hookStepM2World(r)
	}
	if r.flares[0].X <= start.X+2 {
		t.Fatalf("grounded flare did not travel forward before resting: start=%v flare=%+v", start, r.flares[0])
	}
}

func verifyHeadlampScanAndLoss(t *testing.T) {
	t.Helper()
	stock := qualified(Profile{})
	stock.Career.Headlamps = 1
	p := deploy(Input{Real: true, Headlamp: true, Grapple: false}, stock)
	if !p.pilotM2.pack.Headlamp || p.Grapple {
		t.Fatalf("headlamp should be independent of grapple: headlamp=%v grapple=%v", p.pilotM2.pack.Headlamp, p.Grapple)
	}
	r := openTestRaid(27, true)
	p.Point = Point{100, 103}
	hatch := newGate(140.5, 103, 99)
	hatch.Kind = maintenanceExit
	hatch.hidden = true
	r.exits = []Gate{hatch}
	r.Players["p1"] = &p

	// UseGadget fallback when Belt & Gadget are empty activates Headlamp scan.
	p.input.UseGadget = true
	r.stepPilot(&p)
	if p.scanUntil != surveyDuration || r.exits[0].hidden {
		t.Fatalf("headlamp scan failed: scan=%d hidden=%v", p.scanUntil, r.exits[0].hidden)
	}
	// 15s cooldown blocks immediate re-trigger.
	p.input.UseGadget = false
	r.stepPilot(&p)
	p.scanUntil = 0
	p.input.HeadlampScan = true
	r.stepPilot(&p)
	if p.scanUntil != 0 {
		t.Fatal("headlamp scan bypassed 15s cooldown")
	}
	// Death drops headlamp in pilot_pack while preserving Secure Case.
	p.pilotM2.pack.Secure = []packItem{makeLootPackItem("encrypted_drive", 1)}
	r.recordLoss(&p, "")
	r.drop(&p)
	if p.pilotM2.pack.Headlamp || len(p.Report.SecureLoot) != 1 || p.Report.Headlamp {
		t.Fatalf("headlamp/secure loss mismatch: headlamp=%v rep=%+v", p.pilotM2.pack.Headlamp, p.Report)
	}
}
