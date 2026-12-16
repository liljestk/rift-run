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
}

func spawnDrone(p Point, kind string) Drone {
	spec := specFor(kind)
	facing := 1.0
	if int(p.X)%2 == 1 {
		facing = -1.0
	}
	id := int(math.Abs(p.X)*31+math.Abs(p.Y)*97) + 1
	return Drone{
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
}

func visibleDrones(drones []Drone, x, y int) []Drone {
	out := make([]Drone, 0, 20)
	for _, d := range drones {
		margin := 6.
		if d.Kind == leviathan {
			margin = 12
		}
		if math.Abs(d.X-float64(x+viewWidth/2)) < viewWidth/2+margin && math.Abs(d.Y-float64(y+viewHeight/2)) < viewHeight/2+margin {
			out = append(out, d)
		}
	}
	return out
}

func (r *Raid) damageDrone(i, dmg int, source *Pilot) bool {
	return r.damageDroneImpulse(i, dmg, 0, 0, source, true)
}

func (r *Raid) damageDroneImpulse(i, dmg int, ix, iy float64, source *Pilot, awardKill bool) bool {
	d := &r.Drones[i]
	spec := specFor(d.Kind)
	if d.Kind == leviathan {
		r.creditBoss(source, min(d.HP, dmg))
	}
	d.HP -= dmg
	if d.Kind != "turret" && spec.Mass > 0 {
		d.VX += ix / spec.Mass
		d.VY += iy / spec.Mass
	}
	if source != nil {
		d.lastSeen = source.Point
		d.memory = spec.MemoryTicks
		if d.Neutral {
			d.provoked = 180
		} else {
			d.attacker = source
			d.retaliation = retaliationTicks
			r.alertNearby(d.Point, source.Point, spec.AlertRadius)
		}
	}
	if d.HP > 0 {
		return false
	}
	pos, kind := d.Point, d.Kind
	r.Drones = slices.Delete(r.Drones, i, i+1)
	if !awardKill {
		source = nil
	}
	r.onEnemyDestroyed(pos, kind, source)
	return true
}

func (r *Raid) onEnemyDestroyed(pos Point, kind string, source *Pilot) {
	if kind == leviathan {
		r.bossWreck(pos)
		return
	}
	if kind == "drifter" || kind == "colossus" {
		drops := 1
		if kind == "colossus" {
			drops = 3
		}
		for k := range drops {
			r.Ore = append(r.Ore, Point{pos.X + float64(k-1)*1.4, pos.Y - 0.5})
		}
	}
	if source != nil && kind != "drifter" {
		r.onKill(source, pos)
	}
}

func (r *Raid) alertNearby(origin, threat Point, radius float64) {
	if radius <= 0 {
		return
	}
	for i := range r.Drones {
		ally := &r.Drones[i]
		if ally.Neutral || ally.distance(origin) > radius {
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
	r.reactToBlasts()
	for i := len(r.Drones) - 1; i >= 0; i-- {
		b := &r.Drones[i]
		r.updateAttacker(b)
		if b.Kind == leviathan {
			r.stepBoss(b)
			continue
		}
		b.Lock = nil
		if b.cool > 0 {
			b.cool--
		}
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
			b.memory = spec.MemoryTicks
		}
		if b.Kind == "turret" {
			if !r.turretStep(b, target, dist) {
				r.damageDrone(i, b.HP, nil)
			}
			continue
		}
		r.stepEnemy(b, target, dist)
	}
}

func (r *Raid) stepEnemy(b *Drone, target *Pilot, dist float64) {
	switch b.Kind {
	case "mite":
		r.miteStep(b, target, dist)
	case "walker":
		r.walkerStep(b, target, dist)
	case "leaper":
		r.leaperStep(b, target, dist)
	case "digger":
		r.diggerStep(b, target, dist)
	case "striker":
		r.strikerStep(b, target, dist)
	case "sentry":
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

func enemyRange(kind string) float64 {
	return specFor(kind).SightRange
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
		reach := baseRange
		if p.Cores > 0 && !b.Neutral {
			reach *= 1.5
		}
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

func (r *Raid) clearLine(a, b Point) bool {
	steps := int(math.Ceil(a.distance(b) * 1.5))
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		if r.solid(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t) {
			return false
		}
	}
	return true
}
