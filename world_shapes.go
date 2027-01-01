// Diverse non-island terrain archetypes: ridges, caverns, canyons, calderas and ruins.
package main

import (
	"math"
	"math/rand/v2"
)

const surfaceBaseline = 450

func (w *World) fillCol(x, top, bottom int, mat byte) {
	if x < 0 || x >= w.W {
		return
	}
	for y := max(0, top); y < min(w.H, bottom); y++ {
		w.Rows[y][x] = mat
	}
}

func (w *World) carveEllipse(cx, cy, rx, ry int) {
	if rx <= 0 || ry <= 0 {
		return
	}
	for y := max(1, cy-ry); y <= min(w.H-2, cy+ry); y++ {
		dy := float64(y-cy) / float64(ry)
		for x := max(1, cx-rx); x <= min(w.W-2, cx+rx); x++ {
			dx := float64(x-cx) / float64(rx)
			if dx*dx+dy*dy <= 1 {
				w.Rows[y][x] = '.'
			}
		}
	}
}

func (w *World) arch(x1, x2, y, thick, sag int, mat byte) {
	span := max(1, x2-x1)
	for x := max(0, x1); x <= min(w.W-1, x2); x++ {
		t := float64(x-x1)/float64(span)*2 - 1
		top := y + int(float64(sag)*(t*t-1))
		w.fillCol(x, top, top+thick, mat)
	}
}

func (w *World) canBury(x, y int) bool {
	if x < 6 || x >= w.W-6 || y < 6 || y >= w.H-6 || w.Rows[y][x] != '#' {
		return false
	}
	return w.Compact || y < spawnY-48 || y > spawnY+8
}

func (w *World) addVein(rng *rand.Rand, x, y int) {
	if w.canBury(x, y) {
		w.Ore = append(w.Ore, Point{float64(x), float64(y)})
	}
	nx, ny := x+2+rng.IntN(3), y+rng.IntN(5)-2
	if w.canBury(nx, ny) {
		w.Ore = append(w.Ore, Point{float64(nx), float64(ny)})
	}
}

func (w *World) shapeDistrict(rng *rand.Rand, start, end int, biome string) {
	switch biome {
	case biomeCavern:
		w.carveCavern(rng, start, end)
	case biomeCanyon:
		w.carveCanyon(rng, start, end)
	case biomeVolcanic:
		w.carveVolcanic(rng, start, end)
	case biomeRuins:
		w.carveRuins(rng, start, end)
	default:
		w.carveAlpine(rng, start, end)
	}
}

func (w *World) carveAlpine(rng *rand.Rand, start, end int) {
	p1 := rng.Float64() * 6.28
	p2 := rng.Float64() * 6.28
	base := surfaceBaseline - 125
	if w.Compact {
		base = w.H - 42
	}
	for x := start; x < end; x++ {
		ridge := base + int(34*math.Sin(float64(x)/55+p1)+18*math.Cos(float64(x)/21+p2))
		w.fillCol(x, ridge, w.H, '#')
		if x%28 == 0 && ridge+16 < w.H {
			w.anchors[cell{x, ridge + 16}] = true
		}
	}
	for x := start + 52; x < end-40; x += 88 + rng.IntN(48) {
		cy := base + 14 + rng.IntN(46)
		w.carveEllipse(x, cy, 24+rng.IntN(18), 11+rng.IntN(8))
	}
	for x := start + 48; x < end-48; x += 96 + rng.IntN(55) {
		top := 56 + rng.IntN(max(18, base-108))
		w.shelf(rng, x, top, 14+rng.IntN(12), 12+rng.IntN(10))
		w.addVein(rng, x, top+5)
		w.addVein(rng, x, surfaceBaseline-14)
	}
}

func (w *World) carveCavern(rng *rand.Rand, start, end int) {
	p1 := rng.Float64() * 6.28
	p2 := rng.Float64() * 6.28
	ceilBase, floorBase := 96, surfaceBaseline-110
	if w.Compact {
		ceilBase, floorBase = 34, w.H-38
	}
	for x := start; x < end; x++ {
		roof := ceilBase + int(22*math.Sin(float64(x)/46+p1)+9*math.Cos(float64(x)/14+p2))
		floor := floorBase + int(24*math.Cos(float64(x)/52+p2)+8*math.Sin(float64(x)/19+p1))
		if x >= 26 {
			w.fillCol(x, 0, roof, '#')
		}
		w.fillCol(x, floor, w.H, '#')
		if x%26 == 0 {
			if x >= 26 {
				w.anchors[cell{x, max(4, roof-8)}] = true
			}
			w.anchors[cell{x, min(w.H-6, floor+10)}] = true
		}
	}
	for x := start + 64; x < end-56; x += 92 + rng.IntN(44) {
		w.carveCavernDetail(rng, x, ceilBase, floorBase)
	}
}

