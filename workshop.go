package main

func (in Input) validWorkshop() bool {
	if in.Request == "" || len(in.Request) > 48 || len(in.Target) > 24 {
		return false
	}
	if in != (Input{Work: in.Work, Target: in.Target, Request: in.Request}) {
		return false
	}
	switch in.Work {
	case "sell":
		return in.Target == "core"
	case "pin":
		return in.Target == "" || workshop.Recipes[in.Target].Level > 0
	case "buy":
		return workshop.Supply[in.Target] > 0
	case "build", "research":
		return workshop.Recipes[in.Target].Level > 0
	}
	return false
}

func (p *Profile) craft(in Input) bool {
	if !in.validWorkshop() {
		return false
	}
	c := &p.Career
	switch in.Work {
	case "buy":
		return p.buyStock(in.Target)
	case "sell":
		if c.Cores <= 0 {
			return false
		}
		c.Cores--
		p.Bank += coreValue
		return true
	case "pin":
		c.Pinned = in.Target
		return true
	case "research":
		index := workshop.Recipes[in.Target].Project
		project := workshop.Projects[index]
		if c.Research[index] || c.level() < project.Level || c.Cores < project.Cores {
			return false
		}
		c.Cores -= project.Cores
		c.Research[index] = true
		return true
	default:
		return c.eligible(in.Target) && p.build(workshop.Recipes[in.Target])
	}
}

func (p *Profile) build(r recipe) bool {
	c := &p.Career
	if p.Bank < r.Amber || c.Scrap < r.Scrap || c.Circuits < r.Circuits || c.Alloy < r.Alloy {
		return false
	}
	p.Bank -= r.Amber
	c.Scrap -= r.Scrap
	c.Circuits -= r.Circuits
	c.Alloy -= r.Alloy
	switch r.Kind {
	case "weapon":
		p.Stash[r.Item]++
	case "armor":
		p.Locker[r.Item-1]++
	case "hook":
		c.Hooks++
	}
	return true
}
