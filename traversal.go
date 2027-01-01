// Validate a new Frontier before admission. Probes borrow terrain read-only,
// and simulate the slowest movement rules even for Fast layouts.
package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

const (
	layoutRetries = 8
	fallbackSeed  = 44
	routeTicks    = 40 * hz
)

func buildWorld(seed uint64, compact, real bool, districts int) World {
	if compact {
		return generateLayout(seed, true, real, districts)
	}
	return checkedFrontier(seed, real, districts, generateLayout)
}

type layoutBuilder func(uint64, bool, bool, int) World

func checkedFrontier(seed uint64, real bool, districts int, build layoutBuilder) World {
	rng := rand.New(rand.NewPCG(seed, retryStream))
	for range layoutRetries + 1 {
		w := build(seed, false, real, districts)
		if w.validRoutes() {
			return w
		}
		seed = rng.Uint64()
	}
	// Pinned, independently tested at all three room sizes and in both modes.
	return generateLayout(fallbackSeed, false, real, districts)
}

func (w *World) addHandholds() {
	for _, start := range w.Starts {
		if w.hasHandhold(start) {
			continue
		}
		x, y := int(start.X), int(start.Y)-14
		base := float64((x/district)*district + baseX)
		gate := w.escapeFor(start).X
		if w.SectorID != "" {
			w.beam(x-4, x+4, y)
			w.anchors[cell{x, y}] = true
			continue
		}
		if start.X < min(base, gate) && x >= 6 {
			w.strut(x-5, y, int(start.Y)+4)
			w.beam(x-5, x+3, y)
		} else if start.X > max(base, gate) && x+5 < w.W {
			w.strut(x+5, y, int(start.Y)+4)
			w.beam(x-3, x+5, y)
		} else {
			w.beam(x-3, x+3, y)
		}
	}
}

func (w World) hasHandhold(start Point) bool {
	w.Real = true
	p := Pilot{Point: start}
	p.climb(w)
	return p.Anchor != nil && start.distance(*p.Anchor) >= minRope
}

func (w World) validRoutes() bool {
	if len(w.Starts) != maxFrontierPilots || len(w.Gates) != w.gateCount() || !w.validStations() || !w.validExits() {
		return false
	}
	if w.SectorID != "" && !w.validSectorEntryways() {
		return false
	}
	w.Real = true
	minSpacing := 190.0
	if w.SectorID != "" {
		minSpacing = sectorSpawnMinSpacing
	}
	for _, d := range w.Drones {
		if w.nearSpawn(d.Point) {
			return false
		}
	}
	for i, s := range w.Starts {
		if !w.validStart(s) {
			return false
		}
		for _, prior := range w.Starts[:i] {
			if prior.distance(s) < minSpacing {
				return false
			}
		}
	}
	return true
}

func (w World) validStart(s Point) bool {
	i := int(s.X) / district
	if i < 0 || i >= len(w.Chart) || !w.hasHandhold(s) {
		return false
	}
	for dx := -2; dx <= 2; dx++ {
		x := s.X + float64(dx)
		if !w.solid(x, s.Y+4) {
			return false
		}
		for dy := -2; dy < 4; dy++ {
			if w.solid(x, s.Y+float64(dy)) {
				return false
			}
		}
	}
	gate := w.escapeFor(s)
	if !w.validDestination(gate) {
		return false
	}
	if w.SectorID != "" {
		return w.walkTo(s, gate.X, true)
	}
	return w.walkTo(s, gate.X, true) && w.walkTo(s, float64(i*district+baseX), false)
}

// Walk to the district gate with its starter weapon, then test a separate
// sprint to the guarded interior. No combat, jumping or excavation is assumed.
func (w World) walkTo(s Point, x float64, exit bool) bool {
	p := deploy(Input{Real: w.Real}, Profile{})
	p.Point = s
	p.input = Input{Boost: true, Right: s.X < x, Left: s.X > x, Assist: true, Use: exit}
	r := Raid{World: w}
	if exit {
		r.Caches = slices.Clone(w.Caches)
		r.enableRouteLifts()
	}
	for range routeTicks {
		p.move(w)
		if p.HP < 100 || p.Y > roadY+24 || w.wet(p.Point) {
			return false
		}
		if exit && p.Finds == 0 {
			r.equipment(&p)
		}
		if math.Abs(p.X-x) < 3 {
			return !exit || p.Bonus > 0 && r.extracting(&p)
		}
	}
	return false
}
