// Optional high-value cargo attracts a hunter. It commits to a visible line before each pass.
package main

import (
	"math"
	"slices"
)

const (
	coreValue    = 5
	chargeTicks  = 24
	diveTicks    = 13
	pursuitDelay = hz * 2
	dashDelay    = hz * 3
	dashTicks    = 5
	hunterDamage = 25
)

type Hunter struct {
	Point
	Target   Point
	Charge   int
	Dive     int
	velocity Point
}

type pursuit struct {
	Cores   int
	Hunter  *Hunter
	Dash    int
	Evade   int
	Kills   int
	delay   int
	pressed bool
}

func (r *Raid) takeCores(p *Pilot) {
	r.Cores = slices.DeleteFunc(r.Cores, func(core Point) bool {
		if p.distance(core) > 3 || r.solid(core.X, core.Y) {
			return false
		}
		p.Cores++
		p.Cargo += coreValue
		return true
	})
}

func (p *Pilot) dash() {
	if p.Dash > 0 {
		p.Dash--
	}
	if p.Evade > 0 {
		p.Evade--
	}
	start := p.input.Dash && !p.pressed && p.Dash == 0
	p.pressed = p.input.Dash
	if !start {
		return
	}
	a := math.Atan2(p.input.Aim.Y-p.Y, p.input.Aim.X-p.X)
	p.vx = maxSpeed * math.Cos(a)
	p.vy = maxSpeed * math.Sin(a)
	p.Dash = dashDelay
	if p.Suit == 0 {
		p.Dash -= hz
	}
	p.Evade = dashTicks
	p.Grounded = false
}

func (p *Pilot) pursue() {
	if p.Cores == 0 {
		return
	}
	if p.delay > 0 {
		p.delay--
		return
	}
	if p.Hunter == nil {
		side := 1.
		if p.X > width-36 {
			side = -1
		}
		spawn := Point{p.X + side*30, max(2, p.Y-17)}
		p.Hunter = &Hunter{Point: spawn, Charge: chargeTicks, Target: p.Point}
		return
	}
	h := p.Hunter
	if h.Charge > 0 {
		h.Charge--
		if h.Charge > chargeTicks/2 {
			h.Target = p.Point
		}
		if h.Charge == 0 {
			h.Dive = diveTicks
			h.velocity = Point{(h.Target.X - h.X) / 9, (h.Target.Y - h.Y) / 9}
		}
		return
	}
	hit := h.sweep(p)
	if hit || h.Dive == 0 {
		if hit && p.Evade == 0 {
			p.markHit("hunter", "", 0)
			p.hurt(hunterDamage)
		}
		p.Hunter = nil
		p.delay = max(hz, pursuitDelay-6*(p.Cores-1))
	}
}

func (h *Hunter) sweep(p *Pilot) bool {
	h.Dive--
	steps := max(1, math.Ceil(math.Hypot(h.velocity.X, h.velocity.Y)))
	for range int(steps) {
		h.X += h.velocity.X / steps
		h.Y += h.velocity.Y / steps
		if p.distance(h.Point) < 2.7 {
			return true
		}
	}
	return false
}

func (r *Raid) intercept(source *Pilot, hit Point) bool {
	for _, p := range r.Players {
		if p.Status != "live" || p.Hunter == nil || hit.distance(p.Hunter.Point) > 2.6 {
			continue
		}
		p.Hunter = nil
		p.delay = pursuitDelay * 2
		r.onKill(source, hit)
		return true
	}
	return false
}

func (p *Pilot) reward() {
	p.Kills++
	p.Dash = 0
}
