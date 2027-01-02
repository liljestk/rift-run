// Deterministic zoned enemy and NPC placement: budgeted garrisons, packs, snipers, colossi and drifters.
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
	w.deferred = nil
	if w.Real && !w.Compact {
		for i := range w.Chart {
			w.addEnemy(Point{float64(i*district + exitX + scoutOffset), roadY - 3}, "scout", "approach")
		}
	}
	startTpl := rng.IntN(3)
	baseIdx := 0
	for _, s := range w.Sites {
		if s.Base {
			w.spawnBaseGarrison(s, (startTpl+baseIdx)%3)
			baseIdx++
		}
	}
	w.spawnLootGuards(rng)
	w.spawnFastUndergroundFauna(rng)
	w.spawnWanderers(rng)
	w.tagFrontierEcosystem()
	hookSpawnGuardian(w)
}

func (w *World) spawnFastUndergroundFauna(rng *rand.Rand) {
	if w.Real || w.Compact {
		return
	}
	cavernY := content.Caves.cavernLine()
	for i := 0; i < len(w.Biomes); i += 2 {
		ox := i * district
		pt, ok := w.scanCaveRoamSpot(ox+120, ox+district-120, cavernY+20, w.H-40)
		if !ok {
			continue
		}
		w.spawnSkitterCavePack(rng, pt, 400+i)
		wPt, wok := w.scanCaveRoamSpot(ox+district/2, ox+district-80, cavernY+20, w.H-40)
		if !wok {
			wPt = pt
		}
		budget := fortifiedSiteBudget
		if d := w.spawnLiveBudgeted(wPt, "wraith", "patrol", &budget); d != nil {
			d.Faction = factionFauna
			d.Cloak = 90
			d.roamCenter = wPt
			d.roamRadius = 85
		}
	}
	if w.H >= stratum3Y+120 {
		for attempt := range 12 {
			pt := Point{float64(w.W/2 + rng.IntN(300) - 150 + attempt*30), float64(stratum3Y + 90)}
			if w.wyrmProtectedPoint(pt) {
				continue
			}
			d := spawnDrone(pt, "wyrm")
			d.ID = w.nextDroneID()
			d.zone = "patrol"
			d.Faction = factionFauna
			d.roamCenter = pt
			d.roamRadius = 220
			initWyrmSegments(&d)
			w.Drones = append(w.Drones, d)
			break
		}
	}
}

func (w *World) tagFrontierEcosystem() {
	if w.Compact || (w.Real && w.SectorID == "") {
		return
	}
	for i := range w.Drones {
		d := &w.Drones[i]
		if d.zone == "approach" || isGuardian(d.Kind) || d.Kind == outpostTurretKind {
			continue
		}
		if d.Neutral {
			d.Faction = factionNeutral
			d.roamCenter = d.home
			d.roamRadius = 135
		} else if d.Y >= float64(content.Caves.cavernLine()) {
			d.Faction = factionFauna
			d.roamCenter = d.home
			d.roamRadius = 75
		} else {
			zi := max(0, int(d.X)/district)
			d.Faction = biomeFaction(w.biomeAt(int(d.X)), zi, w.Seed)
			d.roamCenter = d.home
			d.roamRadius = 95
			if d.zone == "base" {
				d.roamRadius = 36
			}
		}
		applyEnemyVariety(w, d, w.Seed+uint64(i*17), roleSolo)
	}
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
	w.trySpawnBudgeted(p, kind, zone, nil)
}

func (w *World) spawnMitePack(rng *rand.Rand, center Point, zone string, budget *int) {
	count := 2 + rng.IntN(2)
	for i := range count {
		off := Point{center.X + float64(i-1)*2.4, center.Y - float64(i%2)*1.5}
		if w.nearSpawn(off) {
			continue
		}
		w.trySpawnBudgeted(off, "mite", zone, budget)
	}
}

