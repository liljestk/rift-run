// Extraction pack/secure settlement, Armory Stash slot accounting, and Post-Raid Recovery Tray commands.
package main

import (
	"slices"
	"strconv"
)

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
	cap := stashCapFor(1)
	overflowed := 0
	for _, item := range rep.SecureLoot {
		overflowed += settleOnePackItem(prof, item, cap, true)
	}
	if rep.Outcome != "extracted" {
		return overflowed
	}
	for _, item := range rep.PackLoot {
		overflowed += settleOnePackItem(prof, item, cap, true)
	}
	if rep.Headlamp {
		overflowed += settleOnePackItem(prof, packItem{DefID: "headlamp", Category: "tool", Qty: 1}, cap, true)
	}
	return overflowed
}

func settleOnePackItem(prof *Profile, item packItem, cap int, routeOverflow bool) int {
	if item.Qty <= 0 {
		return 0
	}
	def, hasDef := lootByID(item.DefID)
	if hasDef && (def.Category == "schematic" || def.Category == "intel") {
		prof.Career.SchematicMask |= schematicBit(item.DefID)
		bonus := def.Value * item.Qty
		prof.Bank += bonus
		prof.Earned += bonus
		return 0
	}
	if hasDef && def.Category == "relic" {
		prof.Career.RelicMask |= relicBit(item.DefID)
		bonus := def.Value * item.Qty
		prof.Bank += bonus
		prof.Earned += bonus
		return 0
	}
	if item.ToolID > 0 && physicalWeapon(item.ToolID) {
		return depositUnitItem(prof, item, cap, routeOverflow, func() {
			prof.Stash[item.ToolID]++
			prof.Career.Journal.markWeapon(item.ToolID)
		})
	}
	if item.ArmorID > 0 && item.ArmorID <= len(armorShop) {
		return depositUnitItem(prof, item, cap, routeOverflow, func() {
			prof.Locker[item.ArmorID-1]++
		})
	}
	return settleCatalogItem(prof, item, def, hasDef, cap, routeOverflow)
}

func settleCatalogItem(prof *Profile, item packItem, def lootItemDef, hasDef bool, cap int, routeOverflow bool) int {
	switch item.DefID {
	case "headlamp":
		return depositUnitItem(prof, item, cap, routeOverflow, func() { prof.Career.Headlamps++ })
	case "vault_keycard":
		return depositUnitItem(prof, item, cap, routeOverflow, func() { prof.Career.Keycards++ })
	}
	if idx := matIndex(item.DefID); idx >= 0 {
		return depositStacked(prof, item, &prof.Career.MatBank[idx], stashStackFor(item.DefID, defaultMatStashStack), cap, routeOverflow)
	}
	if idx := consumableIndex(item.DefID); idx >= 0 {
		return depositStacked(prof, item, &prof.Career.BeltStock[idx], stashStackFor(item.DefID, defaultConsStashStack), cap, routeOverflow)
	}
	if hasDef && def.Category == "ammo" {
		if cal := ammoIndex(def.Caliber); cal >= 0 {
			return depositStacked(prof, item, &prof.Career.AmmoStock[cal], stashStackFor(item.DefID, defaultAmmoStashStack), cap, routeOverflow)
		}
	}
	if routeOverflow {
		pushOverflow(prof, item)
		return item.Qty
	}
	return item.Qty
}

func depositUnitItem(prof *Profile, item packItem, cap int, routeOverflow bool, deposit func()) int {
	overflowed := 0
	for range item.Qty {
		if usedStashSlots(prof) < cap {
			deposit()
			continue
		}
		if routeOverflow {
			unit := item
			unit.Qty = 1
			pushOverflow(prof, unit)
		}
		overflowed++
	}
	return overflowed
}

func depositStacked(prof *Profile, item packItem, slot *int, stashStack, cap int, routeOverflow bool) int {
	freeSlots := max(0, cap-usedStashSlots(prof))
	partial := 0
	if *slot > 0 && *slot%stashStack != 0 {
		partial = stashStack - (*slot % stashStack)
	}
	fit := min(item.Qty, partial+freeSlots*stashStack)
	*slot += fit
	rem := item.Qty - fit
	if rem > 0 && routeOverflow {
		excess := item
		excess.Qty = rem
		pushOverflow(prof, excess)
	}
	return rem
}

func pushOverflow(prof *Profile, item packItem) {
	stack := 1
	if def, ok := lootByID(item.DefID); ok && def.StashStack > 1 && item.ToolID == 0 && item.ArmorID == 0 {
		stack = def.StashStack
	}
	rem := item.Qty
	if stack > 1 {
		for i := range prof.Career.Overflow {
			cur := &prof.Career.Overflow[i]
			if rem <= 0 || cur.DefID != item.DefID || cur.ToolID != 0 || cur.ArmorID != 0 || cur.Qty >= stack {
				continue
			}
			take := min(rem, stack-cur.Qty)
			cur.Qty += take
			rem -= take
		}
	}
	for i := range prof.Career.Overflow {
		if rem <= 0 {
			return
		}
		if prof.Career.Overflow[i].Qty > 0 {
			continue
		}
		take := min(rem, stack)
		slot := item
		slot.Qty = take
		prof.Career.Overflow[i] = slot
		rem -= take
	}
}

func clearOverflow(prof *Profile) bool {
	cap := stashCapFor(1)
	moved := false
	for i := range prof.Career.Overflow {
		item := prof.Career.Overflow[i]
		if item.Qty <= 0 {
			continue
		}
		rem := settleOnePackItem(prof, item, cap, false)
		if rem == item.Qty {
			continue
		}
		moved = true
		if rem <= 0 {
			prof.Career.Overflow[i] = packItem{}
		} else {
			prof.Career.Overflow[i].Qty = rem
		}
	}
	return moved
}

func validOverflowSlot(target string) bool {
	idx, err := strconv.Atoi(target)
	return err == nil && idx >= 0 && idx < maxOverflow && strconv.Itoa(idx) == target
}

func sellOverflow(prof *Profile, target string) bool {
	if target == "all" {
		sold := false
		for i := range prof.Career.Overflow {
			if sellOverflowSlot(prof, i) {
				sold = true
			}
		}
		return sold
	}
	idx, err := strconv.Atoi(target)
	if err != nil || idx < 0 || idx >= maxOverflow {
		return false
	}
	return sellOverflowSlot(prof, idx)
}

func sellOverflowSlot(prof *Profile, idx int) bool {
	item := prof.Career.Overflow[idx]
	if item.Qty <= 0 {
		return false
	}
	val := overflowItemValue(item)
	prof.Bank += val
	prof.Earned += val
	prof.Career.Overflow[idx] = packItem{}
	return true
}

func overflowItemValue(item packItem) int {
	if def, ok := lootByID(item.DefID); ok && def.Value > 0 {
		return def.Value * item.Qty
	}
	if item.ToolID > 0 && item.ToolID < len(tools) {
		return max(1, tools[item.ToolID].Price/2) * item.Qty
	}
	if item.ArmorID > 0 && item.ArmorID <= len(armorShop) {
		return max(1, armorShop[item.ArmorID-1].Price/2) * item.Qty
	}
	return max(1, item.Qty)
}
