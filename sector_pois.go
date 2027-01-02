// Unique Fallout-style Sector POIs and legacy stations.go console integration.
package main

import (
	"math/rand/v2"
	"slices"
)

type sectorPOISpec struct {
	ID, Name, Action, Hint string
	Amber                  int
}

var falloutPOICatalog = map[string]sectorPOISpec{
	"rail_checkpoint":  {"rail_checkpoint", "Rail Checkpoint", "Inspect manifest", "Search the guard shack along the tracks", 2},
	"ranger_tower":     {"ranger_tower", "Ranger Tower", "Scan ridge log", "Climb the fire watchtower for salvage", 2},
	"timber_lodge":     {"timber_lodge", "Timber Lodge", "Ransack lodge", "Check the hearth loft and cellar", 2},
	"freight_yard":     {"freight_yard", "Freight Yard", "Open boxcar", "Loot the derailed shipping cars", 2},
	"switching_house":  {"switching_house", "Switching House", "Cut signal box", "Clear the upper lever deck", 2},
	"signal_bunker":    {"signal_bunker", "Signal Bunker", "Sweep comm rack", "Enter the reinforced surface blockhouse", 3},
	"radar_array":      {"radar_array", "Radar Array", "Pull drive core", "Climb the truss tower for intel", 3},
	"fuel_depot":       {"fuel_depot", "Fuel Depot", "Crack pump locker", "Mind the volatile drums near the pumps", 3},
	"pumping_station":  {"pumping_station", "Pumping Station", "Drain valve house", "Search above the sump grates", 3},
	"sunken_armory":    {"sunken_armory", "Sunken Armory", "Pry locker", "Drop through the cracked slab roof", 3},
	"mycology_lab":     {"mycology_lab", "Mycology Lab", "Extract sample", "Watch the dark specimen bays", 3},
	"geothermal_plant": {"geothermal_plant", "Geothermal Plant", "Vent turbine", "Follow the pipe gantry carefully", 4},
	"smelter_ruins":    {"smelter_ruins", "Smelter Ruins", "Salvage crucible", "Check the furnace catwalk", 4},
	"viaduct_fortress": {"viaduct_fortress", "Viaduct Fortress", "Breach keep", "Fight up the ruined overpass bastions", 4},
}

var fallbackFalloutOrder = []string{
	"rail_checkpoint", "ranger_tower", "timber_lodge", "freight_yard",
	"switching_house", "signal_bunker", "radar_array", "fuel_depot",
	"pumping_station", "sunken_armory", "mycology_lab", "geothermal_plant",
	"smelter_ruins", "viaduct_fortress",
}

func isLegacyStation(id string) bool {
	switch id {
	case "relay_station", "freight_bridge", "mining_camp", "excavation_pit", "machine_depot", "research_bunker":
		return true
	}
	return false
}

func legacyLandmarkDef(id string) (landmarkDef, bool) {
	for _, d := range content.Districts.Entries {
		for _, s := range d.Sites {
			if s.ID == id {
				return s, true
			}
		}
	}
	return landmarkDef{}, false
}

type poiSlot struct {
	zone       int
	x          int
	allowPit   bool
	onCorridor bool
}

var sectorPOISlots = []poiSlot{
	{0, 550, true, false},
	{1, 910, true, false},
	{2, 1865, true, false},
	{3, 2150, true, false},
	{3, 2380, true, false},
	{5, 3685, true, false},
	{6, 4380, true, false},
	{1, 1200, false, true},
	{4, 2660, false, true},
	{6, 3990, false, true},
}

var sectorZoneNames = []string{
	"West Ridge", "Rail Valley", "Midland Cut", "Central Ravine",
	"East Crossing", "Old Outskirts", "Far Rim",
}

func (w *World) placeSectorPOIs(rng *rand.Rand, sec sectorDef) {
	w.Chart = make([]districtSurvey, sectorZones)
	for i := range sectorZones {
		w.Chart[i] = districtSurvey{Name: sectorZoneNames[i]}
	}
	deck := buildSectorPOIDeck(rng, sec)
	legacyIDs, falloutIDs := splitPOIDeck(deck)
	free := slices.Clone(sectorPOISlots)
	siteCount := 0
	for _, id := range legacyIDs {
		slot, rest := takePOISlot(free, true)
		free = rest
		w.placeLegacySectorPOI(rng, id, slot, siteCount)
		siteCount++
	}
	for _, id := range falloutIDs {
		slot, rest := takePOISlot(free, false)
		free = rest
		w.placeFalloutSectorPOI(rng, id, slot, siteCount, sec.Chapter)
		siteCount++
	}
}

