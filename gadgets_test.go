package main

import "testing"

func openTestRaid(seed uint64, real bool) *Raid {
	r := gameRoom(seed, false, real)
	r.Drones = nil
	r.Caches = nil
	r.Gates = []Gate{newGate(100, 100, 1)}
	r.clearBox(40, 160, 60, 120)
	for x := 40; x <= 160; x++ {
		r.Rows[105][x] = '#'
	}
	return r
}

func pressGadget(r *Raid, p *Pilot, down bool) {
	p.input.UseGadget = down
	r.stepPilot(p)
}

func TestGadgetMedicalInjector(t *testing.T) {
	r := openTestRaid(7, false)
	p := deploy(Input{Gadget: gadgetInjector, Suit: vanguardSuit}, fastLoaners())
	p.Point = Point{80, 103}
	r.Players["p1"] = &p

	// Refuses at full Vanguard HP (135) with zero charge wasted.
	pressGadget(r, &p, true)
	if p.GadgetCharges != 2 || p.HP != 135 {
		t.Fatalf("consumed at full HP: charges=%d hp=%d", p.GadgetCharges, p.HP)
	}
	pressGadget(r, &p, false)

	// Heals +30 capped at maxHP(Suit) and enforces rising-edge + 45-tick cooldown.
	p.HP = 80
	pressGadget(r, &p, true)
	if p.HP != 110 || p.GadgetCharges != 1 {
		t.Fatalf("expected 110 HP and 1 charge, got hp=%d charges=%d", p.HP, p.GadgetCharges)
	}
	// Holding UseGadget continuously across 60 ticks must NOT trigger 2nd charge.
	for range 60 {
		pressGadget(r, &p, true)
	}
	if p.HP != 110 || p.GadgetCharges != 1 {
		t.Fatalf("held key fired second charge: hp=%d charges=%d", p.HP, p.GadgetCharges)
	}
	// Release and re-press caps heal at 135 and consumes last charge.
	pressGadget(r, &p, false)
	pressGadget(r, &p, true)
	if p.HP != 135 || p.GadgetCharges != 0 {
		t.Fatalf("second heal failed: hp=%d charges=%d", p.HP, p.GadgetCharges)
	}
}

func TestGadgetInjectorCooldownAndCustody(t *testing.T) {
	stock := qualified(Profile{})
	stock.Career.Gadgets[gadgetInjector-1] = 1
	l := fundedLedger(t, stock)
	items := reservation{Real: true, Gadget: gadgetInjector}
	if _, err := l.begin("test", "inj1", stock, items); err != nil {
		t.Fatal(err)
	}
	r := openTestRaid(9, true)
	p := deploy(Input{Real: true, Gadget: gadgetInjector}, stock)
	p.Point = Point{80, 103}
	r.Players["p1"] = &p
	r.track(&p, "inj1")

	p.HP = 20
	pressGadget(r, &p, true)
	pressGadget(r, &p, false)
	// Pressing again after only 20 ticks must respect 45-tick cooldown.
	for range 20 {
		pressGadget(r, &p, false)
	}
	pressGadget(r, &p, true)
	if p.GadgetCharges != 1 || p.HP != 50 {
		t.Fatalf("bypassed 45-tick cooldown: hp=%d charges=%d", p.HP, p.GadgetCharges)
	}
	pressGadget(r, &p, false)
	for range 30 {
		pressGadget(r, &p, false)
	}
	pressGadget(r, &p, true)
	if p.GadgetCharges != 0 || p.HP != 80 {
		t.Fatalf("expected 2nd heal after cooldown: hp=%d charges=%d", p.HP, p.GadgetCharges)
	}
	recordExtract(&p)
	saved, _, err := l.settle("test", "inj1", outcome{Report: *p.Report, Moves: p.transfers()})
	if err != nil || saved.Career.Gadgets[gadgetInjector-1] != 0 {
		t.Fatalf("consumed custody settle failed: err=%v gadgets=%v", err, saved.Career.Gadgets)
	}
}

