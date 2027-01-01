// Local gravity resolves disturbed snow and sand without scanning the world every tick.
package main

import "math"

type cell struct{ x, y int }

const queueLimit = 12000

func isSandy(biome string, x, y, h int) bool {
	if biome == biomeCanyon && (x/14)%3 != 0 {
		return true
	}
	if biome == biomeAlpine && x%district > 398 {
		return true
	}
	return y > h*2/3 && (biome == biomeVolcanic || biome == biomeAlpine || biome == biomeRuins)
}

func (w *World) sediment() {
	surfaceLimit := w.H
	if !w.Compact {
		surfaceLimit = content.Caves.cavernLine()
	}
	for y := 1; y < w.H; y++ {
		for x, v := range w.Rows[y] {
			if v != '#' || w.Rows[y-1][x] != '.' {
				continue
			}
			if isSandy(w.biomeAt(x), x, y, w.H) {
				for i := y; i < min(y+4, w.H) && w.Rows[i][x] == '#'; i++ {
					w.Rows[i][x] = 'a'
				}
			} else if y < surfaceLimit {
				w.Rows[y][x] = 's'
			}
		}
	}
}
func (w *World) wake(x, y int) {
	if x < 0 || x >= w.W || y < 0 || y >= w.H-1 || len(w.settling) >= queueLimit {
		return
	}
	v := w.Rows[y][x]
	if v == 'a' || v == 's' {
		w.settling = append(w.settling, cell{x, y})
	}
}
func (w *World) dig(p Point) {
	for y := max(0, int(p.Y)-3); y <= min(w.H-1, int(p.Y)+3); y++ {
		for x := max(0, int(p.X)-3); x <= min(w.W-1, int(p.X)+3); x++ {
			if math.Hypot(float64(x)+.5-p.X, float64(y)+.5-p.Y) >= 3 {
				continue
			}
			w.Rows[y][x] = '.'
			for i := -1; i <= 1; i++ {
				w.wake(x+i, y-1)
			}
		}
	}
}
func (w *World) settle() {
	count := min(len(w.settling), 1400)
	for _, v := range w.settling[:count] {
		material := w.Rows[v.y][v.x]
		if material != 's' && material != 'a' {
			continue
		}
		w.fall(v, material)
	}
	w.settling = w.settling[count:]
}
func (w *World) fall(v cell, m byte) {
	dx := 1 - 2*((v.x+v.y)%2)
	for _, offset := range []int{0, dx, -dx} {
		x := v.x + offset
		if x < 0 || x >= w.W || w.Rows[v.y+1][x] != '.' {
			continue
		}
		if offset != 0 && (m == 's' || w.Rows[v.y][x] != '.') {
			continue
		}
		w.Rows[v.y][v.x] = '.'
		w.Rows[v.y+1][x] = m
		w.wake(x, v.y+1)
		for i := -1; i <= 1; i++ {
			w.wake(v.x+i, v.y-1)
		}
		return
	}
}
