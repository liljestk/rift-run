// Seeded districts and collision materials in tile units.
package main

import (
	"bytes"
	"math"
	"math/rand/v2"
)

const (
	district         = 640
	defaultDistricts = 6
	height           = 900
	spawnX           = 60
	spawnY           = 214
	exitX            = spawnX + 100
	exitY            = spawnY
	baseX            = spawnX + 285
)

type Point struct{ X, Y float64 }

func (p Point) distance(q Point) float64 {
	dx, dy := p.X-q.X, p.Y-q.Y
	return math.Sqrt(dx*dx + dy*dy)
}
func (p Point) distSq(q Point) float64 {
	dx, dy := p.X-q.X, p.Y-q.Y
	return dx*dx + dy*dy
}

type Site struct {
	Point
	Base bool
}
type World struct {
	Tier      int
	SectorID  string
	Entryways []entryway
	*matterField
	worldRC
	exits         []Gate
	power         *powerCell
	Torches       []Point
	keep          map[cell]bool
	Chart         []districtSurvey
	Real, Compact bool
	rotation      []int
	anchors       map[cell]bool
	pines         map[int][]Pine
	W, H          int
	Biomes        []string
	Sites         []Site
	Starts        []Point
	Caches        []Cache
	Seed          uint64
	Rows          [][]byte
	Cores, Ore    []Point
	Gates         []Gate
	Drones        []Drone
	settling      []cell
}

func generate(seed uint64) World                { return landscape(seed, false) }
func landscape(seed uint64, compact bool) World { return terrain(seed, compact, false) }
func terrain(seed uint64, compact, real bool) World {
	return buildWorld(seed, compact, real, defaultDistricts)
}
func generateLayout(seed uint64, compact, real bool, districts int) World {
	return regionLayout(seed, compact, real, districts, initialTier(real))
}
func regionLayout(seed uint64, compact, real bool, districts, tier int) World {
	rng := rand.New(rand.NewPCG(seed, worldStream))
	w := World{Tier: tier, Real: real, anchors: make(map[cell]bool), Seed: seed, W: district * districts, H: height, Compact: compact}
	if compact {
		w.W = 360
		w.H = 170
	}
	w.Biomes = assignBiomes(rng, compact, districts)
	slab := bytes.Repeat([]byte("."), w.W*w.H)
	w.Rows = make([][]byte, w.H)
	for y := range w.H {
		w.Rows[y] = slab[y*w.W : (y+1)*w.W]
	}
	w.wild(rng)
	if compact {
		w.vault(rng)
	} else {
		for x := 0; x < w.W; x += district {
			w.frontier(rng, x)
		}
	}
	if real {
		w.crossings()
	}
	w.finish(rng)
	if !compact {
		w.landmarks()
		w.extraStarts()
		w.linkApproaches()
		w.placeExits()
		w.addHandholds()
		w.caves()
		if w.Real {
			w.starterRoutes()
			w.pairBunkers()
		}
	}
	w.geology()
	hookUndergroundExplore(&w)
	w.populateEnemies(rng)
	w.markBuried()
	if real {
		w.tuneDrops()
	}
	if !compact {
		w.crownElite()
		w.placePower()
		hookPlaceNamedCaches(&w)
		hookPlaceRecorder(&w)
	}
	if real {
		hookRealLootTune(&w)
		w.tuneGuards()
	}
	w.plant()
	return w
}

func (w *World) wild(rng *rand.Rand) {
	if w.Compact {
		w.shapeDistrict(rng, 0, w.W, w.Biomes[0])
		return
	}
	for i, biome := range w.Biomes {
		start := i * district
		w.shapeDistrict(rng, start, start+district, biome)
	}
}

func (w *World) clearBox(x1, x2, y1, y2 int) {
	for y := max(1, y1); y <= min(w.H-2, y2); y++ {
		for x := max(0, x1); x <= min(w.W-1, x2); x++ {
			w.Rows[y][x] = '.'
		}
	}
}

func (w *World) frontier(rng *rand.Rand, offset int) {
	x := spawnX + offset
	w.Starts = append(w.Starts, Point{float64(x), spawnY})
	w.Gates = append(w.Gates, newGate(float64(x+100), exitY, len(w.Gates)+1))
	w.clearBox(x-26, x+124, spawnY-44, spawnY+3)
	w.shelf(rng, x+22, spawnY-38, 10, 12)
	w.platform(x-24, x+118, spawnY+4, 44)
	w.build(x+56, spawnY+4, false)
	w.Ore = append(w.Ore, Point{float64(x + 34), spawnY})
	w.Caches = append(w.Caches, Cache{Point: Point{float64(x + 10), spawnY + 2}, Gear: 2, Amber: 1})
	w.clearBox(x+155, x+200, spawnY-26, spawnY+6)
	w.Cores = append(w.Cores, Point{float64(x + 178), spawnY - 11})
	w.clearBox(x+236, x+334, spawnY-30, spawnY+3)
	w.base(offset+baseX, spawnY, rng)
	w.placeDistrictExtras(rng, x)
	w.clearBox(x+175, x+181, spawnY-20, spawnY+3)
}

