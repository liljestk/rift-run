// Floating shelves have buried anchors. Only inspect rock bordering a fresh excavation.
package main

import (
	"math"
	"slices"
)

type Pine struct {
	Point
	Height int
}

func (w *World) plant() {
	w.pines = make(map[int][]Pine)
	limit := w.H
	if !w.Compact {
		limit = content.Caves.cavernLine()
	}
	for y, row := range w.Rows {
		if y >= limit {
			break
		}
		for x, m := range row {
			if m != 's' || y < 11 {
				continue
			}
			hash := (uint64(x)*73856093 ^ uint64(y)*19349663 ^ w.Seed) * 2654435761
			if x%8 != int(((uint64(x/8)*39823^uint64(y)^w.Seed)*2654435761)>>8%5)+1 {
				continue
			}
			w.pines[x] = append(w.pines[x], Pine{Point{float64(x) + .5, float64(y)}, 5 + int(hash>>10%7)})
		}
	}
}
func (w World) forest(x, y int) []Pine {
	var out []Pine
	for i := x - 3; i < x+viewWidth+4; i++ {
		for _, t := range w.pines[i] {
			if int(t.Y) >= y && int(t.Y)-t.Height < y+viewHeight {
				out = append(out, t)
			}
		}
	}
	return out
}
func (w World) trunk(p Point) bool {
	for _, t := range w.pines[int(p.X)] {
		if p.Y < t.Y && t.Y-p.Y < float64(t.Height) {
			return true
		}
	}
	return false
}
func (w World) floraMaterial(x int) (string, string) {
	switch w.biomeAt(x) {
	case biomeVolcanic:
		return "rock", "rock"
	case biomeRuins:
		return "metal", "scrap"
	default:
		return "wood", "wood"
	}
}

func (r *Raid) breakTrees(p Point, radius int) {
	for x := int(p.X) - radius - 2; x <= int(p.X)+radius+2; x++ {
		if len(r.pines[x]) == 0 {
			continue
		}
		r.pines[x] = slices.DeleteFunc(r.pines[x], func(t Pine) bool {
			dy := max(0., t.Y-float64(t.Height)-p.Y, p.Y-t.Y)
			struck := radius >= 5 && math.Hypot(p.X-t.X, dy) <= float64(radius)
			if !struck && r.solid(t.X, t.Y+.5) && r.solid(t.X, t.Y+1) {
				return false
			}
			dir := 1.0
			if t.X < p.X {
				dir = -1.0
			}
			blastMat, chunkMat := r.floraMaterial(int(t.X))
			r.emitBlast(Point{t.X, t.Y - float64(t.Height)*.4}, 1, blastMat)
			for j := range 2 {
				vx := dir*(.3+float64(j)*.22) + float64(j%2*2-1)*.18
				vy := -.42 - .22*float64(j)
				r.fragment(Point{t.X, t.Y - 1.5 - float64(j)*2.2}, Point{vx, vy}, chunkMat, .65+float64(j%2)*.22)
			}
			return true
		})
	}
}
func (r *Raid) demolishBy(p Point, radius int, owner *Pilot) {
	r.demolishScaled(p, radius, owner, 1)
}

func (r *Raid) demolishScaled(p Point, radius int, owner *Pilot, structScale float64) {
	eff := float64(radius) * max(1.0, structScale)
	r.Sites = slices.DeleteFunc(r.Sites, func(s Site) bool {
		span, h, threshold := s.effSpan(), s.effHeight(), s.effThreshold()
		if math.Abs(p.X-s.X) > float64(span+radius) || p.Y < s.Y-float64(h+radius) || p.Y > s.Y+float64(radius) {
			return false
		}
		x, y := int(s.X), int(s.Y)
		supports := 0
		for i := max(0, x-span); i <= min(r.W-1, x+span); i++ {
			if r.Rows[y][i] == 'b' && y+1 < r.H && r.Rows[y+1][i] == '#' {
				supports++
			}
		}
		if eff < float64(threshold) && supports >= span {
			return false
		}
		for j := max(0, y-h); j <= min(r.H-1, y); j++ {
			for i := max(0, x-span); i <= min(r.W-1, x+span); i++ {
				if r.Rows[j][i] == 'b' && !r.isHardAnchored(cell{i, j}) {
					r.Rows[j][i] = '.'
					r.wake(i, j-1)
				}
			}
		}
		r.collapseSite(s, p, span, h, owner)
		return true
	})
}
func (r *Raid) collapseSite(s Site, blast Point, span, h int, owner *Pilot) {
	if len(r.impulses) < 16 {
		r.impulses = append(r.impulses, shock{Point{s.X, s.Y - float64(h)*.5}, float64(span + 8)})
	}
	mat := "wood"
	if s.Base {
		mat = "brick"
	}
	r.emitBlast(Point{s.X, s.Y - float64(h)*.45}, max(6, span/2), mat)
	step := 4
	if s.Base {
		step = 5
	}
	for i := -span; i <= span; i += step {
		px := s.X + float64(i)
		push := (px - blast.X) / max(6., float64(span))
		kind, size := "panel", 1.55
		switch (i + span) % 3 {
		case 0:
			kind, size = "slab", 2.1
		case 1:
			kind, size = "beam", 1.65
		default:
			if !s.Base {
				kind, size = "wood", 1.4
			}
		}
		py := s.Y - float64(h) + float64((i+span)%5)*1.4
		vy := -.75 - math.Abs(math.Cos(float64(i)*.45))*.75
		r.fragmentBy(Point{px, py}, Point{push*1.45 + float64(i%3-1)*.25, vy}, kind, size, owner)
	}
}

