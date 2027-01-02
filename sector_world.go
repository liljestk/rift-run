// Non-repeating 4,480 x 1,200 Real Frontier Sector sandbox generator.
package main

import (
	"bytes"
	"math"
	"math/rand/v2"
)

const (
	sectorWidth           = 4480
	sectorHeight          = 1200
	sectorZones           = 7
	sectorSpawnMinSpacing = 320
	sectorSafeRadius      = 56.0
	sectorDeepStratumY    = float64(stratum3Y)
	sectorSurfaceFluidCap = 900
	sectorCoreFluidCap    = 1400
)

var sectorStartXs = []int{60, 440, 1040, 1400, 1780, 2480, 2840, 3220, 3820, 4160}

func init() {
	hookBuildSectorWorld = buildSectorWorld
}

func buildSectorWorld(seed uint64, sectorID string) (World, bool) {
	sec, ok := sectorByID(sectorID)
	if !ok {
		sec, ok = sectorByID("outer_ridge")
		if !ok {
			return World{}, false
		}
	}
	rng := rand.New(rand.NewPCG(seed, retryStream))
	for range layoutRetries + 1 {
		w := generateSectorLayout(seed, sec)
		if w.validRoutes() {
			return w, true
		}
		seed = rng.Uint64()
	}
	return generateSectorLayout(fallbackSeed, sec), true
}

func generateSectorLayout(seed uint64, sec sectorDef) World {
	tRng := rand.New(rand.NewPCG(seed, sectorTerrainStream))
	pRng := rand.New(rand.NewPCG(seed, sectorPOIStream))
	eRng := rand.New(rand.NewPCG(seed, sectorEntrywayStream))
	w := newSectorWorld(seed, sec)
	w.shapeSectorSurface(tRng, sec)
	w.placeSectorStartsAndExits(tRng)
	w.placeSectorPOIs(pRng, sec)
	w.addHandholds()
	landings := w.carveSectorEntryways(eRng, sec)
	w.buildSectorUnderground(eRng, sec)
	w.applyEntrywayLandings(landings)
	w.finishSectorWorld(tRng, sec)
	return w
}

func newSectorWorld(seed uint64, sec sectorDef) World {
	w := World{
		Tier:        sec.Tier,
		SectorID:    sec.ID,
		Real:        true,
		Seed:        seed,
		W:           sectorWidth,
		H:           sectorHeight,
		Biomes:      make([]string, sectorZones),
		anchors:     make(map[cell]bool),
		matterField: newMatter(),
	}
	for i := range sectorZones {
		if i%2 == 0 {
			w.Biomes[i] = sec.Biome
		} else {
			w.Biomes[i] = sec.SecondaryBiome
		}
	}
	slab := bytes.Repeat([]byte("."), w.W*w.H)
	w.Rows = make([][]byte, w.H)
	for y := range w.H {
		w.Rows[y] = slab[y*w.W : (y+1)*w.W]
	}
	w.initSectorRotation(rand.New(rand.NewPCG(seed, worldStream)))
	return w
}

func (w *World) initSectorRotation(rng *rand.Rand) {
	order := rng.Perm(len(families))
	pool := make([]int, rotationSize)
	for i := range pool {
		grade := min(4, i/3)
		if i == legendarySlot {
			grade = 4
		}
		pool[i] = legacy + order[i]*patterns*perks + grade*perks + rng.IntN(perks)
	}
	w.rotation = pool
}

func (w *World) shapeSectorSurface(rng *rand.Rand, sec sectorDef) {
	zoneOffsets := [sectorZones]int{0, -14, 10, -18, 12, -8, 16}
	p1, p2 := rng.Float64()*6.28, rng.Float64()*6.28
	for x := range w.W {
		zi := min(sectorZones-1, x/district)
		blend := float64(x%district) / float64(district)
		nextZi := min(sectorZones-1, zi+1)
		base := float64(zoneOffsets[zi])*(1-blend) + float64(zoneOffsets[nextZi])*blend
		amp := 16.0
		if sec.Biome == biomeCanyon || sec.Biome == biomeVolcanic {
			amp = 22.0
		}
		ridge := roadY + int(base+amp*math.Sin(float64(x)/85+p1)+8*math.Cos(float64(x)/29+p2))
		ridge = max(185, min(268, ridge))
		w.fillCol(x, ridge, w.H, '#')
		if x%32 == 0 {
			w.anchors[cell{x, min(w.H-6, ridge+18)}] = true
		}
	}
	w.placeSectorSurfaceDetails(rng, sec)
}

func (w *World) placeSectorSurfaceDetails(rng *rand.Rand, sec sectorDef) {
	wildSpans := [][2]int{{500, 960}, {1860, 2400}, {3300, 3740}}
	for _, span := range wildSpans {
		for x := span[0] + 40; x < span[1]-40; x += 110 + rng.IntN(45) {
			if sec.Biome == biomeRuins {
				w.arch(x-20, x+20, spawnY-44, 5, 0, '#')
			} else {
				w.shelf(rng, x, spawnY-36+rng.IntN(16), 14+rng.IntN(8), 10+rng.IntN(6))
			}
			w.addVein(rng, x, stratum2Y-16)
		}
	}
}

