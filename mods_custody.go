// Physical custody lifecycle for modded weapons and lined armor across deploy, swap, drop, loot, and extract.
package main

import (
	"slices"
	"strings"
)

func findBestModCopyIdx(copies [maxModCopies]moddedCopy, kind string, itemID int, wantUID string) int {
	best := -1
	for i, mc := range copies {
		if mc.Kind != kind || mc.ItemID != itemID {
			continue
		}
		if wantUID != "" && mc.UID == wantUID {
			return i
		}
		if best < 0 {
			best = i
			continue
		}
		if kind == "weapon" && hasAnyMod(mc.Mods) && !hasAnyMod(copies[best].Mods) {
			best = i
		} else if kind == "armor" && mc.Lining != "" && copies[best].Lining == "" {
			best = i
		}
	}
	return best
}

func peekModCopies(c career, gear int, armor outfit) (*moddedCopy, [armorSlots]moddedCopy) {
	var wMod *moddedCopy
	var aLin [armorSlots]moddedCopy
	if physicalWeapon(gear) {
		if idx := findBestModCopyIdx(c.ModCopies, "weapon", gear, ""); idx >= 0 {
			cp := c.ModCopies[idx]
			wMod = &cp
		}
	}
	for slot, id := range armor {
		if id <= 0 || id > len(armorShop) {
			continue
		}
		if idx := findBestModCopyIdx(c.ModCopies, "armor", id, ""); idx >= 0 {
			aLin[slot] = c.ModCopies[idx]
		}
	}
	return wMod, aLin
}

func checkoutModCopies(p *Profile, wMod *moddedCopy, aLin [armorSlots]moddedCopy, gear int, armor outfit) {
	if physicalWeapon(gear) && wMod != nil && wMod.UID != "" {
		if idx := findModCopyByUID(p.Career.ModCopies, "weapon", gear, wMod.UID); idx >= 0 {
			p.Career.ModCopies[idx] = moddedCopy{}
		}
	}
	for slot, id := range armor {
		if id <= 0 || id > len(armorShop) || aLin[slot].UID == "" {
			continue
		}
		if idx := findModCopyByUID(p.Career.ModCopies, "armor", id, aLin[slot].UID); idx >= 0 {
			p.Career.ModCopies[idx] = moddedCopy{}
		}
	}
}

func restoreModCopies(p *Profile, wMod *moddedCopy, aLin [armorSlots]moddedCopy) {
	if wMod != nil && wMod.Kind != "" {
		storeModCopy(p, *wMod)
	}
	for _, mc := range aLin {
		if mc.Kind != "" {
			storeModCopy(p, mc)
		}
	}
}

func (p *Pilot) initDeployWeaponMod(in Input, profile Profile) {
	if !physicalWeapon(in.Gear) || !p.canUse(weaponKey(in.Gear)) || profile.Stash[in.Gear] <= 0 {
		return
	}
	if idx := findBestModCopyIdx(profile.Career.ModCopies, "weapon", in.Gear, ""); idx >= 0 {
		mc := profile.Career.ModCopies[idx]
		p.pilotM3.bagMods[0] = mc.Mods
		p.pilotM3.bagUIDs[0] = mc.UID
		p.pilotM3.weaponMods = mc.Mods
	}
}

func (p *Pilot) initDeployArmorLinings(c career) {
	for slot, id := range p.Armor {
		if id <= 0 || id > len(armorShop) {
			continue
		}
		if idx := findBestModCopyIdx(c.ModCopies, "armor", id, ""); idx >= 0 {
			mc := c.ModCopies[idx]
			p.pilotM3.armorLinings[slot] = mc.Lining
			p.pilotM3.armorUIDs[slot] = mc.UID
		}
	}
}

func (p *Pilot) syncActiveWeaponMods() {
	if p == nil {
		return
	}
	if p.Slot <= 0 || p.Slot-1 >= len(p.Bag) || p.Gear == handgunID {
		p.pilotM3.weaponMods = [4]string{}
		return
	}
	p.pilotM3.weaponMods = p.pilotM3.bagMods[p.Slot-1]
}

func storeModCopy(prof *Profile, mc moddedCopy) bool {
	if prof == nil || mc.Kind == "" || mc.ItemID <= 0 {
		return false
	}
	if mc.UID == "" || uidInUse(prof.Career.ModCopies, mc.UID) {
		mc.UID = nextModUID(prof.Career, mc.Kind, mc.ItemID)
	}
	for i := range prof.Career.ModCopies {
		if prof.Career.ModCopies[i].Kind == "" {
			prof.Career.ModCopies[i] = mc
			return true
		}
	}
	return false
}

func depositModCopy(prof *Profile, item packItem) {
	if item.ToolID > 0 && physicalWeapon(item.ToolID) && hasAnyMod(item.Mods) {
		storeModCopy(prof, moddedCopy{Kind: "weapon", ItemID: item.ToolID, Mods: item.Mods})
	}
	if item.ArmorID > 0 && item.ArmorID <= len(armorShop) && item.Lining != "" {
		storeModCopy(prof, moddedCopy{Kind: "armor", ItemID: item.ArmorID, Lining: item.Lining})
	}
}

