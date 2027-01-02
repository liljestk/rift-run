package main

import (
	"math/rand/v2"
	"slices"
)

const (
	foothills      = 1
	mines          = 2
	depths         = 3
	minutesInTicks = 60 * hz
)

type tierInfo struct {
	Name           string
	Level, Minutes int
	Terrain, Finds string
}

var regions = []tierInfo{
	{"Foothills", 1, 0, "Dry trails · lone scouts", "Salvage, scrap, Cores and rare field arms"},
	{"Mines", 11, 15, "Flooded shafts · patrol pairs", "Uncommon arms, circuits and buried Rare caches"},
	{"Depths", 25, 45, "Lava caverns · squads", "Rare/Epic arms, alloy and abyssal vaults"},
}

func initialTier(real bool) int {
	if real {
		return foothills
	}
	return 0
}

func buildRegion(seed uint64, k roomKey, n int) World {
	if k.real && !k.compact && k.sectorID != "" {
		if w, ok := hookBuildSectorWorld(seed, k.sectorID); ok {
			w.SectorID = k.sectorID
			w.worldM5.riftRank = k.riftRank
			return w
		}
	}
	var w World
	if k.tier <= foothills {
		w = buildWorld(seed, k.compact, k.real, n)
	} else if k.compact {
		w = regionLayout(seed, true, true, n, k.tier)
	} else {
		build := func(seed uint64, compact, real bool, d int) World {
			return regionLayout(seed, compact, real, d, k.tier)
		}
		w = checkedFrontier(seed, true, n, build)
		if w.Tier != k.tier {
			w = build(fallbackSeed, false, true, n)
		}
	}
	w.SectorID = k.sectorID
	w.worldM5.riftRank = k.riftRank
	return w
}
func (c career) tier() int {
	lv := c.level()
	switch {
	case lv >= 40 && c.ActiveTicks >= 45*minutesInTicks:
		return 4
	case lv >= 25 && c.ActiveTicks >= 45*minutesInTicks:
		return depths
	case lv >= 11 && c.ActiveTicks >= 15*minutesInTicks:
		return mines
	default:
		return foothills
	}
}

func (p *Pilot) districtTier(real bool) int {
	if !real {
		return 0
	}
	if p.permit == nil {
		return foothills
	}
	return min(depths, p.permit.tier())
}

// Roll only generated items. Dropped copies always keep the original ID.
func (w *World) tuneDrops() {
	rng := rand.New(rand.NewPCG(w.Seed, 111))
	for i := range w.Caches {
		c := &w.Caches[i]
		guarded := c.buried || c.Amber >= 3 || c.Armor > 0
		if !w.Compact && w.nearSpawn(c.Point) {
			guarded = false
		}
		grade := w.rollGrade(guarded, rng)
		if w.Tier == depths && c.Amber == 12 && c.Y > roadY+140 {
			grade = max(grade, 3)
		}
		if c.Gear >= legacy && c.Gear < inventorySize {
			c.Gear += perks * (grade - tools[c.Gear].Pattern)
		}
		if c.Armor > 0 {
			c.Armor = armorID(armorShop[c.Armor-1].Slot, grade+1)
			c.Strength = armorShop[c.Armor-1].Strength
		}
		c.Amber += w.tierAmberBonus(guarded)
		p := w.yieldParts(guarded)
		c.Parts.Scrap = max(c.Parts.Scrap, p.Scrap)
		c.Parts.Circuits = max(c.Parts.Circuits, p.Circuits)
		c.Parts.Alloy = max(c.Parts.Alloy, p.Alloy)
	}
}

func (w World) tierAmberBonus(guarded bool) int {
	if !guarded {
		return 0
	}
	if w.Tier == mines {
		return 2
	}
	if w.Tier == depths {
		return 5
	}
	return 0
}
func (w World) rollGrade(guarded bool, rng *rand.Rand) int {
	if !guarded || w.Tier == foothills {
		return 0
	}
	roll := rng.IntN(100)
	if w.Tier == mines {
		if roll < 14 {
			return 2
		}
		return 1
	}
	if roll < 2 {
		return 4
	}
	if roll < 25 {
		return 3
	}
	return 2
}

