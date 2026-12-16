// Stable item IDs describe combinations of a chassis, grade and special effect.
package main

import (
	"slices"
)

const (
	bagLimit = 8
	maxDrops = 1800
)

type Cache struct {
	Armor, Strength int
	Remaining       *Magazine
	Point
	Gear, Amber int
	Drop        bool
}
type Tool struct {
	Kind                         string
	Clip, Reload, Blast, Pattern int
	Name, Detail, Color          string
	Reach                        float64
	Interval, Damage             int
	Grade, Effect                string
	Price, Base                  int
}
type modifier struct{ name, effect, detail string }

var grades = []string{"Common", "Uncommon", "Rare", "Epic", "Legendary"}
var colors = []string{"#e2edf0", "#68ffb3", "#50bdff", "#c594ff", "#ffad42"}
var affixes = []modifier{
	{"Vampire", "drain", "Heal 12 on kills"},
	{"Popcorn", "burst", "Drone kills scatter amber"},
	{"Comet", "kick", "Propels you backwards"},
	{"Static", "arc", "Chains into nearby drones"},
}
var tools = catalog()

func catalog() []Tool {
	base := []Tool{
		{Name: "Pulse", Detail: "Balanced drill", Reach: 34, Interval: 5, Damage: 18},
		{Name: "Lance", Detail: "Long reach, slower pulse", Reach: 54, Interval: 9, Damage: 29},
		{Name: "Flare", Detail: "Rapid close-range pulses", Reach: 23, Interval: 3, Damage: 14},
		{Name: "Nova", Detail: "Wide excavation blasts", Reach: 41, Interval: 7, Damage: 24},
	}
	out := make([]Tool, inventorySize)
	for i := range legacy {
		grade := i / 4
		v := base[i%4]
		v.Base = i % 4
		v.Grade = grades[grade]
		v.Color = colors[grade]
		v.Damage += grade * 3
		v.Reach += float64(grade * 2)
		v.Price = []int{2, 5, 9, 16, 28}[grade]
		if grade > 0 {
			mod := affixes[(grade+i)%len(affixes)]
			v.Name = mod.name + " " + v.Name
			v.Detail = mod.detail
			v.Effect = mod.effect
		}
		out[i] = v
	}
	variants(out)
	return out
}
func (p Profile) purchase(path string, id int) (Profile, error) {
	if id < 2 || id >= legacy || p.Bank < tools[id].Price {
		return p, nil
	}
	next := p
	next.Bank -= tools[id].Price
	next.Stash[id]++
	return persist(path, p, next)
}
func (p Profile) checkout(path string, id int, loadout outfit) (Profile, error) {
	next := p
	if id >= 2 && id < len(tools) && p.Stash[id] > 0 {
		next.Stash[id]--
	}
	for _, piece := range loadout {
		if piece > 0 {
			next.Locker[piece-1]--
		}
	}
	if next == p {
		return p, nil
	}
	return persist(path, p, next)
}

func (r *Raid) drop(p *Pilot) {
	if p.Status != "live" {
		return
	}
	delete(r.bossDamage, r.pilotID(p))
	r.shed(p)
	for i, item := range p.Bag {
		if len(r.Caches) >= maxDrops {
			break
		}
		value := 0
		if i == 0 {
			value = p.Cargo
		}
		r.Caches = append(r.Caches, Cache{Point: p.Point, Remaining: &p.Ammo[i], Gear: item, Amber: value, Drop: true})
	}
	if len(p.Bag) == 0 && p.Cargo > 0 && len(r.Caches) < maxDrops {
		r.Caches = append(r.Caches, Cache{Point: p.Point, Gear: -1, Amber: p.Cargo, Drop: true})
	}
	p.Cargo, p.Cores, p.Bonus, p.Gear, p.Slot = 0, 0, 0, 0, 0
	p.Ammo = nil
	p.Bag = nil
	p.Hunter = nil
	p.Status = "lost"
}

func (r *Raid) pickup(p *Pilot) {
	for i, c := range r.Caches {
		if p.distance(c.Point) > 4 || r.solid(c.X, c.Y) {
			continue
		}
		if c.Armor > 0 && !p.recoverPlate(c) {
			continue
		}
		if c.Gear >= 0 {
			if len(p.Bag) >= bagLimit {
				continue
			}
			slot, gear := p.Slot, p.Gear
			p.pack(c.Gear, c.Remaining)
			// Only auto-equip the first find, and never interrupt a shot.
			if p.input.Assist && !p.input.Pick && (p.input.Fire || len(p.Bag) > 1) {
				p.Slot, p.Gear = slot, gear
			}
			p.Finds++
		}
		p.Cargo += c.Amber
		r.Caches = slices.Delete(r.Caches, i, i+1)
		return
	}
}

func (r *Raid) onKill(p *Pilot, pos Point) {
	r.killEffect(p, pos, tools[p.Gear].Effect)
}
func (r *Raid) killEffect(p *Pilot, pos Point, effect string) {
	p.reward()
	switch effect {
	case "drain":
		p.HP = min(100+35*p.Suit, p.HP+12)
	case "burst":
		if len(r.Ore) < 8000 {
			r.Ore = append(r.Ore, pos, Point{pos.X + 1, pos.Y - 1})
		}
	case "arc":
		r.Drones = slices.DeleteFunc(r.Drones, func(d Drone) bool {
			if d.Kind == leviathan || pos.distance(d.Point) > 14 {
				return false
			}
			p.reward()
			return true
		})
	}
}
