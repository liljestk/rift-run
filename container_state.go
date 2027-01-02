// Pack equip actions, 1.5s Secure Case stow channel, corpse pack drop, and cloned snapshot views.
package main

import (
	"math"
	"slices"
)

func (r *Raid) canClaimWeaponItem(p *Pilot, item packItem) bool {
	return canClaimPackItem(r, p, item)
}

func (r *Raid) assignPackWeaponRef(p *Pilot, item *packItem) {
	assignPackItemRef(r, p, item)
}

func retirePackWeaponDrop(p *Pilot, item *packItem) {
	retirePackItemDrop(p, item)
}

func (r *Raid) lootEquipPack(p *Pilot, packSlot int) bool {
	ps := &p.pilotM2.pack
	if packSlot < 0 || packSlot >= len(ps.Items) {
		return false
	}
	item := ps.Items[packSlot]
	if item.ToolID > 0 && item.ToolID < len(tools) {
		return r.equipPackWeapon(p, packSlot, item)
	}
	def, hasDef := lootByID(item.DefID)
	if item.Category == "consumable" || (hasDef && def.Category == "consumable") {
		return equipPackConsumable(ps, packSlot, item)
	}
	return false
}

func (r *Raid) equipPackWeapon(p *Pilot, packSlot int, item packItem) bool {
	ps := &p.pilotM2.pack
	maxBag := bagLimit
	if r.Real && r.SectorID != "" && ps.Capacity > 0 {
		maxBag = 1
	}
	if len(p.Bag) < maxBag {
		if _, ok := ps.removeSlot(packSlot); !ok {
			return false
		}
		bagIdx := len(p.Bag)
		p.pilotM3.bagMods[bagIdx] = item.Mods
		p.pilotM3.bagUIDs[bagIdx] = ""
		p.pilotM3.weaponMods = item.Mods
		p.Gear = item.ToolID
		mag := equipWeaponMag(p, item)
		p.pack(item.ToolID, &mag)
		syncEquippedWeaponRef(r, p, bagIdx, item.ref)
		hookRecordWeaponSeen(p, item.ToolID)
		return true
	}
	return r.replaceBagWeapon(p, packSlot, item)
}

func (r *Raid) replaceBagWeapon(p *Pilot, packSlot int, item packItem) bool {
	ps := &p.pilotM2.pack
	repIdx := p.Slot - 1
	if repIdx < 0 || repIdx >= len(p.Bag) {
		repIdx = 0
	}
	oldID := p.Bag[repIdx]
	if oldID > 0 && len(ps.Items)-1 >= ps.Capacity {
		return false
	}
	removed, ok := ps.removeSlot(packSlot)
	if !ok {
		return false
	}
	if oldID > 0 {
		oldItem := packItem{
			DefID: "weapon", Category: "weapon", ToolID: oldID, Qty: 1, Mods: p.pilotM3.bagMods[repIdx],
			Loaded: p.Ammo[repIdx].Loaded, Reserve: p.Ammo[repIdx].Reserve, HasAmmo: true,
		}
		if p.copies != nil {
			oldItem.ref = p.copies.weapons[repIdx]
		}
		if _, added := ps.addItem(oldItem); !added {
			ps.Items = slices.Insert(ps.Items, min(packSlot, len(ps.Items)), removed)
			return false
		}
	}
	p.pilotM3.bagMods[repIdx] = item.Mods
	p.pilotM3.bagUIDs[repIdx] = ""
	p.pilotM3.weaponMods = item.Mods
	p.Bag[repIdx] = item.ToolID
	p.Slot = repIdx + 1
	p.Gear = item.ToolID
	p.Ammo[repIdx] = equipWeaponMag(p, item)
	p.syncActiveWeaponMods()
	syncEquippedWeaponRef(r, p, repIdx, item.ref)
	hookRecordWeaponSeen(p, item.ToolID)
	return true
}

