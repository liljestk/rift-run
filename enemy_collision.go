// Terrain clearance is independent of the circular combat hitbox.
package main

import "math"

const contactEpsilon = 1e-6

type enemyHull struct{ half, top, sole float64 }

// Model dimensions at six pixels per tile, including the boot sole.
func hullFor(b *Drone) enemyHull {
	s := b.Scale / 6
	switch b.Kind {
	case "walker":
		return enemyHull{5 * s, 15 * s, 10.6 * s}
	case "sniper":
		return enemyHull{5 * s, 15 * s, 10.9 * s}
	case "leaper", "stalker":
		return enemyHull{7 * s, 8 * s, 9.6 * s}
	case "colossus":
		return enemyHull{9 * s, 16.5 * s, 14.9 * s}
	case "turret", "outpost_turret":
		return enemyHull{10 * s, 9 * s, 7.7 * s}
	case "mite":
		return enemyHull{6 * s, 5 * s, 4 * s}
	case "skitter":
		return enemyHull{5 * s, 5 * s, 5 * s}
	case "wraith":
		return enemyHull{5.5 * s, 14 * s, 10.5 * s}
	case "wyrm":
		return enemyHull{14 * s, 12 * s, 12 * s}
	case "drifter":
		return enemyHull{8 * s, 8 * s, 11 * s}
	case "sentry":
		return enemyHull{11 * s, 9 * s, 9 * s}
	default:
		return enemyHull{12 * s, 7 * s, 7 * s}
	}
}

func (w *World) fitsEnemy(h enemyHull, x, y float64) bool {
	for row := math.Floor(y - h.top + contactEpsilon); row < y+h.sole-contactEpsilon; row++ {
		for col := math.Floor(x - h.half + contactEpsilon); col < x+h.half-contactEpsilon; col++ {
			if w.solid(col, row) {
				return false
			}
		}
	}
	return true
}

// Also recover from loose material settling around an existing unit.
func (w *World) clearEnemy(b *Drone, h enemyHull) bool {
	if w.fitsEnemy(h, b.X, b.Y) {
		return true
	}
	for i := 0; i <= 6; i++ {
		y := math.Floor(b.Y+h.sole-contactEpsilon) - float64(i) - h.sole
		if w.fitsEnemy(h, b.X, y) {
			b.Y = y
			return true
		}
	}
	return false
}

func (w *World) placeEnemy(b *Drone) bool {
	h := hullFor(b)
	switch b.Kind {
	case "digger", "wyrm":
		return true
	case "turret", "outpost_turret":
		b.Y = math.Floor(b.Y) + 1 - h.sole
	case "walker", "sniper", "leaper", "stalker", "colossus", "skitter", "wraith":
		b.Y = math.Floor(b.Y) + 1 - h.sole
		b.Grounded = true
		return w.clearEnemy(b, h)
	}
	return w.fitsEnemy(h, b.X, b.Y)
}

func (r *Raid) applyFlightStep(b *Drone) {
	h := hullFor(b)
	if !r.clearEnemy(b, h) {
		return
	}
	if r.fitsEnemy(h, b.X+b.VX, b.Y) {
		b.X += b.VX
	} else {
		b.VX *= -0.35
	}
	if r.fitsEnemy(h, b.X, b.Y+b.VY) {
		b.Y += b.VY
	} else {
		b.VY *= -0.35
	}
}

func (r *Raid) walkHorizontal(b *Drone, h enemyHull) {
	steps := max(1, int(math.Ceil(math.Abs(b.VX)*2)))
	dx := b.VX / float64(steps)
	for range steps {
		x := b.X + dx
		if r.fitsEnemy(h, x, b.Y) {
			b.X = x
		} else if b.Grounded && r.fitsEnemy(h, b.X, b.Y-1) && r.fitsEnemy(h, x, b.Y-1) {
			b.X = x
			b.Y--
		} else {
			b.VX = 0
			return
		}
	}
}

func (r *Raid) groundPhysics(b *Drone) {
	h := hullFor(b)
	if !r.clearEnemy(b, h) {
		return
	}
	wasAir := !b.Grounded && b.VY > 0.45
	b.VY = min(1.8, b.VY+0.085)
	r.walkHorizontal(b, h)
	b.Grounded = false
	steps := max(1, int(math.Ceil(math.Abs(b.VY)*2)))
	dy := b.VY / float64(steps)
	for range steps {
		if r.fitsEnemy(h, b.X, b.Y+dy) {
			b.Y += dy
			continue
		}
		if dy > 0 {
			b.Y = math.Floor(b.Y+dy+h.sole-contactEpsilon) - h.sole
			b.Grounded = true
			if wasAir {
				r.disturbGround(Point{b.X, math.Round(b.Y + h.sole)}, 1)
			}
		} else {
			b.Y = math.Ceil(b.Y+dy-h.top+contactEpsilon) + h.top
		}
		b.VY = 0
		return
	}
}
