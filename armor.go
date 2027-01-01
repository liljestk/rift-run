// Armor IDs are one-based. Each slot has a contiguous run of five grades.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	armorSlots        = 3
	armorGrades       = 5
	buriedArmorGrades = 2 // Buried caches roll Common or Uncommon plates.
	baseArmorGrades   = 3 // Base caches roll up to Rare plates.
)

type outfit [armorSlots]int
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

// armorID maps a zero-based slot and one-based grade to a one-based shop ID.
func armorID(slot, grade int) int {
	return slot*armorGrades + grade
}

// rollArmor picks any slot with a grade up to maxGrade using a single draw.
func rollArmor(rng *rand.Rand, maxGrade int) int {
	n := rng.IntN(armorSlots * maxGrade)
	return armorID(n%armorSlots, 1+n/armorSlots)
}

func (p Profile) order(in Input) Profile {
	key := weaponKey(in.Buy)
	if in.BuyArmor != 0 {
		key = plateKey(in.BuyArmor)
	}
	p.buyStock(key)
	return p
}

func (p *Profile) buyStock(key string) bool {
	base := workshop.Supply[key]
	if base == 0 || !p.Career.eligible(key) {
		return false
	}
	price := hookStandingPrice(base, p.Career.Standing)
	if p.Bank < price {
		return false
	}
	p.Bank -= price
	r := workshop.Recipes[key]
	if r.Kind == "armor" {
		p.Locker[r.Item-1]++
	} else {
		p.Stash[r.Item]++
		p.Career.Journal.markWeapon(r.Item)
	}
	return true
}

func (p *Pilot) fit(ids outfit, stock Profile) {
	for slot, id := range ids {
		if id > 0 && id <= len(armorShop) && armorShop[id-1].Slot == slot && stock.Locker[id-1] > 0 && p.canUse(plateKey(id)) {
			p.Armor[slot] = id
			p.Plates[slot] = p.plateStrength(armorShop[id-1].Strength)
			p.Capacity += p.Plates[slot]
		}
	}
}

// Armor slot roles: Helmet mitigates debris/precision and extends breath;
// Vest mitigates direct combat; Greaves mitigate falls/heat and raise safe fall speed.
const (
	helmetBreathBase  = 2 * hz // +3s at Common up to +7s at Legendary.
	helmetBreathStep  = hz
	greavesFallFactor = 1.30
	scoutFallFactor   = 1.20
	scoutReelFactor   = 1.20
	scoutClimbFactor  = 1.35
	vanguardPoise     = 0.65
)

func (p Pilot) breathLimit() int {
	base := airTicks
	if p.Armor[0] != 0 && p.Plates[0] > 0 {
		grade := (p.Armor[0]-1)%armorGrades + 1
		base = airTicks + helmetBreathBase + grade*helmetBreathStep
	}
	return max(1, int(math.Round(float64(base)*rebreatherAirScale(&p))))
}

func (p Pilot) fallLimit(w World) float64 {
	limit := safeImpact
	if w.Real {
		limit = humanImpact * p.fallBonusScale()
	}
	if p.Suit == 0 {
		limit *= scoutFallFactor
	}
	if p.Armor[2] > 0 && p.Plates[2] > 0 {
		limit *= greavesFallFactor
	}
	return limit
}

func (p Pilot) poise() float64 {
	if p.Suit == vanguardSuit {
		return vanguardPoise
	}
	return 1
}

// specialistSlot returns the preferred armor slot and damage percentage for a cause.
func specialistSlot(cause string) (int, int) {
	switch cause {
	case "collapse", "sniper marksman", "hunter", "gate":
		return 0, 65
	case "fall", "lava", "fire":
		return 2, 55
	case "", "drowning":
		return -1, 100
	default:
		return 1, 65
	}
}

func (p *Pilot) absorbSlot(slot, n int) int {
	used := min(n, p.Plates[slot])
	p.Plates[slot] -= used
	n -= used
	if p.Plates[slot] == 0 && p.Armor[slot] != 0 {
		// Bound the receipt even if many replacements break in one raid.
		if p.permit != nil && len(p.broken) < bagLimit {
			p.broken = append(p.broken, breakage{p.Armor[slot], p.lastCause})
		}
		p.retirePlate(slot, "broken")
		p.lostArmor[slot] = p.Armor[slot]
		p.Armor[slot] = 0
	}
	return n
}

func (p *Pilot) hurt(n int) {
	if n <= 0 {
		return
	}
	pref, pct := specialistSlot(p.lastCause)
	if pref >= 0 && p.Plates[pref] > 0 {
		n = max(1, (n*pct+50)/100)
		n = p.absorbSlot(pref, n)
	}
	for i := range p.Plates {
		if i == pref || n <= 0 {
			continue
		}
		n = p.absorbSlot(i, n)
	}
	p.HP -= n
}
func (r *Raid) shed(p *Pilot) {
	for slot, id := range p.Armor {
		if id == 0 {
			continue
		}
		ref := p.dropCopy("armor", slot, id, len(r.Caches) < maxDrops)
		if len(r.Caches) < maxDrops {
			at := Point{p.X + float64(slot-1), p.Y}
			r.Caches = append(r.Caches, Cache{ref: ref, Point: at, Gear: -1, Armor: id, Strength: p.Plates[slot], Drop: true})
		}
	}
	p.protection = protection{}
}
func (p *Pilot) recoverPlate(c Cache) bool {
	if !p.canUse(plateKey(c.Armor)) {
		return p.packPlate(c)
	}
	slot := armorShop[c.Armor-1].Slot
	if p.Plates[slot] >= c.Strength {
		return false
	}
	if p.copies != nil {
		if len(p.copies.retired) >= maxDrops {
			return false
		}
		p.retirePlate(slot, "replaced")
		p.copies.armor[slot] = c.ref
	} else {
		p.pilotM3.armorLinings[slot] = ""
		p.pilotM3.armorUIDs[slot] = ""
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
