// Real movement uses a three-tile pilot as a 1.8 metre reference.
package main

import "math"

const (
	shortReach   = 24
	throwSpeed   = 1.2
	climbSpeed   = .15
	humanWalk    = .22
	humanSprint  = .54
	humanGravity = .034
	humanJump    = .46
	humanImpact  = .84
	grabReach    = 1.25
	throwSamples = 4
)

func (w World) reach() float64 {
	if w.Real {
		return shortReach
	}
	return hookReach
}

func (p *Pilot) walk(w World, dir float64) {
	speed := humanWalk
	if p.input.Boost {
		speed = humanSprint
		if p.Suit == vanguardSuit {
			speed *= 0.90
		}
	}
	if p.Grounded {
		p.vx = .65*p.vx + .35*speed*dir
	} else {
		p.vx = .96*p.vx + .04*speed*dir
	}
	p.vy += humanGravity
	if p.Tail != nil {
		p.descend()
	}
	p.vx = max(-humanSprint, min(humanSprint, p.vx))
	p.vy = max(-humanJump, min(1.8, p.vy))
	if p.Grapple {
		p.tension()
	}
	p.travel(w)
}

func (p *Pilot) releaseRope() {
	p.Anchor, p.Throw, p.Tail = nil, nil, nil
	p.OnRope, p.droppedLine = false, false
	p.flight = 0
}

// A thrown line pays out under the anchor. It never pulls the pilot to it.
func (p *Pilot) realRope(w World) {
	in := p.input
	held := in.Hook || in.Assist && in.Climb
	if !held {
		p.releaseRope()
	} else if !p.hooked {
		p.beginThrow(w)
	}
	p.hooked = held
	if p.Throw != nil {
		p.advanceThrow(w)
	}
	if p.Anchor != nil && !w.solid(p.Anchor.X, p.Anchor.Y) {
		p.releaseRope()
	}
	if p.Tail != nil {
		p.payOut(w)
	}
}

func (p *Pilot) beginThrow(w World) {
	if p.Grounded && p.input.Down {
		p.dropLine(w)
		return
	}
	if p.input.Assist && p.input.Climb {
		p.climb(w)
	} else {
		p.cast(w)
	}
	if p.Anchor == nil {
		return
	}
	p.target = *p.Anchor
	p.Anchor = nil
	p.origin = p.Point
	p.flight = 0
	tip := p.Point
	p.Throw = &tip
}

// Choose the initial velocity to reach the aimed point under gravity.
// Check the arc in substeps so an overhang can interrupt the throw.
func (p *Pilot) advanceThrow(w World) {
	speed := throwSpeed * p.ropeSpeedScale()
	duration := max(1, math.Ceil(p.origin.distance(p.target)/speed))
	for i := 1; i <= throwSamples; i++ {
		t := float64(p.flight) + float64(i)/throwSamples
		hit := Point{
			p.origin.X + (p.target.X-p.origin.X)*t/duration,
			p.origin.Y + (p.target.Y-p.origin.Y)*t/duration - humanGravity*t*(duration-t)/2,
		}
		if w.solid(hit.X, hit.Y) {
			p.landLine(w, hit)
			return
		}
		*p.Throw = hit
	}
	p.flight++
	if float64(p.flight) >= duration {
		p.releaseRope()
	}
}

func (p *Pilot) landLine(w World, hit Point) {
	if hit.X < 0 || hit.Y < 0 || hit.X >= float64(w.W) || hit.Y >= float64(w.H) || p.distance(hit) > shortReach {
		p.releaseRope()
		return
	}
	p.Anchor = &hit
	p.Tail = p.Throw
	p.Throw = nil
}

func (p *Pilot) payOut(w World) {
	step := throwSpeed * p.ropeSpeedScale() / throwSamples
	for range throwSamples {
		y := min(p.Anchor.Y+shortReach, p.Tail.Y+step)
		if w.solid(p.Tail.X, y) {
			break
		}
		p.Tail.Y = y
	}
	p.Length = p.Tail.Y - p.Anchor.Y
	if !p.droppedLine && math.Abs(p.X-p.Tail.X) <= grabReach && p.Y <= p.Tail.Y+bodyHeight && p.Y >= p.Anchor.Y {
		p.OnRope = w.clearLine(p.Point, Point{p.Tail.X, p.Y})
	}
}

// Short rock ledges link the road, roofs and high shelves without sealing
// entrances or replacing existing terrain.
func (w *World) crossings() {
	if w.Compact {
		for _, x := range []int{45, 68, 110, 128, 150, 210, 232, 250, 292, 315} {
			w.ledge(x, 78)
			w.ledge(x+6, 63)
		}
		return
	}
	for _, start := range w.Starts {
		x := int(start.X)
		for _, dx := range []int{4, 24, 39, 75, 96, 116, 140, 165, 190, 215, 240, 258, 312, 334} {
			w.ledge(x+dx, spawnY-13)
			w.ledge(x+dx+7, spawnY-28)
		}
		for dx := 128; dx < 244; dx += 20 {
			w.ledge(x+dx, spawnY+4)
		}
	}
}

func (w *World) ledge(x, y int) {
	for i := x - 6; i <= x+6; i++ {
		for j := y; j <= y+2; j++ {
			if w.Rows[j][i] == '.' {
				w.Rows[j][i] = '#'
			}
		}
	}
	w.anchors[cell{x, y + 1}] = true
}

// Find a lip within arm's reach and pay out a hanging line on its open side.
func (p *Pilot) dropLine(w World) {
	p.castRay(w, 0, 1)
	if p.Anchor == nil {
		return
	}
	x := math.Floor(p.X) + .5
	y := p.Anchor.Y
	for step := 1.; step <= 3; step++ {
		for _, dir := range []float64{1, -1} {
			edge := x + dir*step
			if !w.solid(edge, y) && !w.solid(edge, y-1) {
				p.Anchor = &Point{edge - dir, y}
				p.Tail = &Point{edge, y}
				p.droppedLine = true
				p.OnRope = true
				return
			}
		}
	}
	p.releaseRope()
}

// Hold the hanging line at the lip. Above the lip, allow a step back onto land.
func (p *Pilot) descend() {
	if !p.OnRope {
		return
	}
	if p.droppedLine && p.Y <= p.Anchor.Y-bodyHeight && math.Abs(p.X-p.Tail.X) > .45 {
		if p.input.Down {
			p.vx = math.Copysign(humanWalk, p.Tail.X-p.X)
		}
		return
	}
	climb := climbSpeed * p.climbSpeedScale()
	if p.Suit == 0 && p.input.Up && !p.input.Down {
		climb *= scoutClimbFactor
	}
	p.vx = max(-humanWalk, min(humanWalk, p.Tail.X-p.X))
	p.vy = climb * axis(p.input.Down, p.input.Up)
	if p.Y >= p.Tail.Y && p.vy > 0 {
		p.vy = 0
	}
	if p.droppedLine && p.Y <= p.Anchor.Y-bodyHeight-.2 {
		p.vy = max(0, p.vy)
		p.vx = humanWalk * axis(p.input.Right, p.input.Left)
	}
}