func (w World) yieldParts(guarded bool) parts {
	if !guarded || w.Tier == foothills {
		return parts{Scrap: 1}
	}
	if w.Tier == mines {
		return parts{Circuits: 1}
	}
	return parts{Alloy: 1}
}

func (w World) rewardGrade(grade int) int {
	if !w.Real || w.Tier == 0 {
		return grade
	}
	return min(grade, (w.Tier-1)*2)
}

// Foothills has a single light guard per site and excludes support units.
// Mines keeps base pairs (with Shield Carrier and Repair Drone) plus underground
// gallery/buried guards. The named bounty stays even when its squad drops.
func (w *World) tuneGuards() {
	if w.Tier == depths {
		return
	}
	w.deferred = filterDeferredTier(w.deferred, w.Real, w.Tier)
	count := map[int]int{}
	deep := map[int]int{}
	w.Drones = slices.DeleteFunc(w.Drones, func(d Drone) bool {
		return w.dropTierGuard(d, count, deep)
	})
	w.lightGuards()
}

func (w *World) keepDeepMinesGuard(d Drone, deep map[int]int) bool {
	if w.wet(d.Point) || (d.zone != "buried" && !(d.zone == "loot" && d.Y > roadY+40)) {
		return false
	}
	slot := (int(d.X) / district) * 2
	if d.zone == "loot" {
		slot++
	}
	if deep[slot] >= 2 {
		return false
	}
	deep[slot]++
	return true
}

func (w *World) dropTierGuard(d Drone, count, deep map[int]int) bool {
	if d.zone == "approach" || d.Neutral || d.Elite != "" {
		return false
	}
	if isGuardian(d.Kind) || w.Tier == foothills {
		return true
	}
	if w.keepDeepMinesGuard(d, deep) {
		return false
	}
	if d.zone != "base" {
		return true
	}
	group := int(d.X) / district
	if d.Kind != "shield_carrier" && d.Kind != "repair_drone" && count[group] >= 2 {
		return true
	}
	count[group]++
	return false
}
func (w *World) lightGuards() {
	for i, d := range w.Drones {
		if d.Neutral || d.zone == "approach" {
			continue
		}
		if w.Tier == mines && d.Elite == "" && (d.Kind == "shield_carrier" || d.Kind == "repair_drone") {
			continue
		}
		kind := "walker"
		if d.Elite != "" {
			kind = "scout"
		} else if d.zone == "buried" {
			kind = "digger"
		}
		guard := spawnDrone(d.Point, kind)
		guard.ID, guard.zone, guard.Elite = d.ID, d.zone, d.Elite
		if guard.Elite != "" {
			guard.HP *= eliteHealth
			guard.MaxHP = guard.HP
		}
		if w.placeEnemy(&guard) {
			w.Drones[i] = guard
		}
	}
	if w.Compact && len(w.Drones) < 2 {
		w.addEnemy(Point{172, 90}, "scout", "vault")
	}
}

func (w World) eventCacheGrade(rng *rand.Rand, kind string) int {
	if w.Real && w.Tier == foothills {
		return 0
	}
	if w.Real && w.Tier == mines {
		if rng.IntN(100) < 30 {
			return 2
		}
		return 1
	}
	if kind == eventExposedVault {
		if rng.IntN(100) < 25 {
			return 4
		}
		return 3
	}
	if rng.IntN(100) < 40 {
		return 3
	}
	return 2
}

func (w World) eventCacheParts(kind string) parts {
	if w.Real && w.Tier == foothills {
		return parts{Scrap: 1}
	}
	if kind == eventExposedVault {
		if !w.Real || w.Tier >= depths {
			return parts{Alloy: 1}
		}
		return parts{Circuits: 1}
	}
	return parts{Scrap: 1, Circuits: 1}
}

func (w World) escapedEliteKind(rng *rand.Rand) string {
	if w.Real && w.Tier == foothills {
		return "walker"
	}
	if w.Real && w.Tier == mines {
		return "sentry"
	}
	if rng.IntN(2) == 0 {
		return "colossus"
	}
	return "striker"
}
