// NPC environment interactions: blast reactions, snow/sand disturbance, tree felling, cover and scavenging.
package main

import "math"

func (r *Raid) reactToBlasts() {
	for _, bl := range r.blasts {
		if bl.Age != 1 || bl.Radius < 3 {
			continue
		}
		reach := float64(bl.Radius)*6 + 24
		for i := range r.Drones {
			d := &r.Drones[i]
			if d.distance(bl.Point) > reach {
				continue
			}
			spec := specFor(d.Kind)
			if d.Neutral {
				d.lastSeen = bl.Point
				d.provoked = max(d.provoked, 90)
				d.memory = spec.MemoryTicks
				continue
			}
			if d.memory < spec.MemoryTicks/2 {
				d.lastSeen = bl.Point
				d.memory = spec.MemoryTicks
			}
		}
	}
}

func (r *Raid) disturbGround(p Point, radius int) {
	cx, cy := int(p.X), int(p.Y)
	for dx := -radius; dx <= radius; dx++ {
		for dy := 0; dy <= 2; dy++ {
			r.wake(cx+dx, cy+dy)
		}
	}
}

func (r *Raid) thrusterWash(p Point) {
	cx, cy := int(p.X), int(p.Y)
	for dy := 1; dy <= 5; dy++ {
		if r.solid(p.X, float64(cy+dy)) {
			r.wake(cx, cy+dy)
			r.wake(cx-1, cy+dy)
			r.wake(cx+1, cy+dy)
			return
		}
	}
}

func (r *Raid) colossusCrushEnv(b *Drone, dir float64) {
	ahead := Point{b.X + dir*(b.Radius+0.5), b.Y - 0.5}
	r.trunk(ahead)
	if r.Ticks%8 == 0 && math.Abs(b.VX) > 0.04 {
		r.disturbGround(Point{b.X, math.Round(b.Y + hullFor(b).sole)}, 2)
	}
	base := b.Y
	if b.Grounded {
		base = math.Round(b.Y + hullFor(b).sole)
	}
	if r.solid(ahead.X, base-0.3) && !r.solid(ahead.X+dir*1.4, base-0.3) && r.Ticks%10 == 0 {
		r.dig(Point{ahead.X, base - 0.3})
		r.dig(Point{ahead.X, base - 1.3})
		r.disturbGround(ahead, 2)
	}
}

func (r *Raid) findNearbyLoot(from Point, maxDist float64) (Point, bool) {
	best := Point{}
	bestD := maxDist
	for _, o := range r.Ore {
		if r.solid(o.X, o.Y) {
			continue
		}
		if d := from.distance(o); d < bestD {
			bestD = d
			best = o
		}
	}
	for _, c := range r.Caches {
		if r.solid(c.X, c.Y) {
			continue
		}
		if d := from.distance(c.Point); d < bestD {
			bestD = d
			best = c.Point
		}
	}
	return best, bestD < maxDist
}

func (r *Raid) coverDirection(b *Drone, target *Pilot) float64 {
	away := -faceToward(b.X, target.X)
	for step := 2.0; step <= 8.0; step += 2.0 {
		probe := Point{b.X + away*step, b.Y - 0.4}
		if !r.solid(probe.X, probe.Y) && !r.clearLine(probe, target.Point) {
			return away
		}
	}
	return away
}
