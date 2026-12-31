// Optional high-value cargo attracts a hunter. It commits to a visible line before each pass.
package main

import (
	"math"
	"slices"
)

const (
	coreValue            = 5
	chargeTicks          = 24
	diveTicks            = 13
	pursuitDelay         = hz * 2
	dashDelay            = hz * 3
	dashTicks            = 5
	hunterDamage         = 25
	hunterBaseHP         = 16
	hunterStepHP         = 10
	hunterMaxHP          = 48
	maxHunterRewardKills = 3
	multiCoreChargeStep  = 4
	minChargeTicks       = 14
	multiCoreDamageStep  = 5
	multiCoreDelayStep   = 9
	multiCoreMaxExtra    = 2
)

type Hunter struct {
	Point
	Target   Point
	Charge   int
	Dive     int
	HP       int `json:",omitempty"`
	velocity Point
}

type pursuit struct {
	Jammed      bool `json:",omitempty"`
	Cores       int
	Hunter      *Hunter
	Dash        int
	Evade       int
	Kills       int
	hunterKills int
	delay       int
	pressed     bool
}

func (r *Raid) takeCores(p *Pilot) {
	r.Cores = slices.DeleteFunc(r.Cores, func(core Point) bool {
		if p.distance(core) > 3 || r.solid(core.X, core.Y) {
			return false
		}
		p.receiveCores(1, r.Real)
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

func (p Pilot) coreThreat() int {
	return max(0, min(multiCoreMaxExtra, p.Cores-1))
}

func (p *Pilot) pursue(worldWidth int) {
	if p.Cores == 0 || p.Jammed {
		return
	}
	if p.delay > 0 {
		p.delay--
		return
	}
	if p.Hunter == nil {
		side := 1.
		if p.X > float64(worldWidth-36) {
			side = -1
		}
		spawn := Point{p.X + side*30, max(2, p.Y-17)}
		hp := min(hunterMaxHP, hunterBaseHP+p.hunterKills*hunterStepHP)
		charge := max(minChargeTicks, chargeTicks-p.coreThreat()*multiCoreChargeStep)
		p.Hunter = &Hunter{Point: spawn, Charge: charge, Target: p.Point, HP: hp}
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
			p.hurt(hunterDamage + p.coreThreat()*multiCoreDamageStep)
		}
		p.Hunter = nil
		p.delay = max(hz/2, pursuitDelay-p.coreThreat()*multiCoreDelayStep)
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
	return r.interceptWith(source, hit, tools[source.Gear].Effect)
}

func (r *Raid) interceptWith(source *Pilot, hit Point, effect string) bool {
	dmg := hunterBaseHP
	if source != nil && source.Gear >= 0 && source.Gear < len(tools) {
		dmg = max(hunterBaseHP, tools[source.Gear].Damage)
	}
	for _, p := range r.Players {
		if p.Status != "live" || p.Hunter == nil || hit.distance(p.Hunter.Point) > 2.6 {
			continue
		}
		r.hitHunter(source, p, dmg, hit, effect)
		return true
	}
	return false
}

// hitHunter damages an active hunter. Beyond maxHunterRewardKills interceptions
// per expedition, shooting hunters still defends the pilot and resets Dash,
// but stops paying Real XP or weapon kill perks so camping exits cannot farm.
func (r *Raid) hitHunter(source, target *Pilot, dmg int, at Point, effect string) bool {
	if target.Hunter == nil {
		return false
	}
	target.Hunter.HP -= max(1, dmg)
	if target.Hunter.HP > 0 {
		return false
	}
	target.Hunter = nil
	target.delay = pursuitDelay * 2
	target.hunterKills++
	if source == nil || source.Status != "live" || source.HP <= 0 {
		return true
	}
	if target.hunterKills <= maxHunterRewardKills {
		r.killEffect(source, at, effect)
	} else {
		source.reward()
		source.record.HunterExcess++
	}
	return true
}

func (p *Pilot) reward() {
	p.Kills++
	p.Dash = 0
}
