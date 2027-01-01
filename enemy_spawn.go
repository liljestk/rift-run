// Deterministic zoned enemy and NPC placement: quiet expanses, packs, snipers, colossi and drifters.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	spawnSafeRadius   = 46.0
	wanderMinSpacing  = 74.0
	lootClusterRadius = 32.0
)

func (w *World) populateEnemies(rng *rand.Rand) {
	w.Drones = nil
	for _, s := range w.Sites {
		if s.Base {
			w.spawnBaseGarrison(rng, s)
		}
	}
	w.spawnLootGuards(rng)
	w.spawnWanderers(rng)
	if w.Real && !w.Compact {
		for i := range w.Chart {
			w.addEnemy(Point{float64(i*district + exitX + scoutOffset), roadY - 3}, "scout", "approach")
		}
	}
	hookSpawnGuardian(w)
}

func (w *World) nearSpawn(p Point) bool {
	for _, s := range w.Starts {
		if p.distance(s) < spawnSafeRadius {
			return true
		}
	}
	return false
}

func (w *World) nearDrone(p Point, radius float64) bool {
	for _, d := range w.Drones {
		if d.distance(p) < radius {
			return true
		}
	}
	return false
}

func (w *World) groundSpot(cx, cy float64) (Point, bool) {
	for dy := -5; dy <= 10; dy++ {
		y := math.Floor(cy) + float64(dy)
		if !w.solid(cx, y) && w.solid(cx, y+1) {
			return Point{cx, y + .2}, true
		}
	}
	return Point{}, false
}

func (w *World) addEnemy(p Point, kind, zone string) {
	if zone != "approach" && w.quietRoad(p) {
		return
	}
	if p.X < 4 || p.X >= float64(w.W-4) || p.Y < 4 || p.Y >= float64(w.H-4) {
		return
	}
	if kind != "digger" && w.solid(p.X, p.Y) {
		return
	}
	d := spawnDrone(p, kind)
	if !w.placeEnemy(&d) || (!w.Compact && w.nearSpawn(d.Point)) {
		return
	}
	d.ID = len(w.Drones) + 1
	d.zone = zone
	w.Drones = append(w.Drones, d)
}

func (w *World) spawnMitePack(rng *rand.Rand, center Point, zone string) {
	count := 2 + rng.IntN(2)
	for i := range count {
		off := Point{center.X + float64(i-1)*2.4, center.Y - float64(i%2)*1.5}
		if w.nearSpawn(off) {
			continue
		}
		w.addEnemy(off, "mite", zone)
	}
}

func (w *World) spawnBaseGarrison(rng *rand.Rand, s Site) {
	for _, dx := range []float64{-20, 20} {
		if spot, ok := w.groundSpot(s.X+dx, s.Y-2); ok {
			w.addEnemy(spot, "turret", "base")
		}
	}
	w.addEnemy(Point{s.X - 12, s.Y - 12}, "striker", "base")
	w.addEnemy(Point{s.X + 12, s.Y - 11}, "sentry", "base")
	if spot, ok := w.groundSpot(s.X-6, s.Y-2); ok {
		w.addEnemy(spot, "walker", "base")
	}
	if spot, ok := w.groundSpot(s.X+9, s.Y-2); ok {
		kind := "leaper"
		if rng.IntN(2) == 0 {
			kind = "colossus"
		}
		w.addEnemy(spot, kind, "base")
	}
	if spot, ok := w.groundSpot(s.X-14, s.Y-21); ok {
		w.addEnemy(spot, "sniper", "base")
	} else if spot, ok := w.groundSpot(s.X+15, s.Y-21); ok {
		w.addEnemy(spot, "sniper", "base")
	}
}

func (w *World) spawnLootGuards(rng *rand.Rand) {
	for _, c := range w.Caches {
		if w.nearSpawn(c.Point) {
			continue
		}
		if w.solid(c.X, c.Y) {
			if !w.nearDrone(c.Point, 24) {
				w.addEnemy(Point{c.X + float64(rng.IntN(9)-4), c.Y + 3}, "digger", "buried")
			}
			continue
		}
		if w.nearDrone(c.Point, lootClusterRadius) {
			continue
		}
		w.spawnCacheSquad(rng, c.Point)
	}
}

func (w *World) spawnCacheSquad(rng *rand.Rand, at Point) {
	if spot, ok := w.groundSpot(at.X-4, at.Y-1); ok {
		roll := rng.IntN(4)
		kind := "walker"
		if roll == 0 {
			kind = "leaper"
		} else if roll == 1 {
			kind = "sniper"
		}
		w.addEnemy(spot, kind, "loot")
	}
	if rng.IntN(3) == 0 {
		if spot, ok := w.groundSpot(at.X+5, at.Y-1); ok {
			w.addEnemy(spot, "turret", "loot")
			return
		}
	}
	if rng.IntN(4) == 0 {
		w.spawnMitePack(rng, Point{at.X + 3, at.Y - 7}, "loot")
		return
	}
	flyer := "scout"
	if rng.IntN(3) == 0 {
		flyer = "striker"
	}
	w.addEnemy(Point{at.X + 3, at.Y - 9}, flyer, "loot")
}

func (w *World) spawnWanderers(rng *rand.Rand) {
	stepX := 62
	if w.Compact {
		stepX = 46
	}
	for x := 36; x < w.W-36; x += stepX {
		for y := 34; y < w.H-38; y += 52 {
			if rng.IntN(5) != 0 {
				continue
			}
			pt := Point{float64(x + rng.IntN(24) - 12), float64(y + rng.IntN(18) - 9)}
			if w.nearSpawn(pt) || w.nearDrone(pt, wanderMinSpacing) {
				continue
			}
			w.spawnLoneWanderer(rng, pt)
		}
	}
}

func (w *World) spawnLoneWanderer(rng *rand.Rand, pt Point) {
	if spot, ok := w.groundSpot(pt.X, pt.Y); ok && rng.IntN(2) == 0 {
		roll := rng.IntN(5)
		kind := "walker"
		if roll == 0 || roll == 1 {
			kind = "leaper"
		} else if roll == 2 {
			kind = "sniper"
		}
		w.addEnemy(spot, kind, "wander")
		return
	}
	if w.solid(pt.X, pt.Y) && rng.IntN(3) == 0 {
		w.addEnemy(pt, "digger", "wander")
		return
	}
	if !w.solid(pt.X, pt.Y) {
		roll := rng.IntN(4)
		if roll == 0 {
			w.addEnemy(pt, "drifter", "ambient")
		} else if roll == 1 {
			w.spawnMitePack(rng, pt, "wander")
		} else {
			w.addEnemy(pt, "scout", "wander")
		}
	}
}
