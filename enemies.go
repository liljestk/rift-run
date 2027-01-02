// Varied NPC enemy and ambient archetypes: state, acquisition, squad callouts and damage.
package main

import (
	"math"
	"slices"
)

type Drone struct {
	Point
	ID          int
	Kind        string
	Elite       string `json:",omitempty"`
	HP, MaxHP   int
	Radius      float64
	Scale       float64
	State       string
	Neutral     bool
	Lock        *Point
	Angle       float64
	Facing      float64
	VX, VY      float64
	Grounded    bool
	Ceiling     bool
	home        Point
	lastSeen    Point
	zone        string
	cool        int
	windup      int
	burst       int
	memory      int
	provoked    int
	attacker    *Pilot
	retaliation int
	phase       int
	enemyStatus
	droneRC
	droneLiving
}

func spawnDrone(p Point, kind string) Drone {
	spec := specFor(kind)
	facing := 1.0
	if int(p.X)%2 == 1 {
		facing = -1.0
	}
	id := int(math.Abs(p.X)*31+math.Abs(p.Y)*97) + 1
	d := Drone{
		Point:   p,
		ID:      id,
		home:    p,
		Kind:    kind,
		HP:      spec.HP,
		MaxHP:   spec.HP,
		Radius:  spec.Radius,
		Scale:   spec.Scale,
		State:   "patrol",
		Neutral: spec.Neutral,
		Facing:  facing,
		phase:   int(math.Abs(p.X)*3+math.Abs(p.Y)) % 60,
	}
	initSupportDrone(&d)
	d.intelTier = intelTierFor(kind, false)
	if spec.Neutral {
		d.Faction = factionNeutral
	} else if kind == outpostTurretKind {
		d.Faction = factionHub
	}
	return d
}

func (r *Raid) damageDrone(i, dmg int, source *Pilot) bool {
	return r.damageDroneDirect(i, dmg, 0, 0, source, true, false)
}
func (r *Raid) damageDroneImpulse(i, dmg int, ix, iy float64, source *Pilot, awardKill bool) bool {
	return r.damageDroneDirect(i, dmg, ix, iy, source, awardKill, false)
}

func (r *Raid) damageDroneDirect(i, dmg int, ix, iy float64, source *Pilot, awardKill, pierce bool) bool {
	return r.damageDroneAt(i, dmg, ix, iy, Point{}, source, awardKill, pierce)
}

func (r *Raid) damageDroneAt(i, dmg int, ix, iy float64, hit Point, source *Pilot, awardKill, pierce bool) bool {
	d := &r.Drones[i]
	spec := specFor(d.Kind)
	var blocked bool
	if dmg, blocked = r.applyRCDroneDamage(i, d, hit, dmg, source, pierce); blocked {
		return false
	}
	dmg, wyrmWeak := applyWyrmWeakPoint(d, hit, dmg)
	if !pierce && !wyrmWeak && dmg > 0 {
		dmg = max(1, dmg-enemyArmor(d.Kind))
	}
	if isGuardian(d.Kind) {
		r.creditBoss(source, min(d.HP, dmg))
	}
	d.HP -= dmg
	onUndergroundDroneHit(d, dmg)
	if !isTurretKind(d.Kind) && spec.Mass > 0 {
		d.VX += ix / spec.Mass
		d.VY += iy / spec.Mass
	}
	r.provokeDrone(d, spec, source)
	if d.HP > 0 {
		return false
	}
	pos, kind, zone, elite, eid := d.Point, d.Kind, d.zone, d.Elite != "", d.ID
	skipDrop := d.skipDrop || source == nil
	r.Drones = slices.Delete(r.Drones, i, i+1)
	if elite {
		r.creditEliteID(eid, pos, source)
		r.onEliteKilled(pos, zone)
		if source != nil && source.Status == "live" && source.HP > 0 {
			source.record.EliteKills++
		}
	}
	recordDroneKill(source, kind)
	if !awardKill {
		source = nil
	}
	r.onEnemyDestroyed(pos, kind, source, skipDrop)
	return true
}

func recordDroneKill(source *Pilot, kind string) {
	if source == nil {
		return
	}
	hookRecordEnemyKill(source, kind)
	if kind == "wyrm" && source.Status == "live" && source.HP > 0 {
		source.record.WyrmKills++
	}
}

func (r *Raid) provokeDrone(d *Drone, spec enemySpec, source *Pilot) {
	if source == nil || d.Kind == outpostTurretKind {
		return
	}
	d.lastSeen, d.memory = source.Point, spec.MemoryTicks
	if d.Neutral {
		d.provoked = 180
		return
	}
	d.attacker, d.retaliation = source, retaliationTicks
	r.alertNearby(d.Point, source.Point, spec.AlertRadius)
}

