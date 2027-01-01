// Both hosts use the room clock. A late join or a lost raid frame cannot
// restart the warning or postpone a tremor.
package main

import (
	"errors"
	"math/rand/v2"
	"slices"
)

type condition struct {
	ID                                      string
	Weight, IntervalSeconds, WarningSeconds int
}

func validateConditions(defs []condition) error {
	required := map[string]bool{"normal": true, "blizzard": true, "seismic": true}
	total := 0
	for _, d := range defs {
		if !required[d.ID] || d.Weight < 0 || d.Weight > 100 {
			return errors.New("invalid or duplicate Frostline condition")
		}
		delete(required, d.ID)
		total += d.Weight
		if d.ID == "seismic" {
			if d.WarningSeconds < 1 || d.WarningSeconds > 15 || d.IntervalSeconds < d.WarningSeconds+2 || d.IntervalSeconds > maxRaidSeconds {
				return errors.New("invalid tremor schedule")
			}
		} else if d.WarningSeconds != 0 || d.IntervalSeconds != 0 {
			return errors.New("unexpected tremor schedule")
		}
	}
	if total == 0 || len(required) > 0 {
		return errors.New("missing playable conditions")
	}
	return nil
}

type weatherView struct {
	Condition string `json:",omitempty"`
	// Positive ticks until impact, negative during the shake, zero when calm.
	Tremor int `json:",omitempty"`
}
type environment struct {
	weatherView
	next, interval, warning int
	pending                 []Point
}

func newEnvironment(seed uint64, compact bool, limit int) environment {
	if compact {
		return environment{}
	}
	total := 0
	for _, d := range content.Conditions {
		total += d.Weight
	}
	n := rand.New(rand.NewPCG(seed, conditionStream)).IntN(total)
	for _, d := range content.Conditions {
		n -= d.Weight
		if n < 0 {
			period := d.IntervalSeconds * hz
			return environment{weatherView: weatherView{Condition: d.ID}, next: limit - period, interval: period, warning: d.WarningSeconds * hz}
		}
	}
	panic("invalid condition weights")
}

func (r *Raid) stepWeather() {
	env := &r.weather
	if env.Condition != "seismic" || r.Ticks <= 0 {
		return
	}
	switch {
	case env.next > 0 && r.Ticks == env.next:
		env.next -= env.interval
		env.Tremor = -hz
		r.queueTremor()
	case env.Tremor < 0:
		env.Tremor++
	case env.next > 0 && r.Ticks-env.next <= env.warning:
		env.Tremor = r.Ticks - env.next
	default:
		env.Tremor = 0
	}
	if len(env.pending) > 0 {
		r.disturb(env.pending[0])
		env.pending = env.pending[1:]
	}
}

// Tick one epicenter at a time in stable order. Players standing together
// share a single disturbance. The room holds at most ten pilots.
func (r *Raid) queueTremor() {
	var ids []string
	for id, p := range r.Players {
		if p.Status == "live" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	var points []Point
	for _, id := range ids {
		at := r.Players[id].Point
		if !slices.ContainsFunc(points, func(q Point) bool { return q.distance(at) < 20 }) {
			points = append(points, at)
		}
	}
	r.weather.pending = points
}

// Wake loose material and inspect overhead exposed rock. Reuse normal
// support checks and debris limits. Never carve terrain or hit gates directly.
func (r *Raid) disturb(at Point) {
	x, y := int(at.X), int(at.Y)
	alpine := r.biomeAt(x) == biomeAlpine
	seen := make(map[cell]int)
	for j := min(y+4, r.H-2); j >= max(1, y-32); j-- {
		for i := max(1, x-22); i <= min(r.W-2, x+22); i++ {
			if r.Rows[j+1][i] != '.' {
				continue
			}
			r.wake(i, j)
			if alpine {
				r.wakeAlpineOverhang(i, j)
			}
			c := cell{i, j}
			if j >= y || !r.rock(c) || len(seen) >= 1200 || seen[c] != 0 {
				continue
			}
			group := r.island(c, seen)
			if len(group) > 0 {
				r.release(group)
			}
		}
	}
	r.tremorEffects(at)
}

// Tremors briefly stagger nearby hostiles and loosen one buried cache cover,
// turning the 5-second warning into both a shelter check and a tactical opening.
func (r *Raid) tremorEffects(at Point) {
	for i := range r.Drones {
		d := &r.Drones[i]
		if !isGuardian(d.Kind) && !d.Neutral && d.distance(at) <= 32 {
			d.cool = max(d.cool, 18)
		}
	}
	for i := range r.Caches {
		c := &r.Caches[i]
		if !c.buried || c.distance(at) > 22 {
			continue
		}
		cx, cy := int(c.X), int(c.Y)
		if cy > 1 && r.Rows[cy-1][cx] == '#' {
			r.Rows[cy-1][cx] = '.'
			r.wake(cx, cy-2)
			return
		}
	}
}

func (r *Raid) coldExposureDamage(p *Pilot, dmg int) int {
	if r != nil && r.weather.Condition == "blizzard" {
		return hookArmorLiningResist(p, "cold", dmg)
	}
	return dmg
}
