// Post-Raid Recovery Tray deposit, overflow auto-liquidation, and Workshop clear/sell actions.
package main

import "strconv"

func depositUnitItem(prof *Profile, rep *RunReport, item packItem, cap int, routeOverflow bool, deposit func()) int {
	overflowed := 0
	for range item.Qty {
		if usedStashSlots(prof) < cap {
			deposit()
			continue
		}
		if routeOverflow {
			unit := item
			unit.Qty = 1
			pushOverflow(prof, rep, unit)
		}
		overflowed++
	}
	return overflowed
}

func depositStacked(prof *Profile, rep *RunReport, item packItem, slot *int, stashStack, cap int, routeOverflow bool) int {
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
		pushOverflow(prof, rep, excess)
	}
	return rem
}

func pushOverflow(prof *Profile, rep *RunReport, item packItem) {
	stack := overflowStackLimit(item)
	rem := item.Qty
	if stack > 1 {
		rem = mergeOverflowStack(&prof.Career.Overflow, item, stack, rem)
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
	if rem > 0 {
		excess := item
		excess.Qty = rem
		liquidateItem(prof, rep, excess)
	}
}

func overflowStackLimit(item packItem) int {
	if item.ToolID != 0 || item.ArmorID != 0 || item.Loaded != 0 {
		return 1
	}
	if def, ok := lootByID(item.DefID); ok && def.StashStack > 1 {
		return def.StashStack
	}
	return 1
}

func mergeOverflowStack(tray *[maxOverflow]packItem, item packItem, stack, rem int) int {
	for i := range tray {
		cur := &tray[i]
		if rem <= 0 {
			break
		}
		if cur.DefID != item.DefID || cur.ToolID != 0 || cur.ArmorID != 0 || cur.Loaded != 0 || cur.Qty >= stack {
			continue
		}
		take := min(rem, stack-cur.Qty)
		cur.Qty += take
		rem -= take
	}
	return rem
}

func liquidateItem(prof *Profile, rep *RunReport, item packItem) {
	val := overflowItemValue(item)
	creditAmber(prof, val)
	if rep == nil {
		return
	}
	rep.LiquidatedAmber += val
	if item.ToolID > 0 && physicalWeapon(item.ToolID) {
		for range item.Qty {
			rep.LiquidatedWeapons = append(rep.LiquidatedWeapons, item.ToolID)
		}
	}
}

func clearOverflow(prof *Profile) bool {
	cap := stashCapFor(prof.Career.stationLv(stationArmory))
	moved := false
	for i := range prof.Career.Overflow {
		item := prof.Career.Overflow[i]
		if item.Qty <= 0 {
			continue
		}
		rem := settleOnePackItem(prof, nil, item, cap, false)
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
	creditAmber(prof, overflowItemValue(item))
	prof.Career.Overflow[idx] = packItem{}
	return true
}

func overflowItemValue(item packItem) int {
	if def, ok := lootByID(item.DefID); ok && def.Value > 0 {
		if def.Category == "ammo" && def.Power > 0 && item.Loaded > 0 && item.Loaded < def.Power {
			top := max(1, (def.Value*item.Loaded+def.Power/2)/def.Power)
			return min(def.Value, top) + (item.Qty-1)*def.Value
		}
		return def.Value * item.Qty
	}
	if item.ToolID > 0 && item.ToolID < len(tools) {
		return max(1, weaponSellPrice(item.ToolID)) * item.Qty
	}
	if item.ArmorID > 0 && item.ArmorID <= len(armorShop) {
		return max(1, armorSellPrice(item.ArmorID)) * item.Qty
	}
	return max(1, item.Qty)
}
