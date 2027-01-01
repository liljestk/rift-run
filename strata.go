package main

import (
	"math/rand/v2"
	"slices"
)

const galleryStratumStep = 170

// Entrances stay below the surface until a pilot cuts the last two tiles.
// Each return flight is shorter than one basic climbing line.
type stratum struct{ Left, Right, Floor, Hazard, Pool, Span int }

func (w *World) geology() {
	w.matterField = newMatter()
	if !w.Real {
		w.arenaSources()
		return
	}
	if w.Compact {
		w.naturalBasin(116, 95, 16, 2, water)
		if w.Tier == depths {
			w.naturalBasin(244, 95, 14, 2, lava)
		}
		w.realHazards()
		return
	}
	rng := rand.New(rand.NewPCG(w.Seed, 109))
	for i := range w.Chart {
		x := i*district + spawnX - practiceWest
		y := roadY + practiceDepth
		for level := 1; level <= w.Tier; level++ {
			floor := roadY + level*galleryStratumStep + rng.IntN(10)
			hazard := water
			if level == depths {
				hazard = lava
			}
			layer := stratum{x, x + 119, floor, hazard, x + 48 + rng.IntN(21), 12 + level*7}
			w.gallery(layer, y, level)
			y = floor
		}
		cx := i*district + 245 + rng.IntN(40)
		switch w.Biomes[i] {
		case biomeAlpine, biomeRuins:
			w.placeSurfaceBasin(cx, 18, 5, water)
		case biomeVolcanic:
			if w.Tier >= depths {
				w.placeSurfaceBasin(cx, 16, 4, lava)
			}
		}
	}
	w.Torches = slices.DeleteFunc(w.Torches, func(pt Point) bool { return w.solid(pt.X, pt.Y) })
	w.realHazards()
}

func (w *World) gallery(l stratum, start, level int) {
	w.layers = append(w.layers, l)
	for _, x := range []int{l.Left, l.Right} {
		top := start
		if level == 1 && x == l.Right {
			top = roadY
		}
		w.shaft(x, top, l.Floor)
	}
	w.clearBox(l.Left-6, l.Right+6, l.Floor-11, l.Floor-1)
	w.beam(l.Left-7, l.Right+7, l.Floor)
	for x := l.Left; x < l.Right; x += 21 {
		w.Torches = append(w.Torches, Point{float64(x), float64(l.Floor - 5)})
	}
	w.naturalBasin(l.Pool, l.Floor, l.Span, level*3, l.Hazard)
	w.serviceLoop(l)
	if level == mines {
		w.sunkenRoom(l)
	}
	if level == depths {
		w.sealedRoom(l)
	}
	stash := Point{float64(l.Right - 14), float64(l.Floor - 2)}
	w.Caches = append(w.Caches, Cache{Point: stash, Amber: 2 + level, Gear: w.rotation[commonRotation+level], gallery: true})
	w.Ore = append(w.Ore, Point{stash.X - 3, stash.Y})
}

// A submerged passage beneath the lake leads into a room with an air pocket.
func (w *World) sunkenRoom(l stratum) {
	x, y := l.Pool+l.Span/2, l.Floor
	w.clearBox(x+1, x+20, y+1, y+9)
	w.beam(x+1, x+20, y)
	w.beam(x-1, x+20, y+10)
	w.strut(x+21, y+1, y+10)
	w.strut(x, y+6, y+10)
	w.strut(x+7, y+1, y+6)
	w.clearBox(x-4, x+6, y+2, y+5)
	for j := y + 2; j < y+10; j++ {
		for col := x - 4; col <= x+20; col++ {
			if j == y+2 && col > x+6 {
				continue
			}
			w.seedFluid(cell{col, j}, water)
		}
	}
	w.Torches = append(w.Torches, Point{float64(x + 14), float64(y + 2)})
	w.Caches = append(w.Caches, Cache{Gear: w.rotation[rareRotation], Amber: 8, Point: Point{float64(x + 17), float64(y + 8)}, gallery: true})
}

// Cut through a short brick seal to reach the last vault on the east wall.
func (w *World) sealedRoom(l stratum) {
	x, y := l.Right+8, l.Floor
	w.clearBox(x, x+15, y-11, y-1)
	w.beam(x-1, x+16, y)
	w.beam(x, x+16, y-12)
	w.strut(x+16, y-12, y)
	w.strut(x-1, y-11, y)
	w.strut(x, y-11, y)
	w.Torches = append(w.Torches, Point{float64(x + 10), float64(y - 6)})
	w.Caches = append(w.Caches, Cache{Gear: w.rotation[legendarySlot], Amber: 12, Point: Point{float64(x + 10), float64(y - 2)}, gallery: true})
}

func (w *World) shaft(x, top, floor int) {
	w.clearBox(x-5, x+5, top+2, floor-1)
	for y := top + 15; y < floor-5; y += 15 {
		w.beam(x-5, x+1, y)
		w.beam(x-1, x+5, y-7)
		w.Torches = append(w.Torches, Point{float64(x - 3), float64(y - 3)})
	}
}

