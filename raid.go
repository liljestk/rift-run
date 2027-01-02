// Fixed-step raid rules. Networking and durable rewards live outside the simulation.
package main

import (
	"math"
	"slices"
)

const (
	hz        = 30
	holdTicks = hz * 2
	capacity  = 20
)

type Input struct {
	Posting, SectorID, LootAction, Work, Target, Request, KitName                  string
	Element                                                                        int
	KitSlot, Gadget, Signal, LootContainer, LootSlot, PackSlot, BeltSlot, RiftRank int
	UseGadget, Grapple, Real, Headlamp, HeadlampScan                               bool
	DeployBelt                                                                     [3]uint8
	DeployAmmo                                                                     [4]uint8
	Armor                                                                          outfit
	BuyArmor, Watch, Mode, Buy, Mission, SecondMission, Gear, Suit, Select         int
	Leave, Reload, Pick, Assist, Climb, Dig, Truce                                 bool
	Left, Right, Up, Down, Boost, Hook, Jump, Dash, Fire, Use, Join                bool
	Aim                                                                            Point
}
type Pilot struct {
	Mastery   int  `json:",omitempty"`
	Case      bool `json:",omitempty"`
	contest   *competition
	holdingID int
	work      stationHold
	copies    *copyBook
	protection
	fieldProgress
	exposureState
	deathState
	pilotRC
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
	cooling      int
	flashTicks   int
	DigHint      string `json:",omitempty"`
	digHintTicks int
}
type Raid struct {
	contest     *competition
	weather     environment
	stations    stationState
	surge       surgeState
	copyPrefix  string
	copyCounter int
	peak        int
	bossDamage  map[string]int
	dynamics
	ballistics
	goreState
	raidRC
	droneGrid droneIndex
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
	return gameRoom(seed, compact, false)
}
func gameRoom(seed uint64, compact, real bool) *Raid {
	return sizedRaid(seed, compact, real, defaultDistricts)
}

func sizedRaid(seed uint64, compact, real bool, districts int) *Raid {
	return regionalRaid(seed, roomKey{real, compact, initialTier(real), "", 0}, districts)
}
func regionalRaid(seed uint64, key roomKey, districts int) *Raid {
	compact := key.compact
	limit := formatForKey(key).Seconds * hz
	world := buildRegion(seed, key, districts)
	r := &Raid{World: world, weather: newEnvironment(world.Seed, compact, limit),
		Players: make(map[string]*Pilot), Ticks: limit, HoldTicks: holdTicks, Hz: hz}
	hookInitM3Raid(r)
	return r
}

func (r *Raid) step() {
	r.Ticks--
	r.stepWeather()
	r.stepGore()
	r.settle()
	r.markDronesDirty()
	r.stepExits()
	r.stepMissions()
	hookStepSurge(r)
	hookStepDirector(r)
	hookStepEvents(r)
	hookStepSignals(r)
	hookStepM2World(r)
	for _, id := range r.liveIDs() {
		r.stepPilot(r.Players[id])
	}
	r.advanceShots()
	r.debris()
	r.updateGates()
	r.loose()
	r.markDronesDirty()
	r.hunt()
	r.react()
	r.advanceCase()
	if len(r.Chart) > 0 && r.Ticks%hz == 0 {
		r.checkRecovery()
	}
	for _, p := range r.Players {
		if p.Status == "spectating" && r.Ticks <= r.endTick() {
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
		case r.Ticks <= r.endTick():
			r.expirePilot(p)
		case p.Hold >= holdTicks && r.stillExtracting(p):
			p.Status = "secured"
			r.reserveCase(p)
		}
	}
}

