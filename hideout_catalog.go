// Versioned Hideout station, fabrication, mod, lining, and 24-mission chapter catalogs.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type stationLevelDef struct {
	Level         int
	MinRank       int
	Amber         int
	Cores         int
	SchematicsReq int
	StashCap      int `json:",omitempty"`
	MatCost       [matCount]int
	Unlock        string
}

type stationDef struct {
	ID     string
	Name   string
	Detail string
	Levels []stationLevelDef
}

type craftDef struct {
	ID        string
	Name      string
	Kind      string
	DefID     string
	Tier      int
	Station   int
	StationLv int
	MinRank   int
	Amber     int
	Cores     int
	Mats      [matCount]int
	Detail    string
}

type modDef struct {
	ID       string
	Name     string
	Slot     int
	ArmoryLv int
	Amber    int
	Mats     [matCount]int
	Detail   string
}

type liningDef struct {
	ID     string
	Name   string
	FabLv  int
	Amber  int
	Mats   [matCount]int
	Detail string
}

type hideoutCatalog struct {
	Version  int
	Stations []stationDef
	Crafts   []craftDef
	Mods     []modDef
	Linings  []liningDef
}

type chapterMission struct {
	ID          string
	Chapter     int
	Step        int
	Name        string
	SectorID    string
	Objective   string
	Target      int
	Goal        string
	RewardAmber int
	RewardXP    int
	Unlock      string
}

var (
	stationOrder           = [stationCount]string{"research_lab", "armory", "fabrication_bench", "survey_command"}
	validCraftKinds        = []string{"pack", "cutter", "secure", "consumable", "ammo", "headlamp"}
	validLiningIDs         = []string{"cold", "toxic", "thermal"}
	validChapterObjectives = []string{
		"loot_weapon", "loot_armor", "collect_amber", "kill_enemies",
		"visit_site", "extract_core", "survive_deep", "kill_boss", "extract_sector",
	}
)

func nonNegMats(m [matCount]int) bool {
	for _, v := range m {
		if v < 0 {
			return false
		}
	}
	return true
}

func validateHideout(h hideoutCatalog, lc lootCatalog) error {
	if h.Version != 1 || len(h.Stations) != stationCount {
		return errors.New("invalid hideout version or station count")
	}
	if err := validateStations(h.Stations); err != nil {
		return err
	}
	lootIDs := make(map[string]bool, len(lc.Entries))
	for _, item := range lc.Entries {
		lootIDs[item.ID] = true
	}
	if err := validateCrafts(h.Crafts, lootIDs); err != nil {
		return err
	}
	if err := validateMods(h.Mods); err != nil {
		return err
	}
	return validateLinings(h.Linings)
}

func validateStations(stations []stationDef) error {
	for i, st := range stations {
		if st.ID != stationOrder[i] || strings.TrimSpace(st.Name) == "" || len(st.Levels) != maxStationLv {
			return fmt.Errorf("invalid station %d (%q)", i, st.ID)
		}
		prevRank, prevStash := 0, 0
		for lv, def := range st.Levels {
			if err := validateStationLevel(i, st.ID, lv, def, prevRank, prevStash); err != nil {
				return err
			}
			prevRank = def.MinRank
			prevStash = def.StashCap
		}
	}
	return nil
}

func validateStationLevel(idx int, id string, lv int, def stationLevelDef, prevRank, prevStash int) error {
	if def.Level != lv+1 || def.MinRank < 1 || def.MinRank > maxLevel || def.MinRank <= prevRank {
		return fmt.Errorf("invalid rank progression on %s lv %d", id, lv+1)
	}
	if !validStationCost(lv, def) {
		return fmt.Errorf("invalid cost or unlock on %s lv %d", id, lv+1)
	}
	if idx == stationArmory {
		return validateArmoryLevel(lv, def, prevStash)
	}
	return nil
}

func validStationCost(lv int, def stationLevelDef) bool {
	if def.Amber < 0 || def.Cores < 0 || def.SchematicsReq < 0 || !nonNegMats(def.MatCost) || strings.TrimSpace(def.Unlock) == "" {
		return false
	}
	return lv != 0 || (def.Amber == 0 && def.Cores == 0 && def.SchematicsReq == 0 && def.MatCost == ([matCount]int{}))
}

