// The survey uses streams independent of terrain and loot. New loot rolls
// cannot shift a pilot's route or change which districts they encounter.
package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

type landmarkDef struct{ ID, Name, Hint, Action string }
type districtDef struct {
	ID, Name string
	Sites    []landmarkDef
}
type landmark struct {
	Point
	landmarkDef
	Bit    uint16
	Panel  Point
	Backup *Point  `json:",omitempty"`
	Cuts   []Point `json:",omitempty"`
}
type districtSurvey struct {
	Name  string
	Sites []landmark
}

const roadY = spawnY + 4

func validateDistricts(defs entries[districtDef]) error {
	required := map[string][]string{
		"village":  {"relay_station"},
		"pass":     {"freight_bridge"},
		"quarry":   {"mining_camp", "excavation_pit"},
		"facility": {"machine_depot", "research_bunker"},
	}
	if defs.Version != 1 || len(defs.Entries) != len(required) {
		return fmt.Errorf("invalid district definitions")
	}
	for _, d := range defs.Entries {
		want := required[d.ID]
		if len(want) == 0 || d.Name == "" || len(d.Sites) != len(want) {
			return fmt.Errorf("invalid district %q", d.ID)
		}
		var ids []string
		for _, site := range d.Sites {
			if site.Name == "" || site.Hint == "" || site.Action == "" {
				return fmt.Errorf("incomplete landmark %q", site.ID)
			}
			ids = append(ids, site.ID)
		}
		if !slices.Equal(ids, want) {
			return fmt.Errorf("incompatible landmarks for %q", d.ID)
		}
		delete(required, d.ID)
	}
	return nil
}

func (w *World) landmarks() {
	layout := rand.New(rand.NewPCG(w.Seed, layoutStream))
	loot := rand.New(rand.NewPCG(w.Seed, supplyStream))
	defs := content.Districts.Entries
	var order []int
	for offset := 0; offset < w.W; offset += district {
		if len(order) == 0 {
			order = layout.Perm(len(defs))
		}
		d := defs[order[0]]
		order = order[1:]
		survey := districtSurvey{Name: d.Name}
		w.clearBox(offset+392, offset+606, roadY-35, roadY-1)
		w.platform(offset+392, offset+606, roadY, 17)
		for i, def := range d.Sites {
			x := offset + 435 + 120*i + layout.IntN(13) - 6
			if len(d.Sites) == 1 && layout.IntN(2) == 1 {
				x += 120
			}
			site := landmark{Point: w.buildLandmark(def.ID, x), landmarkDef: def, Bit: 1 << (2*len(w.Chart) + i)}
			w.installStation(&site)
			survey.Sites = append(survey.Sites, site)
			w.landmarkSupply(site, loot)
		}
		w.Chart = append(w.Chart, survey)
	}
}

func (w *World) landmarkSupply(site landmark, rng *rand.Rand) {
	// Draw from this world's rotation without creating a second legendary.
	start, span := 0, commonRotation
	value := 1
	if site.ID == "research_bunker" || site.ID == "excavation_pit" {
		start, span = commonRotation, rareRotation
		value = 3
	}
	id := w.rotation[start+rng.IntN(span)]
	w.Caches = append(w.Caches, Cache{Point: site.Point, Gear: id, Amber: value})
}

func (w *World) buildLandmark(id string, x int) Point {
	y := roadY
	switch id {
	case "relay_station":
		w.beam(x-7, x+7, y-14)
		w.strut(x-7, y-14, y-6)
		w.strut(x+5, y-29, y-14)
		w.steps(x, y, 1)
		w.steps(x, y, -1)
		y -= 14
	case "freight_bridge":
		w.clearBox(x-23, x+23, y, y+21)
		w.platform(x-23, x+23, y+22, 12)
		w.beam(x-25, x+25, y)
		for _, dx := range []int{-20, 20} {
			w.strut(x+dx, y-18, y-6)
			w.strut(x+dx, y, y+22)
		}
		w.beam(x-20, x+20, y-18)
		w.beam(x-7, x+7, y-8)
		w.beam(x+9, x+13, y-6)
		y -= 8
	case "mining_camp":
		w.build(x, y, false)
		w.beam(x-15, x+15, y)
		w.beam(x-20, x-12, y-7)
	case "excavation_pit":
		w.clearBox(x-25, x+25, y, y+15)
		w.platform(x-25, x+25, y+16, 14)
		w.steps(x, y+16, 0)
		w.clearBox(x+pitShaft-3, x+pitShaft+3, y+4, y+15)
		w.platform(x+pitShaft-3, x+pitShaft+3, y+16, 12)
		y += 16
	case "machine_depot":
		w.strut(x-16, y-20, y-6)
		w.strut(x+16, y-20, y-14)
		w.beam(x-16, x+16, y-20)
		w.beam(x-16, x+7, y-9)
		w.beam(x+10, x+14, y-7)
		w.beam(x+16, x+20, y-5)
		w.beam(x+22, x+24, y-3)
		w.beam(x+26, x+28, y-1)
		y -= 9
	case "research_bunker":
		w.clearBox(x-14, x+14, y+4, y+14)
		w.platform(x-15, x+15, y+15, 13)
		w.beam(x-15, x+15, y+3)
		w.strut(x-14, y+3, y+15)
		w.strut(x+14, y+3, y+15)
		y += 15
	}
	return Point{float64(x) + .5, float64(y) - 1.5}
}

func (w *World) beam(left, right, y int) {
	for x := left; x <= right; x++ {
		w.Rows[y][x] = 'b'
	}
}
func (w *World) strut(x, top, bottom int) {
	for y := top; y < bottom; y++ {
		w.Rows[y][x] = 'b'
	}
}

// Two-tile rises fit a standing Real jump. Side stairs leave the center
// clear for a grapple, a drop or direct excavation.
func (w *World) steps(x, y, dir int) {
	first := 0
	if dir != 0 {
		first = 2
	} // Keep a full-height passage beneath the relay.
	for i := first; i < 7; i++ {
		dx := (26 - i*3) * dir
		if dir == 0 {
			dx = -(6 + i*3)
		}
		w.beam(x+dx-1, x+dx+1, y-2*(i+1))
	}
}