func (w *World) spawnBaseGarrison(s Site, template int) {
	before := len(w.Drones)
	budget := fortifiedSiteBudget
	switch template {
	case 0:
		w.spawnGroundUnit(s.X+9, s.Y-2, "colossus", "base", &budget)
		w.spawnGroundUnit(s.X-20, s.Y-2, "turret", "base", &budget)
		w.trySpawnBudgeted(Point{s.X + 5, s.Y - 12}, "repair_drone", "base", &budget)
		w.trySpawnBudgeted(Point{s.X - 12, s.Y - 12}, "scout", "base", &budget)
	case 1:
		w.spawnGroundUnit(s.X+9, s.Y-2, "walker", "base", &budget)
		w.spawnGroundUnit(s.X-6, s.Y-2, "shield_carrier", "base", &budget)
		w.trySpawnBudgeted(Point{s.X + 4, s.Y - 11}, "repair_drone", "base", &budget)
		w.spawnGroundUnit(s.X+20, s.Y-2, "turret", "base", &budget)
		w.spawnRoofSniper(s, &budget)
	default:
		w.trySpawnBudgeted(Point{s.X - 12, s.Y - 12}, "striker", "base", &budget)
		w.trySpawnBudgeted(Point{s.X + 12, s.Y - 11}, "sentry", "base", &budget)
		w.spawnGroundUnit(s.X-6, s.Y-2, "shield_carrier", "base", &budget)
		w.spawnRoofSniper(s, &budget)
		w.spawnGroundUnit(s.X+9, s.Y-2, "leaper", "base", &budget)
	}
	if s.ID > 0 {
		for i := before; i < len(w.Drones); i++ {
			w.Drones[i].homeSiteID = s.ID
			w.Drones[i].Faction = s.Faction
		}
	}
}

func (w *World) spawnGroundUnit(x, y float64, kind, zone string, budget *int) {
	if spot, ok := w.groundSpot(x, y); ok {
		w.trySpawnBudgeted(spot, kind, zone, budget)
	}
}

func (w *World) spawnRoofSniper(s Site, budget *int) {
	if spot, ok := w.groundSpot(s.X-14, s.Y-21); ok {
		w.trySpawnBudgeted(spot, "sniper", "base", budget)
	} else if spot, ok := w.groundSpot(s.X+15, s.Y-21); ok {
		w.trySpawnBudgeted(spot, "sniper", "base", budget)
	}
}

func (w *World) spawnLootGuards(rng *rand.Rand) {
	for _, pass := range []bool{true, false} {
		for _, c := range w.Caches {
			if c.gallery != pass || w.nearSpawn(c.Point) {
				continue
			}
			if w.solid(c.X, c.Y) {
				if !w.nearDrone(c.Point, 24) {
					budget := standardEncounterBudget
					w.trySpawnBudgeted(Point{c.X + float64(rng.IntN(9)-4), c.Y + 3}, "digger", "buried", &budget)
				}
				continue
			}
			if w.nearDrone(c.Point, lootClusterRadius) {
				continue
			}
			w.spawnCacheSquad(rng, c.Point)
		}
	}
}

func (w *World) spawnCacheSquad(rng *rand.Rand, at Point) {
	budget := standardEncounterBudget
	if spot, ok := w.groundSpot(at.X-4, at.Y-1); ok {
		roll := rng.IntN(4)
		kind := "walker"
		if roll == 0 {
			kind = "leaper"
		} else if roll == 1 {
			kind = "sniper"
		}
		w.trySpawnBudgeted(spot, kind, "loot", &budget)
	}
	if rng.IntN(3) == 0 {
		if spot, ok := w.groundSpot(at.X+5, at.Y-1); ok {
			if w.trySpawnBudgeted(spot, "turret", "loot", &budget) {
				return
			}
		}
	}
	if rng.IntN(4) == 0 {
		w.spawnMitePack(rng, Point{at.X + 3, at.Y - 7}, "loot", &budget)
		return
	}
	flyer := "scout"
	if rng.IntN(3) == 0 && budget >= enemyBudgetCost("striker", false) {
		flyer = "striker"
	} else if rng.IntN(2) == 0 && budget >= enemyBudgetCost("sentry", false) {
		flyer = "sentry"
	}
	w.trySpawnBudgeted(Point{at.X + 3, at.Y - 9}, flyer, "loot", &budget)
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
	budget := standardEncounterBudget
	if spot, ok := w.groundSpot(pt.X, pt.Y); ok && rng.IntN(2) == 0 {
		roll := rng.IntN(5)
		kind := "walker"
		if roll == 0 || roll == 1 {
			kind = "leaper"
		} else if roll == 2 {
			kind = "sniper"
		}
		w.trySpawnBudgeted(spot, kind, "wander", &budget)
		return
	}
	if w.solid(pt.X, pt.Y) && rng.IntN(3) == 0 {
		w.trySpawnBudgeted(pt, "digger", "wander", &budget)
		return
	}
	if !w.solid(pt.X, pt.Y) {
		roll := rng.IntN(4)
		if roll == 0 {
			w.trySpawnBudgeted(pt, "drifter", "ambient", nil)
		} else if roll == 1 {
			w.spawnMitePack(rng, pt, "wander", &budget)
		} else {
			w.trySpawnBudgeted(pt, "scout", "wander", &budget)
		}
	}
}
