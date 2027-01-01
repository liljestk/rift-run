// Bounded server-authoritative gore and impact blood events for pilots.
package main

import (
	"math"
	"slices"
)

const (
	goreLimit = 64
	goreTTL   = 4
)

type GoreEvent struct {
	Point
	VX, VY          float64
	Amount, ID, Age int
	Fatal           bool
	// VictimID lets clients flash their own hit vignette without guessing by distance.
	VictimID string `json:",omitempty"`
}

type goreState struct {
	gore   []GoreEvent
	goreID int
}

func (r *Raid) bleed(victim *Pilot, vx, vy float64, amount int, fatal bool) {
	if amount <= 0 && !fatal {
		return
	}
	if len(r.gore) >= goreLimit {
		r.gore = r.gore[1:]
	}
	r.goreID++
	r.gore = append(r.gore, GoreEvent{
		Point:    victim.Point,
		VX:       vx,
		VY:       vy,
		Amount:   max(1, amount),
		ID:       r.goreID,
		Fatal:    fatal,
		VictimID: r.pilotID(victim),
	})
}

func (r *Raid) stepGore() {
	r.gore = slices.DeleteFunc(r.gore, func(g GoreEvent) bool { return g.Age >= goreTTL })
	for i := range r.gore {
		r.gore[i].Age++
	}
}

func (r *Raid) visibleGore(focus Point) []GoreEvent {
	var out []GoreEvent
	for _, g := range r.gore {
		if focus.distance(g.Point) < 200 {
			out = append(out, g)
		}
	}
	return out
}

func (r *Raid) inflict(p *Pilot, dmg int, vx, vy float64, cause, killerID string, killerGear int) {
	if p.Status != "live" || dmg <= 0 {
		return
	}
	spd := math.Hypot(vx, vy)
	if spd > 4 {
		vx = vx / spd * 4
		vy = vy / spd * 4
	}
	if p.pilotM4.downedTicks > 0 {
		if p.pilotM4.downedHP-dmg <= 0 {
			p.markHit(cause, killerID, killerGear)
		}
		if killerID != "" {
			hookOnPilotDamage(r, p, killerID, dmg)
		}
		applyDownedDamage(r, p, dmg, vx, vy, killerID, killerGear)
		return
	}
	p.markHit(cause, killerID, killerGear)
	if killerID != "" {
		hookOnPilotDamage(r, p, killerID, dmg)
	}
	disruptReviveBy(r, p)
	p.hurt(dmg)
	if p.HP > 0 {
		r.bleed(p, vx, vy, dmg, false)
	} else {
		if hookTryEnterDowned(r, p, cause, killerID) {
			return
		}
		if killer := r.Players[killerID]; killer != nil && killerGear == dinnerBellID {
			hookNamedKill(r, killer, p.Point)
		}
		r.eliminate(p)
	}
}
