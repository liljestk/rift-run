// Extraction pack/secure settlement and Armory Stash slot accounting.
package main

import "slices"

const (
	defaultMatStashStack  = 40
	defaultConsStashStack = 12
	defaultAmmoStashStack = 20
)

func init() {
	hookSettlePackLoot = settlePackLoot
}

func stashStackFor(id string, fallback int) int {
	if def, ok := lootByID(id); ok && def.StashStack > 0 {
		return def.StashStack
	}
	return fallback
}

func usedStashSlots(prof *Profile) int {
	slots := 0
	for id := loanerWeapons; id < storageSize; id++ {
		if physicalWeapon(id) {
			slots += prof.Stash[id]
		}
	}
	for _, qty := range prof.Locker {
		slots += qty
	}
	slots += prof.Career.Headlamps + prof.Career.Hooks + prof.Career.Keycards
	for _, qty := range prof.Career.Gadgets {
		slots += qty
	}
	for i, qty := range prof.Career.MatBank {
		slots += stackedSlotCount(qty, stashStackFor(matIDByIndex(i), defaultMatStashStack))
	}
	for i, qty := range prof.Career.BeltStock {
		slots += stackedSlotCount(qty, stashStackFor(consumableIDByIndex(i), defaultConsStashStack))
	}
	for i, qty := range prof.Career.AmmoStock {
		slots += stackedSlotCount(qty, stashStackFor(ammoDefs[i], defaultAmmoStashStack))
	}
	return slots
}

func stackedSlotCount(qty, stack int) int {
	if qty <= 0 || stack <= 0 {
		return 0
	}
	return (qty + stack - 1) / stack
}

func hasOverflow(c career) bool {
	for _, it := range c.Overflow {
		if it.Qty > 0 {
			return true
		}
	}
	return false
}

func collectExtractPackLoot(p *Pilot) (packLoot, secureLoot []packItem, headlamp bool) {
	ps := &p.pilotM2.pack
	if ps.Capacity <= 0 {
		return nil, nil, false
	}
	packLoot = slices.Clone(ps.Items)
	for _, b := range ps.Belt {
		if b.DefID != "" && b.Qty > 0 {
			packLoot = append(packLoot, b)
		}
	}
	secureLoot = slices.Clone(ps.Secure)
	return packLoot, secureLoot, ps.Headlamp
}

func settlePackLoot(prof *Profile, rep *RunReport) int {
	if prof == nil || rep == nil || rep.Outcome == "interrupted" || rep.Cause == "disconnect" {
		return 0
	}
	cap := stashCapFor(prof.Career.stationLv(stationArmory))
	overflowed := 0
	for _, item := range rep.SecureLoot {
		overflowed += settleOnePackItem(prof, rep, item, cap, true)
	}
	if rep.Outcome != "extracted" {
		return overflowed
	}
	for _, item := range rep.PackLoot {
		overflowed += settleOnePackItem(prof, rep, item, cap, true)
	}
	if rep.Headlamp {
		overflowed += settleOnePackItem(prof, rep, packItem{DefID: "headlamp", Category: "tool", Qty: 1}, cap, true)
	}
	return overflowed
}

func settleOnePackItem(prof *Profile, rep *RunReport, item packItem, cap int, routeOverflow bool) int {
	if item.Qty <= 0 {
		return 0
	}
	def, hasDef := lootByID(item.DefID)
	if hasDef && (def.Category == "schematic" || def.Category == "intel") {
		prof.Career.SchematicMask |= schematicBit(item.DefID)
		creditAmber(prof, def.Value*item.Qty)
		return 0
	}
	if hasDef && def.Category == "relic" {
		prof.Career.RelicMask |= relicBit(item.DefID)
		creditAmber(prof, def.Value*item.Qty)
		return 0
	}
	if item.ToolID > 0 && physicalWeapon(item.ToolID) {
		return depositUnitItem(prof, rep, item, cap, routeOverflow, func() {
			prof.Stash[item.ToolID]++
			prof.Career.Journal.markWeapon(item.ToolID)
			depositModCopy(prof, item)
		})
	}
	if item.ArmorID > 0 && item.ArmorID <= len(armorShop) {
		return depositUnitItem(prof, rep, item, cap, routeOverflow, func() {
			prof.Locker[item.ArmorID-1]++
			depositModCopy(prof, item)
		})
	}
	return settleCatalogItem(prof, rep, item, def, hasDef, cap, routeOverflow)
}

func settleCatalogItem(prof *Profile, rep *RunReport, item packItem, def lootItemDef, hasDef bool, cap int, routeOverflow bool) int {
	switch item.DefID {
	case "headlamp":
		return depositUnitItem(prof, rep, item, cap, routeOverflow, func() { prof.Career.Headlamps++ })
	case "vault_keycard":
		return depositUnitItem(prof, rep, item, cap, routeOverflow, func() { prof.Career.Keycards++ })
	}
	if idx := matIndex(item.DefID); idx >= 0 {
		return depositStacked(prof, rep, item, &prof.Career.MatBank[idx], stashStackFor(item.DefID, defaultMatStashStack), cap, routeOverflow)
	}
	if idx := consumableIndex(item.DefID); idx >= 0 {
		return depositStacked(prof, rep, item, &prof.Career.BeltStock[idx], stashStackFor(item.DefID, defaultConsStashStack), cap, routeOverflow)
	}
	if hasDef && def.Category == "ammo" {
		return settleAmmoItem(prof, rep, item, def, cap, routeOverflow)
	}
	if routeOverflow {
		pushOverflow(prof, rep, item)
	}
	return item.Qty
}

func settleAmmoItem(prof *Profile, rep *RunReport, item packItem, def lootItemDef, cap int, routeOverflow bool) int {
	cal := ammoIndex(def.Caliber)
	if cal < 0 {
		if routeOverflow {
			pushOverflow(prof, rep, item)
		}
		return item.Qty
	}
	if def.Power > 0 && item.Loaded >= def.Power {
		item.Loaded = 0
	}
	if def.Power > 0 && item.Loaded > 0 && item.Loaded < def.Power {
		partial := item
		partial.Qty = 1
		liquidateItem(prof, rep, partial)
		if item.Qty <= 1 {
			return 0
		}
		item.Qty--
		item.Loaded = 0
	}
	return depositStacked(prof, rep, item, &prof.Career.AmmoStock[cal], stashStackFor(item.DefID, defaultAmmoStashStack), cap, routeOverflow)
}

func creditAmber(prof *Profile, val int) {
	if val <= 0 {
		return
	}
	prof.Bank += val
	prof.Earned += val
}
