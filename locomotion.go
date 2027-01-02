// Pilot terrain collision and smooth step-up / step-down locomotion on uneven ground.
package main

import "math"

const (
	bodyHalf    = .45 // horizontal half-width (matches visual torso and fits 1-tile rope drops)
	headHalf    = .35 // narrower ceiling probe avoids corner-snagging in tight cave roofs
	maxStepUp   = 2   // max grounded step-up in tiles (tries 1 tile first, then 2)
	maxStepDown = 2   // max grounded step-down in tiles to follow uneven cave slopes
)

func (w World) groundAt(x, footY float64) bool {
	return w.solid(x, footY) || w.solid(x-bodyHalf, footY) || w.solid(x+bodyHalf, footY)
}

func (w World) ceilingAt(x, headY float64) bool {
	return w.solid(x, headY) || w.solid(x-headHalf, headY) || w.solid(x+headHalf, headY)
}

// Check 3-tile pilot clearance (2*bodyHeight) at candidate center ny.
func (p *Pilot) canStandAt(w World, x, front, ny float64) bool {
	head := ny - bodyHeight + .1
	shin := ny + bodyHeight - .1
	if w.solid(front, shin) || w.solid(front, ny) || w.solid(front, head) {
		return false
	}
	back := x - math.Copysign(bodyHalf, p.vx)
	if w.solid(p.X, head) || w.solid(back, head) {
		return false
	}
	return p.Y-ny <= 1.1 || !w.solid(p.X, ny)
}

// Step up to the lowest clear tile top within reach (1 tile before 2) while supported.
func (p *Pilot) tryStepUp(w World, x, front float64, supported bool) bool {
	if !supported {
		return false
	}
	footRow := int(math.Floor(p.Y + bodyHeight - .05))
	for rise := 0; rise <= maxStepUp; rise++ {
		ny := float64(footRow-rise) - bodyHeight
		if ny >= p.Y || p.Y-ny > maxStepUp+.15 {
			continue
		}
		if p.canStandAt(w, x, front, ny) {
			p.Y = ny
			p.X = x
			return true
		}
	}
	return false
}

// Advance horizontally, stepping cleanly over uneven cave rises without overshoot.
func (p *Pilot) stride(w World, x float64, supported bool) {
	if p.vx == 0 {
		return
	}
	front := x + math.Copysign(bodyHalf, p.vx)
	if !w.solid(front, p.Y) && !w.solid(front, p.Y+bodyHeight-.1) {
		p.X = x
		return
	}
	if p.tryStepUp(w, x, front, supported) {
		return
	}
	p.vx = 0
}

func (p *Pilot) landFall(w World) {
	limit := p.fallLimit(w)
	if p.vy <= limit {
		return
	}
	base := safeImpact
	if w.Real {
		base = humanImpact
	}
	p.Fall = int(math.Ceil((p.vy - limit) * 41 * safeImpact / base))
	p.markHit("fall", "", 0)
	p.hurt(p.Fall)
}

func (p *Pilot) stepDown(w World) bool {
	swinging := (!w.Real || p.Grapple) && p.Anchor != nil
	if p.OnRope || swinging || w.wet(p.Point) {
		return false
	}
	for drop := 1; drop <= maxStepDown; drop++ {
		probe := p.Y + bodyHeight + float64(drop) + .05
		if w.groundAt(p.X, probe) {
			p.Y = math.Floor(probe) - bodyHeight
			p.vy = 0
			return true
		}
	}
	return false
}

func (p *Pilot) stepVertical(w World, dy float64, grounded bool) bool {
	if p.vy < 0 {
		ny := p.Y + dy
		if !w.ceilingAt(p.X, ny-bodyHeight) {
			p.Y = ny
		} else {
			p.Y = math.Floor(ny-bodyHeight) + 1 + bodyHeight
			p.vy = 0
		}
		return false
	}
	probe := p.Y + dy + bodyHeight
	if p.vy == 0 {
		probe = p.Y + bodyHeight + .05
	}
	if w.groundAt(p.X, probe) {
		if !grounded && p.vy > 0 {
			p.landFall(w)
		}
		p.Y = math.Floor(probe) - bodyHeight
		p.vy = 0
		return true
	}
	if grounded && p.stepDown(w) {
		return true
	}
	p.Y += dy
	return false
}

// Small steps avoid tunneling through one-tile ledges on a fast release.
func (p *Pilot) travel(w World) {
	p.drag(w)
	grounded := p.Grounded
	steps := max(1, math.Ceil(math.Hypot(p.vx, p.vy)*3))
	for range int(steps) {
		p.stride(w, p.X+p.vx/steps, grounded)
		grounded = p.stepVertical(w, p.vy/steps, grounded)
	}
	p.Grounded = grounded
}
