// Real Frontier weapon scarcity, salvage crate conversion, and tier/depth/family scaling.
package main

import "math/rand/v2"

const (
	deepLootStratumY = 450.0
	deepVaultY       = 490.0
	abyssalVaultY    = 700.0
)

func init() {
	hookRealLootTune = tuneRealLoot
}

func realWeaponMaxGrade(tier int) int {
	switch {
	case tier <= foothills:
		return 2
	case tier == mines:
		return 3
	default:
		return 4
	}
}

// pilotLevelBonus returns an upward rarity shift (+2% per pilot level above the
// tier's entry level floor) for dynamic event crates and guardian drops.
func pilotLevelBonus(level, tier int) int {
	if tier < 1 || tier > len(regions) {
		return 0
	}
	delta := level - regions[tier-1].Level
	if delta <= 0 {
		return 0
	}
	return delta * 2
}

func (w World) deepLootLine() float64 {
	if w.SectorID != "" {
		return float64(stratum2Y)
	}
	return deepLootStratumY
}

func (w World) deepVaultLine() float64 {
	if w.SectorID != "" {
		return float64(stratum3Y)
	}
	return deepVaultY
}

func (w World) abyssalVaultLine() float64 {
	if w.SectorID != "" {
		return float64(stratum4Y)
	}
	return abyssalVaultY
}

func isDeepVaultCache(w World, c Cache) bool {
	if w.SectorID != "" {
		return c.Y >= w.deepVaultLine()
	}
	return c.Y > deepVaultY || (c.gallery && c.Amber >= 8+w.tierAmberBonus(true))
}

func isSealedVaultCache(w World, c Cache) bool {
	if w.SectorID != "" {
		return c.Y >= w.abyssalVaultLine()
	}
	return c.Y > abyssalVaultY || (w.Tier == depths && c.gallery && c.Amber >= 12+w.tierAmberBonus(true))
}

// tuneRealLoot runs after tuneDrops, named caches and recorder placement.
// It thins ordinary Real Frontier weapon caches into Supply/Salvage Crates
// while keeping rare tier- and depth-scaled weapons in buried/deep spots.
func tuneRealLoot(w *World) {
	if !w.Real {
		return
	}
	rng := rand.New(rand.NewPCG(w.Seed, realLootStream))
	for i := range w.Caches {
		c := &w.Caches[i]
		if c.Gear < 0 || c.Gear >= namedStart || c.Armor > 0 || c.Gadget > 0 || c.Recorder || w.isStarterCache(*c) {
			continue
		}
		if !w.Compact && !keepRealWeapon(*w, *c, rng) {
			convertToSalvageCrate(w, c, rng)
			continue
		}
		c.Gear = rollRealWeapon(*w, *c, rng)
	}
}

func keepRealWeapon(w World, c Cache, rng *rand.Rand) bool {
	if isSealedVaultCache(w, c) {
		return rng.IntN(100) < 38
	}
	if isDeepVaultCache(w, c) {
		odds := 16
		if w.Tier == mines {
			odds = 22
		} else if w.Tier >= depths {
			odds = 26
		}
		return rng.IntN(100) < odds
	}
	if c.buried || c.gallery || c.Y > w.deepLootLine() {
		odds := 8
		if w.Tier == mines {
			odds = 12
		} else if w.Tier >= depths {
			odds = 16
		}
		return rng.IntN(100) < odds
	}
	odds := 2
	if w.Tier == mines {
		odds = 4
	} else if w.Tier >= depths {
		odds = 6
	}
	return rng.IntN(100) < odds
}

func convertToSalvageCrate(w *World, c *Cache, rng *rand.Rand) {
	c.Gear = -1
	deep := c.buried || c.gallery || c.Y > w.deepLootLine()
	switch {
	case w.Tier <= foothills:
		c.Amber += 1
		c.Parts.Scrap += 1
		if deep {
			c.Amber += 1
			c.Parts.Scrap += 1
		}
		c.Parts.Circuits, c.Parts.Alloy = 0, 0
	case w.Tier == mines:
		c.Amber += 2
		if deep {
			c.Amber += 1
			c.Parts.Circuits += 1
			c.Parts.Scrap = max(c.Parts.Scrap, 1)
		} else {
			c.Parts.Scrap += 1
			if rng.IntN(2) == 0 {
				c.Parts.Circuits += 1
			}
		}
		c.Parts.Alloy = 0
	default:
		c.Amber += 3
		if deep {
			c.Amber += 1
			c.Parts.Alloy += 1
			c.Parts.Circuits += 1
		} else {
			c.Parts.Circuits += 1
			if rng.IntN(100) < 35 {
				c.Parts.Alloy += 1
			}
		}
	}
}

func rollRealWeapon(w World, c Cache, rng *rand.Rand) int {
	grade := rollRealWeaponGrade(w, c, rng)
	deep := c.buried || c.gallery || c.Y > w.deepLootLine()
	fam := rollRealFamily(w.Tier, deep, rng)
	return legacy + fam*patterns*perks + grade*perks + rng.IntN(perks)
}

func rollRealWeaponGrade(w World, c Cache, rng *rand.Rand) int {
	roll := rng.IntN(100)
	deep := c.buried || c.gallery || c.Y > w.deepLootLine()
	switch {
	case w.Tier <= foothills:
		return rollFoothillsGrade(deep, roll)
	case w.Tier == mines:
		return rollMinesGrade(isDeepVaultCache(w, c), deep, roll)
	default:
		return rollDepthsGrade(isSealedVaultCache(w, c), isDeepVaultCache(w, c), roll)
	}
}

func rollFoothillsGrade(deep bool, roll int) int {
	if deep {
		if roll < 4 {
			return 2
		}
		if roll < 22 {
			return 1
		}
		return 0
	}
	if roll < 2 {
		return 2
	}
	if roll < 10 {
		return 1
	}
	return 0
}

func rollMinesGrade(vault, deep bool, roll int) int {
	if vault {
		if roll < 8 {
			return 3
		}
		if roll < 40 {
			return 2
		}
		return 1
	}
	if deep {
		if roll < 6 {
			return 3
		}
		if roll < 28 {
			return 2
		}
		if roll < 88 {
			return 1
		}
		return 0
	}
	if roll < 4 {
		return 3
	}
	if roll < 22 {
		return 2
	}
	if roll < 80 {
		return 1
	}
	return 0
}

func rollDepthsGrade(sealed, vault bool, roll int) int {
	if sealed {
		if roll < 15 {
			return 4
		}
		return 3
	}
	if vault {
		if roll < 10 {
			return 4
		}
		if roll < 45 {
			return 3
		}
		return 2
	}
	if roll < 5 {
		return 4
	}
	if roll < 30 {
		return 3
	}
	if roll < 95 {
		return 2
	}
	return 1
}

func rollRealFamily(tier int, deep bool, rng *rand.Rand) int {
	if tier >= depths {
		return rng.IntN(len(families))
	}
	maxLv := remapRank(3)
	if tier <= foothills && deep && rng.IntN(100) < 8 {
		maxLv = remapRank(4)
	} else if tier == mines {
		maxLv = remapRank(6)
	}
	var allowed []int
	for fam := range len(families) {
		if workshop.Projects[4+fam].Level <= maxLv {
			allowed = append(allowed, fam)
		}
	}
	return allowed[rng.IntN(len(allowed))]
}
