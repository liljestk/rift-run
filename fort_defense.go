// Tier 3-4 reinforced H3 fort masonry, soft BreachPts sabotage, and destructible Alarm Relays.
package main

import (
	"math"
	"slices"
)

func (w World) fortWallHardness(x, y int) int {
	if !w.Real || w.Compact || y >= stratum2Y || w.Rows[y][x] != 'b' {
		return 0
	}
	for _, s := range w.Sites {
		if s.Tier < 3 {
			continue
		}
		span, h := s.effSpan(), s.effHeight()
		if x < int(s.X)-span-1 || x > int(s.X)+span+1 || y < int(s.Y)-h-5 || y > int(s.Y) {
			continue
		}
		for _, bp := range s.BreachPts {
			if math.Hypot(float64(x)+0.5-bp.X, float64(y)+0.5-bp.Y) <= 1.5 {
				return 1
			}
		}
		return 3
	}
	return 0
}

func (r *Raid) hitFortFeatures(at Point, radius float64, owner *Pilot) bool {
	hitAny := false
	reach := radius + 1.8
	for i := range r.Sites {
		s := &r.Sites[i]
		if s.Tier < 3 {
			continue
		}
		if s.AlarmPos != (Point{}) && at.distance(s.AlarmPos) <= reach {
			old := s.AlarmPos
			s.AlarmPos = Point{}
			s.Alarm = 0
			r.emitBlast(old, 2, "metal")
			hitAny = true
		}
		if r.hitSiteBreachPts(s, at, reach, owner) {
			hitAny = true
		}
	}
	return hitAny
}

func (r *Raid) hitSiteBreachPts(s *Site, at Point, reach float64, owner *Pilot) bool {
	if len(s.BreachPts) == 0 {
		return false
	}
	var triggered []Point
	s.BreachPts = slices.DeleteFunc(s.BreachPts, func(bp Point) bool {
		if at.distance(bp) <= reach {
			triggered = append(triggered, bp)
			return true
		}
		return false
	})
	for _, bp := range triggered {
		r.resolveBreachPoint(s, bp, owner)
	}
	return len(triggered) > 0
}

func (r *Raid) resolveBreachPoint(s *Site, bp Point, owner *Pilot) {
	r.emitBlast(bp, 3, "metal")
	roofLine := s.Y - float64(s.effHeight()) + 1.5
	isRoof := bp.Y <= roofLine
	rx := 1
	if isRoof {
		rx = 2
	}
	cx, cy := int(bp.X), int(bp.Y)
	for y := max(1, cy-1); y <= min(r.H-2, cy+1); y++ {
		for x := max(1, cx-rx); x <= min(r.W-2, cx+rx); x++ {
			if r.Rows[y][x] == 'b' {
				r.Rows[y][x] = '.'
				r.wake(x, y-1)
			}
		}
	}
	if !isRoof {
		s.turretsDown = true
		r.disableFortTurrets(s.ID, owner)
	}
}

func (r *Raid) disableFortTurrets(siteID int, owner *Pilot) {
	if siteID <= 0 {
		return
	}
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		if d.homeSiteID == siteID && d.Kind == "turret" {
			r.emitBlast(d.Point, 3, "metal")
			r.damageDroneDirect(i, d.HP+10, 0, 0, owner, true, true)
		}
	}
}

func (r *Raid) hitFortOrWorldTarget(source *Pilot, hit Point, gear int) bool {
	return r.hitFortFeatures(hit, 0.2, source) || r.hitSourceBy(hit, hit.X-source.X, source) || r.interceptWith(source, hit, gear)
}

func (r *Raid) hitsFortFeatureInFlight(at Point, pad float64) bool {
	reach := pad + 1.5
	for i := range r.Sites {
		s := &r.Sites[i]
		if s.Tier < 3 {
			continue
		}
		if s.AlarmPos != (Point{}) && at.distance(s.AlarmPos) <= reach {
			return true
		}
		for _, bp := range s.BreachPts {
			if at.distance(bp) <= reach {
				return true
			}
		}
	}
	return false
}

func (r *Raid) triggerFortAlarm(s *Site, threat Point) {
	if s.AlarmPos == (Point{}) || s.Alarm > 0 || s.Faction == factionNone {
		return
	}
	s.Alarm = 12 * hz
	r.forEachDroneX(s.X-90, s.X+90, func(_ int, d *Drone) bool {
		if d.HP <= 0 || d.Neutral || d.Faction != s.Faction || isGuardian(d.Kind) {
			return true
		}
		if d.distance(s.Point) <= 90 {
			d.lastSeen = threat
			d.memory = max(d.memory, 12*hz)
			d.waypoint = s.Point
			d.hasWaypoint = true
			d.pauseTicks = 0
		}
		return true
	})
}
