// Subterranean vibration ring buffer and pilot footstep/action acoustic emission for Dune wyrms.
package main

import (
	"math"
	"slices"
)

const (
	wyrmVibrationCap = 16
	wyrmVibrationTTL = 4 * hz
)

type vibration struct {
	Point
	strength int
	ttl      int
}

func (r *Raid) emitVibration(at Point, strength int) {
	if strength <= 0 {
		return
	}
	v := vibration{Point: at, strength: strength, ttl: wyrmVibrationTTL}
	if len(r.vibrations) < wyrmVibrationCap {
		r.vibrations = append(r.vibrations, v)
		return
	}
	worst := 0
	for i := 1; i < len(r.vibrations); i++ {
		if r.vibrations[i].strength < r.vibrations[worst].strength ||
			(r.vibrations[i].strength == r.vibrations[worst].strength && r.vibrations[i].ttl < r.vibrations[worst].ttl) {
			worst = i
		}
	}
	r.vibrations[worst] = v
}

func (r *Raid) stepVibrations() {
	if len(r.vibrations) == 0 {
		return
	}
	for i := range r.vibrations {
		r.vibrations[i].ttl--
	}
	r.vibrations = slices.DeleteFunc(r.vibrations, func(v vibration) bool { return v.ttl <= 0 })
}

func (r *Raid) emitPilotStepVibration(p *Pilot) {
	if p == nil || p.Status != "live" || !p.Grounded || math.Abs(p.vx) < 0.1 {
		return
	}
	if !p.input.Boost && math.Abs(p.vx) <= 0.72 {
		return
	}
	fx, fy := int(p.X), int(p.Y+bodyHeight+0.6)
	if !r.inBounds(fx, fy) || r.Rows[fy][fx] == 'b' || r.Rows[fy][fx] == '.' {
		return
	}
	if r.Ticks%10 == 0 {
		r.emitVibration(p.Point, 1)
	}
}

func (r *Raid) strongestVibration(b *Drone) (vibration, bool) {
	var best vibration
	bestScore := -1.0
	for _, v := range r.vibrations {
		reach := 45.0 + float64(v.strength)*25.0
		d := b.distance(v.Point)
		if d > reach {
			continue
		}
		score := float64(v.strength)*100.0 + (reach - d)
		if score > bestScore {
			bestScore, best = score, v
		}
	}
	return best, bestScore >= 0
}
