// Environmental elemental canisters and vents placed deterministically in Real worlds.
package main

const (
	hazardEdgeMargin   = 4
	hazardMinSpacing   = 3.0
	hazardHitRadius    = 1.7
	hazardFuelHalfSpan = 5
	hazardSnapDepth    = 10
)

func (w *World) realHazards() {
	if w.matterField == nil {
		return
	}
	if w.Compact {
		w.realVaultHazards()
		return
	}
	w.realBaseHazards()
	w.realLandmarkHazards()
	if w.Tier >= mines {
		w.realGalleryHazards()
	}
}

func (w *World) realVaultHazards() {
	y := 95 - 1
	w.placeHazard(140, y, water)
	w.placeHazard(162, y, frost)
	w.placeHazard(198, y, flame)
	w.placeHazard(220, y, gust)
}

func (w *World) realBaseHazards() {
	for _, s := range w.Sites {
		if !s.Base {
			continue
		}
		idx := int(s.X) / district
		x, y := int(s.X), int(s.Y)-2
		if idx%2 == 0 {
			w.placeHazard(x-18, y, water)
			w.placeHazard(x+18, y, frost)
		} else {
			w.placeHazard(x-18, y, flame)
			w.placeHazard(x+18, y, gust)
		}
	}
}

func (w *World) realLandmarkHazards() {
	for _, area := range w.Chart {
		for _, s := range area.Sites {
			switch s.ID {
			case "machine_depot":
				w.placeHazard(int(s.X)-10, roadY-2, flame)
			case "mining_camp":
				w.placeHazard(int(s.X)-10, roadY-2, water)
			}
		}
	}
}

func (w *World) realGalleryHazards() {
	for _, l := range w.layers {
		y := l.Floor - 2
		switch l.Hazard {
		case water:
			w.placeHazard(l.Pool-l.Span/2-3, y, frost)
		case lava:
			w.placeHazard(l.Pool-l.Span/2-3, y, water)
			w.placeHazard(l.Pool+l.Span/2+3, y, gust)
		}
	}
}

// snapFloor finds the open dry air cell resting directly atop solid terrain at or below (x, y).
func (w World) snapFloor(x, y int) (int, bool) {
	if x < hazardEdgeMargin || x >= w.W-hazardEdgeMargin || y < hazardEdgeMargin || y >= w.H-hazardEdgeMargin {
		return 0, false
	}
	if w.Rows[y][x] != '.' {
		return 0, false
	}
	limit := min(w.H-hazardEdgeMargin-1, y+hazardSnapDepth)
	for row := y; row <= limit; row++ {
		if w.Rows[row][x] != '.' {
			return 0, false
		}
		if w.Rows[row+1][x] != '.' {
			if w.substance(cell{x, row}) != 0 {
				return 0, false
			}
			return row, true
		}
	}
	return 0, false
}

func (w *World) placeHazard(x, y, kind int) {
	if w.matterField == nil {
		return
	}
	fy, ok := w.snapFloor(x, y)
	if !ok {
		return
	}
	pt := Point{float64(x) + .5, float64(fy) + .5}
	if w.quietRoad(pt) {
		return
	}
	for _, e := range w.emitters {
		if e.distance(pt) < hazardMinSpacing {
			return
		}
	}
	w.emitters = append(w.emitters, emitter{Point: pt, Kind: kind})
	if kind == flame {
		w.placeFuelStrip(x, fy)
	}
}

func (w *World) placeFuelStrip(x, y int) {
	for col := x - hazardFuelHalfSpan; col <= x+hazardFuelHalfSpan; col++ {
		if col <= 1 || col >= w.W-2 {
			continue
		}
		cx := float64(col) + .5
		if !w.solid(cx, float64(y)+.5) && w.solid(cx, float64(y+1)+.5) && w.substance(cell{col, y}) == 0 {
			w.fuel[cell{col, y}] = true
		}
	}
}

func (r *Raid) emitterAt(at Point) bool {
	if r.matterField == nil {
		return false
	}
	for _, e := range r.emitters {
		if e.Wait == 0 && e.distance(at) < hazardHitRadius {
			return true
		}
	}
	return false
}

func hazardElementDamage(p *Pilot, kind string, dmg int) int {
	return hookArmorLiningResist(p, kind, dmg)
}
