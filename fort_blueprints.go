// 4-tier compositional dwellings and fortified faction bases with varied silhouettes, wings, and breach points.
package main

import "math/rand/v2"

type Site struct {
	Point
	Base         bool
	ID           int     `json:",omitempty"`
	Span         int     `json:",omitempty"`
	Height       int     `json:",omitempty"`
	Threshold    int     `json:",omitempty"`
	Tier         uint8   `json:",omitempty"`
	Style        uint8   `json:",omitempty"`
	Faction      uint8   `json:",omitempty"`
	Alarm        int     `json:",omitempty"`
	Contested    bool    `json:",omitempty"`
	AlarmPos     Point   `json:",omitempty"`
	BreachPts    []Point `json:",omitempty"`
	captureTick  int
	captureFac   uint8
	turretsDown  bool
	hadDefenders bool
}

func (s Site) effSpan() int {
	if s.Span > 0 {
		return s.Span
	}
	if s.Base {
		return 26
	}
	return 15
}

func (s Site) effHeight() int {
	if s.Height > 0 {
		return s.Height
	}
	if s.Base {
		return 20
	}
	return 12
}

func (s Site) effThreshold() int {
	if s.Threshold > 0 {
		return s.Threshold
	}
	if s.Base {
		return 9
	}
	return 5
}

func fortDimensions(rng *rand.Rand, tier uint8) (span, h, threshold int) {
	switch tier {
	case 1:
		return 8 + rng.IntN(5), 10 + rng.IntN(5), 5
	case 2:
		return 13 + rng.IntN(6), 16 + rng.IntN(9), 7
	case 3:
		return 19 + rng.IntN(7), 22 + rng.IntN(9), 10
	default:
		return 27 + rng.IntN(10), 28 + rng.IntN(11), 14
	}
}

func (w *World) buildFort(rng *rand.Rand, x, y int, tier, faction uint8, onCorridor bool) Site {
	span, h, threshold := fortDimensions(rng, tier)
	maxSpan := min(x-12, w.W-12-x)
	if span > maxSpan {
		span = max(8, maxSpan)
	}
	if y-h-8 < 8 {
		h = max(10, y-16)
	}
	style := uint8(rng.IntN(4))
	w.clearBox(x-span-2, x+span+2, y-h-8, y-1)
	w.platform(x-span-3, x+span+3, y, 44)
	doorH := 7
	if !onCorridor && tier >= 3 {
		doorH = 6
	}
	w.beam(x-span-1, x+span+1, y)
	w.beam(x-span-1, x+span+1, y-h)
	w.strut(x-span, y-h, y-doorH)
	w.strut(x+span, y-h, y-doorH)
	w.decorateFortInterior(rng, x, y, span, h, tier, style)
	w.anchors[cell{x, min(w.H-4, y+6)}] = true
	site := Site{
		Point:     Point{float64(x), float64(y)},
		Base:      tier >= 3,
		Span:      span,
		Height:    h,
		Threshold: threshold,
		Tier:      tier,
		Style:     style,
		Faction:   faction,
	}
	if tier >= 3 {
		site.AlarmPos = Point{float64(x - span + 3), float64(y - h - 2)}
		site.BreachPts = []Point{
			{float64(x - span), float64(y - h/2 - 2)},
			{float64(x), float64(y - h)},
		}
		if tier >= 4 {
			site.BreachPts = append(site.BreachPts, Point{float64(x + span), float64(y - h/2 - 2)})
		}
	}
	return site
}

func (w *World) decorateFortInterior(rng *rand.Rand, x, y, span, h int, tier, style uint8) {
	if tier >= 2 {
		deckY := y - 15
		if h <= 16 {
			deckY = y - h/2
		}
		w.beam(x-span+5, x+span-5, deckY)
	}
	if tier >= 3 {
		vaultY := y - h + 6
		if vaultY < y-16 {
			w.beam(x-span/2, x+span/2, vaultY)
		}
		side := 1
		if rng.IntN(2) == 0 {
			side = -1
		}
		wx := x + side*(span-4)
		w.beam(wx-4, wx+4, y-h-4)
		w.strut(wx-3, y-h-4, y-h)
		w.strut(wx+3, y-h-4, y-h)
	}
	w.buildFortRoofCrown(x, y-h, span, style)
}