func buildSectorPOIDeck(rng *rand.Rand, sec sectorDef) []string {
	target := 8 + rng.IntN(3)
	seen := map[string]bool{}
	deck := make([]string, 0, target)
	for _, id := range sec.POIs {
		if !seen[id] && (isLegacyStation(id) || falloutPOICatalog[id].ID != "") {
			seen[id] = true
			deck = append(deck, id)
		}
	}
	extras := slices.Clone(fallbackFalloutOrder)
	rng.Shuffle(len(extras), func(i, j int) { extras[i], extras[j] = extras[j], extras[i] })
	for _, id := range extras {
		if len(deck) >= target {
			break
		}
		if !seen[id] {
			seen[id] = true
			deck = append(deck, id)
		}
	}
	return deck
}

func splitPOIDeck(deck []string) (legacyIDs, falloutIDs []string) {
	for _, id := range deck {
		if id == "mining_camp" {
			legacyIDs = append([]string{id}, legacyIDs...)
		} else if isLegacyStation(id) {
			legacyIDs = append(legacyIDs, id)
		} else {
			falloutIDs = append(falloutIDs, id)
		}
	}
	return legacyIDs, falloutIDs
}

func takePOISlot(slots []poiSlot, needNonCorridor bool) (poiSlot, []poiSlot) {
	for i, s := range slots {
		if !needNonCorridor || s.allowPit {
			return s, append(slots[:i], slots[i+1:]...)
		}
	}
	return slots[0], slots[1:]
}

func (w *World) placeLegacySectorPOI(rng *rand.Rand, id string, slot poiSlot, bitIdx int) {
	def, ok := legacyLandmarkDef(id)
	if !ok {
		return
	}
	w.clearBox(slot.x-30, slot.x+38, roadY-32, roadY-1)
	w.platform(slot.x-30, slot.x+38, roadY, 44)
	site := landmark{Point: w.buildLandmark(id, slot.x), landmarkDef: def, Bit: 1 << bitIdx}
	w.installStation(&site)
	w.Chart[slot.zone].Sites = append(w.Chart[slot.zone].Sites, site)
	if id == "machine_depot" || id == "research_bunker" || rng.IntN(2) == 0 {
		w.landmarkSupply(site, rng)
	}
}

func (w *World) placeFalloutSectorPOI(rng *rand.Rand, id string, slot poiSlot, bitIdx, chapter int) {
	spec := falloutPOICatalog[id]
	tier := fortTierForPOI(rng, id, chapter, slot.onCorridor)
	fac := biomeFaction(w.biomeAt(slot.x), slot.zone, w.Seed)
	fort := w.buildFort(rng, slot.x, roadY, tier, fac, slot.onCorridor)
	fort.ID = len(w.Sites) + 1
	w.Sites = append(w.Sites, fort)
	panel := Point{float64(slot.x) + .5, float64(roadY) - 1.5}
	def := landmarkDef{ID: spec.ID, Name: spec.Name, Action: spec.Action, Hint: spec.Hint}
	site := landmark{Point: panel, landmarkDef: def, Panel: panel, Bit: 1 << bitIdx}
	w.Chart[slot.zone].Sites = append(w.Chart[slot.zone].Sites, site)
	if rng.IntN(100) < 45 {
		gear := w.rotation[rng.IntN(commonRotation)]
		if w.Tier >= mines && rng.IntN(3) == 0 {
			gear = w.rotation[commonRotation+rng.IntN(rareRotation)]
		}
		w.Caches = append(w.Caches, Cache{Point: panel, Gear: gear, Amber: spec.Amber})
	}
	if rng.IntN(100) < 40 {
		w.Ore = append(w.Ore, Point{float64(slot.x + 8), float64(roadY - 1)})
	}
	w.Torches = append(w.Torches, Point{float64(slot.x - 4), float64(roadY - 5)})
}
