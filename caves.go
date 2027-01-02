// Terraria-style depth for Frontier districts: worm tunnels, pockets with
// wall torches, up to two brick cabins with loot and torches, and ore beside walls.
// Parameters live in content/caves.json; carving stays in Stratum 2 (cavernLine..490)
// on an independent RNG stream so validated surface routes never change.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	upperCaveBottom      = 490
	maxCabinsPerDistrict = 1
	minCabinSpacing      = 60
)

type pocket struct {
	x, y, rx, ry int
}

type districtCaves struct {
	offset  int
	biome   biomeCaveConfig
	cabinX  []int
	torches int
}

// keepBuried records ore and buried cache cells. Carving leaves them solid, so
// they show as nuggets in cave walls and stay valid dig targets.
func (w *World) keepBuried() map[cell]bool {
	keep := map[cell]bool{}
	for _, o := range w.Ore {
		keep[cell{int(o.X), int(o.Y)}] = true
	}
	for _, c := range w.Caches {
		if w.solid(c.X, c.Y) {
			keep[cell{int(c.X), int(c.Y)}] = true
		}
	}
	return keep
}

func (w *World) caves() {
	if w.Compact {
		return
	}
	cfg := content.Caves
	w.keep = w.keepBuried()
	defer func() { w.keep = nil }()
	rng := rand.New(rand.NewPCG(w.Seed, caveStream))
	for offset := 0; offset < w.W; offset += district {
		state := districtCaves{offset: offset, biome: cfg.Biomes[w.biomeAt(offset)]}
		for range cfg.Worms.Count {
			w.worm(rng, cfg, &state)
		}
	}
}

func (w World) upperCaveMaxY(cfg caveConfig) int {
	return min(upperCaveBottom, w.H-cfg.FloorMargin)
}

func (w *World) caveY(cfg caveConfig, y int) int {
	return min(max(y, cfg.cavernLine()+4), w.upperCaveMaxY(cfg)-4)
}

// worm carves one winding tunnel with pockets inside Stratum 2 (Upper Caves).
// Up to two enclosed pocket sites per district become brick cabins.
func (w *World) worm(rng *rand.Rand, cfg caveConfig, state *districtCaves) {
	wc := cfg.Worms
	x := float64(state.offset + 20 + rng.IntN(district-40))
	band := max(1, w.upperCaveMaxY(cfg)-cfg.cavernLine()-22)
	y := float64(w.caveY(cfg, cfg.cavernLine()+10+rng.IntN(band)))
	angle := rng.Float64() * 2 * math.Pi
	steps := wc.MinSteps + rng.IntN(wc.MaxSteps-wc.MinSteps+1)
	pockets, ores := 0, 0
	for i := range steps {
		angle += (rng.Float64() - .5) * wc.TurnRate
		x, y, angle = w.stepWorm(cfg, state.offset, x, y, angle)
		radius := wormRadius(wc, state.biome.RadiusBonus, i)
		w.carveCave(cfg, int(x), int(y), radius, radius)
		if i%(steps/wc.Pockets+1) == steps/(2*wc.Pockets) && pockets < wc.Pockets {
			pockets++
			w.carvePocket(rng, cfg, state, int(x), int(y))
		}
		if i%wc.OreStride == wc.OreStride/2 && ores < max(1, wc.OrePerWorm/3) {
			if w.placeTunnelOre(int(x), int(y)+radius+1) {
				ores++
			}
		}
	}
}

func (w *World) stepWorm(cfg caveConfig, offset int, x, y, angle float64) (float64, float64, float64) {
	x += math.Cos(angle) * cfg.Worms.StepX
	y += math.Sin(angle) * cfg.Worms.StepY
	lo, hi := float64(cfg.cavernLine()+4), float64(w.upperCaveMaxY(cfg)-4)
	if y < lo || y > hi {
		angle = -angle
		y = float64(w.caveY(cfg, int(y)))
	}
	x = min(max(x, float64(offset+6)), float64(min(w.W, offset+district)-7))
	return x, y, angle
}

func wormRadius(wc wormConfig, bonus, step int) int {
	span := float64(wc.MaxRadius - wc.MinRadius)
	wave := (1 + math.Sin(float64(step)*.15)) * 0.5
	return wc.MinRadius + bonus + int(span*wave+0.5)
}

