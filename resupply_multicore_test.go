package main

import "testing"

func resupplyTestPilot(at Point, breakGreavesWithID bool) *Pilot {
	p := operator(at)
	p.pack(legacy, &Magazine{Loaded: 2, Reserve: 1})
	clip2 := tools[legacy+perks].Clip
	p.pack(legacy+perks, &Magazine{Loaded: clip2, Reserve: clip2*3 - 1})
	p.Armor = outfit{1, 6, 0}
	p.Plates = outfit{2, armorShop[5].Strength - 1, 0}
	if breakGreavesWithID {
		p.Armor[2] = 11
	}
	return p
}

func assertResupplied(t *testing.T, label string, p *Pilot) {
	t.Helper()
	clip1 := tools[legacy].Clip
	clip2 := tools[legacy+perks].Clip
	wantHelmet := 2 + max(1, (armorShop[0].Strength*35+50)/100)
	if p.Ammo[0].Reserve != 1+clip1 {
		t.Fatalf("%s weapon 0 reserve=%d want %d", label, p.Ammo[0].Reserve, 1+clip1)
	}
	if p.Ammo[1].Reserve != clip2*3 {
		t.Fatalf("%s weapon 1 reserve=%d want cap %d", label, p.Ammo[1].Reserve, clip2*3)
	}
	if p.Plates[0] != wantHelmet || p.Plates[1] != armorShop[5].Strength {
		t.Fatalf("%s plates=%v want [%d %d 0]", label, p.Plates, wantHelmet, armorShop[5].Strength)
	}
	if p.Plates[2] != 0 {
		t.Fatalf("%s broken plate restored: %v", label, p.Plates)
	}
}

func assertNotResupplied(t *testing.T, label string, p *Pilot) {
	t.Helper()
	clip2 := tools[legacy+perks].Clip
	if p.Ammo[0].Reserve != 1 || p.Ammo[1].Reserve != clip2*3-1 {
		t.Fatalf("%s ammo unexpectedly changed: %+v", label, p.Ammo)
	}
	if p.Plates[0] != 2 || p.Plates[1] != armorShop[5].Strength-1 || p.Plates[2] != 0 {
		t.Fatalf("%s plates unexpectedly changed: %v", label, p.Plates)
	}
}

func TestFieldResupplyRefillsAmmoAndPatchesIntactPlates(t *testing.T) {
	for _, siteID := range []string{"mining_camp", "machine_depot"} {
		r := sizedRaid(94, false, true, 4)
		s := stationByID(t, r, siteID)
		op := resupplyTestPilot(s.Panel, false)
		near := resupplyTestPilot(Point{s.Panel.X + 20, s.Panel.Y}, true)
		far := resupplyTestPilot(Point{s.Panel.X + 40, s.Panel.Y}, false)
		down := resupplyTestPilot(Point{s.Panel.X + 5, s.Panel.Y}, false)
		down.HP = 0
		r.Players = map[string]*Pilot{"op": op, "near": near, "far": far, "down": down}
		for range stationTicks {
			r.operate(op)
		}
		assertResupplied(t, siteID+" operator", op)
		assertResupplied(t, siteID+" near", near)
		assertNotResupplied(t, siteID+" far", far)
		assertNotResupplied(t, siteID+" down", down)
	}

	r := sizedRaid(94, false, true, 4)
	relay := stationByID(t, r, "relay_station")
	op := resupplyTestPilot(relay.Panel, false)
	r.Players = map[string]*Pilot{"op": op}
	for range stationTicks {
		r.operate(op)
	}
	assertNotResupplied(t, "relay_station", op)
}

func measureHunterCycle(t *testing.T, cores int) (charge, dmg, flank int) {
	t.Helper()
	r := auditLab(180, 120)
	p := deploy(Input{}, Profile{})
	p.Point = Point{80, 60}
	p.Cores = cores
	r.Players["p"] = &p
	r.stepPursuit(&p)
	if p.Hunter == nil {
		t.Fatalf("cores=%d did not spawn hunter", cores)
	}
	charge = p.Hunter.Charge
	for range charge {
		r.stepPursuit(&p)
	}
	if p.Hunter == nil || p.Hunter.Dive != diveTicks {
		t.Fatalf("cores=%d missing dive after %d ticks", cores, charge)
	}
	hpBefore := p.HP
	for range diveTicks {
		if p.Hunter == nil || p.Hunter.Dive == 0 {
			break
		}
		r.stepPursuit(&p)
	}
	return charge, hpBefore - p.HP, p.Hunter.Flank
}

func checkMultiCoreBounty(t *testing.T) {
	t.Helper()
	p := Profile{}
	p.recordMission("salvage")
	p.recordMission("salvage")
	items := reservation{Real: true}
	cases := []struct {
		cores, bonus, xp, bank int
	}{
		{1, 0, 8, 5},
		{2, 6, 20, 16},
		{3, 12, 20, 33},
	}
	for _, tc := range cases {
		res := outcome{
			MissionID: "salvage",
			Report:    RunReport{Real: true, Outcome: "extracted", Amber: 2, Bonus: 3, Cores: tc.cores},
		}
		rep := p.apply(items, res)
		if rep.CoreBonus != tc.bonus || rep.XP != tc.xp || p.Bank != tc.bank || p.Earned != tc.bank {
			t.Fatalf("cores=%d got bonus=%d xp=%d bank=%d earned=%d",
				tc.cores, rep.CoreBonus, rep.XP, p.Bank, p.Earned)
		}
	}
	lost := p.apply(items, outcome{
		MissionID: "salvage",
		Report:    RunReport{Real: true, Outcome: "lost", Cores: 3},
	})
	if lost.CoreBonus != 0 || p.Bank != 33 {
		t.Fatalf("lost 3-core got bonus=%d bank=%d", lost.CoreBonus, p.Bank)
	}
}

func TestMultiCoreHunterEscalationAndBounty(t *testing.T) {
	cases := []struct {
		cores, charge, dmg, flank int
	}{
		{1, 26, 32, 42},
		{2, 22, 40, 36},
		{3, 18, 48, 30},
		{4, 18, 48, 30},
	}
	for _, tc := range cases {
		charge, dmg, flank := measureHunterCycle(t, tc.cores)
		if charge != tc.charge || dmg != tc.dmg || flank != tc.flank {
			t.Fatalf("cores=%d got charge=%d dmg=%d flank=%d want %d/%d/%d",
				tc.cores, charge, dmg, flank, tc.charge, tc.dmg, tc.flank)
		}
	}
	checkMultiCoreBounty(t)
}
