// Four-stratum underground generation and sparse Sector enemy placement.
package main

import (
	"math/rand/v2"
	"slices"
)

func (w *World) buildSectorUnderground(rng *rand.Rand, sec sectorDef) {
	keep := w.buildExploreKeep()
	st := exploreState{rng: rng, keep: keep, budget: sectorSurfaceFluidCap, hasLava: sec.HasMagma}
	w.carveSectorStratum2(&st)
	st.budget = sectorCoreFluidCap
	w.carveSectorStratum3(&st)
	st.budget = sectorCoreFluidCap
	w.carveSectorStratum4(&st, sec)
	for _, e := range w.Entryways {
		w.carveTunnel(keep, e.BottomX, e.BottomY, e.BottomX+40, min(720, e.BottomY+45), 4)
	}
	w.Torches = slices.DeleteFunc(w.Torches, func(pt Point) bool { return w.solid(pt.X, pt.Y) })
}

func pickZones(rng *rand.Rand, count int) [sectorZones]bool {
	var picked [sectorZones]bool
	order := rng.Perm(sectorZones)
	for i := 0; i < min(count, sectorZones); i++ {
		picked[order[i]] = true
	}
	return picked
}

func (w *World) carveSectorStratum2(st *exploreState) {
	withCache := pickZones(st.rng, 3)
	for zi := range sectorZones {
		ox := zi * district
		for t := range 3 {
			x0 := ox + 80 + st.rng.IntN(district-160)
			y0 := stratum2Y + 45 + st.rng.IntN(160)
			x1 := min(w.W-40, x0+90+st.rng.IntN(110))
			y1 := stratum2Y + 55 + st.rng.IntN(155)
			w.carveTunnel(st.keep, x0, y0, x1, y1, 3)
			if t == 0 || (t == 1 && st.rng.IntN(2) == 0) {
				w.placeDeepOre((x0+x1)/2, y0+8)
			}
		}
		cx, cy := ox+220+st.rng.IntN(200), stratum2Y+100+st.rng.IntN(90)
		w.carveSafeEllipse(st.keep, cx, cy, 18, 8)
		w.spendBasin(st, cx, cy+4, 16, 4, water)
		w.Torches = append(w.Torches, Point{float64(cx) + .5, float64(cy-1) + .5})
		if withCache[zi] {
			w.Caches = append(w.Caches, Cache{
				Point: Point{float64(cx+10) + .5, float64(cy+2) + .5},
				Gear:  -1,
				Amber: 2,
				Parts: w.coreParts(),
			})
		}
	}
}

func (w *World) carveSectorStratum3(st *exploreState) {
	withCache := pickZones(st.rng, 4)
	for zi := range sectorZones {
		ox := zi * district
		hx, hy := ox+280+st.rng.IntN(120), stratum3Y+100+st.rng.IntN(110)
		w.carveVaultedHall(st, hx, hy, 32, 13)
		w.carveSubterraneanLake(st, hx, hy+9, withCache[zi])
		if zi+1 < sectorZones {
			w.carveTunnel(st.keep, hx+28, hy, ox+district+260, stratum3Y+110, 4)
		}
	}
	w.placeSectorDeepLift(st, 1460, 690, deepLiftBaseID)
	w.placeSectorDeepLift(st, 3060, 720, deepLiftBaseID+1)
}

func (w *World) placeSectorDeepLift(st *exploreState, lx, floorY, id int) {
	w.clearBox(lx-12, lx+12, floorY-11, floorY-1)
	w.beam(lx-12, lx+12, floorY)
	w.beam(lx-12, lx+12, floorY-12)
	w.fillRockBox(lx-12, floorY+1, lx+12, floorY+3)
	w.anchors[cell{lx, floorY + 2}] = true
	w.Torches = append(w.Torches,
		Point{float64(lx-7) + .5, float64(floorY-5) + .5},
		Point{float64(lx+7) + .5, float64(floorY-5) + .5})
	w.carveTunnel(st.keep, lx-12, floorY-4, lx-140, floorY-10, 4)
	w.carveTunnel(st.keep, lx+12, floorY-4, lx+140, floorY-10, 4)
	lift := newGate(float64(lx)+.5, float64(floorY)-bodyHeight, id)
	lift.Kind, lift.Wait = emergencyLift, inactive
	w.exits = append(w.exits, lift)
}

func (w *World) carveSectorStratum4(st *exploreState, sec sectorDef) {
	fluid := water
	if sec.HasMagma {
		fluid = lava
	}
	withBuried := pickZones(st.rng, 4)
	for zi := range sectorZones {
		ox := zi * district
		cx, cy := ox+240+st.rng.IntN(160), stratum4Y+120+st.rng.IntN(90)
		w.carveSafeEllipse(st.keep, cx, cy, 32, 14)
		w.carveCoreLake(st, cx, cy+9, fluid)
		if withBuried[zi] {
			w.placeBuriedMineralCache(cx-34, cy+2)
		}
		if zi == 1 || zi == 3 || zi == 5 {
			w.placeVaultAlloyChamber(st, ox+480, stratum4Y+170)
		}
	}
}