func (w *World) serviceLoop(l stratum) {
	// A dry gallery bypasses the pool. Alternate footholds lead up at both ends.
	y := l.Floor - 15
	left, right := l.Pool-l.Span/2-7, l.Pool+l.Span/2+7
	w.clearBox(left-5, right+5, y-7, l.Floor-1)
	w.beam(left, right, y)
	for _, x := range []int{left, right} {
		w.beam(x-3, x+3, y+8)
		w.Torches = append(w.Torches, Point{float64(x), float64(y - 3)})
	}
}

func (w *World) basin(cx, floor, width, depth, kind int) {
	x := cx - width/2
	w.clearBox(x, x+width-1, floor, floor+depth-1)
	w.beam(x-1, x+width, floor+depth)
	w.strut(x-1, floor, floor+depth)
	w.strut(x+width, floor, floor+depth)
	for y := floor; y < floor+depth; y++ {
		for col := x; col < x+width; col++ {
			w.seedFluid(cell{col, y}, kind)
		}
	}
}

// naturalBasin carves an organic rock-walled bowl embedded in solid terrain.
func (w *World) naturalBasin(cx, floor, width, depth, kind int) int {
	if w.matterField == nil || width < 4 || depth < 2 {
		return 0
	}
	half := width / 2
	left, right := max(2, cx-half), min(w.W-3, cx+half)
	placed := 0
	for col := left; col <= right; col++ {
		t := float64(col-cx) / float64(max(1, half))
		localDepth := max(1, int(float64(depth)*(1-0.65*t*t)+0.5))
		for y := floor; y < min(w.H-2, floor+localDepth); y++ {
			if w.Rows[y][col] == 'b' {
				continue
			}
			w.Rows[y][col] = '.'
			if w.seedFluid(cell{col, y}, kind) {
				placed++
			}
		}
		for y := min(w.H-2, floor+localDepth); y <= min(w.H-2, floor+depth+1); y++ {
			if w.Rows[y][col] == '.' {
				w.Rows[y][col] = '#'
			}
		}
	}
	for _, bank := range []int{left - 1, right + 1} {
		for y := max(1, floor); y <= min(w.H-2, floor+depth+1); y++ {
			if w.Rows[y][bank] == '.' {
				w.Rows[y][bank] = '#'
			}
		}
	}
	return placed
}

// findTerrainFloor locates an embedded solid-rock surface hollow below minY for a natural basin.
func (w World) findTerrainFloor(cx, minY, maxY, halfW, depth int) (int, bool) {
	if cx-halfW-2 < 2 || cx+halfW+2 >= w.W-2 {
		return 0, false
	}
	for y := max(minY, roadY+20); y <= min(maxY, w.H-depth-6); y++ {
		if w.Rows[y-1][cx] != '.' || w.Rows[y][cx] != '#' {
			continue
		}
		if w.solidBasinBed(cx, y, halfW, depth) {
			return y, true
		}
	}
	return 0, false
}

func (w World) solidBasinBed(cx, floor, halfW, depth int) bool {
	for col := cx - halfW - 1; col <= cx+halfW+1; col++ {
		for y := floor + 1; y <= floor+depth+2; y++ {
			if w.Rows[y][col] != '#' {
				return false
			}
		}
	}
	for _, o := range w.Ore {
		if o.X >= float64(cx-halfW-2) && o.X <= float64(cx+halfW+2) && o.Y >= float64(floor-5) && o.Y <= float64(floor+depth+2) {
			return false
		}
	}
	for _, c := range w.Caches {
		if c.X >= float64(cx-halfW-2) && c.X <= float64(cx+halfW+2) && c.Y >= float64(floor-5) && c.Y <= float64(floor+depth+2) {
			return false
		}
	}
	return true
}

func (w *World) placeSurfaceBasin(cx, width, depth, kind int) int {
	halfW := width / 2
	fy, ok := w.findTerrainFloor(cx, roadY+22, surfaceBaseline-20, halfW, depth)
	if !ok {
		return 0
	}
	// Open modest headroom directly above the water/lava rim without touching the surface road.
	for col := cx - halfW; col <= cx+halfW; col++ {
		for y := max(roadY+16, fy-4); y < fy; y++ {
			if w.Rows[y][col] == '#' {
				w.Rows[y][col] = '.'
			}
		}
	}
	return w.naturalBasin(cx, fy, width, depth, kind)
}

func (w *World) arenaSources() {
	if w.Compact {
		w.naturalBasin(118, 95, 14, 4, water)
		w.naturalBasin(242, 95, 14, 4, lava)
		for i, x := range []int{104, 144, 196, 228} {
			w.placeArenaSource(x, 94, i+1)
		}
		return
	}
	for i := range w.Chart {
		x := i * district
		w.placeSurfaceBasin(x+188, 18, 5, water)
		w.placeSurfaceBasin(x+252, 16, 4, lava)
		for k, dx := range []int{180, 226, 254, 296} {
			w.placeArenaSource(x+dx, roadY-2, k+1)
		}
	}
}

func (w *World) placeArenaSource(x, y, kind int) {
	fy, ok := w.snapFloor(x, y)
	if !ok {
		return
	}
	pt := Point{float64(x) + .5, float64(fy) + .5}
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
