// Recheck the guaranteed starting routes once a second. Losing all of
// them opens a shared emergency exit even if a harder detour might exist.
package main

import (
	"math"
	"slices"
)

func (r *Raid) checkRecovery() {
	for i, g := range r.exits {
		if g.Kind == recoveryExit {
			if !r.safePad(g.Point) {
				r.relocate(&r.exits[i])
			}
			return
		}
	}
	if r.surgeBlocksRecovery() {
		return
	}
	for _, g := range r.Gates {
		if r.standardRoute(g) {
			return
		}
	}
	g := newGate(0, 0, 3*len(r.Chart)+1)
	g.Kind = recoveryExit
	if r.relocate(&g) {
		r.exits = append(r.exits, g)
	}
}

func (w World) standardRoute(g Gate) bool {
	if g.Sealed || w.wet(g.Point) || w.solid(g.X, g.Y) || g.ID <= 0 || g.ID > len(w.Starts) {
		return false
	}
	w.Real = true
	p := Pilot{Point: w.Starts[g.ID-1], HP: 100}
	if w.solid(p.X, p.Y) {
		return false
	}
	p.input = Input{Boost: true, Right: g.X > p.X, Left: g.X < p.X}
	for range routeTicks {
		if p.distance(g.Point) < exitRadius {
			return true
		}
		before := p.Point
		p.move(w)
		if w.wet(p.Point) || p.HP < 100 || before == p.Point || math.Abs(p.Y-g.Y) > shortReach {
			return false
		}
	}
	return false
}

func (w World) safePad(at Point) bool {
	for dx := -1; dx <= 1; dx++ {
		x := at.X + float64(dx)
		if w.wet(Point{x, at.Y}) || !w.solid(x, at.Y+bodyHeight) {
			return false
		}
		for dy := -2; dy <= 1; dy++ {
			if w.solid(x, at.Y+float64(dy)) {
				return false
			}
		}
	}
	return true
}

// Anchor in a live pilot's clear reach first, then on a surviving spawn
// platform. If the floor is completely gone the beacon can hover in open air.
func (r *Raid) relocate(g *Gate) bool {
	var ids []string
	for id, p := range r.Players {
		if p.Status == "live" && p.HP > 0 && !r.solid(p.X, p.Y) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		if at, ok := r.nearbyPad(r.Players[id].Point); ok {
			g.Point = at
			return true
		}
	}
	for _, s := range r.Starts {
		at := Point{s.X, s.Y + 4 - bodyHeight}
		if r.safePad(at) {
			g.Point = at
			return true
		}
	}
	if len(ids) > 0 {
		g.Point = r.Players[ids[0]].Point
		return true
	}
	return false
}

func (r *Raid) nearbyPad(from Point) (Point, bool) {
	for dy := -3; dy <= 4; dy++ {
		for dx := -6; dx <= 6; dx++ {
			at := Point{math.Floor(from.X) + float64(dx) + .5, math.Floor(from.Y) + float64(dy) + .5}
			if r.safePad(at) && r.clearLine(from, at) {
				return at, true
			}
		}
	}
	return Point{}, false
}