func (w *World) carvePocket(rng *rand.Rand, cfg caveConfig, state *districtCaves, x, y int) {
	wc := cfg.Worms
	rx := wc.PocketMinX + rng.IntN(wc.PocketMaxX-wc.PocketMinX+1) + state.biome.RadiusBonus
	ry := wc.PocketMinY + rng.IntN(wc.PocketMaxY-wc.PocketMinY+1)
	p := pocket{x, y, rx, ry}
	if len(state.cabinX) < maxCabinsPerDistrict && w.spacedCabin(state.cabinX, p.x) && w.placeCabin(rng, cfg, p) {
		state.cabinX = append(state.cabinX, p.x)
		return
	}
	w.carveCave(cfg, p.x, p.y, p.rx, p.ry)
	pt := Point{float64(p.x) + .5, float64(p.y) + .5}
	if state.torches < state.biome.PocketTorches && p.y >= cfg.cavernLine() && !w.solid(pt.X, pt.Y) {
		w.Torches = append(w.Torches, pt)
		state.torches++
	}
}

func (w World) spacedCabin(xs []int, x int) bool {
	for _, prev := range xs {
		if absInt(prev-x) < minCabinSpacing {
			return false
		}
	}
	return true
}

func (w *World) placeTunnelOre(x, y int) bool {
	if !w.canBury(x, y) {
		return false
	}
	w.Ore = append(w.Ore, Point{float64(x), float64(y)})
	w.keep[cell{x, y}] = true
	return true
}

// carveCave clears an ellipse clipped to the Stratum 2 cave band.
func (w *World) carveCave(cfg caveConfig, cx, cy, rx, ry int) {
	for y := max(cfg.cavernLine(), cy-ry); y <= min(w.upperCaveMaxY(cfg), cy+ry); y++ {
		dy := float64(y-cy) / float64(ry)
		for x := max(1, cx-rx); x <= min(w.W-2, cx+rx); x++ {
			dx := float64(x-cx) / float64(rx)
			if dx*dx+dy*dy <= 1 && !w.keep[cell{x, y}] {
				w.Rows[y][x] = '.'
			}
		}
	}
}

// solidShare reports the solid fraction of a box, used to keep cabins buried.
func (w World) solidShare(x0, y0, x1, y1 int) float64 {
	solid, total := 0, 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			total++
			if w.solid(float64(x), float64(y)) {
				solid++
			}
		}
	}
	return float64(solid) / float64(max(1, total))
}

func (w World) overlapsKeep(x0, y0, x1, y1 int) bool {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if w.keep[cell{x, y}] {
				return true
			}
		}
	}
	return false
}

// placeCabin builds a room at the pocket site if the area is still mostly rock.
func (w *World) placeCabin(rng *rand.Rand, cfg caveConfig, p pocket) bool {
	cc := cfg.Cabin
	x0, y0 := p.x-cc.Width/2, w.caveY(cfg, p.y-cc.Height/2)
	x1, y1 := x0+cc.Width-1, y0+cc.Height-1
	margin := max(8, cc.PassageLength+1)
	if x0 < margin || x1 >= w.W-margin || y1 > w.upperCaveMaxY(cfg) {
		return false
	}
	if w.Real && (x0/district != x1/district || x0%district < 195) {
		return false
	}
	if w.overlapsKeep(x0-cc.PassageLength, y0, x1+cc.PassageLength, y1) {
		return false
	}
	if w.solidShare(x0-4, y0-4, x1+4, y1+4) < cc.MinSolidShare {
		return false
	}
	w.buildCabin(cc, x0, y0, x1, y1, rng.IntN(2) == 0)
	return true
}

func (w *World) buildCabin(cc cabinConfig, x0, y0, x1, y1 int, doorLeft bool) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			edge := y == y0 || y == y1 || x == x0 || x == x1
			w.Rows[y][x] = '.'
			if edge {
				w.Rows[y][x] = 'b'
				// Later tunnels must not cut the walls or floor.
				w.keep[cell{x, y}] = true
			}
		}
	}
	door, out := x1, 1
	if doorLeft {
		door, out = x0, -1
	}
	for d := range cc.PassageLength {
		for y := y1 - cc.DoorHeight; y < y1; y++ {
			w.Rows[y][door+out*d] = '.'
		}
	}
	floor := float64(y1) - .5
	w.Caches = append(w.Caches, Cache{Point: Point{float64(x0+x1) / 2, floor}, Amber: cc.Amber, Gear: -1})
	ty := float64(y0+cc.TorchInsetY) + .5
	w.Torches = append(w.Torches,
		Point{float64(x0+cc.TorchInsetX) + .5, ty},
		Point{float64(x1-cc.TorchInsetX) + .5, ty},
	)
}
