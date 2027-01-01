// TDD tests for per-copy weapon mod and armor lining install rules and wire validation.
package main

import "testing"

func maxedModProfile() Profile {
	var p Profile
	p.Bank = 1000
	p.Career.RealXP = workshop.Thresholds[maxLevel-1]
	p.Career.Cores = 50
	p.Career.MatBank = maxMaterials()
	p.Career.Stations = [stationCount]uint8{5, 5, 5, 5}
	for i := range p.Career.Research {
		p.Career.Research[i] = true
	}
	return p
}

func modTestPilot(toolID int, modSlot int, modID string) *Pilot {
	prof := maxedModProfile()
	c := prof.Career
	p := &Pilot{
		Status: "live", HP: 100, permit: &c,
		Gear: toolID, Slot: 1, Bag: []int{toolID},
		Ammo:    []Magazine{{Loaded: tools[toolID].Clip, Reserve: tools[toolID].Clip}},
		pilotM2: pilotM2{pack: initPilotPack(c, false, [3]packItem{}, nil)},
	}
	if modID != "" {
		p.pilotM3.bagMods[0][modSlot] = modID
		p.pilotM3.weaponMods[modSlot] = modID
	}
	return p
}

func TestWeaponMods(t *testing.T) {
	verifyModInstallRules(t)
	verifyModWireValidation(t)
	verifyModCombatFormulas(t)
	verifyModNoiseAndWeakPoint(t)
	verifyModFastAndHandgunIsolation(t)
	verifyWeaponModsCustody(t)
	verifyWeaponModRegressions(t)
}

func verifyModInstallRules(t *testing.T) {
	t.Helper()
	toolID := legacy + patterns*perks
	p := maxedModProfile()
	checkModInstallRejects(t, &p, toolID)
	mod, _ := modByID("silencer")
	bankBefore, matsBefore := p.Bank, p.Career.MatBank
	if !installWeaponMod(&p, toolID, "silencer") {
		t.Fatal("valid silencer install rejected")
	}
	assertModCostDeducted(t, p, bankBefore, matsBefore, mod.Amber, mod.Mats)
	mc := p.Career.ModCopies[0]
	if mc.Kind != "weapon" || mc.ItemID != toolID || mc.Mods[0] != "silencer" || mc.UID == "" {
		t.Fatalf("unexpected ModCopies[0]: %+v", mc)
	}
	bankAfter := p.Bank
	if installWeaponMod(&p, toolID, "silencer") || p.Bank != bankAfter {
		t.Fatal("duplicate mod install charged or succeeded")
	}
	if !installWeaponMod(&p, toolID, "compensator") || p.Career.ModCopies[0].Mods[0] != "compensator" {
		t.Fatal("failed to replace barrel mod")
	}
	p.Career.Stations[stationArmory] = 5
	if !installWeaponMod(&p, toolID, "masterwork_frame") || p.Career.ModCopies[0].Mods[3] != "masterwork_frame" {
		t.Fatal("failed to install masterwork_frame in slot 3")
	}
	checkModCopiesFull(t, toolID)
}

func checkModInstallRejects(t *testing.T, p *Profile, toolID int) {
	t.Helper()
	if installWeaponMod(p, 0, "silencer") || installWeaponMod(p, handgunID, "silencer") {
		t.Fatal("accepted non-physical weapon for mod install")
	}
	if installWeaponMod(p, toolID, "silencer") {
		t.Fatal("installed mod without owning weapon in Stash")
	}
	p.Stash[toolID] = 1
	p.Career.Stations[stationArmory] = 1
	if installWeaponMod(p, toolID, "silencer") {
		t.Fatal("installed barrel mod below Armory Lv 2")
	}
	p.Career.Stations[stationArmory] = 2
	if installWeaponMod(p, toolID, "extended_mag") || installWeaponMod(p, toolID, "unknown_mod") {
		t.Fatal("accepted gated or unknown mod")
	}
	mod, _ := modByID("silencer")
	p.Bank = mod.Amber - 1
	if installWeaponMod(p, toolID, "silencer") {
		t.Fatal("installed mod with insufficient amber")
	}
	p.Bank = 500
	p.Career.MatBank = [matCount]int{}
	if installWeaponMod(p, toolID, "silencer") {
		t.Fatal("installed mod with insufficient mats")
	}
	p.Career.MatBank = maxMaterials()
}