func (w *World) buildFortRoofCrown(x, roofY, span int, style uint8) {
	if roofY < 10 {
		return
	}
	switch style {
	case 1: // Sloped pitched ridge
		w.beam(x-span+4, x+span-4, roofY-2)
		w.beam(x-span/2, x+span/2, roofY-4)
	case 2: // Crenellated battlements
		for bx := x - span; bx <= x+span-2; bx += 4 {
			w.beam(bx, bx+1, roofY-1)
			w.beam(bx, bx+1, roofY-2)
		}
	case 3: // Watchtower spire
		w.strut(x-3, roofY-6, roofY)
		w.strut(x+3, roofY-6, roofY)
		w.beam(x-5, x+5, roofY-6)
	}
}

func fortTierForPOI(rng *rand.Rand, id string, chapter int, onCorridor bool) uint8 {
	if chapter <= 1 {
		switch id {
		case "ranger_tower", "radar_array", "signal_bunker", "sunken_armory":
			return 2
		default:
			if rng.IntN(3) == 0 {
				return 2
			}
			return 1
		}
	}
	if chapter == 2 {
		switch id {
		case "signal_bunker", "sunken_armory", "fuel_depot", "pumping_station", "radar_array", "viaduct_fortress":
			if !onCorridor {
				return 3
			}
			return 2
		default:
			return 2
		}
	}
	switch id {
	case "viaduct_fortress", "smelter_ruins", "geothermal_plant":
		if !onCorridor {
			return 4
		}
		return 3
	case "signal_bunker", "sunken_armory", "mycology_lab", "fuel_depot", "radar_array":
		return 3
	default:
		if rng.IntN(2) == 0 {
			return 3
		}
		return 2
	}
}

func (w *World) buildBaseFort(x, y int, rng *rand.Rand) {
	if !w.Real && !w.Compact {
		fac := biomeFaction(w.biomeAt(x), x/district, w.Seed)
		site := w.buildFort(rng, x, y+4, 3+uint8(rng.IntN(2)), fac, false)
		site.Base = true
		site.ID = len(w.Sites) + 1
		w.Sites = append(w.Sites, site)
		return
	}
	w.build(x, y+4, true)
}

func (w *World) spawnFortTurrets(sec sectorDef) {
	if sec.Chapter < 2 {
		return
	}
	for _, s := range w.Sites {
		if s.Tier < 3 || s.Faction < factionSyndicate || w.quietRoad(s.Point) || w.nearSpawn(s.Point) {
			continue
		}
		offsets := []float64{-float64(s.Span) + 6}
		if s.Tier >= 4 {
			offsets = append(offsets, float64(s.Span)-6)
		}
		for _, dx := range offsets {
			w.placeFortTurret(s, s.X+dx)
		}
	}
}

func (w *World) placeFortTurret(s Site, tx float64) {
	candidates := []Point{
		{tx, s.Y - float64(s.Height) - 1},
		{tx, s.Y - float64(s.Height) - 5},
		{tx, s.Y - float64(s.Height/2) - 1},
		{s.X, s.Y - float64(s.Height) - 1},
	}
	for _, pt := range candidates {
		spot, ok := w.groundSpot(pt.X, pt.Y-2)
		if !ok {
			spot = pt
		}
		budget := fortifiedSiteBudget
		if d := w.spawnLiveBudgeted(spot, "turret", "base", &budget); d != nil {
			d.Faction = s.Faction
			d.homeSiteID = s.ID
			d.roamCenter = spot
			return
		}
	}
}
