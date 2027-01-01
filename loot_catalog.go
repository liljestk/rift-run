// Versioned loot registry validation, stable index mappings, and weapon caliber lookup.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	matCount        = 8
	consumableCount = 5
	caliberCount    = 4
	maxModCopies    = 180
	maxOverflow     = 24
	baseStashCap    = 40
)

type lootItemDef struct {
	ID            string
	Name          string
	Category      string
	Caliber       string `json:",omitempty"`
	Detail        string
	Color         string
	StackMax      int
	StashStack    int
	Value         int
	Power         int      `json:",omitempty"`
	SecureAllowed bool     `json:",omitempty"`
	Apex          bool     `json:",omitempty"`
	Sectors       []string `json:",omitempty"`
}

type lootCatalog struct {
	Version int
	Entries []lootItemDef
}

var (
	matOrder = [matCount]string{
		"scrap_steel", "copper_wiring", "cryo_cells", "sandstone_silica",
		"bio_spores", "basalt_ore", "abyssal_alloy", "rift_shards",
	}
	consumableOrder = [consumableCount]string{
		"medkit", "breaching_charge", "chem_flare", "o2_canister", "smoke_dampener",
	}
	ammoOrder  = [caliberCount]string{"sidearm", "kinetic", "energy", "ordnance"}
	ammoDefs   = [caliberCount]string{"ammo_sidearm", "ammo_kinetic", "ammo_energy", "ammo_ordnance"}
	relicOrder = []string{
		"relic_compass", "relic_signal_log", "relic_rail_manifest", "relic_cryo_heart",
		"relic_radar_core", "relic_desert_gyro", "relic_hydro_valve", "relic_quarry_seal",
		"relic_mycelial_sample", "relic_echo_prism", "relic_magma_prism", "relic_thermal_core",
		"relic_citadel_cipher", "relic_rift_monolith",
	}
	schematicOrder = []string{
		"schematic_pistol", "schematic_rifle", "schematic_energy",
		"schematic_ordnance", "schematic_cutter", "encrypted_drive",
	}
	validLootCats = []string{"material", "schematic", "intel", "keycard", "ammo", "tool", "consumable", "relic"}
	caliberByKind = map[string]string{
		"pistol": "sidearm", "handgun": "sidearm",
		"shotgun": "kinetic", "smg": "kinetic", "rifle": "kinetic", "burst": "kinetic",
		"spike": "kinetic", "skip": "kinetic", "spiral": "kinetic", "needle": "kinetic",
		"arrow": "kinetic", "disc": "kinetic",
		"beam": "energy", "pulse": "energy", "lance": "energy", "flare": "energy",
		"nova": "energy", "prism": "energy", "laser": "energy", "orb": "energy",
		"grenade": "ordnance", "rocket": "ordnance", "egg": "ordnance", "mortar": "ordnance",
		"meteor": "ordnance", "mine": "ordnance", "arc": "ordnance", "bubble": "ordnance",
		"hail": "ordnance", "borer": "ordnance", "chicken": "ordnance", "swarm": "ordnance",
	}
)

func validateLoot(lc lootCatalog, sectors []sectorDef) error {
	if lc.Version != 1 {
		return errors.New("unsupported loot version")
	}
	if len(lc.Entries) == 0 {
		return errors.New("empty loot catalog")
	}
	validSectors := make(map[string]bool, len(sectors))
	for _, s := range sectors {
		validSectors[s.ID] = true
	}
	seen := make(map[string]bool, len(lc.Entries))
	for _, item := range lc.Entries {
		if seen[item.ID] {
			return fmt.Errorf("duplicate loot item %q", item.ID)
		}
		if err := validateLootItem(item, validSectors); err != nil {
			return err
		}
		seen[item.ID] = true
	}
	return nil
}

func validateLootItem(item lootItemDef, validSectors map[string]bool) error {
	if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Name) == "" || !slices.Contains(validLootCats, item.Category) {
		return fmt.Errorf("invalid loot item %q", item.ID)
	}
	if item.StackMax < 1 || item.StashStack < item.StackMax || item.Value < 0 || item.Power < 0 {
		return fmt.Errorf("invalid loot bounds on %q", item.ID)
	}
	wantSecure := item.Category == "schematic" || item.Category == "intel" || item.Category == "keycard"
	if item.SecureAllowed != wantSecure {
		return fmt.Errorf("invalid secure flag on %q", item.ID)
	}
	if item.Category == "ammo" && ammoIndex(item.Caliber) < 0 {
		return fmt.Errorf("invalid ammo caliber %q on %q", item.Caliber, item.ID)
	}
	for _, sec := range item.Sectors {
		if !validSectors[sec] {
			return fmt.Errorf("loot %q references unknown sector %q", item.ID, sec)
		}
	}
	return nil
}

func lootByID(id string) (lootItemDef, bool) {
	for _, item := range content.Loot.Entries {
		if item.ID == id {
			return item, true
		}
	}
	return lootItemDef{}, false
}

func matIndex(id string) int {
	return slices.Index(matOrder[:], id)
}

func matIDByIndex(i int) string {
	if i < 0 || i >= len(matOrder) {
		return ""
	}
	return matOrder[i]
}

func consumableIndex(id string) int {
	return slices.Index(consumableOrder[:], id)
}

func consumableIDByIndex(i int) string {
	if i < 0 || i >= len(consumableOrder) {
		return ""
	}
	return consumableOrder[i]
}

func ammoIndex(caliber string) int {
	return slices.Index(ammoOrder[:], caliber)
}

func ammoDefForCaliber(caliber string) string {
	idx := ammoIndex(caliber)
	if idx < 0 {
		return ""
	}
	return ammoDefs[idx]
}

func toolCaliber(toolID int) string {
	if toolID < 0 || toolID >= len(tools) {
		return ""
	}
	kind := tools[toolID].Kind
	if kind == "" {
		return "energy"
	}
	return caliberByKind[kind]
}

func relicBit(id string) uint32 {
	idx := slices.Index(relicOrder, id)
	if idx < 0 {
		return 0
	}
	return 1 << uint(idx)
}

func schematicIndex(id string) int {
	return slices.Index(schematicOrder, id)
}

func schematicBit(id string) uint32 {
	idx := schematicIndex(id)
	if idx < 0 {
		return 0
	}
	return 1 << uint(idx)
}
