// Armor IDs are one-based. Each slot has a contiguous run of five grades.
package main

type outfit [3]int
type protection struct {
	Armor, Plates outfit
	Capacity      int
}
type plate struct {
	Name, Grade, Color    string
	Slot, Price, Strength int
}

var armorShop = plates()

func plates() []plate {
	out := make([]plate, 0, 15)
	for slot, name := range []string{"Helmet", "Vest", "Greaves"} {
		for i, tier := range grades {
			out = append(out, plate{name, tier, colors[i], slot, []int{2, 4, 8, 14, 24}[i] + slot, 12 + i*6 + slot*2})
		}
	}
	return out
}
func (p Profile) order(path string, in Input) (Profile, error) {
	if in.BuyArmor == 0 {
		return p.purchase(path, in.Buy)
	}
	id := in.BuyArmor
	if id < 1 || id > len(armorShop) || p.Bank < armorShop[id-1].Price {
		return p, nil
	}
	next := p
	next.Bank -= armorShop[id-1].Price
	next.Locker[id-1]++
	return persist(path, p, next)
}
func (p *Pilot) fit(ids outfit, stock Profile) {
	for slot, id := range ids {
		if id > 0 && id <= len(armorShop) && armorShop[id-1].Slot == slot && stock.Locker[id-1] > 0 {
			p.Armor[slot] = id
			p.Plates[slot] = armorShop[id-1].Strength
			p.Capacity += p.Plates[slot]
		}
	}
}
func (p *Pilot) hurt(n int) {
	for i, h := range p.Plates {
		used := min(n, h)
		p.Plates[i] -= used
		n -= used
		if p.Plates[i] == 0 && p.Armor[i] != 0 {
			p.lostArmor[i] = p.Armor[i]
			p.Armor[i] = 0
		}
	}
	p.HP -= n
}
func (r *Raid) shed(p *Pilot) {
	for slot, id := range p.Armor {
		if id != 0 && len(r.Caches) < maxDrops {
			r.Caches = append(r.Caches, Cache{Point: Point{p.X + float64(slot-1), p.Y}, Gear: -1, Armor: id, Strength: p.Plates[slot], Drop: true})
		}
	}
	p.protection = protection{}
}
func (p *Pilot) recoverPlate(c Cache) bool {
	slot := armorShop[c.Armor-1].Slot
	if p.Plates[slot] >= c.Strength {
		return false
	}
	p.Armor[slot] = c.Armor
	p.Plates[slot] = c.Strength
	full := 0
	for _, id := range p.Armor {
		if id > 0 {
			full += armorShop[id-1].Strength
		}
	}
	p.Capacity = max(p.Capacity, full)
	return true
}