func assertModCostDeducted(t *testing.T, p Profile, bankBefore int, matsBefore [matCount]int, amber int, mats [matCount]int) {
	t.Helper()
	if p.Bank != bankBefore-amber {
		t.Fatalf("bank=%d want %d", p.Bank, bankBefore-amber)
	}
	for i, cost := range mats {
		if p.Career.MatBank[i] != matsBefore[i]-cost {
			t.Fatalf("mat[%d]=%d want %d", i, p.Career.MatBank[i], matsBefore[i]-cost)
		}
	}
}

func checkModCopiesFull(t *testing.T, toolID int) {
	t.Helper()
	p := maxedModProfile()
	p.Stash[toolID] = 1
	for i := range p.Career.ModCopies {
		p.Career.ModCopies[i] = moddedCopy{UID: "busy", Kind: "armor", ItemID: 1, Lining: "cold"}
	}
	bank := p.Bank
	if installWeaponMod(&p, toolID, "silencer") || p.Bank != bank {
		t.Fatal("installed mod with full ModCopies table")
	}
}

func verifyModWireValidation(t *testing.T) {
	t.Helper()
	p := maxedModProfile()
	p.Stash[68] = 1
	p.Locker[0] = 1
	for _, bad := range []string{"68", "0:silencer", "68:bogus", "068:silencer", "68:a:b"} {
		if order("install_mod", bad, "m").validWorkshop() {
			t.Fatalf("accepted invalid install_mod target %q", bad)
		}
	}
	if !order("install_mod", "68:silencer", "m1").validWorkshop() || !order("install_mod", "12:masterwork_frame", "m2").validWorkshop() {
		t.Fatal("rejected valid install_mod wire command")
	}
	if !p.craft(order("install_mod", "68:silencer", "m3")) || p.Career.ModCopies[0].Mods[0] != "silencer" {
		t.Fatal("craft install_mod failed")
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"workshop","Work":"install_mod","Target":"68:silencer","Request":"f","Gear":1}`)); err == nil {
		t.Fatal("accepted forged extra field on install_mod")
	}
}

func TestArmorLinings(t *testing.T) {
	verifyLiningInstallAndWire(t)
	verifyLiningResistanceEffects(t)
	verifyArmorLiningsCustody(t)
	verifyArmorLiningRegressions(t)
}

func verifyLiningInstallAndWire(t *testing.T) {
	t.Helper()
	p := maxedModProfile()
	if installArmorLining(&p, 0, "cold") || installArmorLining(&p, len(armorShop)+1, "cold") || installArmorLining(&p, 1, "cold") {
		t.Fatal("accepted invalid or unowned armor for lining")
	}
	p.Locker[0] = 1
	p.Career.Stations[stationFabrication] = 1
	if installArmorLining(&p, 1, "cold") {
		t.Fatal("installed cold lining below Fabrication Lv 2")
	}
	p.Career.Stations[stationFabrication] = 2
	if installArmorLining(&p, 1, "toxic") || installArmorLining(&p, 1, "thermal") {
		t.Fatal("installed lining above Fabrication level")
	}
	p.Career.Stations[stationFabrication] = 4
	lin, _ := liningByID("cold")
	bank, mats := p.Bank, p.Career.MatBank
	if !installArmorLining(&p, 1, "cold") {
		t.Fatal("valid cold lining install rejected")
	}
	assertModCostDeducted(t, p, bank, mats, lin.Amber, lin.Mats)
	if installArmorLining(&p, 1, "cold") {
		t.Fatal("duplicate lining install succeeded")
	}
	if !order("install_lining", "1:thermal", "ln1").validWorkshop() || order("install_lining", "1:bogus", "ln2").validWorkshop() {
		t.Fatal("invalid install_lining wire validation")
	}
	if !p.craft(order("install_lining", "1:thermal", "ln3")) || p.Career.ModCopies[0].Lining != "thermal" {
		t.Fatal("craft install_lining failed")
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"workshop","Work":"install_lining","Target":"1:cold","Request":"f","Buy":1}`)); err == nil {
		t.Fatal("accepted forged extra field on install_lining")
	}
}
