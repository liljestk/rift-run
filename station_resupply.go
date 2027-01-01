// Field resupply rewards completing mining camps and machine depots with
// one reserve magazine per weapon and a partial patch for intact armor plates.
package main

const (
	resupplyPlatePct    = 35
	resupplyShareRadius = 24.0
)

func (r *Raid) applyFieldResupply(operator *Pilot, s *landmark, at Point) {
	if s.ID != "mining_camp" && s.ID != "machine_depot" {
		return
	}
	if operator != nil && operator.Status == "live" && operator.HP > 0 {
		resupplyPilot(operator)
	}
	for _, p := range r.Players {
		if p != operator && p.Status == "live" && p.HP > 0 && p.distance(at) <= resupplyShareRadius {
			resupplyPilot(p)
		}
	}
}

func resupplyPilot(p *Pilot) {
	for i, id := range p.Bag {
		if i < len(p.Ammo) && id >= 0 && id < len(tools) && tools[id].Clip > 0 && p.canUse(weaponKey(id)) {
			clip := tools[id].Clip
			p.Ammo[i].Reserve = min(clip*3, p.Ammo[i].Reserve+clip)
		}
	}
	for slot, id := range p.Armor {
		if id > 0 && id <= len(armorShop) && p.Plates[slot] > 0 {
			maxStr := armorShop[id-1].Strength
			patch := max(1, (maxStr*resupplyPlatePct+50)/100)
			p.Plates[slot] = min(maxStr, p.Plates[slot]+patch)
		}
	}
}