func syncEquippedWeaponRef(r *Raid, p *Pilot, bagIdx int, ref copyRef) {
	if p.copies == nil || bagIdx < 0 || bagIdx >= len(p.copies.weapons) {
		return
	}
	if ref.Token == "" {
		ref = r.newCopy()
	}
	p.copies.weapons[bagIdx] = ref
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

func lootStartStow(p *Pilot, packSlot int) bool {
	ps := &p.pilotM2.pack
	ok, reason := ps.canStowSecure(packSlot)
	if !ok {
		p.DigHint = reason
		p.digHintTicks = 2 * hz
		return false
	}
	ps.StowTicks = stowChannelTicks
	ps.StowIdx = packSlot
	ps.stowHP = p.HP
	return true
}

func cancelStow(ps *packState) bool {
	active := ps.StowTicks > 0 || ps.StowIdx >= 0
	ps.StowTicks = 0
	ps.StowIdx = -1
	ps.stowHP = 0
	return active
}

func stepM2Pilot(r *Raid, p *Pilot, from Point, hpBefore, firedBefore int) {
	if r == nil || p == nil || !r.Real || p.Status != "live" {
		return
	}
	if p.input.LootAction != "" {
		in := p.input
		p.input.LootAction = ""
		handleLootAction(r, p, in)
	}
	stepStow(p, from, hpBefore, firedBefore)
	stepConsumables(r, p, from, hpBefore, firedBefore)
	hookStepM4Pilot(r, p)
	hookStepM5Pilot(r, p)
}

func stepStow(p *Pilot, from Point, hpBefore, firedBefore int) {
	ps := &p.pilotM2.pack
	if ps.StowTicks <= 0 {
		return
	}
	hurt := p.HP < hpBefore || (ps.stowHP > 0 && p.HP < ps.stowHP)
	sprinted := p.input.Boost && p.Point != from
	if p.Fired != firedBefore || hurt || p.input.Dash || sprinted {
		cancelStow(ps)
		return
	}
	ps.stowHP = p.HP
	ps.StowTicks--
	if ps.StowTicks > 0 {
		return
	}
	if ok, _ := ps.canStowSecure(ps.StowIdx); !ok {
		cancelStow(ps)
		return
	}
	if item, removed := ps.removeSlot(ps.StowIdx); removed {
		ps.Secure = append(ps.Secure, item)
	}
}

func dropPilotPack(r *Raid, p *Pilot) {
	dropPilotPackWithExtra(r, p, nil)
}

func dropPilotPackWithExtra(r *Raid, p *Pilot, extra []packItem) {
	if r == nil || p == nil || !r.Real || r.Compact {
		return
	}
	dropped, keptSecure := p.pilotM2.pack.dropOnDeath()
	p.pilotM2.pack.Secure = keptSecure
	for i := range dropped {
		retirePackItemDrop(p, &dropped[i])
	}
	for i := range extra {
		extra[i].bonusDone = true
	}
	dropped = append(dropped, extra...)
	if len(dropped) == 0 || len(r.containers) >= maxContainers {
		return
	}
	r.nextContainerID++
	r.containers = append(r.containers, lootContainer{
		ID: r.nextContainerID, Kind: "pilot_pack", Point: p.Point,
		Items: dropped, Corpse: true, release: p.release,
	})
}

func visibleContainers(r *Raid, focus Point) []containerView {
	if r == nil || len(r.containers) == 0 {
		return nil
	}
	var out []containerView
	for _, c := range r.containers {
		if (c.release != nil && !*c.release) || math.Abs(c.X-focus.X) > viewWidth || math.Abs(c.Y-focus.Y) > viewHeight {
			continue
		}
		out = append(out, containerView{
			ID: c.ID, Kind: c.Kind, Point: c.Point, Locked: c.Locked, KeyID: c.KeyID,
			Items: slices.Clone(c.Items), Corpse: c.Corpse,
		})
	}
	return out
}

func pilotPackView(p *Pilot) *packView {
	if p == nil || p.pilotM2.pack.Capacity <= 0 {
		return nil
	}
	ps := &p.pilotM2.pack
	return &packView{
		Capacity: ps.Capacity, Items: slices.Clone(ps.Items),
		SecureCap: ps.SecureCap, Secure: slices.Clone(ps.Secure),
		Belt: ps.Belt, Headlamp: ps.Headlamp,
		LowLightOptic: hookHasLowLightOptic(p),
		WeaponMods:    p.pilotM3.weaponMods,
		ArmorLinings:  p.pilotM3.armorLinings,
		CutterTier:    ps.CutterTier,
		StowTicks:     ps.StowTicks, MedTicks: ps.MedTicks,
	}
}
