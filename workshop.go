package main

import "strconv"

func (in Input) validWorkshop() bool {
	if in.Request == "" || len(in.Request) > 48 || len(in.Target) > 24 {
		return false
	}
	if in.Work == "loadout" {
		return in.validLoadout()
	}
	if in != (Input{Work: in.Work, Target: in.Target, Request: in.Request}) {
		return false
	}
	switch in.Work {
	case "sell":
		return validSellTarget(in.Target)
	case "fav":
		return validFavTarget(in.Target)
	case "skill":
		return validSkillTarget(in.Target)
	case "pin":
		return in.Target == "" || workshop.Recipes[in.Target].Level > 0
	case "buy":
		return workshop.Supply[in.Target] > 0
	case "build", "research":
		return workshop.Recipes[in.Target].Level > 0
	case "clear_overflow", "sell_overflow":
		return validOverflowWork(in)
	default:
		return validExtWork(in)
	}
}

func validExtWork(in Input) bool {
	switch in.Work {
	case "upgrade_station", "decode_schematic", "craft_m3", "claim_codex", "install_mod", "install_lining":
		return validM3Work(in)
	case "operation", "claim_project":
		return validM5Work(in)
	}
	return false
}

func validOverflowWork(in Input) bool {
	if in.Work == "clear_overflow" {
		return in.Target == ""
	}
	return in.Target == "all" || validOverflowSlot(in.Target)
}

func validSellTarget(t string) bool {
	return t == "core" || t == "dupes" || validItemTarget(t)
}

func validSkillTarget(t string) bool {
	return t == "reset" || parseSkillIndex(t) >= 0
}

func validItemTarget(t string) bool {
	if len(t) < 2 {
		return false
	}
	switch t[0] {
	case 'w', 'a', 'g':
		return validFavTarget(t) || (t[0] == 'g' && len(t) == 2 && t[1] >= '1' && t[1] <= '0'+gadgetSlots)
	}
	return false
}

func validFavTarget(t string) bool {
	if len(t) < 2 || len(t) > 5 {
		return false
	}
	for _, b := range t[1:] {
		if b < '0' || b > '9' {
			return false
		}
	}
	return t[0] == 'w' || t[0] == 'a'
}

func (in Input) validLoadout() bool {
	if in.Request == "" || len(in.Request) > 48 || len(in.KitName) > maxCallsign || !validKitSelection(in) {
		return false
	}
	if in.Target != "" && in.Target != "kit"+strconv.Itoa(in.KitSlot) {
		return false
	}
	return in == Input{
		Work: "loadout", Request: in.Request, Target: in.Target,
		KitSlot: in.KitSlot, KitName: in.KitName,
		Gear: in.Gear, Armor: in.Armor, Suit: in.Suit, Grapple: in.Grapple, Gadget: in.Gadget,
	}
}

func (p *Profile) craft(in Input) bool {
	if !in.validWorkshop() {
		return false
	}
	c := &p.Career
	switch in.Work {
	case "loadout":
		return hookApplyLoadout(p, in)
	case "fav":
		return hookApplyInventory(p, in)
	case "skill":
		return hookApplySkill(p, in)
	case "buy":
		return p.buyStock(in.Target)
	case "sell":
		return p.sellOrder(in)
	case "pin":
		c.Pinned = in.Target
		return true
	case "research":
		return p.researchProject(in.Target)
	case "clear_overflow":
		return clearOverflow(p)
	case "sell_overflow":
		return sellOverflow(p, in.Target)
	case "upgrade_station", "decode_schematic", "craft_m3", "claim_codex", "install_mod", "install_lining":
		return hookApplyM3Work(p, in)
	case "operation":
		return hookApplyM5Work(p, in)
	default:
		return c.eligible(in.Target) && p.build(workshop.Recipes[in.Target])
	}
}

func (p *Profile) sellOrder(in Input) bool {
	if in.Target != "core" {
		return hookApplyInventory(p, in)
	}
	if p.Career.Cores <= 0 {
		return false
	}
	p.Career.Cores--
	p.Bank += coreValue
	return true
}

func (p *Profile) researchProject(target string) bool {
	c := &p.Career
	index := workshop.Recipes[target].Project
	project := workshop.Projects[index]
	cost := effectiveResearchCores(*c, index)
	if c.Research[index] || c.level() < project.Level || c.stationLv(stationResearch) < requiredResearchLab(project.Level) || c.Cores < cost {
		return false
	}
	c.Cores -= cost
	c.Research[index] = true
	return true
}

func (p *Profile) build(r recipe) bool {
	c := &p.Career
	if p.Bank < r.Amber || !c.spendParts(r) {
		return false
	}
	p.Bank -= r.Amber
	switch r.Kind {
	case "weapon":
		p.Stash[r.Item]++
		c.Journal.markWeapon(r.Item)
	case "armor":
		p.Locker[r.Item-1]++
	case "hook":
		c.Hooks++
	case "gadget":
		c.Gadgets[r.Item-1]++
	}
	return true
}
