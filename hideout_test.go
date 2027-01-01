package main

import "testing"

func maxMaterials() [matCount]int {
	var m [matCount]int
	for i := range m {
		m[i] = 50
	}
	return m
}

func TestHideoutUpgradeStation(t *testing.T) {
	var p Profile
	// Fails when rank, amber, cores, schematics, or mats are short.
	if p.craft(order("upgrade_station", "0", "u0")) {
		t.Fatal("upgraded research_lab without requirements")
	}
	p.Career.RealXP = workshop.Thresholds[7] // Rank 8
	p.Bank = 100
	p.Career.Cores = 20
	p.Career.MatBank = maxMaterials()
	p.Career.SchematicMask = schematicBit("schematic_pistol")
	if p.craft(order("upgrade_station", "research_lab", "u1")) {
		t.Fatal("un-decoded schematic satisfied SchematicsReq")
	}
	if !p.craft(order("decode_schematic", "schematic_pistol", "d1")) {
		t.Fatal("failed to decode owned schematic")
	}
	bankBefore, coresBefore := p.Bank, p.Career.Cores
	matsBefore := p.Career.MatBank
	if !p.craft(order("upgrade_station", "research_lab", "u2")) {
		t.Fatal("valid research_lab upgrade rejected")
	}
	def := content.Hideout.Stations[stationResearch].Levels[1]
	if p.Career.stationLv(stationResearch) != 2 || p.Bank != bankBefore-def.Amber || p.Career.Cores != coresBefore-def.Cores {
		t.Fatalf("unexpected post-upgrade state: lv=%d bank=%d cores=%d", p.Career.stationLv(stationResearch), p.Bank, p.Career.Cores)
	}
	for i, cost := range def.MatCost {
		if p.Career.MatBank[i] != matsBefore[i]-cost {
			t.Fatalf("mat[%d]=%d, want %d", i, p.Career.MatBank[i], matsBefore[i]-cost)
		}
	}
	checkArmoryUpgradeCap(t, &p)
}