func (w *World) carveCavernDetail(rng *rand.Rand, x, ceilBase, floorBase int) {
	if rng.IntN(2) == 0 {
		top := ceilBase - 8
		h := 22 + rng.IntN(22)
		for dx := -7; dx <= 7; dx++ {
			taper := h * (8 - absInt(dx)) / 8
			w.fillCol(x+dx, top, top+taper, '#')
		}
	} else {
		mid := (ceilBase + floorBase) / 2
		w.fillCol(x-5, ceilBase-6, floorBase+8, '#')
		w.fillCol(x-4, ceilBase-6, floorBase+8, '#')
		w.fillCol(x-3, ceilBase-6, floorBase+8, '#')
		w.fillCol(x-2, ceilBase-6, floorBase+8, '#')
		w.carveEllipse(x, mid+rng.IntN(16)-8, 12, 10)
	}
	w.carveEllipse(x+28, floorBase+22, 26, 12)
	w.addVein(rng, x-4, ceilBase-14)
	w.addVein(rng, x+10, floorBase+12)
}

func (w *World) carveCanyon(rng *rand.Rand, start, end int) {
	floor := surfaceBaseline - 58
	if w.Compact {
		floor = w.H - 28
	}
	for x := start; x < end; x++ {
		y := floor + int(6*math.Sin(float64(x)/28))
		w.fillCol(x, y, w.H, '#')
		if x%30 == 0 {
			w.anchors[cell{x, min(w.H-6, y+8)}] = true
		}
	}
	x := start + 24
	for x < end-70 {
		mesaW := 52 + rng.IntN(54)
		mesaTop := max(54, floor-66-rng.IntN(74))
		if w.Compact {
			mesaW = 38 + rng.IntN(28)
			mesaTop = max(34, floor-34-rng.IntN(24))
		}
		for mx := x; mx < min(end-12, x+mesaW); mx++ {
			step := 0
			if mx-x < 10 || x+mesaW-mx < 10 {
				step = 12
			}
			w.fillCol(mx, mesaTop+step, w.H, '#')
			if (mx-x)%24 == 12 {
				w.anchors[cell{mx, mesaTop + step + 14}] = true
			}
		}
		w.addVein(rng, x+mesaW/2, mesaTop+22)
		gap := 38 + rng.IntN(36)
		if x+mesaW+gap < end-20 {
			w.arch(x+mesaW-6, x+mesaW+gap+6, mesaTop+18, 7, 10, '#')
		}
		x += mesaW + gap
	}
}

func (w *World) carveVolcanic(rng *rand.Rand, start, end int) {
	floor := surfaceBaseline - 68
	if w.Compact {
		floor = w.H - 30
	}
	mid := (start + end) / 2
	span := max(1, (end-start)/2)
	for x := start; x < end; x++ {
		d := float64(x-mid) / float64(span)
		rim := int(58 * d * d)
		if w.Compact {
			rim = int(22 * d * d)
		}
		y := floor - rim + int(9*math.Sin(float64(x)/17))
		w.fillCol(x, y, w.H, '#')
		if x%26 == 0 {
			w.anchors[cell{x, min(w.H-6, y+10)}] = true
		}
	}
	for x := start + 54; x < end-54; x += 64 + rng.IntN(34) {
		spireH := 62 + rng.IntN(72)
		if w.Compact {
			spireH = 26 + rng.IntN(26)
		}
		baseW := 10 + rng.IntN(8)
		for dx := -baseW; dx <= baseW; dx++ {
			h := spireH * (baseW + 1 - absInt(dx)) / (baseW + 1)
			w.fillCol(x+dx, floor-h, floor+14, '#')
		}
		w.anchors[cell{x, floor - spireH/3}] = true
		w.addVein(rng, x, floor-spireH/2)
	}
	for x := start + 90; x < end-90; x += 130 {
		w.carveEllipse(x, floor+20, 34, 11)
	}
}

func (w *World) carveRuins(rng *rand.Rand, start, end int) {
	floor := surfaceBaseline - 86
	if w.Compact {
		floor = w.H - 34
	}
	for x := start; x < end; x++ {
		y := floor + int(10*math.Sin(float64(x)/40))
		w.fillCol(x, y, w.H, '#')
		if x%28 == 0 {
			w.anchors[cell{x, min(w.H-6, y+10)}] = true
		}
	}
	decks := []int{spawnY - 46, spawnY + 42}
	if w.Compact {
		decks = []int{50, 126}
	}
	for _, dy := range decks {
		for x := start + 30; x < end-64; x += 98 + rng.IntN(42) {
			span := 44 + rng.IntN(32)
			w.arch(x, min(end-14, x+span), dy, 6, 0, '#')
			for px := x + 4; px <= min(end-16, x+span-4); px += span - 8 {
				w.fillCol(px-2, dy, floor+12, '#')
				w.fillCol(px-1, dy, floor+12, '#')
				w.fillCol(px, dy, floor+12, '#')
				w.anchors[cell{px, dy + 8}] = true
			}
		}
	}
	for x := start + 80; x < end-80; x += 120 {
		w.carveEllipse(x, floor+26, 28, 14)
	}
	for x := start + 44; x < end-44; x += 110 {
		w.addVein(rng, x, surfaceBaseline-12)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