// oreDropSpacing separates amber dropped by one wreck, in tiles.
const oreDropSpacing = 1.4

func (r *Raid) alertNearby(origin, threat Point, radius float64) {
	if radius <= 0 {
		return
	}
	reach := radius * r.biomeEchoScale(origin)
	for i := range r.Drones {
		ally := &r.Drones[i]
		if ally.Neutral || ally.distance(origin) > reach {
			continue
		}
		spec := specFor(ally.Kind)
		if ally.memory < spec.MemoryTicks/2 {
			ally.lastSeen = threat
			ally.memory = spec.MemoryTicks
		}
	}
}

func (r *Raid) hunt() {
	r.stepVibrations()
	r.reactToBlasts()
	for i := len(r.Drones) - 1; i >= 0; i-- {
		if i >= len(r.Drones) {
			i = len(r.Drones) - 1
		}
		if i < 0 {
			break
		}
		curID := r.Drones[i].ID
		r.tickOneDrone(i)
		if i > 0 && i-1 < len(r.Drones) && r.Drones[i-1].ID == curID {
			i--
		}
	}
}

func (r *Raid) tickOneDrone(i int) {
	b := &r.Drones[i]
	r.updateAttacker(b)
	if isGuardian(b.Kind) {
		hookStepGuardian(r, b)
		return
	}
	b.Lock = nil
	if b.cool > 0 && (b.Chill == 0 || r.Ticks%2 == 0) {
		b.cool--
	}
	if b.zone == "approach" {
		r.patrolScout(b)
		return
	}
	if !r.inActiveBubble(b.Point) {
		if r.Ticks%6 == 0 {
			r.stepFarRoam(b)
		}
		return
	}
	target, dist := r.sensePilotTarget(b)
	if isTurretKind(b.Kind) {
		if !r.turretStep(b, target, dist) {
			r.damageDroneDirect(i, b.HP, 0, 0, nil, true, true)
		}
		return
	}
	r.stepEnemy(b, target, dist)
}

func (r *Raid) sensePilotTarget(b *Drone) (*Pilot, float64) {
	if b.memory > 0 {
		b.memory--
	}
	if b.provoked > 0 {
		b.provoked--
	}
	target, dist := r.acquire(b)
	if target != nil {
		spec := specFor(b.Kind)
		if !b.Neutral && b.memory == 0 && spec.AlertRadius > 0 {
			r.alertNearby(b.Point, target.Point, spec.AlertRadius)
		}
		b.lastSeen = target.Point
		b.lastVel = Point{target.vx, target.vy}
		b.memory = spec.MemoryTicks
		b.Alert = 2
	} else if b.memory > 0 {
		b.Alert = 1
	} else {
		b.Alert = 0
	}
	return target, dist
}

func (r *Raid) stepEnemy(b *Drone, target *Pilot, dist float64) {
	if target == nil && r.stepNPCCombat(b) {
		return
	}
	if hookStepSupportEnemy(r, b, target, dist) || r.stepUndergroundEnemy(b, target, dist) {
		return
	}
	switch b.Kind {
	case "mite":
		r.miteStep(b, target, dist)
	case "walker":
		r.walkerStep(b, target, dist)
	case "leaper", "stalker":
		r.leaperStep(b, target, dist)
	case "digger":
		r.diggerStep(b, target, dist)
	case "striker":
		r.strikerStep(b, target, dist)
	case "sentry", "shield_carrier", "repair_drone":
		r.sentryStep(b, target, dist)
	case "sniper":
		r.sniperStep(b, target, dist)
	case "colossus":
		r.colossusStep(b, target, dist)
	case "drifter":
		r.drifterStep(b, target, dist)
	default:
		r.scoutStep(b, target, dist)
	}
}

func (r *Raid) acquire(b *Drone) (*Pilot, float64) {
	if b.attacker != nil {
		return b.attacker, b.distance(b.attacker.Point)
	}
	baseRange := specFor(b.Kind).SightRange
	var best *Pilot
	bestScore := 1e9
	bestDist := 0.
	for _, p := range r.Players {
		if p.Status != "live" {
			continue
		}
		reach := r.sightReach(b, p, baseRange)
		d := b.distance(p.Point)
		if d > reach {
			continue
		}
		score := d
		if p.Cores > 0 && !b.Neutral {
			score *= 0.55
		}
		if score < bestScore {
			bestScore, bestDist, best = score, d, p
		}
	}
	return best, bestDist
}
