// Stable project positions are part of saved profiles. Append only. The client
// receives resolved recipes, never supplies its own grade, price or output.
package main

import (
	"slices"
	"strconv"
)

const (
	armorProject  = 20
	hookProject   = armorProject + armorGrades
	gadgetProject = hookProject + 1
	projects      = gadgetProject + gadgetSlots
	pulseCopy     = handgunID + 1
	storageSize   = namedStart + 3
	maxLevel      = 50
)

type parts struct {
	Scrap    int `json:",omitempty"`
	Circuits int `json:",omitempty"`
	Alloy    int `json:",omitempty"`
}

type career struct {
	RealXP, ActiveTicks int
	Cores, Hooks        int
	parts
	Research       [projects]bool
	Pinned         string
	Skills         [skillCount]uint8
	Gadgets        [gadgetSlots]int
	Favorites      [storageSize]bool
	ArmorFav       [armorSlots * armorGrades]bool
	Loadouts       [loadoutSlots]savedKit
	Journal        journalRecord
	MatBank        [matCount]int
	BeltStock      [consumableCount]int
	AmmoStock      [caliberCount]int
	Headlamps      int
	PackTier       uint8
	CutterTier     uint8
	SecureTier     uint8
	RelicMask      uint32
	SchematicMask  uint32
	Keycards       int
	ModCopies      [maxModCopies]moddedCopy
	Overflow       [maxOverflow]packItem
	Stations       [stationCount]uint8
	DecodedMask    uint32
	ChapterStage   uint8
	SectorsVisited uint16
	CodexClaims    uint32
	Standing       int
	RiftRank       uint8
	OpID           uint8
	OpStage        uint8
	OpClears       uint16
	OpDoneMask     uint8
}

type project struct {
	ID, Name     string
	Level, Cores int
}

type recipe struct {
	Project, Level int
	Kind           string
	Item, Amber    int
	parts
	Mats [matCount]int
}

type workshopCatalog struct {
	Projects   [projects]project
	Recipes    map[string]recipe
	Thresholds [maxLevel]int
	Supply     map[string]int
}

var workshop = workshopDefinitions()

func workshopDefinitions() workshopCatalog {
	var w workshopCatalog
	w.Recipes = make(map[string]recipe)
	w.Thresholds = buildThresholds()
	levels := [armorProject]int{2, 3, 4, 5, 2, 5, 6, 2, 7, 4, 5, 3, 3, 9, 7, 6, 8, 8, 4, 9}
	for index, lv := range levels {
		name := tools[index%4].Name
		if index >= 4 {
			name = families[index-4].Name
		}
		w.Projects[index] = project{"family" + strconv.Itoa(index), name, remapRank(lv), 1 + (lv-1)/2}
	}
	for i, lv := range []int{1, 3, 5, 8, 10} {
		w.Projects[armorProject+i] = project{"plate" + strconv.Itoa(i+1), "Grade " + strconv.Itoa(i+1) + " armor", remapRank(lv), i + 1}
	}
	w.Projects[hookProject] = project{"hook", "Grappling hook", remapRank(4), 2}
	hookParts := parts{2, 1, 0}
	w.Recipes["hook"] = recipe{hookProject, remapRank(4), "hook", 0, 6, hookParts, recipeMatCost(4, hookParts)}
	w.addGadgets()
	w.addWeapons()
	for i, plate := range armorShop {
		grade := i % armorGrades
		index := armorProject + grade
		cost := materials(grade)
		cost.Scrap = 1 + grade
		oldLv := []int{1, 3, 5, 8, 10}[grade]
		w.Recipes[plateKey(i+1)] = recipe{index, w.Projects[index].Level, "armor", i + 1, 3 + plate.Slot + grade*4, cost, recipeMatCost(oldLv, cost)}
	}
	w.Supply = map[string]int{}
	for _, key := range []string{"w2", "w3", "a1", "a6", "a11"} {
		w.Supply[key] = 2 * w.Recipes[key].Amber
	}
	w.validate()
	return w
}

func (w *workshopCatalog) addGadgets() {
	defs := []struct {
		id, name string
		lv, amb  int
		cost     parts
	}{
		{"med_injector", "Medical Injector", 1, 4, parts{Scrap: 1}},
		{"survey_pulse", "Survey Pulse", 2, 5, parts{Scrap: 1, Circuits: 1}},
		{"remote_charge", "Remote Charge", 3, 6, parts{Scrap: 2, Circuits: 1}},
	}
	for i, d := range defs {
		idx := gadgetProject + i
		rk := remapRank(d.lv)
		w.Projects[idx] = project{d.id, d.name, rk, 1}
		w.Recipes[gadgetKey(i+1)] = recipe{idx, rk, "gadget", i + 1, d.amb, d.cost, recipeMatCost(d.lv, d.cost)}
	}
}

func (w workshopCatalog) addWeapons() {
	for id, t := range tools {
		if !physicalWeapon(id) || id >= namedStart {
			continue
		}
		index := t.Base
		if index >= legacy {
			index = 4 + index - legacy
		}
		grade := slices.Index(grades, t.Grade)
		lv := max(w.Projects[index].Level, w.Projects[armorProject+grade].Level)
		oldLv := max((w.Projects[index].Level-1)/4+1, (w.Projects[armorProject+grade].Level-1)/4+1)
		amber := [...]int{5, 8, 12, 18, 26}
		cost := materials(grade)
		w.Recipes[weaponKey(id)] = recipe{index, lv, "weapon", id, amber[grade], cost, recipeMatCost(oldLv, cost)}
	}
}

func materials(grade int) parts {
	return [...]parts{{2, 0, 0}, {2, 1, 0}, {0, 2, 1}, {2, 3, 2}, {3, 4, 3}}[grade]
}

func (w workshopCatalog) validate() {
	ids := map[string]bool{}
	for _, p := range w.Projects {
		if p.ID == "" || ids[p.ID] || p.Name == "" || p.Level < 1 || p.Level > maxLevel || p.Cores <= 0 {
			panic("invalid research project")
		}
		ids[p.ID] = true
	}
	if len(w.Recipes) != inventorySize+len(armorShop)+1+gadgetSlots {
		panic("incomplete workshop catalog")
	}
	for key, r := range w.Recipes {
		if r.Level < w.Projects[r.Project].Level || r.Level > maxLevel || r.Amber <= 0 || min(r.Scrap, r.Alloy, r.Circuits) < 0 {
			panic("invalid recipe " + key)
		}
	}
}

func weaponKey(id int) string    { return "w" + strconv.Itoa(id) }
func plateKey(id int) string     { return "a" + strconv.Itoa(id) }
func physicalWeapon(id int) bool { return id >= loanerWeapons && id < storageSize && id != handgunID }

func (c career) level() int {
	for i, threshold := range workshop.Thresholds {
		if threshold > c.RealXP {
			return max(1, i)
		}
	}
	return maxLevel
}

func (c career) eligible(key string) bool {
	if len(key) > 1 && key[0] == 'w' {
		if id, err := strconv.Atoi(key[1:]); err == nil && id >= namedStart && id < storageSize {
			return c.level() >= namedMinRank
		}
	}
	r, ok := workshop.Recipes[key]
	return ok && c.level() >= r.Level && c.stationLv(stationResearch) >= requiredResearchLab(r.Level) && c.Research[r.Project]
}

func (p *Pilot) canUse(key string) bool {
	return p.permit == nil || p.permit.eligible(key)
}
