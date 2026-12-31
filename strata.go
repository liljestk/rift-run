package main

import (
	"math/rand/v2"
	"slices"
)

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
		w.basin(116, 95, 16, 2, water)
		if w.Tier == depths {
			w.basin(244, 95, 14, 2, lava)
		}
		w.realHazards()
		return
	}
	rng := rand.New(rand.NewPCG(w.Seed, 109))
	for i := range w.Chart {
		x := i*district + spawnX - practiceWest
		y := roadY + practiceDepth
		for level := 1; level <= w.Tier; level++ {
			floor := roadY + level*56 + rng.IntN(10)
			hazard := water
			if level == depths {
				hazard = lava
			}
			layer := stratum{x, x + 119, floor, hazard, x + 48 + rng.IntN(21), 12 + level*7}
			w.gallery(layer, y, level)
			y = floor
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
	w.basin(l.Pool, l.Floor, l.Span, level*3, l.Hazard)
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
	w.clearBox(x-1, x+6, y+3, y+5)
	for j := y + 3; j < y+10; j++ {
		for col := x; col <= x+20; col++ {
			if w.Rows[j][col] == '.' {
				w.volume[cell{col, j}] = phase{water, 0}
			}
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
			w.volume[cell{col, y}] = phase{kind, 0}
		}
	}
}

func (w *World) arenaSources() {
	if w.Compact {
		w.basin(118, 95, 14, 4, water)
		w.basin(242, 95, 14, 4, lava)
		w.installSources(104, 95, 45)
		return
	}
	for i := range w.Chart {
		x := i * district
		// Open reservoirs above a dry causeway can spill onto the fight.
		w.clearBox(x+173, x+193, roadY-32, roadY-14)
		w.clearBox(x+242, x+259, roadY-32, roadY-14)
		w.basin(x+183, roadY-20, 17, 5, water)
		w.basin(x+251, roadY-20, 14, 4, lava)
		w.beam(x+174, x+192, roadY)
		w.beam(x+243, x+258, roadY)
		w.installSources(x+167, roadY, 34)
	}
}

func (w *World) installSources(start, y, spacing int) {
	for i, element := range content.Elements.Tools {
		x := start + i*spacing
		w.emitters = append(w.emitters, emitter{Point: Point{float64(x), float64(y - 2)}, Kind: i + 1})
		if element.ID == "fire" {
			for col := x - 7; col <= x+7; col++ {
				w.fuel[cell{col, y - 1}] = true
			}
		}
	}
}
