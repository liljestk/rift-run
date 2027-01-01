// Shared loose-body motion. Sleeping loot wakes when its floor disappears or a blast hits it.
package main

import "math"

type dynamics struct {
	rubble       []Chunk
	impulses     []shock
	moving, next map[Point]Point
}
type shock struct {
	Point
	reach float64
}

func (r *Raid) loose() {
	if r.moving == nil {
		r.moving = make(map[Point]Point)
		r.next = make(map[Point]Point)
	}
	clear(r.next)
	for i := range r.Caches {
		c := &r.Caches[i]
		c.Point = r.roll(c.Point)
	}
	for _, items := range [][]Point{r.Ore, r.Cores} {
		for i, p := range items {
			items[i] = r.roll(p)
		}
	}
	r.moving, r.next = r.next, r.moving
	r.impulses = r.impulses[:0]
}
func (r *Raid) roll(p Point) Point {
	if r.solid(p.X, p.Y) {
		return p
	}
	v := r.moving[p]
	for _, b := range r.impulses {
		if math.Abs(b.X-p.X) > b.reach {
			continue
		}
		if d := b.distance(p); d < b.reach {
			force := 1 - d/b.reach
			v.X += force * (p.X - b.X) / max(1, d) * 1.8
			v.Y -= force * 1.6
		}
	}
	if v == (Point{}) && r.solid(p.X, p.Y+1) {
		return p
	}
	v.Y = min(2.6, max(-2.6, v.Y+.093))
	v.X = min(2.6, max(-2.6, v.X)) * .98
	steps := math.Ceil(2 * max(math.Abs(v.X), math.Abs(v.Y)))
	for range int(steps) {
		dx, dy := v.X/steps, v.Y/steps
		if !r.solid(p.X+dx, p.Y) {
			p.X += dx
		} else {
			v.X *= -.4
		}
		if r.solid(p.X, p.Y+dy) || dy > 0 && r.solid(p.X, p.Y+dy+.8) {
			v.X *= .64
			v.Y *= -.31
			if math.Abs(v.Y) < .13 {
				v.Y = 0
			}
			break
		}
		p.Y += dy
	}
	if math.Abs(v.X)+math.Abs(v.Y) > .04 {
		r.next[p] = v
	}
	return p
}

type Chunk struct {
	Point
	Kind     string
	Size     float64
	Age, ID  int
	velocity Point
	owner    *Pilot
}

const chunkLimit = 96

func (r *Raid) fragment(p, v Point, kind string, size float64) {
	r.fragmentBy(p, v, kind, size, nil)
}

func (r *Raid) fragmentBy(p, v Point, kind string, size float64, owner *Pilot) {
	if len(r.rubble) >= chunkLimit {
		return
	}
	r.serial++
	r.rubble = append(r.rubble, Chunk{Point: p, velocity: v, Kind: kind, Size: size, ID: r.serial, owner: owner})
}
func (r *Raid) debris() {
	for i := len(r.rubble) - 1; i >= 0; i-- {
		b := r.rubble[i]
		if !r.tumble(&b) {
			r.rubble[i] = b
			continue
		}
		end := len(r.rubble) - 1
		r.rubble[i] = r.rubble[end]
		r.rubble = r.rubble[:end]
	}
}
func (r *Raid) tumble(b *Chunk) bool {
	b.Age++
	if b.Age > 180 {
		return true
	}
	b.velocity.Y = min(3.6, b.velocity.Y+.085)
	speed := math.Hypot(b.velocity.X, b.velocity.Y)
	steps := max(1, math.Ceil(speed*2))
	for range int(steps) {
		b.X += b.velocity.X / steps
		b.Y += b.velocity.Y / steps
		hit := b.Point
		if b.velocity.Y > 0 {
			hit.Y += b.Size * .65
		}
		ground := r.solid(hit.X, hit.Y)
		if !ground && !r.crush(b, speed) {
			continue
		}
		if ground && heavyChunk(b.Kind) && b.Size >= 2 && speed > 1.3 {
			r.craterBy(hit, min(5, int(b.Size)), b.owner)
			r.shatter(b, hit, speed)
		}
		if len(r.blasts) < flashLimit {
			r.blasts = append(r.blasts, Blast{Point: b.Point, Radius: max(1, int(b.Size)), ID: b.ID, Material: b.Kind})
		}
		return true
	}
	return false
}
func (r *Raid) shatter(b *Chunk, hit Point, speed float64) {
	pieces := min(3, max(2, int(b.Size)))
	child := max(.75, b.Size*.46)
	for i := range pieces {
		spread := float64(i)*1.05 - float64(pieces-1)*.52
		vx := b.velocity.X*.35 + spread*.55
		vy := -min(1.4, .45+speed*.32+float64(i%2)*.22)
		r.fragmentBy(Point{hit.X + spread*.4, hit.Y - .9}, Point{vx, vy}, b.Kind, child, b.owner)
	}
}
func (r *Raid) crush(b *Chunk, speed float64) bool {
	if speed < .65 || b.Age < 3 {
		return false
	}
	reach := 1.45 + b.Size*.8
	crushed := r.crushEnemies(b, speed, reach)
	// Resolve every pilot and gate in reach before reporting the impact.
	for _, p := range r.Players {
		if p.Status != "live" {
			continue
		}
		if p.Hunter != nil && p.Hunter.distance(b.Point) < reach+.45 {
			r.hitHunter(b.owner, p, min(65, int(10+speed*b.Size*16)), b.Point, "")
			crushed = true
		}
		if p.distance(b.Point) < reach {
			killerID := ""
			if b.owner != nil && b.owner != p {
				killerID = r.pilotID(b.owner)
			}
			r.inflict(p, min(65, int(4+speed*b.Size*4)), b.velocity.X, b.velocity.Y, "collapse", killerID, 0)
			poise := p.poise()
			p.vx += b.velocity.X * .33 * poise
			crushed = true
		}
	}
	return r.crushGates(b, speed) || crushed
}

func (r *Raid) crushEnemies(b *Chunk, speed, reach float64) bool {
	dmg := min(75, int(10+speed*b.Size*16))
	owner := r.liveOwner(b.owner)
	hit := false
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		if d.distance(b.Point) >= reach+.35 {
			continue
		}
		deal := dmg
		if d.durable() {
			// Durable targets take heavy impact damage without instant removal.
			deal = min(45, min(deal, max(1, d.HP-1)))
		}
		r.damageDroneDirect(i, deal, b.velocity.X*0.6, b.velocity.Y*0.6, owner, true, true)
		hit = true
	}
	return hit
}
func (r *Raid) localChunks(p Point) []Chunk {
	var out []Chunk
	for _, b := range r.rubble {
		if b.distance(p) < 180 {
			out = append(out, b)
		}
	}
	return out
}
