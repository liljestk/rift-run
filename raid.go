// Fixed-step raid rules. Networking and durable rewards live outside the simulation.
package main

import (
	"math"
	"slices"
)

const (
	hz        = 30
	duration  = hz * 240
	holdTicks = hz * 2
	capacity  = 20
)

type Input struct {
	Armor                                                           outfit
	BuyArmor                                                        int
	Watch                                                           int
	Leave                                                           bool
	Reload                                                          bool
	Select                                                          int
	Mode, Buy                                                       int
	Mission, Gear, Suit                                             int
	Pick                                                            bool
	Left, Right, Up, Down, Boost, Hook, Jump, Dash, Fire, Use, Join bool
	Aim                                                             Point
}
type Pilot struct {
	protection
	deathState
	Name string
	home Point
	Point
	HP, Cargo, Hold int
	Beam            *Point
	Status          string
	input           Input
	movement
	pursuit
	kit
	cooling int
}
type Raid struct {
	bossDamage map[string]int
	dynamics
	ballistics
	goreState
	World
	Players   map[string]*Pilot
	Ticks     int
	HoldTicks int
	Hz        int
}

func newRaid(seed uint64) *Raid {
	return room(seed, false)
}
func room(seed uint64, compact bool) *Raid {
	limit := duration
	if compact {
		limit = 90 * hz
	}
	return &Raid{World: landscape(seed, compact), Players: make(map[string]*Pilot), Ticks: limit, HoldTicks: holdTicks, Hz: hz}
}

func (r *Raid) step() {
	r.Ticks--
	r.stepGore()
	r.settle()
	for _, p := range r.Players {
		r.stepPilot(p)
	}
	r.advanceShots()
	r.debris()
	r.updateGates()
	r.loose()
	r.hunt()
	for _, p := range r.Players {
		if p.Status == "spectating" && r.Ticks <= 0 {
			p.Status = "lost"
			p.WatchID = ""
			continue
		}
		if p.Status != "live" {
			continue
		}
		switch {
		case p.HP <= 0:
			r.eliminate(p)
		case r.Ticks <= 0:
			r.recordLoss(p, "timeout")
			r.drop(p)
		case p.Hold >= holdTicks:
			p.Status = "secured"
		}
	}
}

func (r *Raid) stepPilot(p *Pilot) {
	p.Beam = nil
	if p.Status != "live" {
		return
	}
	hpBefore := p.HP
	if r.extracting(p) {
		p.vx, p.vy = 0, 0
		p.Anchor = nil
	} else {
		p.move(r.World)
	}
	if p.HP < hpBefore && p.HP > 0 {
		r.bleed(p.Point, p.vx*0.6, -1.2, hpBefore-p.HP, false)
	}
	if p.HP <= 0 {
		return
	}
	r.fire(p)
	r.collect(p)
	hpBefore = p.HP
	p.pursue()
	if p.HP < hpBefore && p.HP > 0 {
		r.bleed(p.Point, p.vx*0.8, -0.9, hpBefore-p.HP, false)
	}
}

func axis(plus, minus bool) float64 {
	if plus == minus {
		return 0
	}
	if plus {
		return 1
	}
	return -1
}

func (r *Raid) collect(p *Pilot) {
	r.takeCores(p)
	r.equipment(p)
	r.Ore = slices.DeleteFunc(r.Ore, func(o Point) bool {
		if p.distance(o) > 3 || r.solid(o.X, o.Y) {
			return false
		}
		p.Cargo++
		return true
	})
	if r.extracting(p) {
		p.Hold++
	} else {
		p.Hold = 0
	}
}

func (r *Raid) pulse(p *Pilot) {
	tool := tools[p.Gear]
	p.cooling = tool.Interval
	a := p.input.Aim
	angle := math.Atan2(a.Y-p.Y, a.X-p.X)
	if tool.Effect == "kick" {
		p.vx -= .82 * math.Cos(angle)
		p.vy -= .82 * math.Sin(angle)
	}
	for d := 0.; d <= tool.Reach; d += .5 {
		hit := Point{p.X + d*math.Cos(angle), p.Y + d*math.Sin(angle)}
		p.Beam = &hit
		if tool.Base == 3 && (r.trunk(hit) || r.solid(hit.X, hit.Y)) {
			r.crater(hit, 5)
			r.blastGates(hit, 6, tool.Damage, true)
			return
		}
		if r.solid(hit.X, hit.Y) {
			r.dig(hit)

			return
		}
		if r.strike(p, hit) {
			return
		}
	}
}

func (r *Raid) strike(source *Pilot, hit Point) bool {
	if r.intercept(source, hit) {
		return true
	}
	for i, bot := range r.Drones {
		if bot.distance(hit) < max(1.3, bot.Radius) {
			dx, dy := bot.X-source.X, bot.Y-source.Y
			d := max(0.5, math.Hypot(dx, dy))
			r.damageDroneImpulse(i, tools[source.Gear].Damage, dx/d*0.9, dy/d*0.9-0.25, source, true)
			return true
		}
	}
	for _, p := range r.Players {
		if p != source && p.Status == "live" && p.distance(hit) < 1.8 {
			dx, dy := p.X-source.X, p.Y-source.Y
			d := max(0.5, math.Hypot(dx, dy))
			r.inflict(p, tools[source.Gear].Damage, dx/d*2.4, dy/d*2.4, "pilot", r.pilotID(source), source.Gear)
			return true
		}
	}
	if r.hitGate(hit, tools[source.Gear].Damage, tools[source.Gear].Base == 3) {
		return true
	}
	return false
}

func (r *Raid) extracting(p *Pilot) bool {
	return len(r.Gates) > 0 && p.input.Use && (p.Cargo > 0 || len(p.Bag) > 0 || p.Armor != (outfit{})) && p.distance(r.nearest(p.Point).Point) < 8
}

func finished(r *Raid) bool {
	for _, p := range r.Players {
		if p.Status == "live" || p.Status == "spectating" {
			return false
		}
	}
	return true
}

func (r *Raid) start() Point {
	for _, spot := range r.Starts {
		occupied := false
		for _, p := range r.Players {
			if p.Status == "live" && spot.distance(p.home) < 1 {
				occupied = true
				break
			}
		}
		if !occupied {
			return spot
		}
	}
	return r.Starts[0]
}
