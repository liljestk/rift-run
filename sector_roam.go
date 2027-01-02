// Real Sector roaming squads, migrating drifter flocks, and underground fauna spawners.
package main

import "math/rand/v2"

func (w *World) spawnSectorRoamers(rng *rand.Rand, sec sectorDef) {
	squadBase := 100
	w.spawnSectorDrifterFlocks(rng, &squadBase)
	w.spawnSectorSurfacePatrols(rng, sec, &squadBase)
	w.spawnSectorCaveRoamers(rng, sec, &squadBase)
}

func (w *World) spawnSectorDrifterFlocks(rng *rand.Rand, squadID *int) {
	spots := []int{680, 2080, 3480}
	rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })
	for i := range 2 {
		*squadID++
		cx := float64(spots[i] + rng.IntN(160) - 80)
		cy := float64(roadY - 14 - rng.IntN(8))
		count := 2 + rng.IntN(2)
		for k := range count {
			pt := Point{cx + float64(k)*6, cy - float64(k%2)*3}
			if w.solid(pt.X, pt.Y) || w.nearSpawn(pt) {
				continue
			}
			role := roleSolo
			if k == 0 {
				role = roleLeader
			}
			if d := w.spawnLiveBudgeted(pt, "drifter", "ambient", nil); d != nil {
				d.Faction = factionNeutral
				d.squadID = *squadID
				d.roamCenter = pt
				d.roamRadius = 145
				applyEnemyVariety(w, d, w.Seed+uint64(k*13), role)
			}
		}
	}
}

func (w *World) spawnSectorSurfacePatrols(rng *rand.Rand, sec sectorDef, squadID *int) {
	spans := []int{620, 920, 1940, 2240, 3420, 3680}
	rng.Shuffle(len(spans), func(i, j int) { spans[i], spans[j] = spans[j], spans[i] })
	patrolCount := 3
	if sec.Chapter == 2 {
		patrolCount = 4
	} else if sec.Chapter >= 3 {
		patrolCount = 5
	}
	for i := 0; i < min(patrolCount, len(spans)); i++ {
		*squadID++
		bx := float64(spans[i] + rng.IntN(80) - 40)
		spot, ok := w.groundSpot(bx, float64(roadY-6))
		if !ok || w.quietRoad(spot) || w.nearSpawn(spot) {
			continue
		}
		biome := w.biomeAt(int(spot.X))
		fac := biomeFaction(biome, int(spot.X)/district, w.Seed+uint64(i))
		w.spawnPatrolGroup(rng, sec, spot, biome, fac, *squadID)
	}
}

func (w *World) spawnPatrolGroup(rng *rand.Rand, sec sectorDef, spot Point, biome string, fac uint8, squadID int) {
	size := 2
	if sec.Chapter >= 3 && rng.IntN(2) == 0 {
		size = 3
	}
	budget := standardEncounterBudget
	for k := range size {
		aerial := k == size-1 && rng.IntN(2) == 0
		kind := biomeRoamKind(rng, biome, sec.Chapter, aerial)
		pt := Point{spot.X + float64(k*5-4), spot.Y}
		if aerial {
			pt.Y -= 8
		} else if g, ok := w.groundSpot(pt.X, spot.Y-2); ok {
			pt = g
		}
		d := w.spawnLiveBudgeted(pt, kind, "patrol", &budget)
		if d == nil {
			continue
		}
		d.Faction = fac
		d.squadID = squadID
		d.roamCenter = spot
		d.roamRadius = 95 + float64(rng.IntN(45))
		role := roleFlanker
		if k == 0 {
			role = roleLeader
		}
		applyEnemyVariety(w, d, w.Seed+uint64(squadID*7+k), role)
	}
}

func (w *World) spawnSectorCaveRoamers(rng *rand.Rand, sec sectorDef, squadID *int) {
	order := rng.Perm(sectorZones)
	packs := 2
	if sec.Chapter >= 2 {
		packs = 3
	}
	for i := 0; i < min(packs, len(order)); i++ {
		*squadID++
		ox := order[i] * district
		pt, ok := w.scanCaveRoamSpot(ox+120, ox+district-120, stratum2Y+40, stratum3Y+120)
		if !ok {
			continue
		}
		w.spawnSkitterCavePack(rng, pt, *squadID)
	}
	if sec.Chapter >= 2 {
		w.spawnSectorWraiths(rng, sec, order, squadID)
	}
	if sec.Chapter >= 3 {
		w.spawnSectorWyrms(rng, sec)
	}
}

func (w *World) spawnSectorWyrms(rng *rand.Rand, sec sectorDef) {
	count := 1
	if sec.Chapter >= 4 {
		count = 2
	}
	for i := range count {
		for attempt := range 16 {
			x := float64(1050 + i*1900 + rng.IntN(320) + attempt*45)
			y := float64(stratum3Y + 120 + i*220)
			pt := Point{x, y}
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

func (w *World) spawnSkitterCavePack(rng *rand.Rand, pt Point, squadID int) {
	budget := standardEncounterBudget
	count := 3 + rng.IntN(2)
	for k := range count {
		cand := Point{pt.X + float64(k*3-4), pt.Y}
		if g, ok := w.groundSpot(cand.X, pt.Y-1); ok {
			cand = g
		}
		d := w.spawnLiveBudgeted(cand, "skitter", "patrol", &budget)
		if d == nil {
			continue
		}
		d.Faction = factionFauna
		d.squadID = squadID
		d.roamCenter = pt
		d.roamRadius = 75
		role := roleFlanker
		if k == 0 {
			role = roleLeader
		}
		applyEnemyVariety(w, d, w.Seed+uint64(squadID*11+k), role)
	}
}

func (w *World) spawnSectorWraiths(rng *rand.Rand, sec sectorDef, order []int, squadID *int) {
	want := 2
	if sec.Chapter >= 3 {
		want = 3
	}
	placed := 0
	for i := len(order) - 1; i >= 0 && placed < want; i-- {
		ox := order[i] * district
		pt, ok := w.scanCaveRoamSpot(ox+100, ox+district-100, stratum2Y+50, stratum4Y+80)
		if !ok {
			continue
		}
		budget := fortifiedSiteBudget
		d := w.spawnLiveBudgeted(pt, "wraith", "patrol", &budget)
		if d == nil {
			continue
		}
		*squadID++
		d.Faction = factionFauna
		d.Cloak = 90
		d.roamCenter = pt
		d.roamRadius = 90
		applyEnemyVariety(w, d, w.Seed+uint64(*squadID*17), roleSolo)
		placed++
	}
}

func (w *World) scanCaveRoamSpot(minX, maxX, minY, maxY int) (Point, bool) {
	for x := max(20, minX); x < min(w.W-20, maxX); x += 12 {
		for y := max(stratum2Y+20, minY); y < min(w.H-14, maxY); y += 6 {
			pt := Point{float64(x) + 0.5, float64(y)}
			if !w.solid(pt.X, pt.Y) && w.solid(pt.X, pt.Y+1) && !w.wet(pt) && !w.nearSpawn(pt) {
				return pt, true
			}
		}
	}
	return Point{}, false
}
