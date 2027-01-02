//go:build !js

// Regression tests pinning whole-branch final-review fixes across WP1–WP6.
package main

import (
	"math/rand/v2"
	"testing"
)

func TestDynamicEventCacheCustodySettlement(t *testing.T) {
	l := testLedger(t)
	r := regionalRaid(33, roomKey{true, false, mines, "", 0}, 4)
	p := &Pilot{Point: r.Starts[0], Status: "live", HP: 100, permit: &career{}}
	r.Players["p1"] = p
	r.track(p, "run-ev")
	evCache := r.makeEventCache(rand.New(rand.NewPCG(9, 1)), p.Point, eventSupplyDrop)
	if evCache.ref.Token == "" || evCache.ref.Source != "world" {
		t.Fatalf("event cache missing world copyRef: %+v", evCache.ref)
	}
	r.Caches = append(r.Caches, evCache)
	r.pickup(p)
	recordExtract(p)
	res := reservation{Real: true}
	if _, err := l.begin("key1", "run-ev", Profile{}, res); err != nil {
		t.Fatal(err)
	}
	out := outcome{Report: *p.Report, Moves: p.transfers(), MissionID: "salvage"}
	if _, _, err := l.settle("key1", "run-ev", out); err != nil {
		t.Fatalf("dynamic event cache broke Real custody settlement: %v", err)
	}
}

func TestWardenPierceDamageScalesAndBlastFlanksShieldCarrier(t *testing.T) {
	r := room(40, false)
	var idx int
	for i, d := range r.Drones {
		if d.Kind == warden {
			idx = i
			break
		}
	}
	w := &r.Drones[idx]
	p1 := &Pilot{Point: Point{w.X - 10, w.Y}, Status: "live", HP: 100}
	p2 := &Pilot{Point: Point{w.X + 10, w.Y}, Status: "live", HP: 100}
	r.Players["a"], r.Players["b"] = p1, p2
	r.damageDroneDirect(idx, 20, 0, 0, nil, false, true)
	if w.MaxHP != 1260 || !w.scaled {
		t.Fatalf("expected pierce damage to trigger 2-pilot Warden scaling (1260), got max=%d scaled=%v", w.MaxHP, w.scaled)
	}
	sc := spawnDrone(Point{120, 120}, "shield_carrier")
	sc.Facing = 1
	sc.ShieldAngle = 0
	r.Drones = []Drone{sc}
	// Pilot stands IN FRONT of Shield Carrier (+X), but blast detonates BEHIND it (-X).
	frontPilot := &Pilot{Point: Point{130, 120}, Status: "live", HP: 100}
	r.Players["front"] = frontPilot
	r.splash(&Shot{Point: Point{117, 120}, owner: frontPilot, Gear: legacy}, 5, tools[legacy])
	if r.Drones[0].HP >= sc.MaxHP || r.Drones[0].ShieldHP < sc.ShieldMax {
		t.Fatalf("back blast should bypass front shield: hp=%d shield=%d", r.Drones[0].HP, r.Drones[0].ShieldHP)
	}
}

func TestGadgetOnlyExtractionAndRemoteChargeDistantCutter(t *testing.T) {
	p := &Pilot{Status: "live", HP: 100, pilotRC: pilotRC{Gadget: gadgetInjector, GadgetCharges: 2}}
	if !p.canExtractLoot() {
		t.Fatal("gadget-only pilot with charges must be allowed to extract")
	}
	p.GadgetCharges = 0
	if p.canExtractLoot() {
		t.Fatal("0-charge spent gadget alone must not qualify for extraction")
	}
	r := regionalRaid(94, roomKey{true, false, depths, "", 0}, 4)
	depot := stationByID(t, r, "machine_depot")
	// Sever the first support, place a Remote Charge on the second, and detonate from >60 tiles away.
	if len(depot.Cuts) < 2 {
		t.Fatal("expected machine_depot cuts")
	}
	for y := int(depot.Y) - 10; y <= int(depot.Y)+2; y++ {
		r.Rows[y][int(depot.Cuts[0].X)] = '.'
	}
	remote := &Pilot{Point: Point{depot.X + 75, depot.Y}, Status: "live", HP: 100, pilotRC: pilotRC{Gadget: gadgetCharge, GadgetCharges: 0}}
	r.Players["far"] = remote
	r.charges = append(r.charges, remoteCharge{ID: 1, Owner: "far", Point: depot.Cuts[1], Angle: 0, Armed: true})
	r.detonateCharge(remote, 0)
	if remote.credits.fallen&depot.Bit == 0 {
		t.Fatal("expected distant Remote Charge owner to receive depot collapse credit")
	}
}

func TestJournalBuyStockAndBossContributors(t *testing.T) {
	var prof Profile
	prof.Bank = 100
	prof.Career.RealXP = 9000
	for i := range prof.Career.Research {
		prof.Career.Research[i] = true
	}
	if !prof.buyStock("w2") || !prof.Career.Journal.hasWeapon(2) {
		t.Fatal("buyStock must record purchased weapon in Journal.WeaponsSeen")
	}
	r := room(11, false)
	p1 := &Pilot{Point: r.Starts[0], Status: "live", HP: 100}
	p2 := &Pilot{Point: r.Starts[0], Status: "live", HP: 100}
	r.Players["a"], r.Players["b"] = p1, p2
	r.creditBoss(p1, 500)
	r.creditBoss(p2, 400)
	r.bossWreckKind(r.Starts[0], warden)
	bit := journalEnemyBit(warden)
	if p1.runJournal.Enemies&bit == 0 || p2.runJournal.Enemies&bit == 0 {
		t.Fatalf("both guardian contributors must record Warden in Bestiary: p1=%x p2=%x", p1.runJournal.Enemies, p2.runJournal.Enemies)
	}
	if p1.runJournal.WeaponsSeen == ([12]uint32{}) {
		t.Fatal("bossShare weapon must be recorded in runJournal.WeaponsSeen")
	}
}
