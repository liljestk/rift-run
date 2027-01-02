// Optional high-value cargo attracts a persistent Hunter. Once destroyed,
// pursuit clears until a new Core is collected (Option B).
package main

import (
	"math"
	"slices"
)

const (
	coreValue            = 5
	chargeTicks          = 26
	hunterLockTicks      = 9
	minChargeTicks       = 16
	diveTicks            = 14
	flankTicks           = 42
	minFlankTicks        = 30
	pursuitDelay         = hz * 2
	dashDelay            = hz * 3
	dashTicks            = 5
	hunterDamage         = 32
	hunterBaseHP         = 80
	hunterCoreHP         = 25
	hunterStepHP         = 15
	hunterMaxHP          = 160
	maxHunterRewardKills = 3
	multiCoreChargeStep  = 4
	multiCoreDamageStep  = 8
	multiCoreFlankStep   = 6
	multiCoreMaxExtra    = 2
	hunterBoltSpeed      = 2.0
	hunterBoltDamage     = 14
	hunterBoltCoreStep   = 3
	hunterBoltReach      = 46.0
	hunterFlankSpeed     = 1.65
	hunterCatchupSpeed   = 2.6
	hunterDiveHitRadius  = 2.8
	hunterKillAmberDrops = 3
)

type Hunter struct {
	Point
	Target   Point
	Charge   int
	Dive     int
	Flank    int `json:",omitempty"`
	HP       int `json:",omitempty"`
	MaxHP    int `json:",omitempty"`
	velocity Point
	side     float64
	passes   int
}

type pursuit struct {
	Jammed        bool `json:",omitempty"`
	HunterCleared bool `json:",omitempty"`
	Cores         int
	Hunter        *Hunter
	Dash          int
	Evade         int
	Kills         int
	hunterKills   int
	delay         int
	pressed       bool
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

func (r *Raid) stepPursuit(p *Pilot) {
	if p.Cores == 0 || p.Jammed || p.HunterCleared {
		return
	}
	if p.delay > 0 {
		p.delay--
		return
	}
	if p.Hunter == nil {
		r.spawnHunter(p)
		return
	}
	if p.pilotM4.downedTicks > 0 {
		r.holdHunterDowned(p, p.Hunter)
		return
	}
	h := p.Hunter
	if h.Flank > 0 {
		r.stepHunterFlank(p, h)
		return
	}
	if h.Charge > 0 {
		r.stepHunterCharge(p, h)
		return
	}
	r.stepHunterDive(p, h)
}

func (r *Raid) intercept(source *Pilot, hit Point) bool {
	return r.interceptWith(source, hit, tools[source.Gear].Effect)
}

func (r *Raid) interceptWith(source *Pilot, hit Point, effect string) bool {
	dmg := 16
	if source != nil && source.Gear >= 0 && source.Gear < len(tools) {
		dmg = max(12, shotToolDamage(source, source.Gear))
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

// hitHunter damages an active Hunter. Destroying it sets HunterCleared so it
// never respawns on a timer (only a new Core pickup rearms pursuit).
func (r *Raid) hitHunter(source, target *Pilot, dmg int, at Point, effect string) bool {
	if target.Hunter == nil {
		return false
	}
	target.Hunter.HP -= max(1, dmg)
	if target.Hunter.HP > 0 {
		return false
	}
	target.Hunter = nil
	target.HunterCleared = true
	target.delay = 0
	target.hunterKills++
	r.flash(at, 4)
	if source == nil || source.Status != "live" || source.HP <= 0 {
		return true
	}
	source.record.HunterKill = true
	if target.hunterKills <= maxHunterRewardKills {
		r.killEffect(source, at, effect)
		r.dropHunterAmber(at)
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