func (w *World) placeSectorStartsAndExits(rng *rand.Rand) {
	corridors := [][2]int{{32, 560}, {1012, 1808}, {2452, 3248}, {3792, 4288}}
	for _, c := range corridors {
		w.clearBox(c[0], c[1], spawnY-26, roadY-1)
		w.platform(c[0], c[1], roadY, 44)
	}
	var sectorStartDirs = [maxFrontierPilots]int{1, -1, 1, 1, -1, 1, 1, -1, 1, 1}
	for i, bx := range sectorStartXs {
		x := bx
		if i > 0 {
			x += rng.IntN(13) - 6
		}
		w.Starts = append(w.Starts, Point{float64(x), spawnY})
		w.Caches = append(w.Caches, Cache{
			Point: Point{float64(x + 10*sectorStartDirs[i]), spawnY + 2},
			Gear:  -1,
			Amber: 1,
			Parts: parts{Scrap: 1},
		})
	}
	// Practice shaft west of Starts[0], breadcrumb amber east, plus Redline core on east approach.
	px := spawnX - practiceWest
	w.clearBox(px-3, px+3, roadY, roadY+practiceDepth-1)
	w.beam(px-4, px+4, roadY+practiceDepth)
	w.Ore = append(w.Ore, Point{float64(px + 1), float64(roadY + practiceDepth - 1)})
	w.Ore = append(w.Ore, Point{float64(spawnX + 34), spawnY})
	w.Cores = append(w.Cores, Point{spawnX + 178, spawnY - 2})

	w.Gates = []Gate{newGate(160, spawnY, 1), newGate(4260, spawnY, 2)}
	l1 := newGate(1520.5, roadY-bodyHeight, 3)
	l1.Kind, l1.Wait = emergencyLift, inactive
	l2 := newGate(2960.5, roadY-bodyHeight, 4)
	l2.Kind, l2.Wait = emergencyLift, inactive
	w.exits = []Gate{l1, l2}
	for idx, hx := range []int{800, 3560} {
		w.placeSectorHatch(hx, 5+idx)
	}
}

func (w *World) placeSectorHatch(shaft, id int) {
	w.clearBox(shaft-10, shaft+10, roadY-14, roadY-1)
	for y := roadY; y <= roadY+3; y++ {
		w.beam(shaft-7, shaft+7, y)
	}
	w.clearBox(shaft-6, shaft+6, roadY+4, roadY+10)
	w.beam(shaft-7, shaft+7, roadY+11)
	w.strut(shaft-7, roadY+4, roadY+11)
	w.strut(shaft+7, roadY+4, roadY+11)
	hatch := newGate(float64(shaft)+.5, roadY+11-bodyHeight, id)
	hatch.Kind, hatch.Wait, hatch.hidden = maintenanceExit, inactive, true
	w.exits = append(w.exits, hatch)
}

func (w *World) validSectorEntryways() bool {
	if len(w.Entryways) < 3 || len(w.Entryways) > 4 {
		return false
	}
	ok := 0
	for _, e := range w.Entryways {
		if e.BottomY >= stratum3Y && w.hasNaturalEntrywayPath(e) {
			ok++
		}
	}
	return ok >= 2
}

func (w *World) placeSectorCores() {
	for _, baseX := range []int{1280, 2260, 3040, 3920} {
		w.tryPlaceSectorCore(baseX)
	}
}

func (w *World) tryPlaceSectorCore(baseX int) {
	for _, dx := range []int{0, 16, -16, 32, -32, 48, -48} {
		x := float64(baseX + dx)
		if x < 16 || x >= float64(w.W-16) {
			continue
		}
		for y := 100; y < stratum2Y-4; y++ {
			if w.solid(x, float64(y)) || !w.solid(x, float64(y+1)) {
				continue
			}
			pt := Point{x, float64(y) - 2}
			if !w.solid(pt.X, pt.Y) && !w.solid(pt.X, pt.Y+1) && !w.quietRoad(pt) && !w.wet(pt) {
				w.Cores = append(w.Cores, pt)
				return
			}
			break
		}
	}
}

func (w *World) finishSectorWorld(rng *rand.Rand, sec sectorDef) {
	for c := range w.anchors {
		if !w.solid(float64(c.x), float64(c.y)) {
			delete(w.anchors, c)
		}
	}
	w.sediment()
	w.realHazards()
	w.placeSectorCores()
	hookPopulateContainers(w, rand.New(rand.NewPCG(w.Seed, containerStream)), sec)
	w.populateSectorEnemies(rng, sec)
	hookSpawnOutpostTurrets(w, rng, sec)
	w.markBuried()
	w.tuneDrops()
	w.crownElite()
	w.placePower()
	hookPlaceNamedCaches(w)
	hookPlaceRecorder(w)
	hookRealLootTune(w)
	w.plant()
}