func (r *Raid) eject(at Point, radius int) { r.ejectBy(at, radius, nil) }

func (r *Raid) ejectBy(at Point, radius int, owner *Pilot) {
	r.ejectMaterial(at, radius, "rock", owner)
}

func (r *Raid) dig(p Point) { r.digBy(p, nil) }

func (r *Raid) digBy(p Point, owner *Pilot) {
	r.emitVibration(p, 2)
	r.World.dig(p)
	r.fractureBy(p, 3, owner)
}

func (r *Raid) fracture(p Point, radius int) { r.fractureBy(p, radius, nil) }

func (r *Raid) fractureBy(p Point, radius int, owner *Pilot) {
	r.fractureScaled(p, radius, owner, 1)
}

func (r *Raid) fractureScaled(p Point, radius int, owner *Pilot, structScale float64) {
	r.cutStationsBy(p, radius, owner)
	r.hitFortFeatures(p, float64(radius), owner)
	if radius >= 3 && len(r.impulses) < 16 {
		r.impulses = append(r.impulses, shock{p, float64(radius + 5)})
	}
	r.detachBy(p, r.biomeFractureRadius(p, radius), owner)
	r.breach(p, radius)
	r.breakTrees(p, radius)
	r.demolishScaled(p, radius, owner, structScale)
}
func (r *Raid) rock(c cell) bool {
	return c.x >= 0 && c.x < r.W && c.y >= 0 && c.y < r.H && r.Rows[c.y][c.x] == '#'
}
func (r *Raid) detachBy(p Point, radius int, owner *Pilot) {
	seen := make(map[cell]int)
	for y := int(p.Y) - radius - 1; y <= int(p.Y)+radius+1; y++ {
		for x := int(p.X) - radius - 1; x <= int(p.X)+radius+1; x++ {
			d := math.Hypot(float64(x)+.5-p.X, float64(y)+.5-p.Y)
			c := cell{x, y}
			if d > float64(radius)+1.1 || !r.rock(c) || seen[c] != 0 {
				continue
			}
			if len(seen) > 1200 {
				return
			}
			cells := r.island(c, seen)
			if len(cells) > 0 {
				r.releaseBy(cells, owner)
			}
		}
	}
}
func (r *Raid) island(start cell, seen map[cell]int) []cell {
	queue := []cell{start}
	group := len(seen) + 1
	seen[start] = group

	for i := 0; i < len(queue); i++ {
		c := queue[i]
		if len(queue) > 1200 {
			return nil
		}
		if c.y == r.H-1 || r.anchors[c] || r.isHardAnchored(c) {
			return nil
		}
		for _, n := range []cell{{c.x - 1, c.y}, {c.x + 1, c.y}, {c.x, c.y - 1}, {c.x, c.y + 1}} {
			if r.isHardAnchored(n) {
				return nil
			}
			if !r.rock(n) {
				continue
			}
			// A prior search left in the terrain already reached support.
			if seen[n] != 0 && seen[n] != group {
				return nil
			}
			if seen[n] == group {
				continue
			}
			seen[n] = group
			queue = append(queue, n)
		}
	}

	return queue
}
func (r *Raid) release(cells []cell) { r.releaseBy(cells, nil) }

func (r *Raid) releaseBy(cells []cell, owner *Pilot) {
	iceCount := 0
	kept := cells[:0]
	for _, c := range cells {
		if r.isHardAnchored(c) {
			continue
		}
		kept = append(kept, c)
		if r.substance(c) == frost {
			iceCount++
		}
		r.Rows[c.y][c.x] = '.'
		r.wake(c.x, c.y-1)
		if len(r.pines[c.x]) > 0 && c.y > 0 && r.Rows[c.y-1][c.x] == 's' {
			r.breakTrees(Point{float64(c.x), float64(c.y)}, 0)
		}
	}
	if len(kept) == 0 {
		return
	}
	kind := "rock"
	if iceCount*2 >= len(kept) {
		kind = "ice"
	}
	for i := 0; i < len(kept); i += 55 {
		c := kept[i]
		size := max(.7, math.Sqrt(float64(min(55, len(kept)-i)))*.57)
		r.fragmentBy(Point{float64(c.x) + .5, float64(c.y) + .5}, Point{float64(c.x%7-3) * .07, 0}, kind, size, owner)
	}
}
