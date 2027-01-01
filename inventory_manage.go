// Server-authoritative gear resale, favorites, atomic duplicate selling and saved Real loadouts.
package main

import (
	"slices"
	"strconv"
)

const gadgetSellValue = 2

var (
	weaponSellValues = [armorGrades]int{1, 2, 5, 10, 20}
	armorSellValues  = [armorGrades]int{1, 2, 4, 8, 14}
)

func init() {
	hookApplyInventory = applyInventory
	hookApplyLoadout = applyLoadout
}

func weaponSellPrice(id int) int {
	if !physicalWeapon(id) {
		return 0
	}
	grade := slices.Index(grades, tools[id].Grade)
	if grade < 0 || grade >= len(weaponSellValues) {
		return 0
	}
	return weaponSellValues[grade]
}

func armorSellPrice(id int) int {
	if id < 1 || id > len(armorShop) {
		return 0
	}
	return armorSellValues[(id-1)%armorGrades]
}

func applyInventory(p *Profile, in Input) bool {
	switch in.Work {
	case "fav":
		return toggleFavorite(p, in.Target)
	case "sell":
		if in.Target == "dupes" {
			return sellDuplicates(p)
		}
		return sellSingle(p, in.Target)
	}
	return false
}

func parseTargetID(target string) (byte, int, bool) {
	if len(target) < 2 {
		return 0, 0, false
	}
	id, err := strconv.Atoi(target[1:])
	if err != nil || id < 0 {
		return 0, 0, false
	}
	return target[0], id, true
}

func toggleFavorite(p *Profile, target string) bool {
	kind, id, ok := parseTargetID(target)
	if !ok {
		return false
	}
	if kind == 'w' && physicalWeapon(id) {
		p.Career.Favorites[id] = !p.Career.Favorites[id]
		return true
	}
	if kind == 'a' && id >= 1 && id <= len(armorShop) {
		p.Career.ArmorFav[id-1] = !p.Career.ArmorFav[id-1]
		return true
	}
	return false
}

func pruneModCopies(c *career, kind string, itemID, keep int) {
	kept := 0
	for i := range c.ModCopies {
		mc := c.ModCopies[i]
		if mc.Kind != kind || mc.ItemID != itemID {
			continue
		}
		if kept < keep {
			kept++
			continue
		}
		c.ModCopies[i] = moddedCopy{}
	}
}

func sellSingle(p *Profile, target string) bool {
	kind, id, ok := parseTargetID(target)
	if !ok {
		return false
	}
	switch kind {
	case 'w':
		if !physicalWeapon(id) || p.Stash[id] <= 0 {
			return false
		}
		p.Stash[id]--
		pruneModCopies(&p.Career, "weapon", id, p.Stash[id])
		p.Bank += weaponSellPrice(id)
		return true
	case 'a':
		if id < 1 || id > len(armorShop) || p.Locker[id-1] <= 0 {
			return false
		}
		p.Locker[id-1]--
		pruneModCopies(&p.Career, "armor", id, p.Locker[id-1])
		p.Bank += armorSellPrice(id)
		return true
	case 'g':
		if id < 1 || id > gadgetSlots || p.Career.Gadgets[id-1] <= 0 {
			return false
		}
		p.Career.Gadgets[id-1]--
		p.Bank += gadgetSellValue
		return true
	}
	return false
}

func sellDuplicates(p *Profile) bool {
	amber := 0
	for id := range p.Stash {
		if physicalWeapon(id) && p.Stash[id] > 1 && !p.Career.Favorites[id] {
			extra := p.Stash[id] - 1
			p.Stash[id] = 1
			pruneModCopies(&p.Career, "weapon", id, 1)
			amber += extra * weaponSellPrice(id)
		}
	}
	for i := range p.Locker {
		if p.Locker[i] > 1 && !p.Career.ArmorFav[i] {
			extra := p.Locker[i] - 1
			p.Locker[i] = 1
			pruneModCopies(&p.Career, "armor", i+1, 1)
			amber += extra * armorSellPrice(i+1)
		}
	}
	if amber <= 0 {
		return false
	}
	p.Bank += amber
	return true
}

func validKitSelection(in Input) bool {
	if in.KitSlot < 0 || in.KitSlot >= loadoutSlots || in.Suit < 0 || in.Suit >= len(suits) {
		return false
	}
	if in.Gadget < 0 || in.Gadget > gadgetSlots || (in.Gear != 0 && !physicalWeapon(in.Gear)) {
		return false
	}
	for slot, id := range in.Armor {
		if id != 0 && (id < 1 || id > len(armorShop) || armorShop[id-1].Slot != slot) {
			return false
		}
	}
	return true
}

func applyLoadout(p *Profile, in Input) bool {
	if !validKitSelection(in) {
		return false
	}
	p.Career.Loadouts[in.KitSlot] = savedKit{
		Name:    cleanName(in.KitName),
		Gear:    in.Gear,
		Armor:   in.Armor,
		Suit:    in.Suit,
		Grapple: in.Grapple,
		Gadget:  in.Gadget,
	}
	return true
}
