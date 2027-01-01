// Runtime formula tests for weapon mods and elemental armor linings.
package main

import (
	"math"
	"testing"
)

func verifyModCombatFormulas(t *testing.T) {
	t.Helper()
	w := legacy + 2*patterns*perks
	cases := []struct {
		slot int
		id   string
		dmg  int
		rel  int
		spr  float64
		spd  float64
	}{
		{0, "compensator", 100, 40, 0.65, 1.0},
		{0, "long_barrel", 108, 40, 1.0, 1.20},
		{1, "fast_draw", 100, 30, 1.0, 1.0},
		{1, "overcharge_cell", 118, 40, 1.0, 1.0},
		{2, "focus_emitter", 110, 40, 0.75, 1.0},
		{3, "masterwork_frame", 110, 35, 0.85, 1.0},
	}
	for _, tc := range cases {
		p := modTestPilot(w, tc.slot, tc.id)
		if got := hookWeaponModDamage(p, 100); got != tc.dmg {
			t.Fatalf("%s dmg=%d want %d", tc.id, got, tc.dmg)
		}
		if got := p.reloadTicks(40); got != tc.rel {
			t.Fatalf("%s reload=%d want %d", tc.id, got, tc.rel)
		}
		if got := hookWeaponModSpread(p, 1.0); math.Abs(got-tc.spr) > 1e-6 {
			t.Fatalf("%s spread=%v want %v", tc.id, got, tc.spr)
		}
		if got := hookWeaponModSpeed(p, 1.0); math.Abs(got-tc.spd) > 1e-6 {
			t.Fatalf("%s speed=%v want %v", tc.id, got, tc.spd)
		}
	}
	pExt := modTestPilot(w, 1, "extended_mag")
	baseClip := max(2, tools[w].Clip)
	wantClip := max(baseClip+1, int(math.Ceil(float64(baseClip)*1.35)))
	if got := hookWeaponModClip(pExt, baseClip); got != wantClip {
		t.Fatalf("extended_mag clip=%d want %d", got, wantClip)
	}
	if got := hookWeaponModClip(pExt, 1); got != 2 {
		t.Fatalf("extended_mag min +1 failed: got %d", got)
	}
	pLow := modTestPilot(w, 2, "low_light_optic")
	if pv := pilotPackView(pLow); pv == nil || !pv.LowLightOptic {
		t.Fatalf("expected LowLightOptic true in packView, got %+v", pv)
	}
	r := newRaid(2)
	r.Real = true
	r.spawnShot(modTestPilot(w, 0, "long_barrel"), Point{10, 10}, w, 0, false)
	r.spawnShot(modTestPilot(w, 0, ""), Point{10, 10}, w, 0, false)
	if len(r.shots) != 2 || math.Abs(r.shots[0].VX-r.shots[1].VX*1.20) > 1e-6 {
		t.Fatalf("long_barrel spawnShot velocity mismatch: %+v vs %+v", r.shots[0], r.shots[1])
	}
}

func verifyModNoiseAndWeakPoint(t *testing.T) {
	t.Helper()
	w := legacy + patterns*perks
	silenced := modTestPilot(w, 0, "silencer")
	loud := modTestPilot(w, 0, "")
	if got := hookWeaponModNoise(silenced, 28); math.Abs(got-28*0.55) > 1e-6 {
		t.Fatalf("silencer noise=%v want %v", got, 28*0.55)
	}
	r1 := &Raid{Drones: []Drone{spawnDrone(Point{70, 50}, "scout")}}
	loud.Point = Point{50, 50}
	r1.alertGunshotNoise(loud)
	r2 := &Raid{Drones: []Drone{spawnDrone(Point{70, 50}, "scout")}}
	silenced.Point = Point{50, 50}
	r2.alertGunshotNoise(silenced)
	if r1.Drones[0].memory == 0 || r2.Drones[0].memory != 0 {
		t.Fatalf("silencer alert failed: loud=%d silenced=%d", r1.Drones[0].memory, r2.Drones[0].memory)
	}
	therm := modTestPilot(w, 2, "thermal_optic")
	if got := hookWeaponModWeakPoint(therm); math.Abs(got-0.15) > 1e-6 {
		t.Fatalf("thermal_optic weak point=%v want 0.15", got)
	}
	bot := spawnDrone(Point{50, 50}, warden)
	bot.weakPoint, bot.weakKind = &Point{50, 50}, "legs"
	rW := &Raid{}
	if got, want := rW.wardenWeakPointDamage(&bot, Point{50, 50}, 100, therm), int(math.Round(100*wardenLegsMult*1.15)); got != want {
		t.Fatalf("warden thermal_optic dmg=%d want %d", got, want)
	}
}

func verifyModFastAndHandgunIsolation(t *testing.T) {
	t.Helper()
	fast := &Pilot{Status: "live", HP: 100, Gear: 20, Slot: 1, Bag: []int{20}}
	fast.pilotM3.weaponMods = [4]string{"long_barrel", "extended_mag", "thermal_optic", "masterwork_frame"}
	fast.pilotM3.armorLinings = [armorSlots]string{"cold", "toxic", "thermal"}
	if hookWeaponModDamage(fast, 100) != 100 || hookWeaponModReload(fast, 40) != 40 || hookWeaponModClip(fast, 10) != 10 {
		t.Fatal("Fast pilot received weapon mod bonuses")
	}
	if hookArmorLiningResist(fast, "cold", 10) != 10 || hookArmorLiningResist(fast, "thermal", 10) != 10 {
		t.Fatal("Fast pilot received armor lining resistance")
	}
	hg := modTestPilot(handgunID, 3, "masterwork_frame")
	hg.Gear, hg.Slot = handgunID, 0
	if hookWeaponModDamage(hg, 16) != 16 || hookWeaponModWeakPoint(hg) != 0 {
		t.Fatal("free Handgun received weapon mod bonuses")
	}
}

func verifyLiningResistanceEffects(t *testing.T) {
	t.Helper()
	prof := maxedModProfile()
	c := prof.Career
	p := &Pilot{Status: "live", HP: 100, permit: &c}
	p.Armor = outfit{1, 6, 11}
	p.Plates = outfit{12, 12, 12}
	p.pilotM3.armorLinings = [armorSlots]string{"cold", "toxic", "thermal"}
	if hookArmorLiningResist(p, "cold", 12) != 7 || hookArmorLiningResist(p, "toxic", 10) != 6 || hookArmorLiningResist(p, "thermal", 14) != 8 {
		t.Fatal("unexpected lining damage reduction")
	}
	if got := hazardElementDamage(p, "toxic", 10); got != 6 {
		t.Fatalf("toxic hazardElementDamage=%d want 6", got)
	}
	p.Plates[0] = 0
	if hookArmorLiningResist(p, "cold", 12) != 12 {
		t.Fatal("broken plate still conferred cold lining resistance")
	}
	pLava := &Pilot{Status: "live", HP: 100, permit: &c}
	pLava.Armor, pLava.Plates = outfit{0, 0, 11}, outfit{0, 0, 12}
	pLava.pilotM3.armorLinings[2] = "thermal"
	pLava.Heat = hz
	pLava.hazardDamage()
	pPlain := &Pilot{Status: "live", HP: 100, permit: &c}
	pPlain.Armor, pPlain.Plates = outfit{0, 0, 11}, outfit{0, 0, 12}
	pPlain.Heat = hz
	pPlain.hazardDamage()
	if pLava.Plates[2] <= pPlain.Plates[2] {
		t.Fatalf("thermal lining did not reduce lava damage: lined=%d plain=%d", pLava.Plates[2], pPlain.Plates[2])
	}
}