func TestGadgetSurveyPulse(t *testing.T) {
	r := openTestRaid(11, false)
	p := deploy(Input{Gadget: gadgetSurvey}, fastLoaners())
	p.Point = Point{100, 103}
	r.Players["p1"] = &p

	// Place a buried cache 55 tiles directly below pilot (outside 90-tile viewport half-height of 45).
	deep := Point{100.5, 158.5}
	r.Rows[158][100] = '#'
	r.Caches = append(r.Caches, Cache{Point: deep, Amber: 5, Gear: -1, buried: true})

	// Hidden maintenance hatch within 60 tiles.
	hatch := newGate(140.5, 103, 99)
	hatch.Kind = maintenanceExit
	hatch.hidden = true
	r.exits = []Gate{hatch}

	if snap := r.snapshot("p1"); snap.ScanUntil != 0 || len(snap.Caches) != 0 {
		t.Fatalf("expected hidden deep cache before scan: scan=%d caches=%d", snap.ScanUntil, len(snap.Caches))
	}
	pressGadget(r, &p, true)
	if p.GadgetCharges != 2 || hookScanRemaining(r, &p) != 6*hz {
		t.Fatalf("survey pulse failed: charges=%d scan=%d", p.GadgetCharges, hookScanRemaining(r, &p))
	}
	if r.exits[0].hidden {
		t.Fatal("expected survey pulse to reveal hidden hatch within 60 tiles")
	}
	snap := r.snapshot("p1")
	if snap.ScanUntil != 6*hz || len(snap.Caches) != 1 || snap.Caches[0].Point != deep {
		t.Fatalf("snapshot missing scanned buried cache: scan=%d caches=%v", snap.ScanUntil, snap.Caches)
	}
	for range 6 * hz {
		pressGadget(r, &p, false)
	}
	if hookScanRemaining(r, &p) != 0 || len(r.snapshot("p1").Caches) != 0 {
		t.Fatalf("scan did not expire: rem=%d", hookScanRemaining(r, &p))
	}
}

func TestGadgetRemoteCharge(t *testing.T) {
	r := openTestRaid(13, false)
	for y := 96; y <= 105; y++ {
		for x := 86; x <= 90; x++ {
			r.Rows[y][x] = 'b'
		}
	}
	r.Gates = []Gate{newGate(89, 101, 1)}
	r.Gates[0].HP = 30
	p := deploy(Input{Gadget: gadgetCharge}, fastLoaners())
	p.Point = Point{80, 103}
	r.Players["p1"] = &p

	// Aiming at open sky refuses without spending a charge.
	p.input.Aim = Point{80, 50}
	pressGadget(r, &p, true)
	pressGadget(r, &p, false)
	if p.GadgetCharges != 2 || len(hookVisibleCharges(r, p.Point)) != 0 {
		t.Fatalf("threw charge into air: charges=%d armed=%d", p.GadgetCharges, len(r.charges))
	}

	// Throw charge onto masonry wall 6 tiles east, then detonate without spending extra charge.
	p.input.Aim = Point{95, 103}
	pressGadget(r, &p, true)
	pressGadget(r, &p, false)
	if p.GadgetCharges != 1 || len(hookVisibleCharges(r, p.Point)) != 1 {
		t.Fatalf("throw failed: charges=%d armed=%d", p.GadgetCharges, len(r.charges))
	}
	pressGadget(r, &p, true)
	pressGadget(r, &p, false)
	if p.GadgetCharges != 1 || len(r.charges) != 0 {
		t.Fatalf("detonate spent extra charge or left armed: charges=%d armed=%d", p.GadgetCharges, len(r.charges))
	}
	if r.Rows[103][86] != '.' {
		t.Fatal("remote charge did not breach wall")
	}
	if len(r.Gates) != 1 || r.Gates[0].HP != 1 {
		t.Fatalf("final gate protection violated: gates=%v", r.Gates)
	}
	testLastRemoteChargeDetonate(t, r, &p)
}

func testLastRemoteChargeDetonate(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	for range 15 {
		pressGadget(r, p, false)
	}
	p.Point, p.vx, p.vy = Point{80, 103}, 0, 0
	for y := 98; y <= 105; y++ {
		r.Rows[y][74] = '#'
	}
	p.input.Aim = Point{70, 103}
	pressGadget(r, p, true)
	pressGadget(r, p, false)
	if p.GadgetCharges != 0 || len(r.charges) != 1 {
		t.Fatalf("last throw failed: charges=%d armed=%d", p.GadgetCharges, len(r.charges))
	}
	// Detonating last charge must succeed even though GadgetCharges == 0.
	pressGadget(r, p, true)
	if len(r.charges) != 0 || r.Rows[103][74] != '.' {
		t.Fatalf("last charge did not detonate: armed=%d cell=%c", len(r.charges), r.Rows[103][74])
	}
}

