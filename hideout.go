// Authoritative Hideout station upgrades, schematic decoding, crafting, and Survey Command gates.
package main

import (
	"math/bits"
	"slices"
	"strconv"
)

func init() {
	hookSectorSurveyLock = sectorSurveyLock
	hookApplyM3Work = applyM3Work
}

func sectorSurveyLock(c career, sec sectorDef) string {
	if c.stationLv(stationSurvey) < sec.MinSurveyLv {
		return "Requires Survey Command Lv " + strconv.Itoa(sec.MinSurveyLv)
	}
	return ""
}

func validM3Work(in Input) bool {
	switch in.Work {
	case "upgrade_station":
		return stationIndex(in.Target) >= 0
	case "decode_schematic":
		return schematicIndex(in.Target) >= 0
	case "craft_m3":
		_, ok := craftByID(in.Target)
		return ok
	case "claim_codex":
		return parseCodexIndex(in.Target) >= 0
	case "install_mod":
		_, _, ok := parseModTarget(in.Target)
		return ok
	case "install_lining":
		_, _, ok := parseLiningTarget(in.Target)
		return ok
	}
	return false
}

func applyM3Work(p *Profile, in Input) bool {
	switch in.Work {
	case "upgrade_station":
		return upgradeStation(p, stationIndex(in.Target))
	case "decode_schematic":
		return decodeSchematic(p, in.Target)
	case "craft_m3":
		return craftM3Item(p, in.Target)
	case "claim_codex":
		return claimCodexMilestone(p, parseCodexIndex(in.Target))
	case "install_mod":
		id, modID, ok := parseModTarget(in.Target)
		return ok && installWeaponMod(p, id, modID)
	case "install_lining":
		id, liningID, ok := parseLiningTarget(in.Target)
		return ok && installArmorLining(p, id, liningID)
	}
	return false
}

func stationIndex(target string) int {
	if len(target) == 1 && target[0] >= '0' && target[0] < '0'+stationCount {
		return int(target[0] - '0')
	}
	return slices.Index(stationOrder[:], target)
}

func craftByID(id string) (craftDef, bool) {
	for _, c := range content.Hideout.Crafts {
		if c.ID == id {
			return c, true
		}
	}
	return craftDef{}, false
}

func upgradeStation(p *Profile, idx int) bool {
	if p == nil || idx < 0 || idx >= stationCount {
		return false
	}
	cur := p.Career.stationLv(idx)
	if cur >= maxStationLv {
		return false
	}
	next := content.Hideout.Stations[idx].Levels[cur]
	if p.Career.level() < next.MinRank || p.Bank < next.Amber || p.Career.Cores < next.Cores {
		return false
	}
	if bits.OnesCount32(p.Career.DecodedMask) < next.SchematicsReq || !p.Career.spendMats(next.MatCost) {
		return false
	}
	p.Bank -= next.Amber
	p.Career.Cores -= next.Cores
	p.Career.Stations[idx] = uint8(cur + 1)
	return true
}

func decodeSchematic(p *Profile, defID string) bool {
	if p == nil {
		return false
	}
	idx := schematicIndex(defID)
	if idx < 0 {
		return false
	}
	bit := uint32(1) << uint(idx)
	if p.Career.SchematicMask&bit == 0 || p.Career.DecodedMask&bit != 0 {
		return false
	}
	p.Career.DecodedMask |= bit
	return true
}

// schematicMatchesProject maps decoded schematics to Workshop research projects:
//   - schematic_pistol / schematic_rifle / schematic_energy / schematic_ordnance match
//     weapon families (0..19) by projectile caliber (legacy 0..3 are energy).
//   - schematic_cutter matches hook and active utility projects (25..28).
//   - encrypted_drive grants a global research insight discount (including armor 20..24).
func schematicMatchesProject(decodedMask uint32, projectIdx int) bool {
	if decodedMask == 0 || projectIdx < 0 || projectIdx >= projects {
		return false
	}
	if decodedMask&schematicBit("encrypted_drive") != 0 {
		return true
	}
	if projectIdx >= hookProject {
		return decodedMask&schematicBit("schematic_cutter") != 0
	}
	if projectIdx >= armorProject {
		return false
	}
	return decodedMask&schematicForWeaponProject(projectIdx) != 0
}

func schematicForWeaponProject(projectIdx int) uint32 {
	cal := "energy"
	if projectIdx >= 4 {
		cal = caliberByKind[families[projectIdx-4].Kind]
	}
	switch cal {
	case "sidearm":
		return schematicBit("schematic_pistol")
	case "kinetic":
		return schematicBit("schematic_rifle")
	case "energy":
		return schematicBit("schematic_energy")
	case "ordnance":
		return schematicBit("schematic_ordnance")
	}
	return 0
}

// effectiveResearchCores returns a 50% Core discount (rounded up, min 1) when a
// matching schematic is decoded for projectIdx.
func effectiveResearchCores(c career, projectIdx int) int {
	if projectIdx < 0 || projectIdx >= projects {
		return 0
	}
	base := workshop.Projects[projectIdx].Cores
	if schematicMatchesProject(c.DecodedMask, projectIdx) {
		return max(1, (base+1)/2)
	}
	return base
}

func requiredResearchLab(level int) int {
	switch {
	case level >= 37:
		return 4
	case level >= 25:
		return 3
	case level >= 14:
		return 2
	default:
		return 1
	}
}

func craftM3Item(p *Profile, craftID string) bool {
	if p == nil {
		return false
	}
	c, ok := craftByID(craftID)
	if !ok || !canAffordCraft(p, c) {
		return false
	}
	if !applyCraftOutput(p, c) {
		return false
	}
	p.Bank -= c.Amber
	p.Career.Cores -= c.Cores
	p.Career.spendMats(c.Mats)
	return true
}

func canAffordCraft(p *Profile, c craftDef) bool {
	if p.Career.level() < c.MinRank || p.Career.stationLv(c.Station) < c.StationLv {
		return false
	}
	return p.Bank >= c.Amber && p.Career.Cores >= c.Cores && p.Career.hasMats(c.Mats)
}

func applyCraftOutput(p *Profile, c craftDef) bool {
	cap := stashCapFor(p.Career.stationLv(stationArmory))
	switch c.Kind {
	case "pack":
		return upgradeTier(&p.Career.PackTier, c.Tier)
	case "cutter":
		return upgradeTier(&p.Career.CutterTier, c.Tier)
	case "secure":
		return upgradeTier(&p.Career.SecureTier, c.Tier)
	case "headlamp":
		if usedStashSlots(p) >= cap {
			return false
		}
		p.Career.Headlamps++
		return true
	case "consumable":
		return craftStacked(p, c.DefID, consumableIndex(c.DefID), p.Career.BeltStock[:], defaultConsStashStack, cap)
	case "ammo":
		def, ok := lootByID(c.DefID)
		if !ok {
			return false
		}
		return craftStacked(p, c.DefID, ammoIndex(def.Caliber), p.Career.AmmoStock[:], defaultAmmoStashStack, cap)
	}
	return false
}

func upgradeTier(cur *uint8, target int) bool {
	if target <= max(1, int(*cur)) {
		return false
	}
	*cur = uint8(target)
	return true
}

func craftStacked(p *Profile, defID string, idx int, stock []int, fallback, cap int) bool {
	if idx < 0 || idx >= len(stock) {
		return false
	}
	stack := stashStackFor(defID, fallback)
	hasPartial := stock[idx] > 0 && stock[idx]%stack != 0
	if !hasPartial && usedStashSlots(p) >= cap {
		return false
	}
	stock[idx]++
	return true
}