func (r *Raid) stepPilot(p *Pilot) {
	p.Beam = nil
	if p.Status != "live" {
		return
	}
	if p.flashTicks > 0 {
		p.flashTicks--
	}
	if p.digHintTicks > 0 {
		p.digHintTicks--
		if p.digHintTicks == 0 {
			p.DigHint = ""
		}
	}
	from, fired := p.Point, p.Fired
	hpStart := p.HP
	hpBefore := hpStart
	if r.extracting(p) {
		p.vx, p.vy = 0, 0
		p.releaseRope()
	} else {
		p.move(r.World)
	}
	if p.HP < hpBefore && p.HP > 0 {
		r.bleed(p, p.vx*0.6, -1.2, hpBefore-p.HP, false)
	}
	if p.HP <= 0 {
		return
	}
	r.fire(p)
	hookStepGadgets(r, p)
	r.collect(p)
	r.observeReal(p, from, fired)
	hookObserveFastLandmarks(r, p)
	hpBefore = p.HP
	r.stepPursuit(p)
	if p.HP < hpBefore && p.HP > 0 {
		r.bleed(p, p.vx*0.8, -0.9, hpBefore-p.HP, false)
	}
	r.updateStealth(p)
	hookStepM2Pilot(r, p, from, hpStart, fired)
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
	r.operate(p)
	r.takeCores(p)
	r.equipment(p)
	r.Ore = slices.DeleteFunc(r.Ore, func(o Point) bool {
		if math.Abs(o.X-p.X) > 3 || math.Abs(o.Y-p.Y) > 3 || p.distSq(o) > 9 || r.solid(o.X, o.Y) {
			return false
		}
		p.Cargo += skillOreValue(p, 1)
		return true
	})
	r.holdExit(p)
}

func (r *Raid) pulse(p *Pilot) {
	tool := tools[p.Gear]
	p.cooling = tool.Interval
	a := p.input.Aim
	angle := math.Atan2(a.Y-p.Y, a.X-p.X)
	cosA, sinA := math.Cos(angle), math.Sin(angle)
	if tool.Effect == "kick" {
		p.vx -= .82 * cosA
		p.vy -= .82 * sinA
	}
	var last Point
	for d := 0.; d <= tool.Reach; d += .5 {
		last = Point{p.X + d*cosA, p.Y + d*sinA}
		if tool.Base == 3 && (r.trunk(last) || r.solid(last.X, last.Y)) {
			p.Beam = &last
			r.craterForBeam(last, 5, p)
			nova := tool
			nova.Blast = gateMinCraterR
			r.splashScaled(&Shot{Point: last, Gear: p.Gear, owner: p}, 6, nova, hookSkillDemolition(p))
			return
		}
		if r.solid(last.X, last.Y) {
			p.Beam = &last
			r.digForBeam(last, p)
			return
		}
		if r.strike(p, last, p.Gear) {
			p.Beam = &last
			return
		}
	}
	p.Beam = &last
}

func (r *Raid) strike(source *Pilot, hit Point, gear int) bool {
	r.extinguishTorches(hit, torchHitRadius)
	if r.hitSourceBy(hit, hit.X-source.X, source) || r.interceptWith(source, hit, tools[gear].Effect) {
		return true
	}
	hitIdx := -1
	r.forEachDroneX(hit.X-6, hit.X+6, func(i int, bot *Drone) bool {
		rad := max(1.3, bot.Radius)
		if math.Abs(bot.X-hit.X) < rad && math.Abs(bot.Y-hit.Y) < rad && bot.distSq(hit) < rad*rad {
			hitIdx = i
			return false
		}
		return true
	})
	if hitIdx >= 0 {
		bot := &r.Drones[hitIdx]
		dx, dy := bot.X-source.X, bot.Y-source.Y
		d := max(0.5, math.Sqrt(dx*dx+dy*dy))
		at, kind := bot.Point, bot.Kind
		killed := r.damageDroneAt(hitIdx, shotToolDamage(source, gear), dx/d*0.9, dy/d*0.9-0.25, hit, source, false, false)
		if killed && !isGuardian(kind) && !specFor(kind).Neutral {
			r.killEffect(source, at, tools[gear].Effect)
		}
		return true
	}
	for _, p := range r.Players {
		if p != source && p.Status == "live" && p.distSq(hit) < 1.8*1.8 {
			dx, dy := p.X-source.X, p.Y-source.Y
			d := max(0.5, math.Sqrt(dx*dx+dy*dy))
			r.inflict(p, shotToolDamage(source, gear), dx/d*2.4, dy/d*2.4, "pilot", r.pilotID(source), gear)
			return true
		}
	}
	return r.hitGate(hit, tools[gear].Damage, tools[gear].Base == 3)
}

func (r *Raid) extracting(p *Pilot) bool {
	return p.input.Use && r.atGate(p)
}

func (r *Raid) atGate(p *Pilot) bool {
	return r.exitID(p) != 0
}

func finished(r *Raid) bool {
	for _, p := range r.Players {
		if p.Status == "live" || p.Status == "spectating" {
			return false
		}
	}
	return true
}