func (w *World) placeVaultAlloyChamber(st *exploreState, cx, floorY int) {
	x0, x1, y0, y1 := cx-10, cx+10, floorY-10, floorY
	if x0 < 12 || x1 >= w.W-12 || y1 >= w.H-10 {
		return
	}
	w.clearBox(x0+1, x1-1, y0+1, y1-1)
	for x := x0; x <= x1; x++ {
		w.Rows[y0][x] = vaultAlloy
		w.Rows[y1][x] = vaultAlloy
	}
	for y := y0; y <= y1; y++ {
		w.Rows[y][x0] = vaultAlloy
		w.Rows[y][x1] = vaultAlloy
	}
	w.anchors[cell{cx, y1 + 2}] = true
	w.Torches = append(w.Torches,
		Point{float64(x0+3) + .5, float64(y0+3) + .5},
		Point{float64(x1-3) + .5, float64(y0+3) + .5})
	gear, amber, p := w.rotation[st.rng.IntN(commonRotation)], 6, w.coreParts()
	if w.Tier >= depths {
		gear, amber = w.rotation[legendarySlot], 14
	} else if w.Tier == mines {
		gear, amber = w.rotation[commonRotation+st.rng.IntN(rareRotation)], 9
	}
	w.Caches = append(w.Caches, Cache{Point: Point{float64(cx-3) + .5, float64(y1-1) + .5}, Gear: gear, Amber: amber, Parts: p})
}

func (w *World) populateSectorEnemies(rng *rand.Rand, sec sectorDef) {
	w.Drones = nil
	w.deferred = nil
	// Keep one cautious detour scout near Bunker 1's optional Core.
	w.addEnemy(Point{exitX + scoutOffset, roadY - 3}, "scout", "approach")
	w.spawnSectorSurfaceGuards(rng, sec)
	w.spawnSectorDeepGuards(rng, sec)
	if sec.HasGuardian {
		hookSpawnGuardian(w)
	}
}

func (w *World) spawnSectorSurfaceGuards(rng *rand.Rand, sec sectorDef) {
	maxSurface := 5
	if sec.Chapter == 2 {
		maxSurface = 14
	} else if sec.Chapter >= 3 {
		maxSurface = 22
	}
	placed := 0
	for zi, area := range w.Chart {
		fac := biomeFaction(w.biomeAt(zi*district+100), zi, w.Seed)
		for _, site := range area.Sites {
			if placed >= maxSurface || w.quietRoad(site.Panel) || (sec.Chapter == 1 && site.Panel.X < 620) {
				continue
			}
			kind := pickSurfaceGuardKind(rng, sec)
			if spot, ok := w.groundSpot(site.Panel.X+14, site.Panel.Y); ok {
				budget := standardEncounterBudget
				if w.trySpawnBudgeted(spot, kind, "base", &budget) {
					d := &w.Drones[len(w.Drones)-1]
					d.Faction = fac
					d.roamCenter = spot
					d.roamRadius = 36
					applyEnemyVariety(w, d, w.Seed+uint64(placed*19), roleAnchor)
					placed++
				}
			}
		}
	}
	w.spawnSectorRoamers(rng, sec)
	w.spawnFortTurrets(sec)
}

func pickSurfaceGuardKind(rng *rand.Rand, sec sectorDef) string {
	if sec.Chapter >= 2 && rng.IntN(3) == 0 {
		return "sniper"
	}
	if sec.Chapter >= 3 && rng.IntN(3) == 0 {
		return "sweeper"
	}
	return "walker"
}

func (w *World) spawnSectorDeepGuards(rng *rand.Rand, sec sectorDef) {
	for _, c := range w.Caches {
		if c.Y >= stratum2Y && !w.nearSpawn(c.Point) && !w.nearDrone(c.Point, 54) {
			w.trySpawnDeepGuard(rng, sec, c.Point)
		}
	}
	for _, c := range w.containers {
		if c.Y >= stratum2Y && !w.nearSpawn(c.Point) && !w.nearDrone(c.Point, 54) {
			w.trySpawnDeepGuard(rng, sec, c.Point)
		}
	}
}

func (w *World) trySpawnDeepGuard(rng *rand.Rand, sec sectorDef, pt Point) {
	kind := pickDeepGuardKind(rng, sec)
	budget := fortifiedSiteBudget
	off := float64(rng.IntN(7) - 3)
	for _, dx := range []float64{off, 0, -4, 4, -2, 2} {
		cand := Point{pt.X + dx, pt.Y - 1}
		if w.trySpawnBudgeted(cand, kind, "loot", &budget) {
			d := &w.Drones[len(w.Drones)-1]
			d.Faction = factionFauna
			d.roamCenter = cand
			d.roamRadius = 65
			applyEnemyVariety(w, d, w.Seed+uint64(len(w.Drones)*23), roleSolo)
			return
		}
	}
	if kind != "digger" && w.trySpawnBudgeted(pt, "digger", "loot", &budget) {
		d := &w.Drones[len(w.Drones)-1]
		d.Faction = factionFauna
		d.roamCenter = pt
		d.roamRadius = 65
		applyEnemyVariety(w, d, w.Seed+uint64(len(w.Drones)*29), roleSolo)
	}
}

func pickDeepGuardKind(rng *rand.Rand, sec sectorDef) string {
	if sec.Chapter == 2 && rng.IntN(3) == 0 {
		return "shield_carrier"
	}
	if sec.Chapter >= 3 {
		switch rng.IntN(4) {
		case 0:
			return "stalker"
		case 1:
			return "sweeper"
		case 2:
			return "striker"
		}
	}
	return "digger"
}