func collectExtractedMods(p *Pilot) []moddedCopy {
	var out []moddedCopy
	for i, id := range p.Bag {
		if physicalWeapon(id) && i < bagLimit && hasAnyMod(p.pilotM3.bagMods[i]) {
			out = append(out, moddedCopy{UID: p.pilotM3.bagUIDs[i], Kind: "weapon", ItemID: id, Mods: p.pilotM3.bagMods[i]})
		}
	}
	for slot, id := range p.Armor {
		if id > 0 && id <= len(armorShop) && p.pilotM3.armorLinings[slot] != "" {
			out = append(out, moddedCopy{UID: p.pilotM3.armorUIDs[slot], Kind: "armor", ItemID: id, Lining: p.pilotM3.armorLinings[slot]})
		}
	}
	return out
}

func settleModCopies(prof *Profile, rep *RunReport) {
	if prof == nil || rep == nil || rep.Outcome != "extracted" || rep.Cause == "disconnect" {
		return
	}
	for _, mc := range rep.ExtractedMods {
		storeModCopy(prof, mc)
	}
}

func canClaimPackItem(r *Raid, p *Pilot, item packItem) bool {
	if (item.ToolID <= 0 && item.ArmorID <= 0) || item.ref.Token == "" {
		return true
	}
	if p.copies != nil && item.ref.Source == "drop/"+p.copies.run {
		return true
	}
	if item.release != nil && !*item.release {
		return false
	}
	donor, ok := strings.CutPrefix(item.ref.Source, "drop/")
	if !ok {
		return true
	}
	for _, other := range r.Players {
		if other != p && other.copies != nil && other.copies.run == donor && (other.release == nil || !*other.release) {
			return false
		}
	}
	return true
}

func assignPackItemRef(r *Raid, p *Pilot, item *packItem) {
	if item.ToolID <= 0 && item.ArmorID <= 0 {
		return
	}
	if item.ref.Token == "" {
		item.ref = r.newCopy()
		item.release = nil
		return
	}
	if p.copies == nil || item.ref.Source != "drop/"+p.copies.run {
		item.release = nil
		return
	}
	kind := "weapon"
	if item.ArmorID > 0 {
		kind = "armor"
	}
	for i := len(p.copies.retired) - 1; i >= 0; i-- {
		m := p.copies.retired[i]
		if m.Token == item.ref.Token && m.Kind == kind && m.Action == "dropped" {
			item.ref = m.copyRef
			item.release = nil
			p.copies.retired = slices.Delete(p.copies.retired, i, i+1)
			return
		}
	}
	item.release = nil
}

func retirePackItemDrop(p *Pilot, item *packItem) {
	if p.copies == nil || item.ref.Token == "" {
		return
	}
	kind, id := "weapon", item.ToolID
	if item.ArmorID > 0 {
		kind, id = "armor", item.ArmorID
	} else if item.ToolID <= 0 {
		return
	}
	p.copies.retired = append(p.copies.retired, itemMove{item.ref, kind, id, "dropped"})
	item.ref = copyRef{item.ref.Token, "drop/" + p.copies.run}
	item.release = p.release
}

func shedArmorForDrop(r *Raid, p *Pilot, routePack bool) []packItem {
	var extra []packItem
	for slot, id := range p.Armor {
		if id == 0 {
			continue
		}
		if routePack && p.pilotM3.armorLinings[slot] != "" {
			ref := p.dropCopy("armor", slot, id, true)
			extra = append(extra, packItem{
				DefID: "armor", Category: "armor", ArmorID: id, Qty: 1,
				Strength: p.Plates[slot], Lining: p.pilotM3.armorLinings[slot], ref: ref, release: p.release,
			})
			continue
		}
		ref := p.dropCopy("armor", slot, id, len(r.Caches) < maxDrops)
		if len(r.Caches) < maxDrops {
			at := Point{p.X + float64(slot-1), p.Y}
			r.Caches = append(r.Caches, Cache{ref: ref, Point: at, Gear: -1, Armor: id, Strength: p.Plates[slot], Drop: true})
		}
	}
	p.protection = protection{}
	p.pilotM3.armorLinings = [armorSlots]string{}
	p.pilotM3.armorUIDs = [armorSlots]string{}
	return extra
}

func dropBagWeaponsForDrop(r *Raid, p *Pilot, routePack bool) []packItem {
	var extra []packItem
	for i, item := range p.Bag {
		value := 0
		if i == 0 {
			value = p.Cargo
		}
		if routePack && i < bagLimit && hasAnyMod(p.pilotM3.bagMods[i]) {
			ref := p.dropCopy("weapon", i, item, true)
			extra = append(extra, packItem{
				DefID: "weapon", Category: "weapon", ToolID: item, Qty: 1,
				Loaded: p.Ammo[i].Loaded, Reserve: p.Ammo[i].Reserve, HasAmmo: true,
				Mods: p.pilotM3.bagMods[i], ref: ref, release: p.release,
			})
			if value > 0 && len(r.Caches) < maxDrops {
				r.Caches = append(r.Caches, Cache{Point: p.Point, Gear: -1, Amber: value, Drop: true})
			}
			continue
		}
		ref := p.dropCopy("weapon", i, item, len(r.Caches) < maxDrops)
		if len(r.Caches) < maxDrops {
			r.Caches = append(r.Caches, Cache{ref: ref, Point: p.Point, Remaining: &p.Ammo[i], Gear: item, Amber: value, Drop: true})
		}
	}
	p.pilotM3.bagMods = [bagLimit][4]string{}
	p.pilotM3.bagUIDs = [bagLimit]string{}
	p.pilotM3.weaponMods = [4]string{}
	return extra
}

func equipWeaponMag(p *Pilot, item packItem) Magazine {
	if item.HasAmmo {
		return Magazine{Loaded: max(0, item.Loaded), Reserve: max(0, item.Reserve)}
	}
	return fieldMagazine(p, item.ToolID)
}
