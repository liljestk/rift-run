// Server-only locomotion. Lengths are tiles, velocities are tiles per simulation tick.
package main

import "math"

const (
	hookReach  = 88
	minRope    = 3
	reelSpeed  = 1.22
	gravity    = .092
	jumpSpeed  = 1.87
	safeImpact = 2.78
	maxSpeed   = 4.9
	bodyHeight = 1.5
)

type movement struct {
	Anchor         *Point
	Length         float64
	Grounded       bool
	Facing         int
	Fall           int
	vx, vy         float64
	hooked, jumped bool
	grace, buffer  int
}

// Stop at the first occupied tile along the aim ray, excluding world boundaries.
func (p *Pilot) cast(w World) {
	p.castRay(w, p.input.Aim.X-p.X, p.input.Aim.Y-p.Y)
}

func (p *Pilot) castRay(w World, dx, dy float64) {
	d := math.Hypot(dx, dy)
	if d < .01 {
		return
	}
	for t := .25; t <= hookReach; t += .25 {
		hit := Point{p.X + t*dx/d, p.Y + t*dy/d}
		if hit.X < 0 || hit.X >= float64(w.W) || hit.Y < 0 || hit.Y >= float64(w.H) {
			return
		}
		if !w.solid(hit.X, hit.Y) {
			continue
		}
		p.Anchor = &hit
		p.Length = max(minRope, t-1)
		return
	}
}

// A touch climb probes a bounded fan, independently of the firing direction.
func (p *Pilot) climb(w World) {
	dir := axis(p.input.Right, p.input.Left)
	if dir == 0 {
		p.castRay(w, 0, -1)
		if p.Anchor != nil {
			return
		}
		dir = 1
	}
	for _, slope := range [...]float64{.58, .25, 1, 0, 1.6, -.25, -.58, -1} {
		p.castRay(w, dir*slope, -1)
		if p.Anchor != nil {
			return
		}
	}
}

func (p *Pilot) grapple(w World) {
	in := p.input
	assisted := in.Assist && in.Climb
	held := in.Hook || assisted
	if !held || p.Anchor != nil && !w.solid(p.Anchor.X, p.Anchor.Y) {
		p.Anchor = nil
	}
	if held && !p.hooked {
		if assisted {
			p.climb(w)
		} else {
			p.cast(w)
		}
	}
	p.hooked = held
}

func (p *Pilot) controls(w World) {
	in := p.input
	p.grapple(w)
	if p.Grounded {
		p.grace = 4
	} else {
		p.grace--
	}
	if in.Jump && !p.jumped {
		p.buffer = 4
	} else {
		p.buffer--
	}
	p.jumped = in.Jump
	if p.buffer > 0 && (p.grace > 0 || p.Anchor != nil) {
		p.vy = min(p.vy, -jumpSpeed)
		p.Anchor = nil
		p.grace = 0
		p.buffer = 0
		p.Grounded = false
	}
}

// Only constrain outward speed. A slack line leaves momentum untouched.
func (p *Pilot) tension() {
	if p.Anchor == nil {
		return
	}
	adjust := axis(p.input.Down, p.input.Up) * reelSpeed
	p.Length = max(minRope, min(hookReach, p.Length+adjust))
	dx, dy := p.X-p.Anchor.X, p.Y-p.Anchor.Y
	d := math.Hypot(dx, dy)
	if d < .001 {
		return
	}
	nx, ny := dx/d, dy/d
	outward := p.vx*nx + p.vy*ny
	excess := d + outward - p.Length
	if excess <= 0 {
		return
	}
	impulse := min(excess, max(0, outward)+reelSpeed)
	p.vx -= nx * impulse
	p.vy -= ny * impulse
}

func (p *Pilot) move(w World) {
	p.Fall = 0
	p.controls(w)
	dir := axis(p.input.Right, p.input.Left)
	if dir != 0 {
		p.Facing = int(dir)
	}
	if p.Grounded {
		speed := 1.02
		if p.input.Boost {
			speed = 1.65
		}
		p.vx = .71*p.vx + .29*speed*dir
	} else {
		p.vx = .995*p.vx + .058*dir
	}
	p.dash()
	p.vy += gravity
	p.tension()
	speed := math.Hypot(p.vx, p.vy)
	if speed > maxSpeed {
		p.vx *= maxSpeed / speed
		p.vy *= maxSpeed / speed
	}
	p.travel(w)
}

// Step over shallow changes in grade only while supported.
func (p *Pilot) stride(w World, x float64, supported bool) {
	if p.vx == 0 {
		return
	}
	front := x + math.Copysign(.75, p.vx)
	if !w.solid(front, p.Y) && !w.solid(front, p.Y+bodyHeight-.1) {
		p.X = x
		return
	}
	if supported && !w.solid(front, p.Y+bodyHeight-2.1) && !w.solid(front, p.Y-bodyHeight-2) && !w.solid(p.X, p.Y-bodyHeight-2) {
		p.Y -= 2
		p.X = x
		return
	}
	p.vx = 0
}

// Small steps avoid tunneling through one-tile ledges on a fast release.
func (p *Pilot) travel(w World) {
	supported := p.Grounded
	p.Grounded = false
	steps := max(1, math.Ceil(math.Hypot(p.vx, p.vy)*3))
	for range int(steps) {
		x := p.X + p.vx/steps
		p.stride(w, x, supported)
		y := p.Y + p.vy/steps
		if p.vy == 0 {
			continue
		}
		if !w.solid(p.X, y+math.Copysign(bodyHeight, p.vy)) {
			p.Y = y
			continue
		}
		if p.vy > 0 {
			p.Grounded = true
			if p.vy > safeImpact {
				p.Fall = int(math.Ceil((p.vy - safeImpact) * 41))
				p.markHit("fall", "", 0)
				p.hurt(p.Fall)
			}
		}
		p.vy = 0
	}
}
