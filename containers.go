// Atomic container loot actions: unlock, take, swap, drop, equip_pack, and stow start.
package main

import "slices"

const (
	containerLootRadius = 6.0
	dropMergeRadius     = 2.0
	stowChannelTicks    = 45 // 1.5s at 30 Hz
	maxContainers       = 120
	maxLootBytes        = 160
	maxLootContainerID  = 1 << 20
	maxLootSlotIndex    = 64
	lockedSafeHint      = "Locked · Vault Keycard required"
)

func init() {
	hookPopulateContainers = populateSectorContainers
	hookHandleLootAction = handleLootAction
	hookStepM2Pilot = stepM2Pilot
	hookDropPilotPack = dropPilotPack
	hookVisibleContainers = visibleContainers
	hookPackView = pilotPackView
}

func handleLootAction(r *Raid, p *Pilot, in Input) bool {
	if r == nil || p == nil || !r.Real || p.Status != "live" || in.LootAction == "" {
		return false
	}
	switch in.LootAction {
	case "take":
		return r.lootTake(p, in.LootContainer, in.LootSlot)
	case "swap":
		return r.lootSwap(p, in.LootContainer, in.LootSlot, in.PackSlot)
	case "drop":
		return r.lootDrop(p, in.PackSlot)
	case "equip_pack":
		return r.lootEquipPack(p, in.PackSlot)
	case "stow":
		return lootStartStow(p, in.PackSlot)
	case "cancel_stow":
		return cancelStow(&p.pilotM2.pack)
	default:
		return false
	}
}

func (r *Raid) findAccessibleContainer(p *Pilot, id int) (int, bool) {
	for i := range r.containers {
		c := &r.containers[i]
		if c.ID != id {
			continue
		}
		if p.distance(c.Point) > containerLootRadius || r.solid(c.X, c.Y) {
			return -1, false
		}
		return i, true
	}
	return -1, false
}

func tryUnlockContainer(p *Pilot, c *lootContainer) bool {
	if !c.Locked {
		return true
	}
	keyID := c.KeyID
	if keyID == "" {
		keyID = "vault_keycard"
	}
	if consumeKeyItem(&p.pilotM2.pack, keyID) {
		c.Locked = false
		return true
	}
	p.DigHint = lockedSafeHint
	p.digHintTicks = 2 * hz
	return false
}

func consumeKeyItem(ps *packState, keyID string) bool {
	for i := range ps.Items {
		if ps.Items[i].DefID != keyID || ps.Items[i].Qty <= 0 {
			continue
		}
		if ps.Items[i].Qty > 1 {
			ps.Items[i].Qty--
		} else {
			ps.removeSlot(i)
		}
		return true
	}
	for i := range ps.Secure {
		if ps.Secure[i].DefID != keyID || ps.Secure[i].Qty <= 0 {
			continue
		}
		if ps.Secure[i].Qty > 1 {
			ps.Secure[i].Qty--
		} else {
			ps.Secure = slices.Delete(ps.Secure, i, i+1)
		}
		return true
	}
	return false
}

func (r *Raid) lootTake(p *Pilot, containerID, slot int) bool {
	ci, ok := r.findAccessibleContainer(p, containerID)
	if !ok {
		return false
	}
	c := &r.containers[ci]
	if !tryUnlockContainer(p, c) || slot < 0 || slot >= len(c.Items) {
		return false
	}
	item := c.Items[slot]
	added, ok := p.pilotM2.pack.addItem(item)
	if !ok {
		return false
	}
	if added >= item.Qty {
		c.Items = slices.Delete(c.Items, slot, slot+1)
	} else {
		c.Items[slot].Qty -= added
	}
	if len(c.Items) == 0 {
		r.containers = slices.Delete(r.containers, ci, ci+1)
	}
	return true
}

func (r *Raid) lootSwap(p *Pilot, containerID, lootSlot, packSlot int) bool {
	ci, ok := r.findAccessibleContainer(p, containerID)
	if !ok {
		return false
	}
	c := &r.containers[ci]
	if !tryUnlockContainer(p, c) {
		return false
	}
	ps := &p.pilotM2.pack
	if lootSlot < 0 || lootSlot >= len(c.Items) || packSlot < 0 || packSlot >= len(ps.Items) {
		return false
	}
	c.Items[lootSlot], ps.Items[packSlot] = ps.Items[packSlot], c.Items[lootSlot]
	if ps.StowIdx == packSlot {
		cancelStow(ps)
	}
	return true
}

func (r *Raid) lootDrop(p *Pilot, packSlot int) bool {
	ps := &p.pilotM2.pack
	if packSlot < 0 || packSlot >= len(ps.Items) {
		return false
	}
	mergeIdx := -1
	for i := range r.containers {
		c := &r.containers[i]
		if c.Kind == "pilot_pack" && p.distance(c.Point) <= dropMergeRadius && !r.solid(c.X, c.Y) && len(c.Items) < maxLootSlotIndex {
			mergeIdx = i
			break
		}
	}
	if mergeIdx < 0 && len(r.containers) >= maxContainers {
		return false
	}
	item, ok := ps.removeSlot(packSlot)
	if !ok {
		return false
	}
	if mergeIdx >= 0 {
		r.containers[mergeIdx].Items = append(r.containers[mergeIdx].Items, item)
		return true
	}
	r.nextContainerID++
	r.containers = append(r.containers, lootContainer{
		ID: r.nextContainerID, Kind: "pilot_pack", Point: p.Point, Items: []packItem{item},
	})
	return true
}

func (r *Raid) lootEquipPack(p *Pilot, packSlot int) bool {
	ps := &p.pilotM2.pack
	if packSlot < 0 || packSlot >= len(ps.Items) {
		return false
	}
	item := ps.Items[packSlot]
	if item.ToolID > 0 && item.ToolID < len(tools) {
		return equipPackWeapon(p, packSlot, item)
	}
	def, hasDef := lootByID(item.DefID)
	if item.Category == "consumable" || (hasDef && def.Category == "consumable") {
		return equipPackConsumable(ps, packSlot, item)
	}
	return false
}

func equipPackWeapon(p *Pilot, packSlot int, item packItem) bool {
	ps := &p.pilotM2.pack
	if _, ok := ps.removeSlot(packSlot); !ok {
		return false
	}
	mag := fieldMagazine(p, item.ToolID)
	if len(p.Bag) < bagLimit {
		p.pack(item.ToolID, &mag)
		hookRecordWeaponSeen(p, item.ToolID)
		return true
	}
	repIdx := p.Slot - 1
	if repIdx < 0 || repIdx >= len(p.Bag) {
		repIdx = 0
	}
	if oldID := p.Bag[repIdx]; oldID > 0 {
		ps.addItem(packItem{DefID: "weapon", Category: "weapon", ToolID: oldID, Qty: 1})
	}
	p.Bag[repIdx] = item.ToolID
	p.Ammo[repIdx] = mag
	p.Slot = repIdx + 1
	p.Gear = item.ToolID
	hookRecordWeaponSeen(p, item.ToolID)
	return true
}

func equipPackConsumable(ps *packState, packSlot int, item packItem) bool {
	for i := range ps.Belt {
		if ps.Belt[i].DefID != "" && ps.Belt[i].Qty > 0 {
			continue
		}
		if _, ok := ps.removeSlot(packSlot); !ok {
			return false
		}
		if item.Category == "" {
			item.Category = "consumable"
		}
		ps.Belt[i] = item
		return true
	}
	return false
}