func (w *World) placeDistrictExtras(rng *rand.Rand, x int) {
	biome := w.biomeAt(x)
	for i, dx := range []int{160, 213, 352, 411, 468, 513} {
		tx := x + dx
		if tx >= w.W-20 {
			continue
		}
		top := spawnY - 15 + rng.IntN(42)
		if biome == biomeAlpine || i%2 == 0 {
			w.shelf(rng, tx, top, 14+rng.IntN(6), 16+rng.IntN(8))
		} else {
			w.arch(tx-18, tx+18, top, 6, 4, '#')
		}
		if i == 1 {
			w.buryCache(tx, top+9, rng)
		}
	}
}

func (w *World) buryCache(x, y int, rng *rand.Rand) {
	if y >= w.H-10 || w.Rows[y][x] != '#' {
		return
	}
	if rng.IntN(3) == 0 {
		id := rollArmor(rng, buriedArmorGrades)
		w.Caches = append(w.Caches, Cache{Point: Point{float64(x) + .5, float64(y) + .5}, Armor: id, Strength: armorShop[id-1].Strength, Gear: -1, Amber: 2})
		return
	}
	w.Caches = append(w.Caches, Cache{Point: Point{float64(x) + .5, float64(y) + .5}, Amber: 3})
}

func (w *World) vault(rng *rand.Rand) {
	w.clearBox(6, 354, 64, 94)
	for _, x := range []int{20, 340} {
		w.Gates = append(w.Gates, newGate(float64(x), 91, len(w.Gates)+1))
	}
	for i := range 10 {
		w.Starts = append(w.Starts, Point{float64(34 + i*4), 91}, Point{float64(326 - i*4), 91})
	}
	w.platform(6, 354, 95, 16)
	w.build(89, 95, false)
	w.build(271, 95, false)
	w.base(180, 91, rng)
	w.shelf(rng, 115, 53, 21, 10)
	w.shelf(rng, 245, 53, 21, 10)
}

func (w *World) base(x, y int, rng *rand.Rand) {
	w.platform(x-45, x+45, y+4, 22)
	w.build(x, y+4, true)
	w.Cores = append(w.Cores, Point{float64(x), float64(y - 2)})
	for i, dx := range []int{-32, -10, 11, 32} {
		p := Point{float64(x + dx), float64(y)}
		if i == 0 || (i == 2 && w.Compact) {
			w.Caches = append(w.Caches, Cache{Point: p, Amber: 3})
		} else if i == 3 {
			id := rollArmor(rng, baseArmorGrades)
			w.Caches = append(w.Caches, Cache{Point: p, Armor: id, Strength: armorShop[id-1].Strength, Gear: -1})
		}
		if i == 2 || (i == 1 && w.Compact) {
			w.Ore = append(w.Ore, Point{p.X + 2, p.Y})
		}
	}
}

func (w *World) platform(left, right, y, h int) {
	if !w.Compact {
		h = max(h, 44)
	}
	for x := left; x <= right; x++ {
		if (x-left)%36 == 12 {
			w.anchors[cell{x, y + 7}] = true
		}
		depth := h + int(4*math.Sin(float64(x)*.27)+3*math.Cos(float64(x)*.63))
		for row := y; row < min(w.H, y+depth); row++ {
			w.Rows[row][x] = '#'
		}
	}
}
func (w *World) build(x, y int, base bool) {
	span, h := 13, 12
	if base {
		span, h = 24, 20
	}
	w.Sites = append(w.Sites, Site{Point{float64(x), float64(y)}, base})
	for i := y - h; i < y-6; i++ {
		w.Rows[i][x-span] = 'b'
		w.Rows[i][x+span] = 'b'
	}
	for i := x - span - 1; i <= x+span+1; i++ {
		w.Rows[y-h][i] = 'b'
	}
}

func (w *World) finish(rng *rand.Rand) {
	for i := 4; i < len(w.Ore)-4; i += 26 {
		o := w.Ore[i]
		pos := Point{o.X - 5, o.Y}
		if !w.solid(pos.X, pos.Y) {
			w.Caches = append(w.Caches, Cache{Point: pos, Gear: 2 + rng.IntN(6), Amber: 1})
		}
	}
	w.rotateLoot(rng)
	w.sediment()
	for _, site := range w.Sites {
		radius := 15
		if site.Base {
			radius = 26
		}
		for x := int(site.X) - radius; x <= int(site.X)+radius; x++ {
			w.Rows[int(site.Y)][x] = 'b'
		}
	}
}

func (w *World) shelf(rng *rand.Rand, cx, top, radius, depth int) {
	if radius > 2 {
		w.anchors[cell{cx, top + depth/2}] = true
	}
	for x := max(0, cx-radius); x <= min(w.W-1, cx+radius); x++ {
		edge := math.Abs(float64(x-cx) / float64(radius))
		bottom := top + int(float64(depth)*(1-edge*edge)) + rng.IntN(5)
		for y := top + int(edge*edge*4); y < min(w.H, bottom); y++ {
			w.Rows[y][x] = '#'
		}
	}
}

// Out-of-range and NaN coordinates count as solid, so a bad position can never index Rows.
func (w World) solid(x, y float64) bool {
	inside := x >= 0 && x < float64(w.W) && y >= 0 && y < float64(w.H)
	return !inside || w.Rows[int(y)][int(x)] != '.'
}
