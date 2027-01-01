// Real Frontier's first route. Keep the optional descent west of the
// starting ledge so a new pilot can always walk east to Salvage and exit.
package main

import "math"

const (
	practiceWest       = 16
	practiceDepth      = 8
	scoutOffset        = 56
	scoutLeash         = 34
	scoutSpeed         = .15
	scoutWindup        = hz / 2
	firstCoreDelay     = 4 * hz
	safeRoadHeight     = 65
	safeRoadEnd        = exitX + 95
	starterCacheRadius = 14.0
)

func (w *World) isStarterCache(c Cache) bool {
	if w.Compact || c.Armor > 0 || c.Gadget > 0 || c.buried || c.gallery || c.Recorder || c.Amber != 1 {
		return false
	}
	for _, s := range w.Starts {
		if c.Point.distance(s) <= starterCacheRadius {
			return true
		}
	}
	return false
}

func (w *World) starterRoutes() {
	for i := range w.Chart {
		x := i*district + spawnX - practiceWest
		floor := roadY + practiceDepth
		w.clearBox(x-3, x+3, roadY, floor-1)
		w.beam(x-4, x+4, floor)
		w.Ore = append(w.Ore, Point{float64(x + 1), float64(floor - 1)})
	}
	for i := range w.Caches {
		c := &w.Caches[i]
		if w.isStarterCache(*c) {
			// Real starters supply salvage parts and amber rather than handing out free guns at spawn.
			c.Gear = -1
			c.Parts.Scrap = 1
		}
	}
}

func (w *World) quietRoad(at Point) bool {
	if !w.Real || w.Compact || math.Abs(at.Y-roadY) > safeRoadHeight {
		return false
	}
	if w.SectorID != "" {
		for _, s := range w.Starts {
			if at.distance(s) < sectorSafeRadius {
				return true
			}
		}
		return at.X <= safeRoadEnd
	}
	x := math.Mod(at.X, district)
	return x <= safeRoadEnd || math.Abs(x-realLiftX) < safeRoadHeight
}

// Only the Core detour has a scout. Its limited leash and fixed warning
// keep the route back to the bunker open even if the player retreats.
func (r *Raid) patrolScout(b *Drone) {
	var pilot *Pilot
	for _, p := range r.Players {
		if p.Status != "live" || p.HP <= 0 || p.distance(b.home) > scoutLeash {
			continue
		}
		if pilot == nil || p.distSq(b.Point) < pilot.distSq(b.Point) {
			pilot = p
		}
	}
	b.State = "patrol"
	if pilot == nil {
		b.windup = 0
		r.flyToward(b, b.home, scoutSpeed, specScout.Accel)
		return
	}
	b.State = "alert"
	r.flyToward(b, pilot.Point, scoutSpeed, specScout.Accel)
	if b.distance(pilot.Point) > specScout.AttackRange || b.cool > 0 || !r.clearLine(b.Point, pilot.Point) {
		b.windup = 0
		return
	}
	b.State = "windup"
	b.windup++
	if b.windup >= scoutWindup {
		r.melee(pilot, 5, pilot.X-b.X, -.2, "scout drone")
		b.cool = hz
		b.windup = 0
	}
}
