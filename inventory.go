// Stable item IDs describe combinations of a chassis, grade and special effect.
package main

import (
	"slices"
)

const (
	bagLimit = 8
	maxDrops = 1800
	// oreLimit bounds loose amber in one room.
	oreLimit = 8000
	// pickupRadius is the manual and assisted collection range in tiles.
	pickupRadius = 4.0
	// drainHeal is the HP restored by a Vampire kill.
	drainHeal = 12
	// arcRadius is the Static chain-lightning reach in tiles.
	arcRadius = 14.0
	// arcDamage is bounded chain-lightning damage (amplified against wet foes).
	arcDamage    = 28
	arcWetDamage = 42
)

type Cache struct {
	Parts           parts
	Cores           int  `json:",omitempty"`
	Gadget          int  `json:",omitempty"`
	GadgetCharges   int  `json:",omitempty"`
	Recorder        bool `json:",omitempty"`
	ref             copyRef
	Armor, Strength int
	Remaining       *Magazine
	Point
	Gear, Amber int
	Drop        bool
	release     *bool
	buried      bool
	gallery     bool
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
	{"Comet", "kick", "Recoil jump · heavy knockback"},
	{"Static", "arc", "Chains lightning (bonus vs wet)"},
}
var tools = physicalCatalog()

// IDs 0 and 1 are Fast loaners. Their physical Real counterparts have unique
// IDs so a recovery journal cannot mistake an empty checkout for a Pulse.
func physicalCatalog() []Tool {
	base := catalog()
	physical := append(base, starterHandgun(), base[0], base[1])
	for i := range loanerWeapons {
		physical[pulseCopy+i].Name += " Mk I"
		physical[pulseCopy+i].Price = 0
	}
	return append(physical, namedWeapons()...)
}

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
func (r *Raid) drop(p *Pilot) {
	if p.Status != "live" {
		return
	}
	r.releaseCase(p)
	delete(r.bossDamage, r.pilotID(p))
	start := len(r.Caches)
	r.shed(p)
	r.dropSupplies(p)
	hookDropGadget(r, p)
	hookDropPilotPack(r, p)
	for i, item := range p.Bag {
		ref := p.dropCopy("weapon", i, item, len(r.Caches) < maxDrops)
		if len(r.Caches) >= maxDrops {
			continue
		}
		value := 0
		if i == 0 {
			value = p.Cargo
		}
		r.Caches = append(r.Caches, Cache{ref: ref, Point: p.Point, Remaining: &p.Ammo[i], Gear: item, Amber: value, Drop: true})
	}
	if len(p.Bag) == 0 && p.Cargo > 0 && len(r.Caches) < maxDrops {
		r.Caches = append(r.Caches, Cache{Point: p.Point, Gear: -1, Amber: p.Cargo, Drop: true})
	}
	// The hub releases this loss only after its receipt commits.
	if p.release != nil {
		for i := start; i < len(r.Caches); i++ {
			r.Caches[i].release = p.release
		}
	}
	p.Cargo, p.Cores, p.Bonus, p.Gear, p.Slot = 0, 0, 0, 0, 0
	p.Ammo = nil
	p.Bag = nil
	p.Hunter = nil
	p.Jammed = false
	p.Status = "lost"
}

func (r *Raid) pickup(p *Pilot) {
	for i, c := range r.Caches {
		if !r.canPickCache(p, c) || !r.takeCacheGear(p, c) {
			continue
		}
		p.collectSupplies(c)
		p.Cargo += c.Amber
		r.exposeCache(&r.Caches[i])
		r.Caches = slices.Delete(r.Caches, i, i+1)
		return
	}
}

func (r *Raid) canPickCache(p *Pilot, c Cache) bool {
	if c.release != nil && !*c.release {
		return false
	}
	return p.distance(c.Point) <= pickupRadius && !r.solid(c.X, c.Y)
}

func isRealSalvageCrate(real bool, c Cache) bool {
	return real && !c.Drop && c.Armor == 0 && c.Gadget == 0 && (c.Parts != (parts{}) || c.Amber > 0)
}

func (r *Raid) shouldPackWeapon(p *Pilot) bool {
	return r.Real && r.SectorID != "" && p.pilotM2.pack.Capacity > 0 && len(p.Bag) >= 1
}

func (r *Raid) takeCacheGear(p *Pilot, c Cache) bool {
	if c.Armor > 0 && !p.recoverPlate(c) {
		return false
	}
	if c.Gadget > 0 && !hookPickupGadget(r, p, c) {
		return false
	}
	if c.Gear < 0 {
		if isRealSalvageCrate(r.Real, c) {
			p.Finds++
		}
		return true
	}
	if r.shouldPackWeapon(p) {
		return storeFieldWeaponInPack(r, p, c)
	}
	if p.packSize() >= bagLimit {
		return false
	}
	slot, gear := p.Slot, p.Gear
	p.takeWeapon(c)
	hookRecordWeaponSeen(p, c.Gear)
	// Only auto-equip the first find, and never interrupt a shot.
	if p.input.Assist && !p.input.Pick && (p.input.Fire || len(p.Bag) > 1) {
		p.Slot, p.Gear = slot, gear
	}
	p.Finds++
	return true
}

func (r *Raid) onKill(p *Pilot, pos Point) {
	r.killEffect(p, pos, tools[p.Gear].Effect)
}
func (r *Raid) killEffect(p *Pilot, pos Point, effect string) {
	if p == nil || p.Status != "live" || p.HP <= 0 {
		return
	}
	p.reward()
	switch effect {
	case "drain":
		p.HP = min(maxHP(p.Suit), p.HP+drainHeal)
	case "burst":
		if len(r.Ore) < oreLimit {
			r.Ore = append(r.Ore, pos, Point{pos.X + 1, pos.Y - 1})
		}
	case "arc":
		// Chain lightning deals bounded damage (amplified on wet targets) without
		// re-triggering arc or instantly deleting high-HP heavy units.
		r.chainLightning(p, pos)
	}
	hookNamedKill(r, p, pos)
}

func (r *Raid) chainLightning(p *Pilot, pos Point) {
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		if d.Neutral || isGuardian(d.Kind) || pos.distance(d.Point) > arcRadius {
			continue
		}
		dmg := arcDamage
		if d.Wet > 0 {
			dmg = arcWetDamage
		}
		if r.damageDroneDirect(i, dmg, 0, 0, p, false, true) {
			p.reward()
		}
	}
}