func checkArmoryUpgradeCap(t *testing.T, p *Profile) {
	t.Helper()
	// Numeric target "1" upgrades Armory, and capping at Lv 5 rejects further upgrades.
	p.Career.RealXP = workshop.Thresholds[maxLevel-1]
	p.Bank, p.Career.Cores = 1000, 100
	p.Career.MatBank = maxMaterials()
	for wantLv := 2; wantLv <= maxStationLv; wantLv++ {
		if !p.craft(order("upgrade_station", "1", "arm"+string(rune('0'+wantLv)))) || p.Career.stationLv(stationArmory) != wantLv {
			t.Fatalf("armory upgrade to %d failed", wantLv)
		}
	}
	if p.craft(order("upgrade_station", "armory", "arm6")) || p.craft(order("upgrade_station", "4", "bad")) {
		t.Fatal("accepted overflow or invalid station index")
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"workshop","Work":"upgrade_station","Target":"0","Request":"f","Cores":9}`)); err == nil {
		t.Fatal("accepted forged extra field on upgrade_station")
	}
}

func TestHideoutDecodeSchematicAndDiscount(t *testing.T) {
	var p Profile
	if p.craft(order("decode_schematic", "schematic_rifle", "d0")) {
		t.Fatal("decoded unowned schematic")
	}
	if p.craft(order("decode_schematic", "not_a_schematic", "d1")) {
		t.Fatal("decoded invalid schematic")
	}
	p.Career.SchematicMask = schematicBit("schematic_rifle") | schematicBit("schematic_cutter")
	if !p.craft(order("decode_schematic", "schematic_rifle", "d2")) {
		t.Fatal("failed to decode schematic_rifle")
	}
	if p.Career.SchematicMask&schematicBit("schematic_rifle") == 0 {
		t.Fatal("decode cleared SchematicMask extraction record")
	}
	if p.craft(order("decode_schematic", "schematic_rifle", "d3")) {
		t.Fatal("decoded schematic_rifle twice")
	}
	kineticIdx, energyIdx := findFamilyProject("kinetic"), findFamilyProject("energy")
	if got, want := effectiveResearchCores(p.Career, kineticIdx), max(1, (workshop.Projects[kineticIdx].Cores+1)/2); got != want {
		t.Fatalf("kinetic discounted cores = %d, want %d", got, want)
	}
	if got := effectiveResearchCores(p.Career, energyIdx); got != workshop.Projects[energyIdx].Cores {
		t.Fatalf("energy unexpectedly discounted: %d != %d", got, workshop.Projects[energyIdx].Cores)
	}
	if got := effectiveResearchCores(p.Career, armorProject+2); got != workshop.Projects[armorProject+2].Cores {
		t.Fatalf("armor unexpectedly discounted by rifle schematic: %d", got)
	}
	// Research Lab + kinetic project actually charges discounted Core cost.
	p.Career.RealXP = workshop.Thresholds[maxLevel-1]
	p.Career.Stations[stationResearch] = 4
	wantCost := effectiveResearchCores(p.Career, kineticIdx)
	p.Career.Cores = wantCost
	if !p.craft(order("research", weaponKey(legacy+(kineticIdx-4)*patterns*perks), "rk")) || p.Career.Cores != 0 {
		t.Fatalf("discounted research failed or wrong cost: cores=%d wantCost=%d", p.Career.Cores, wantCost)
	}
	// Cutter schematic discounts hook/utility; encrypted_drive discounts armor globally.
	p.Career.DecodedMask |= schematicBit("schematic_cutter")
	if got := effectiveResearchCores(p.Career, hookProject); got != 1 {
		t.Fatalf("hook discounted cores = %d, want 1", got)
	}
	p.Career.DecodedMask = schematicBit("encrypted_drive")
	if got, want := effectiveResearchCores(p.Career, armorProject+4), max(1, (workshop.Projects[armorProject+4].Cores+1)/2); got != want {
		t.Fatalf("encrypted_drive armor cores = %d, want %d", got, want)
	}
}

func findFamilyProject(caliber string) int {
	for i, fam := range families {
		if caliberByKind[fam.Kind] == caliber && workshop.Projects[4+i].Cores >= 3 {
			return 4 + i
		}
	}
	panic("missing family for caliber " + caliber)
}

func findLabTierRecipe(lab int) string {
	for key, r := range workshop.Recipes {
		if requiredResearchLab(workshop.Projects[r.Project].Level) == lab {
			return key
		}
	}
	return ""
}

func TestHideoutResearchLabGate(t *testing.T) {
	p := Profile{Career: career{RealXP: workshop.Thresholds[maxLevel-1], Cores: 50}}
	if !p.craft(order("research", "hook", "hk")) || !p.Career.eligible("hook") {
		t.Fatal("hook (Lv 13) should unlock at Research Lab Lv 1")
	}
	for lab := 2; lab <= 4; lab++ {
		key := findLabTierRecipe(lab)
		if key == "" {
			t.Fatalf("missing recipe for lab tier %d", lab)
		}
		checkLabTierGate(t, &p, key, lab)
	}
}

func checkLabTierGate(t *testing.T, p *Profile, key string, lab int) {
	t.Helper()
	p.Career.Stations[stationResearch] = uint8(lab - 1)
	if p.craft(order("research", key, "bad"+key)) {
		t.Fatalf("researched %s at lab lv %d", key, lab-1)
	}
	p.Career.Stations[stationResearch] = uint8(lab)
	if !p.craft(order("research", key, "ok"+key)) {
		t.Fatalf("failed research %s at lab lv %d", key, lab)
	}
	rLv := workshop.Recipes[key].Level
	p.Career.Stations[stationResearch] = uint8(requiredResearchLab(rLv) - 1)
	if p.Career.eligible(key) {
		t.Fatalf("eligible bypassed lab gate for %s (lv %d)", key, rLv)
	}
	p.Career.Stations[stationResearch] = uint8(requiredResearchLab(rLv))
	if !p.Career.eligible(key) {
		t.Fatalf("eligible rejected %s at required lab lv", key)
	}
}

func TestHideoutCraftM3AndStashCap(t *testing.T) {
	p := Profile{Bank: 500, Career: career{RealXP: workshop.Thresholds[maxLevel-1], Cores: 20, MatBank: maxMaterials()}}
	checkCraftTiers(t, &p)
	checkArmoryCapFlow(t, &p)
}

func checkCraftTiers(t *testing.T, p *Profile) {
	t.Helper()
	if p.craft(order("craft_m3", "pack_mk2", "p0")) {
		t.Fatal("crafted pack_mk2 at Fabrication Bench Lv 1")
	}
	p.Career.Stations[stationFabrication] = 4
	p.Career.Stations[stationResearch] = 3
	if !p.craft(order("craft_m3", "pack_mk2", "p1")) || p.Career.PackTier != 2 {
		t.Fatal("pack_mk2 craft failed")
	}
	if p.craft(order("craft_m3", "pack_mk2", "p2")) {
		t.Fatal("re-crafted owned pack_mk2 tier")
	}
	if !p.craft(order("craft_m3", "cutter_mk2", "c1")) || p.Career.CutterTier != 2 {
		t.Fatal("cutter_mk2 craft failed")
	}
	if !p.craft(order("craft_m3", "secure_mk2", "s1")) || p.Career.SecureTier != 2 {
		t.Fatal("secure_mk2 craft failed")
	}
}

func checkArmoryCapFlow(t *testing.T, p *Profile) {
	t.Helper()
	for i := range baseStashCap - 1 {
		p.Stash[loanerWeapons+i] = 1
	}
	p.Career.BeltStock[consumableIndex("medkit")] = 1
	if p.craft(order("craft_m3", "headlamp", "hl0")) {
		t.Fatal("headlamp bypassed stash cap 40")
	}
	if !p.craft(order("craft_m3", "medkit", "mk1")) || p.Career.BeltStock[consumableIndex("medkit")] != 2 {
		t.Fatal("partial medkit stack blocked at cap 40")
	}
	p.Career.Stations[stationArmory] = 2
	if !p.craft(order("craft_m3", "headlamp", "hl1")) || p.Career.Headlamps != 1 {
		t.Fatal("headlamp failed after Armory Lv 2 cap expansion")
	}
	if !p.craft(order("craft_m3", "ammo_kinetic", "am1")) || p.Career.AmmoStock[ammoIndex("kinetic")] != 1 {
		t.Fatal("ammo_kinetic craft failed")
	}
	checkArmoryOverflowClear(t, p)
}

func checkArmoryOverflowClear(t *testing.T, p *Profile) {
	t.Helper()
	rep := RunReport{Outcome: "extracted", Real: true, PackLoot: []packItem{makeLootPackItem("scrap_steel", 3)}}
	if ovf := hookSettlePackLoot(p, &rep); ovf != 0 || hasOverflow(p.Career) {
		t.Fatalf("Armory Lv 2 failed to settle inside cap 65: ovf=%d", ovf)
	}
	for usedStashSlots(p) < 65 {
		p.Locker[usedStashSlots(p)%len(p.Locker)]++
	}
	p.Career.Overflow[0] = packItem{DefID: "headlamp", Category: "tool", Qty: 1}
	if clearOverflow(p) {
		t.Fatal("clearOverflow succeeded at full Armory Lv 2 cap")
	}
	p.Career.Stations[stationArmory] = 3
	if !clearOverflow(p) || p.Career.Headlamps != 2 || hasOverflow(p.Career) {
		t.Fatal("clearOverflow failed after Armory Lv 3 cap expansion")
	}
}
