// Per-copy physical weapon mods and elemental armor linings: lookup, validation, and Workshop install.
package main

import (
	"strconv"
	"strings"
)

func init() {
	hookWeaponModDamage = weaponModDamage
	hookWeaponModReload = weaponModReload
	hookWeaponModClip = weaponModClip
	hookWeaponModSpread = weaponModSpread
	hookWeaponModSpeed = weaponModSpeed
	hookWeaponModNoise = weaponModNoise
	hookWeaponModWeakPoint = weaponModWeakPoint
	hookHasLowLightOptic = hasLowLightOptic
	hookArmorLiningResist = armorLiningResist
	hookSettleMods = settleModCopies
}

func modByID(id string) (modDef, bool) {
	for _, m := range content.Hideout.Mods {
		if m.ID == id {
			return m, true
		}
	}
	return modDef{}, false
}

func liningByID(id string) (liningDef, bool) {
	for _, l := range content.Hideout.Linings {
		if l.ID == id {
			return l, true
		}
	}
	return liningDef{}, false
}

func hasAnyMod(mods [4]string) bool {
	for _, m := range mods {
		if m != "" {
			return true
		}
	}
	return false
}

func hasModID(p *Pilot, modID string) bool {
	if p == nil || p.permit == nil || p.Gear == handgunID || modID == "" {
		return false
	}
	for _, m := range p.pilotM3.weaponMods {
		if m == modID {
			return true
		}
	}
	return false
}

func hasActiveLining(p *Pilot, kind string) bool {
	if p == nil || p.permit == nil || kind == "" {
		return false
	}
	for i := range armorSlots {
		if p.Armor[i] > 0 && p.Plates[i] > 0 && p.pilotM3.armorLinings[i] == kind {
			return true
		}
	}
	return false
}

func parseStrictIDTarget(target string) (int, string, bool) {
	left, right, ok := strings.Cut(target, ":")
	if !ok || left == "" || right == "" || strings.Contains(right, ":") {
		return 0, "", false
	}
	id, err := strconv.Atoi(left)
	if err != nil || strconv.Itoa(id) != left {
		return 0, "", false
	}
	return id, right, true
}

func parseModTarget(target string) (int, string, bool) {
	id, modID, ok := parseStrictIDTarget(target)
	if !ok || !physicalWeapon(id) {
		return 0, "", false
	}
	if _, exists := modByID(modID); !exists {
		return 0, "", false
	}
	return id, modID, true
}

func parseLiningTarget(target string) (int, string, bool) {
	id, liningID, ok := parseStrictIDTarget(target)
	if !ok || id < 1 || id > len(armorShop) {
		return 0, "", false
	}
	if _, exists := liningByID(liningID); !exists {
		return 0, "", false
	}
	return id, liningID, true
}

func findOrAllocModCopy(c *career, kind string, itemID, owned int) (int, bool) {
	existing, matchIdx, emptyIdx := 0, -1, -1
	for i := range c.ModCopies {
		mc := c.ModCopies[i]
		if mc.Kind == "" && emptyIdx < 0 {
			emptyIdx = i
		}
		if mc.Kind == kind && mc.ItemID == itemID {
			existing++
			if matchIdx < 0 {
				matchIdx = i
			}
		}
	}
	if matchIdx >= 0 {
		return matchIdx, true
	}
	if existing < owned && emptyIdx >= 0 {
		return emptyIdx, true
	}
	return -1, false
}

func findModCopyByUID(copies [maxModCopies]moddedCopy, kind string, itemID int, wantUID string) int {
	if wantUID == "" {
		return -1
	}
	for i, mc := range copies {
		if mc.Kind == kind && mc.ItemID == itemID && mc.UID == wantUID {
			return i
		}
	}
	return -1
}

func uidInUse(copies [maxModCopies]moddedCopy, uid string) bool {
	for _, mc := range copies {
		if mc.Kind != "" && mc.UID == uid {
			return true
		}
	}
	return false
}

func nextModUID(c career, kind string, itemID int) string {
	prefix := "w"
	if kind == "armor" {
		prefix = "a"
	}
	base := prefix + strconv.Itoa(itemID) + "-"
	for seq := 1; ; seq++ {
		uid := base + strconv.Itoa(seq)
		if !uidInUse(c.ModCopies, uid) {
			return uid
		}
	}
}

func installWeaponMod(p *Profile, toolID int, modID string) bool {
	if p == nil || !physicalWeapon(toolID) || p.Stash[toolID] <= 0 {
		return false
	}
	mod, ok := modByID(modID)
	if !ok || p.Career.stationLv(stationArmory) < mod.ArmoryLv {
		return false
	}
	if p.Bank < mod.Amber || !p.Career.hasMats(mod.Mats) {
		return false
	}
	slot, ok := findOrAllocModCopy(&p.Career, "weapon", toolID, p.Stash[toolID])
	if !ok {
		return false
	}
	copy := &p.Career.ModCopies[slot]
	if copy.Kind == "weapon" && copy.Mods[mod.Slot] == mod.ID {
		return false
	}
	p.Bank -= mod.Amber
	p.Career.spendMats(mod.Mats)
	if copy.Kind == "" {
		*copy = moddedCopy{UID: nextModUID(p.Career, "weapon", toolID), Kind: "weapon", ItemID: toolID}
	}
	copy.Mods[mod.Slot] = mod.ID
	return true
}

func installArmorLining(p *Profile, armorID int, liningID string) bool {
	if p == nil || armorID < 1 || armorID > len(armorShop) || p.Locker[armorID-1] <= 0 {
		return false
	}
	lin, ok := liningByID(liningID)
	if !ok || p.Career.stationLv(stationFabrication) < lin.FabLv {
		return false
	}
	if p.Bank < lin.Amber || !p.Career.hasMats(lin.Mats) {
		return false
	}
	slot, ok := findOrAllocModCopy(&p.Career, "armor", armorID, p.Locker[armorID-1])
	if !ok {
		return false
	}
	copy := &p.Career.ModCopies[slot]
	if copy.Kind == "armor" && copy.Lining == lin.ID {
		return false
	}
	p.Bank -= lin.Amber
	p.Career.spendMats(lin.Mats)
	if copy.Kind == "" {
		*copy = moddedCopy{UID: nextModUID(p.Career, "armor", armorID), Kind: "armor", ItemID: armorID}
	}
	copy.Lining = lin.ID
	return true
}
