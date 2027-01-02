// Sector-matched loot table rollers for world containers.
package main

import (
	"math/rand/v2"
	"slices"
)

func sectorNativeLootIDs(sectorID, category string) []string {
	var out []string
	for _, item := range content.Loot.Entries {
		if item.Category == category && slices.Contains(item.Sectors, sectorID) {
			out = append(out, item.ID)
		}
	}
	return out
}

func makeLootPackItem(id string, qty int) packItem {
	def, ok := lootByID(id)
	if !ok {
		return packItem{DefID: "scrap_steel", Category: "material", Qty: max(1, qty)}
	}
	return packItem{DefID: def.ID, Category: def.Category, Qty: max(1, min(def.StackMax, qty))}
}

func rollContainerItems(w *World, rng *rand.Rand, sec sectorDef, kind string) []packItem {
	switch kind {
	case "toolbox":
		return rollToolboxItems(rng, sec)
	case "armory_case":
		return rollArmoryItems(w, rng, sec)
	case "server_rack":
		return rollServerRackItems(rng, sec)
	case "medical_pouch":
		return rollMedicalItems(rng)
	case "ammo_tin":
		return rollAmmoItems(rng, 1)
	case "ore_seam":
		return rollOreSeamItems(rng, sec)
	case "vault_safe":
		return rollVaultSafeItems(rng, sec)
	default:
		return rollToolboxItems(rng, sec)
	}
}

func rollToolboxItems(rng *rand.Rand, sec sectorDef) []packItem {
	mats := sectorNativeLootIDs(sec.ID, "material")
	if len(mats) == 0 {
		mats = []string{"scrap_steel", "copper_wiring"}
	}
	count := 1 + rng.IntN(2)
	out := make([]packItem, 0, count)
	for range count {
		out = append(out, makeLootPackItem(mats[rng.IntN(len(mats))], 1+rng.IntN(2)))
	}
	return out
}

func rollArmoryItems(w *World, rng *rand.Rand, sec sectorDef) []packItem {
	out := []packItem{makeLootPackItem(ammoDefs[rng.IntN(len(ammoDefs))], 1)}
	rareOdds := 12
	if sec.Chapter >= 2 {
		rareOdds = 20
	}
	if rng.IntN(100) < rareOdds && len(out) < containerMaxItems {
		if rng.IntN(2) == 0 {
			schems := []string{"schematic_pistol", "schematic_rifle", "schematic_energy", "schematic_ordnance"}
			out = append(out, makeLootPackItem(schems[min(len(schems)-1, rng.IntN(sec.Chapter+1))], 1))
		} else {
			fam := rollRealFamily(w.Tier, sec.Chapter >= 2, rng)
			grade := min(realWeaponMaxGrade(w.Tier), rng.IntN(2)+max(0, sec.Chapter-2))
			toolID := legacy + fam*patterns*perks + grade*perks + rng.IntN(perks)
			out = append(out, packItem{DefID: "weapon", Category: "weapon", ToolID: toolID, Qty: 1})
		}
	}
	return out
}

func rollServerRackItems(rng *rand.Rand, sec sectorDef) []packItem {
	schems := []string{"schematic_pistol", "schematic_rifle", "schematic_energy", "schematic_ordnance", "schematic_cutter"}
	out := []packItem{makeLootPackItem("copper_wiring", 1+rng.IntN(2))}
	if rng.IntN(100) < 55 {
		if rng.IntN(2) == 0 {
			out = append(out, makeLootPackItem(schems[rng.IntN(len(schems))], 1))
		} else {
			out = append(out, makeLootPackItem("encrypted_drive", 1))
		}
	}
	if sec.Chapter >= 2 && rng.IntN(100) < 30 {
		out = append(out, makeLootPackItem("vault_keycard", 1))
	}
	return out
}

func rollMedicalItems(rng *rand.Rand) []packItem {
	pool := []string{"medkit", "o2_canister", "smoke_dampener", "chem_flare"}
	count := 1 + rng.IntN(2)
	out := make([]packItem, 0, count)
	for range count {
		qty := 1
		if rng.IntN(4) == 0 {
			qty = 2
		}
		out = append(out, makeLootPackItem(pool[rng.IntN(len(pool))], qty))
	}
	return out
}

func rollAmmoItems(rng *rand.Rand, count int) []packItem {
	out := make([]packItem, 0, count)
	for range count {
		out = append(out, makeLootPackItem(ammoDefs[rng.IntN(len(ammoDefs))], 1+rng.IntN(2)))
	}
	return out
}

func rollOreSeamItems(rng *rand.Rand, sec sectorDef) []packItem {
	pool := sectorNativeLootIDs(sec.ID, "material")
	switch sec.Chapter {
	case 1:
		pool = append(pool, "cryo_cells", "scrap_steel")
	case 2:
		pool = append(pool, "basalt_ore", "cryo_cells")
	case 3:
		pool = append(pool, "basalt_ore", "abyssal_alloy")
	default:
		pool = append(pool, "abyssal_alloy", "rift_shards", "basalt_ore")
	}
	count := 1 + rng.IntN(2)
	out := make([]packItem, 0, count)
	for range count {
		out = append(out, makeLootPackItem(pool[rng.IntN(len(pool))], 1+rng.IntN(2)))
	}
	return out
}

func rollVaultSafeItems(rng *rand.Rand, sec sectorDef) []packItem {
	relics := sectorNativeLootIDs(sec.ID, "relic")
	out := make([]packItem, 0, containerMaxItems)
	if len(relics) > 0 {
		out = append(out, makeLootPackItem(relics[rng.IntN(len(relics))], 1))
	}
	schems := []string{"schematic_energy", "schematic_ordnance", "schematic_cutter", "encrypted_drive"}
	out = append(out, makeLootPackItem(schems[rng.IntN(len(schems))], 1))
	alloyID := "abyssal_alloy"
	if sec.Chapter >= 4 && rng.IntN(2) == 0 {
		alloyID = "rift_shards"
	} else if sec.Chapter <= 2 {
		alloyID = "basalt_ore"
	}
	out = append(out, makeLootPackItem(alloyID, 1+rng.IntN(2)))
	return out
}
