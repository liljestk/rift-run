// Pack-slotted caliber ammo box consumption, deploy checkout helpers, and Primary+Backup stowing.
package main

import "errors"

func init() {
	hookConsumePackAmmo = consumePackAmmo
}

func consumePackAmmo(p *Pilot, caliber string, needed int) int {
	if p == nil || caliber == "" || needed <= 0 {
		return 0
	}
	ps := &p.pilotM2.pack
	got := 0
	for i := 0; i < len(ps.Items) && got < needed; {
		item := &ps.Items[i]
		def, ok := lootByID(item.DefID)
		if !ok || (item.Category != "" && item.Category != "ammo") || def.Category != "ammo" || def.Caliber != caliber || item.Qty <= 0 || def.Power <= 0 {
			i++
			continue
		}
		got += drainAmmoSlot(item, def.Power, needed-got)
		if item.Qty <= 0 {
			ps.removeSlot(i)
			continue
		}
		i++
	}
	return got
}

func drainAmmoSlot(item *packItem, roundsPerBox, need int) int {
	got := 0
	for need > 0 && item.Qty > 0 {
		avail := roundsPerBox
		if item.Loaded > 0 {
			avail = min(item.Loaded, roundsPerBox)
		}
		take := min(need, avail)
		got += take
		need -= take
		rem := avail - take
		if rem > 0 {
			item.Loaded = rem
			break
		}
		item.Qty--
		item.Loaded = 0
	}
	return got
}

func hasPackAmmo(p *Pilot, caliber string) bool {
	if p == nil || caliber == "" {
		return false
	}
	for _, item := range p.pilotM2.pack.Items {
		if item.Qty <= 0 {
			continue
		}
		def, ok := lootByID(item.DefID)
		if ok && def.Category == "ammo" && def.Caliber == caliber && (item.Category == "" || item.Category == "ammo") {
			return true
		}
	}
	return false
}

func buildDeployPack(in Input, c career) (headlamp bool, belt [3]packItem, usedBelt [3]uint8, ammo []packItem, usedAmmo [4]uint8) {
	if !in.Real {
		return false, belt, usedBelt, nil, usedAmmo
	}
	headlamp = in.Headlamp && c.Headlamps > 0
	remBelt := c.BeltStock
	for i, code := range in.DeployBelt {
		if code < 1 || int(code) > consumableCount {
			continue
		}
		idx := int(code) - 1
		if remBelt[idx] <= 0 {
			continue
		}
		remBelt[idx]--
		usedBelt[i] = code
		belt[i] = makeLootPackItem(consumableIDByIndex(idx), 1)
	}
	usedAmmo = resolveDeployAmmo(in, c)
	for cal, qty := range usedAmmo {
		if qty > 0 {
			ammo = append(ammo, makeLootPackItem(ammoDefs[cal], int(qty)))
		}
	}
	return headlamp, belt, usedBelt, ammo, usedAmmo
}

func allZeroAmmo(ammo [caliberCount]uint8) bool {
	for _, v := range ammo {
		if v > 0 {
			return false
		}
	}
	return true
}

func resolveDeployAmmo(in Input, c career) [caliberCount]uint8 {
	var used [caliberCount]uint8
	if !allZeroAmmo(in.DeployAmmo) {
		for cal, v := range in.DeployAmmo {
			want := min(4, int(v))
			used[cal] = uint8(min(want, max(0, c.AmmoStock[cal])))
		}
		return used
	}
	if physicalWeapon(in.Gear) {
		if cal := ammoIndex(toolCaliber(in.Gear)); cal >= 0 && c.AmmoStock[cal] > 0 {
			used[cal] = 1
		}
	}
	return used
}

func hasDeployAmmoFor(in Input, c career, gear int) bool {
	if !in.Real || !physicalWeapon(gear) || tools[gear].Clip <= 0 {
		return false
	}
	if in.SectorID != "" {
		return true
	}
	cal := ammoIndex(toolCaliber(gear))
	if cal < 0 || c.AmmoStock[cal] <= 0 {
		return false
	}
	return in.DeployAmmo[cal] > 0 || allZeroAmmo(in.DeployAmmo)
}

func storeFieldWeaponInPack(r *Raid, p *Pilot, c Cache) bool {
	mag := fieldMagazine(p, c.Gear)
	if c.Remaining != nil {
		mag = *c.Remaining
	}
	ref := c.ref
	if ref.Token == "" {
		ref = r.newCopy()
	}
	item := packItem{
		DefID: "weapon", Category: "weapon", ToolID: c.Gear, Qty: 1,
		Loaded: max(0, mag.Loaded), Reserve: max(0, mag.Reserve), HasAmmo: true, ref: ref,
	}
	_, added := p.pilotM2.pack.addItem(item)
	if added {
		hookRecordWeaponSeen(p, c.Gear)
		p.Finds++
	}
	return added
}

func checkoutM2Loadout(p *Profile, headlamp bool, belt [3]uint8, ammo [4]uint8) error {
	if headlamp {
		if p.Career.Headlamps < 1 {
			return errors.New("headlamp unavailable")
		}
		p.Career.Headlamps--
	}
	for _, code := range belt {
		if code >= 1 && int(code) <= consumableCount {
			if p.Career.BeltStock[code-1] < 1 {
				return errors.New("consumable unavailable")
			}
			p.Career.BeltStock[code-1]--
		}
	}
	for cal, qty := range ammo {
		if qty > 0 {
			if p.Career.AmmoStock[cal] < int(qty) {
				return errors.New("ammo unavailable")
			}
			p.Career.AmmoStock[cal] -= int(qty)
		}
	}
	return nil
}

func refundM2Loadout(p *Profile, headlamp bool, belt [3]uint8, ammo [4]uint8) {
	if headlamp {
		p.Career.Headlamps++
	}
	for _, code := range belt {
		if code >= 1 && int(code) <= consumableCount {
			p.Career.BeltStock[code-1]++
		}
	}
	for cal, qty := range ammo {
		p.Career.AmmoStock[cal] += int(qty)
	}
}
