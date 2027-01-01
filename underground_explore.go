// Four-stratum Terraria underground exploration: Stratum 2 springs, Stratum 3
// Deep Caverns (vaulted halls, stalactites, lakes, Deep Lifts) and Stratum 4
// Abyssal/Magma Core (tier-gated lava, bridges, mineral caches & Deep Vaults).
package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

const (
	exploreStream    = 107
	deepCavernBottom = 700
	abyssalFloorPad  = 8
	exploreFluidCap  = 1600
)

func init() { hookUndergroundExplore = generateUndergroundStrata }

type exploreState struct {
	rng            *rand.Rand
	keep           map[cell]bool
	budget, offset int
	hasLava        bool
	hazards        []Point
}

func generateUndergroundStrata(w *World) {
	if w.Compact || w.H < deepCavernBottom || w.matterField == nil {
		return
	}
	rng := rand.New(rand.NewPCG(w.Seed, exploreStream))
	keep := w.buildExploreKeep()
	hasLava := !w.Real || w.Tier >= depths
	var deepHazards []Point
	for i := range w.Chart {
		st := exploreState{rng: rng, keep: keep, budget: exploreFluidCap, offset: i * district, hasLava: hasLava}
		w.exploreUpperSprings(&st)
		w.exploreDeepCaverns(&st, i)
		w.exploreAbyssalCore(&st, i)
		deepHazards = append(deepHazards, st.hazards...)
	}
	w.Torches = slices.DeleteFunc(w.Torches, func(pt Point) bool { return w.solid(pt.X, pt.Y) })
	if w.Tier >= mines {
		for _, pt := range deepHazards {
			w.placeHazard(int(pt.X), int(pt.Y), gust)
		}
	}
}

func (w *World) buildExploreKeep() map[cell]bool {
	keep := map[cell]bool{}
	mark := func(px, py float64, r int) {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				keep[cell{int(px) + dx, int(py) + dy}] = true
			}
		}
	}
	for _, c := range w.Caches {
		mark(c.X, c.Y, 3)
	}
	for _, e := range w.emitters {
		mark(e.X, e.Y, 2)
	}
	for _, o := range w.Ore {
		keep[cell{int(o.X), int(o.Y)}] = true
	}
	return keep
}
func (w *World) canCarveDeep(keep map[cell]bool, x, y int) bool {
	if x < 4 || x >= w.W-4 || y < content.Caves.cavernLine() || y >= w.H-abyssalFloorPad || w.Rows[y][x] == 'b' || keep[cell{x, y}] {
		return false
	}
	for _, l := range w.layers {
		if x >= l.Left-10 && x <= l.Right+25 && y >= l.Floor-26 && y <= l.Floor+14 {
			return false
		}
	}
	return true
}
func (w *World) fillRockBox(x0, y0, x1, y1 int) {
	for y := max(1, y0); y <= min(w.H-3, y1); y++ {
		for x := max(1, x0); x <= min(w.W-2, x1); x++ {
			w.Rows[y][x] = '#'
		}
	}
}
func (w *World) carveSafeEllipse(keep map[cell]bool, cx, cy, rx, ry int) {
	for y := max(content.Caves.cavernLine(), cy-ry); y <= min(w.H-abyssalFloorPad, cy+ry); y++ {
		dy := float64(y-cy) / float64(max(1, ry))
		for x := max(4, cx-rx); x <= min(w.W-5, cx+rx); x++ {
			dx := float64(x-cx) / float64(max(1, rx))
			if dx*dx+dy*dy <= 1 && w.canCarveDeep(keep, x, y) {
				w.Rows[y][x] = '.'
			}
		}
	}
}
func (w *World) carveTunnel(keep map[cell]bool, x0, y0, x1, y1, radius int) {
	steps := max(4, int(math.Hypot(float64(x1-x0), float64(y1-y0))/2))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		w.carveSafeEllipse(keep, int(float64(x0)+float64(x1-x0)*t), int(float64(y0)+float64(y1-y0)*t+math.Sin(t*math.Pi*2)*3), radius+1, radius)
	}
}
func (w *World) spendBasin(st *exploreState, cx, floor, width, depth, kind int) int {
	if st.budget <= 24 {
		return 0
	}
	if width*depth > st.budget {
		width = max(6, st.budget/max(2, depth))
	}
	n := w.naturalBasin(cx, floor, width, depth, kind)
	st.budget = max(0, st.budget-n)
	return n
}