func validateArmoryLevel(lv int, def stationLevelDef, prevStash int) error {
	if def.StashCap <= prevStash {
		return fmt.Errorf("armory lv %d stash cap must increase", lv+1)
	}
	ch2Plus := def.MatCost[3] + def.MatCost[4] + def.MatCost[5] + def.MatCost[6] + def.MatCost[7]
	if lv >= 2 && ch2Plus == 0 {
		return fmt.Errorf("armory lv %d must require Ch 2-4 materials", lv+1)
	}
	return nil
}

func validateCrafts(crafts []craftDef, lootIDs map[string]bool) error {
	if len(crafts) == 0 {
		return errors.New("empty hideout crafts")
	}
	seen := make(map[string]bool, len(crafts))
	for _, c := range crafts {
		if seen[c.ID] || !validCraft(c, lootIDs) {
			return fmt.Errorf("invalid craft %q", c.ID)
		}
		seen[c.ID] = true
	}
	return nil
}

func validCraft(c craftDef, lootIDs map[string]bool) bool {
	if c.ID == "" || strings.TrimSpace(c.Name) == "" || !slices.Contains(validCraftKinds, c.Kind) || !lootIDs[c.DefID] {
		return false
	}
	if c.Station < 0 || c.Station >= stationCount || c.StationLv < 1 || c.StationLv > maxStationLv {
		return false
	}
	return c.MinRank >= 1 && c.MinRank <= maxLevel && c.Tier >= 1 && c.Amber >= 0 && c.Cores >= 0 && nonNegMats(c.Mats)
}

func validateMods(mods []modDef) error {
	if len(mods) != 10 {
		return fmt.Errorf("expected 10 weapon mods, got %d", len(mods))
	}
	seen := make(map[string]bool, len(mods))
	for _, m := range mods {
		if m.ID == "" || seen[m.ID] || strings.TrimSpace(m.Name) == "" || m.Slot < 0 || m.Slot > 3 {
			return fmt.Errorf("invalid mod %q", m.ID)
		}
		if m.ArmoryLv != m.Slot+2 || m.Amber <= 0 || !nonNegMats(m.Mats) || strings.TrimSpace(m.Detail) == "" {
			return fmt.Errorf("invalid mod bounds %q", m.ID)
		}
		seen[m.ID] = true
	}
	return nil
}

func validateLinings(linings []liningDef) error {
	if len(linings) != len(validLiningIDs) {
		return fmt.Errorf("expected %d linings, got %d", len(validLiningIDs), len(linings))
	}
	for i, l := range linings {
		if l.ID != validLiningIDs[i] || strings.TrimSpace(l.Name) == "" || l.FabLv != i+2 {
			return fmt.Errorf("invalid lining %q", l.ID)
		}
		if l.Amber <= 0 || !nonNegMats(l.Mats) || strings.TrimSpace(l.Detail) == "" {
			return fmt.Errorf("invalid lining bounds %q", l.ID)
		}
	}
	return nil
}

func validateChapters(ch entries[chapterMission], sectors []sectorDef) error {
	if ch.Version != 1 || len(ch.Entries) != chapterMissionCount {
		return errors.New("invalid chapters version or count")
	}
	validSectors := make(map[string]bool, len(sectors))
	for _, sec := range sectors {
		validSectors[sec.ID] = true
	}
	seen := make(map[string]bool, len(ch.Entries))
	for i, m := range ch.Entries {
		if seen[m.ID] || !validChapterMission(m, i, validSectors) {
			return fmt.Errorf("invalid chapter mission %q", m.ID)
		}
		seen[m.ID] = true
	}
	return nil
}

func validChapterMission(m chapterMission, i int, validSectors map[string]bool) bool {
	if m.ID == "" || m.Chapter != i/6+1 || m.Step != i%6+1 {
		return false
	}
	if !validSectors[m.SectorID] || !slices.Contains(validChapterObjectives, m.Objective) {
		return false
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Goal) == "" || strings.TrimSpace(m.Unlock) == "" {
		return false
	}
	return m.Target > 0 && m.RewardAmber > 0 && m.RewardXP > 0
}
