// Stable project positions are part of saved profiles. Append only. The client
// receives resolved recipes, never supplies its own grade, price or output.
package main

import (
	"slices"
	"strconv"
)

const (
	armorProject = 20
	hookProject  = armorProject + armorGrades
	projects     = hookProject + 1
	pulseCopy    = handgunID + 1
	storageSize  = pulseCopy + 2
	maxLevel     = 10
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
	Research [projects]bool
	Pinned   string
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
	for i := 1; i < maxLevel; i++ {
		w.Thresholds[i] = w.Thresholds[i-1] + 120 + 12*(i-1)
	}
	levels := [armorProject]int{2, 3, 4, 5, 2, 5, 6, 2, 7, 4, 5, 3, 3, 9, 7, 6, 8, 8, 4, 9}
	for index, lv := range levels {
		name := tools[index%4].Name
		if index >= 4 {
			name = families[index-4].Name
		}
		w.Projects[index] = project{"family" + strconv.Itoa(index), name, lv, 1 + (lv-1)/2}
	}
	for i, lv := range []int{1, 3, 5, 8, 10} {
		w.Projects[armorProject+i] = project{"plate" + strconv.Itoa(i+1), "Grade " + strconv.Itoa(i+1) + " armor", lv, i + 1}
	}
	w.Projects[hookProject] = project{"hook", "Grappling hook", 4, 2}
	w.Recipes["hook"] = recipe{hookProject, 4, "hook", 0, 6, parts{2, 1, 0}}
	w.addWeapons()
	for i, plate := range armorShop {
		grade := i % armorGrades
		index := armorProject + grade
		cost := materials(grade)
		cost.Scrap = 1 + grade
		w.Recipes[plateKey(i+1)] = recipe{index, w.Projects[index].Level, "armor", i + 1, 3 + plate.Slot + grade*4, cost}
	}
	w.Supply = map[string]int{}
	for _, key := range []string{"w2", "w3", "a1", "a6", "a11"} {
		w.Supply[key] = 2 * w.Recipes[key].Amber
	}
	w.validate()
	return w
}

func (w workshopCatalog) addWeapons() {
	for id, t := range tools {
		if !physicalWeapon(id) {
			continue
		}
		index := t.Base
		if index >= legacy {
			index = 4 + index - legacy
		}
		grade := slices.Index(grades, t.Grade)
		lv := max(w.Projects[index].Level, w.Projects[armorProject+grade].Level)
		amber := [...]int{5, 8, 12, 18, 26}
		w.Recipes[weaponKey(id)] = recipe{index, lv, "weapon", id, amber[grade], materials(grade)}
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
	if len(w.Recipes) != inventorySize+len(armorShop)+1 {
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
	r, ok := workshop.Recipes[key]
	return ok && c.level() >= r.Level && c.Research[r.Project]
}

func (p *Pilot) canUse(key string) bool {
	return p.permit == nil || p.permit.eligible(key)
}