func (w *World) exploreUpperSprings(st *exploreState) {
	for s := range 2 {
		cx, cy := st.offset+250+s*175+st.rng.IntN(45), 335+st.rng.IntN(95)
		if !w.springAreaClear(st.keep, cx, cy) {
			continue
		}
		w.carveSafeEllipse(st.keep, cx, cy, 12, 6)
		w.spendBasin(st, cx, cy+3, 14+st.rng.IntN(5), 4, water)
		w.Torches = append(w.Torches, Point{float64(cx) + .5, float64(cy-2) + .5})
		w.placeDeepOre(cx-13, cy+1)
		w.placeDeepOre(cx+13, cy+1)
	}
}
func (w *World) springAreaClear(keep map[cell]bool, cx, cy int) bool {
	for y := max(content.Caves.cavernLine(), cy-7); y <= min(w.H-abyssalFloorPad, cy+10); y++ {
		for x := max(4, cx-14); x <= min(w.W-5, cx+14); x++ {
			if !w.canCarveDeep(keep, x, y) {
				return false
			}
		}
	}
	return true
}
func (w *World) exploreDeepCaverns(st *exploreState, idx int) {
	h1x, h1y := st.offset+285+st.rng.IntN(40), 548+st.rng.IntN(32)
	h2x, h2y := st.offset+475+st.rng.IntN(55), 592+st.rng.IntN(44)
	rx1, ry1 := 24+st.rng.IntN(14), 11+st.rng.IntN(7)
	w.carveVaultedHall(st, h1x, h1y, rx1, ry1)
	w.carveVaultedHall(st, h2x, h2y, 24+st.rng.IntN(14), 11+st.rng.IntN(7))
	w.carveTunnel(st.keep, h1x, h1y, h2x, h2y, 4)
	w.carveTunnel(st.keep, h1x, h1y-12, h1x-20, 465, 3)
	w.carveTunnel(st.keep, h2x, h2y+12, h2x+10, 725, 3)
	if idx+1 < len(w.Chart) {
		w.carveTunnel(st.keep, h2x+20, h2y, st.offset+district+230, 565, 4)
	}
	w.carveSubterraneanLake(st, h2x, h2y+10)
	if idx%2 == 0 {
		w.placeDeepLift(st, idx, h1x, h1y, h2x, h2y)
	}
	st.hazards = append(st.hazards, Point{float64(h1x - rx1/2 + 4), float64(h1y + ry1 - 4)})
}
func (w *World) carveVaultedHall(st *exploreState, cx, cy, rx, ry int) {
	w.carveSafeEllipse(st.keep, cx, cy, rx, ry)
	w.anchors[cell{cx, max(4, cy-ry-3)}] = true
	w.anchors[cell{cx, min(w.H-4, cy+ry+3)}] = true
	for k := range 4 {
		sx, top, length := cx-rx/2+k*(rx/3)+st.rng.IntN(5)-2, cy-ry, 4+st.rng.IntN(6)
		for dy := range length {
			half := max(0, (length-dy)/3)
			w.fillRockBox(max(5, sx-half), top+dy, min(w.W-6, sx+half), min(cy+ry-5, top+dy))
		}
		w.anchors[cell{sx, max(4, top-2)}] = true
	}
	if rx >= 30 {
		w.fillRockBox(cx, cy-ry+2, cx+1, cy-4)
		w.fillRockBox(cx, cy+4, cx+1, cy+ry-3)
	}
	w.Torches = append(w.Torches, Point{float64(cx-rx/2) + .5, float64(cy) + .5}, Point{float64(cx+rx/2) + .5, float64(cy) + .5})
	w.placeDeepOre(cx-rx-1, cy+2)
	w.placeDeepOre(cx+rx+1, cy+2)
}
func (w *World) carveSubterraneanLake(st *exploreState, cx, floor int) {
	span, depth := 28+st.rng.IntN(10), 7+st.rng.IntN(3)
	w.spendBasin(st, cx, floor, span, depth, water)
	ax := cx + span/2 + 8
	if ax+10 >= w.W-6 {
		return
	}
	w.carveSafeEllipse(st.keep, ax, floor-1, 7, 5)
	for y := floor + 2; y <= floor+4; y++ {
		for x := cx + span/2 - 3; x <= ax-3; x++ {
			if w.Rows[y][x] != 'b' {
				w.Rows[y][x] = '.'
				w.seedFluid(cell{x, y}, water)
			}
		}
	}
	w.fillRockBox(ax-5, floor+3, ax+5, floor+3)
	w.Torches = append(w.Torches, Point{float64(ax) + .5, float64(floor-2) + .5})
	gear := w.rotation[st.rng.IntN(commonRotation)]
	if !w.Real || w.Tier >= mines {
		gear = w.rotation[commonRotation+st.rng.IntN(rareRotation)]
	}
	w.Caches = append(w.Caches, Cache{Point: Point{float64(ax) + .5, float64(floor+2) + .5}, Gear: gear, Amber: 5})
	w.placeDeepOre(ax+5, floor+1)
}
func (w *World) placeDeepLift(st *exploreState, idx, h1x, h1y, h2x, h2y int) {
	lx, floorY := st.offset+375+st.rng.IntN(50), 566+st.rng.IntN(28)
	w.clearBox(lx-12, lx+12, floorY-11, floorY-1)
	w.beam(lx-12, lx+12, floorY)
	w.beam(lx-12, lx+12, floorY-12)
	w.fillRockBox(lx-12, floorY+1, lx+12, floorY+3)
	w.anchors[cell{lx, floorY + 2}] = true
	w.carveTunnel(st.keep, h1x, h1y, lx-12, floorY-4, 3)
	w.carveTunnel(st.keep, lx+12, floorY-4, h2x, h2y, 3)
	w.Torches = append(w.Torches, Point{float64(lx-7) + .5, float64(floorY-5) + .5}, Point{float64(lx+7) + .5, float64(floorY-5) + .5})
	lift := newGate(float64(lx)+.5, float64(floorY)-bodyHeight, deepLiftBaseID+idx/2)
	lift.Kind, lift.Wait = emergencyLift, inactive
	w.exits = append(w.exits, lift)
}
func (w *World) exploreAbyssalCore(st *exploreState, idx int) {
	fluid := water
	if st.hasLava {
		fluid = lava
	}
	c1x, c1y := st.offset+280+st.rng.IntN(45), 765+st.rng.IntN(30)
	c2x, c2y := st.offset+480+st.rng.IntN(55), 802+st.rng.IntN(30)
	w.carveSafeEllipse(st.keep, c1x, c1y, 28+st.rng.IntN(10), 12+st.rng.IntN(4))
	w.carveSafeEllipse(st.keep, c2x, c2y, 28+st.rng.IntN(10), 12+st.rng.IntN(4))
	w.carveTunnel(st.keep, c1x, c1y, c2x, c2y, 4)
	w.carveCoreLake(st, c1x, c1y+8, fluid)
	w.carveCoreLake(st, c2x, c2y+8, fluid)
	w.placeBuriedMineralCache(c1x-30, c1y+2)
	w.placeBuriedMineralCache(c2x+30, c2y+2)
	if idx%2 == 1 {
		w.placeAncientDeepVault(st, st.offset+385+st.rng.IntN(45), 815+st.rng.IntN(28))
	}
}
func (w *World) carveCoreLake(st *exploreState, cx, floor, kind int) {
	span, depth := 30+st.rng.IntN(12), 7+st.rng.IntN(3)
	w.spendBasin(st, cx, floor, span, depth, kind)
	w.arch(cx-span/2-2, cx+span/2+2, floor-5, 2, 2, '#')
	w.anchors[cell{cx - span/2 - 2, floor - 4}], w.anchors[cell{cx + span/2 + 2, floor - 4}] = true, true
	w.Torches = append(w.Torches, Point{float64(cx) + .5, float64(floor-9) + .5})
}
func (w *World) coreParts() parts {
	if !w.Real || w.Tier >= depths {
		return parts{Alloy: 2}
	}
	if w.Tier == mines {
		return parts{Circuits: 2}
	}
	return parts{Scrap: 2}
}
func (w *World) placeBuriedMineralCache(x, y int) {
	if x < 10 || x >= w.W-10 || y < deepCavernBottom || y >= w.H-12 {
		return
	}
	w.fillRockBox(x-1, y-1, x+1, y+1)
	amber := 6
	if w.Real && w.Tier == foothills {
		amber = 5
	}
	w.Caches = append(w.Caches, Cache{Point: Point{float64(x) + .5, float64(y) + .5}, Gear: -1, Amber: amber, Parts: w.coreParts()})
	for _, d := range [3][2]int{{-2, 0}, {2, 0}, {0, -2}} {
		w.placeDeepOre(x+d[0], y+d[1])
	}
}
func (w *World) placeAncientDeepVault(st *exploreState, cx, floorY int) {
	x0, x1, y0, y1 := cx-8, cx+8, floorY-9, floorY
	if x0 < 8 || x1 >= w.W-8 || y1 >= w.H-6 {
		return
	}
	w.clearBox(x0+1, x1-1, y0+1, y1-1)
	w.beam(x0, x1, y0)
	w.beam(x0, x1, y1)
	w.strut(x0, y0, y1+1)
	w.strut(x1, y0, y1+1)
	w.anchors[cell{cx, y1 + 2}] = true
	w.Torches = append(w.Torches, Point{float64(x0+3) + .5, float64(y0+3) + .5}, Point{float64(x1-3) + .5, float64(y0+3) + .5})
	gear, amber, p := w.rotation[st.rng.IntN(commonRotation)], 5, w.coreParts()
	if !w.Real || w.Tier >= depths {
		gear, amber = w.rotation[legendarySlot], 12
	} else if w.Tier == mines {
		gear, amber = w.rotation[commonRotation+st.rng.IntN(rareRotation)], 7
	}
	w.Caches = append(w.Caches, Cache{Point: Point{float64(cx-3) + .5, float64(y1-1) + .5}, Gear: gear, Amber: amber, Parts: p},
		Cache{Point: Point{float64(cx+3) + .5, float64(y1-1) + .5}, Gear: -1, Amber: 7, Parts: p})
}
func (w *World) placeDeepOre(x, y int) {
	if w.canBury(x, y) {
		w.Ore = append(w.Ore, Point{float64(x), float64(y)})
	}
}