func TestGadgetRemoteChargeExtractCleanup(t *testing.T) {
	stock := qualified(Profile{})
	stock.Career.Gadgets[gadgetCharge-1] = 1
	l := fundedLedger(t, stock)
	if _, err := l.begin("test", "rc1", stock, reservation{Real: true, Gadget: gadgetCharge}); err != nil {
		t.Fatal(err)
	}
	r := openTestRaid(15, true)
	for y := 98; y <= 105; y++ {
		r.Rows[y][86] = '#'
	}
	p := deploy(Input{Real: true, Gadget: gadgetCharge}, stock)
	p.Point = Point{80, 103}
	p.input.Aim = Point{90, 103}
	r.Players["p1"] = &p
	r.track(&p, "rc1")

	pressGadget(r, &p, true)
	pressGadget(r, &p, false)
	if p.GadgetCharges != 1 || len(hookVisibleCharges(r, p.Point)) != 1 {
		t.Fatalf("charge not armed: charges=%d", p.GadgetCharges)
	}
	// Extracting with 1 remaining charge banks the gadget and hides/cleans un-detonated charges.
	p.Status = "secured"
	if len(hookVisibleCharges(r, p.Point)) != 0 {
		t.Fatal("extracted pilot charge remained visible")
	}
	recordExtract(&p)
	saved, _, err := l.settle("test", "rc1", outcome{Report: *p.Report, Moves: p.transfers()})
	if err != nil || saved.Career.Gadgets[gadgetCharge-1] != 1 {
		t.Fatalf("extract bank failed: err=%v gadgets=%v", err, saved.Career.Gadgets)
	}
}

func TestGadgetDropPickupAndLockCustody(t *testing.T) {
	stockA := qualified(Profile{})
	stockA.Career.Gadgets[gadgetInjector-1] = 1
	l := fundedLedger(t, stockA)
	if _, err := l.begin("test", "runA", stockA, reservation{Real: true, Gadget: gadgetInjector}); err != nil {
		t.Fatal(err)
	}
	r := openTestRaid(19, true)
	a := deploy(Input{Real: true, Gadget: gadgetInjector}, stockA)
	a.Point = Point{80, 103}
	a.release = new(bool)
	r.Players["a"] = &a
	r.track(&a, "runA")

	a.HP = 50
	pressGadget(r, &a, true)
	if a.GadgetCharges != 1 {
		t.Fatalf("expected 1 remaining charge, got %d", a.GadgetCharges)
	}
	r.recordLoss(&a, "disconnect")
	r.drop(&a)
	if _, _, err := l.settle("test", "runA", outcome{Report: *a.Report, Moves: a.transfers()}); err != nil {
		t.Fatal(err)
	}
	*a.release = true
	if len(r.Caches) != 1 || r.Caches[0].Gadget != gadgetInjector || r.Caches[0].GadgetCharges != 1 {
		t.Fatalf("bad dropped gadget cache: %+v", r.Caches)
	}
	testGadgetOverwriteGuardAndLockedExtract(t, l, r)
}

func testGadgetOverwriteGuardAndLockedExtract(t *testing.T, l *ledger, r *Raid) {
	t.Helper()
	// Pilot B already has a charged gadget -> pickup must NOT overwrite it.
	b := deploy(Input{Gadget: gadgetSurvey}, fastLoaners())
	b.Point = Point{80, 103}
	b.input.Assist = true
	r.pickup(&b)
	if b.Gadget != gadgetSurvey || b.GadgetCharges != 3 || len(r.Caches) != 1 {
		t.Fatalf("overwrote charged gadget: gadget=%d charges=%d caches=%d", b.Gadget, b.GadgetCharges, len(r.Caches))
	}

	// Pilot C has no research (locked) and empty gadget slot -> picks up as inert cargo, banks on extract.
	beginEmpty(t, l, "c", "runC")
	c := deploy(Input{Real: true}, Profile{})
	c.Point = Point{80, 103}
	r.Players["c"] = &c
	r.track(&c, "runC")
	r.pickup(&c)
	if c.Gadget != gadgetInjector || c.GadgetCharges != 1 {
		t.Fatalf("pilot C failed pickup: gadget=%d charges=%d", c.Gadget, c.GadgetCharges)
	}
	c.HP = 40
	pressGadget(r, &c, true)
	if c.HP != 40 || c.GadgetCharges != 1 {
		t.Fatalf("locked gadget activated: hp=%d charges=%d", c.HP, c.GadgetCharges)
	}
	recordExtract(&c)
	saved, _, err := l.settle("c", "runC", outcome{Report: *c.Report, Moves: c.transfers()})
	if err != nil || saved.Career.Gadgets[gadgetInjector-1] != 1 {
		t.Fatalf("locked gadget bank failed: err=%v gadgets=%v", err, saved.Career.Gadgets)
	}
}
