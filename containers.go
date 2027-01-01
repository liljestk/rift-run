// Atomic container loot actions: unlock, take, swap, and drop.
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
		if (c.release != nil && !*c.release) || p.distance(c.Point) > containerLootRadius || r.solid(c.X, c.Y) {
			return -1, false
		}
		return i, true
	}
	return -1, false
}

func containerKeyID(c *lootContainer) string {
	if c.KeyID == "" {
		return "vault_keycard"
	}
	return c.KeyID
}

func tryUnlockContainer(p *Pilot, c *lootContainer) bool {
	if !c.Locked {
		return true
	}
	if consumeKeyItem(&p.pilotM2.pack, containerKeyID(c)) {
		c.Locked = false
		return true
	}
	p.DigHint = lockedSafeHint
	p.digHintTicks = 2 * hz
	return false
}

func consumeKeyItem(ps *packState, keyID string) bool {
	idx, inItems, ok := findKeyItem(ps, keyID, -1)
	if !ok {
		return false
	}
	consumeKeyAt(ps, idx, inItems)
	return true
}

func findKeyItem(ps *packState, keyID string, avoidItemSlot int) (idx int, inItems, ok bool) {
	for i := range ps.Items {
		if i == avoidItemSlot || ps.Items[i].DefID != keyID || ps.Items[i].Qty <= 0 {
			continue
		}
		return i, true, true
	}
	for i := range ps.Secure {
		if ps.Secure[i].DefID != keyID || ps.Secure[i].Qty <= 0 {
			continue
		}
		return i, false, true
	}
	return -1, false, false
}

func consumeKeyAt(ps *packState, idx int, inItems bool) (deleted bool) {
	if inItems {
		if ps.Items[idx].Qty > 1 {
			ps.Items[idx].Qty--
			return false
		}
		ps.removeSlot(idx)
		return true
	}
	if ps.Secure[idx].Qty > 1 {
		ps.Secure[idx].Qty--
		return false
	}
	ps.Secure = slices.Delete(ps.Secure, idx, idx+1)
	return true
}

func canTakeFromContainer(p *Pilot, c *lootContainer, slot int) bool {
	ps := &p.pilotM2.pack
	probe := packState{
		Capacity:  ps.Capacity,
		Items:     slices.Clone(ps.Items),
		SecureCap: ps.SecureCap,
		Secure:    slices.Clone(ps.Secure),
	}
	if c.Locked && !consumeKeyItem(&probe, containerKeyID(c)) {
		p.DigHint = lockedSafeHint
		p.digHintTicks = 2 * hz
		return false
	}
	_, ok := probe.addItem(c.Items[slot])
	return ok
}

func (r *Raid) assignPackWeaponRef(item *packItem) {
	if item.ToolID > 0 && item.ref.Token == "" {
		item.ref = r.newCopy()
	}
}

func retirePackWeaponDrop(p *Pilot, item *packItem) {
	if p.copies == nil || item.ToolID <= 0 || item.ref.Token == "" {
		return
	}
	p.copies.retired = append(p.copies.retired, itemMove{item.ref, "weapon", item.ToolID, "dropped"})
	item.ref = copyRef{item.ref.Token, "drop/" + p.copies.run}
}

func (r *Raid) lootTake(p *Pilot, containerID, slot int) bool {
	ci, ok := r.findAccessibleContainer(p, containerID)
	if !ok {
		return false
	}
	c := &r.containers[ci]
	if slot < 0 || slot >= len(c.Items) || !canTakeFromContainer(p, c, slot) {
		return false
	}
	if !tryUnlockContainer(p, c) {
		return false
	}
	item := c.Items[slot]
	r.assignPackWeaponRef(&item)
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

func unlockForSwap(p *Pilot, c *lootContainer, packSlot int) (int, bool) {
	if !c.Locked {
		return packSlot, true
	}
	ps := &p.pilotM2.pack
	keyID := containerKeyID(c)
	idx, inItems, ok := findKeyItem(ps, keyID, packSlot)
	if !ok {
		if ps.Items[packSlot].DefID != keyID || ps.Items[packSlot].Qty <= 0 {
			p.DigHint = lockedSafeHint
			p.digHintTicks = 2 * hz
		}
		return packSlot, false
	}
	deleted := consumeKeyAt(ps, idx, inItems)
	c.Locked = false
	if deleted && inItems && idx < packSlot {
		packSlot--
	}
	return packSlot, true
}

func (r *Raid) lootSwap(p *Pilot, containerID, lootSlot, packSlot int) bool {
	ci, ok := r.findAccessibleContainer(p, containerID)
	if !ok {
		return false
	}
	c := &r.containers[ci]
	ps := &p.pilotM2.pack
	if lootSlot < 0 || lootSlot >= len(c.Items) || packSlot < 0 || packSlot >= len(ps.Items) {
		return false
	}
	packSlot, ok = unlockForSwap(p, c, packSlot)
	if !ok || packSlot < 0 || packSlot >= len(ps.Items) {
		return false
	}
	toContainer := ps.Items[packSlot]
	toPack := c.Items[lootSlot]
	retirePackWeaponDrop(p, &toContainer)
	r.assignPackWeaponRef(&toPack)
	c.Items[lootSlot], ps.Items[packSlot] = toContainer, toPack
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
		if c.Kind != "pilot_pack" || c.Corpse || (c.release != nil && !*c.release) {
			continue
		}
		if p.distance(c.Point) <= dropMergeRadius && !r.solid(c.X, c.Y) && len(c.Items) < maxLootSlotIndex {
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
	retirePackWeaponDrop(p, &item)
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
