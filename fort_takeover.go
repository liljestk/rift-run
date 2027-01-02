// Dynamic faction dwelling raids, contested defense states, and 5-second uncontested fort takeovers.
package main

import "math"

const fortCaptureTicks = 5 * hz

type fortPresence struct {
	defenders int
	turrets   int
	raiders   int
	domFac    uint8
	raiderPos Point
}

func (r *Raid) stepForts() {
	for i := range r.Sites {
		s := &r.Sites[i]
		if s.Tier == 0 || !r.inActiveBubble(s.Point) {
			continue
		}
		if s.Alarm > 0 {
			s.Alarm--
		}
		r.checkFortPilotIntrusion(s)
		pres := r.scanFortPresence(s)
		r.updateFortControl(s, pres)
	}
}

func (r *Raid) checkFortPilotIntrusion(s *Site) {
	if s.Tier < 3 || s.AlarmPos == (Point{}) {
		return
	}
	span := float64(s.effSpan()) + 6
	h := float64(s.effHeight()) + 6
	for _, p := range r.Players {
		if p.Status != "live" || p.HP <= 0 {
			continue
		}
		if math.Abs(p.X-s.X) <= span && p.Y >= s.Y-h && p.Y <= s.Y+4 {
			r.triggerFortAlarm(s, p.Point)
			return
		}
	}
}

func (r *Raid) scanFortPresence(s *Site) fortPresence {
	var pres fortPresence
	var counts [4]int
	span := max(26.0, float64(s.effSpan())+10)
	h := float64(s.effHeight()) + 12
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.HP <= 0 || isFactionProtected(d) {
			continue
		}
		if d.Kind == "turret" && d.homeSiteID == s.ID && d.Faction == s.Faction {
			pres.turrets++
			continue
		}
		if isTurretKind(d.Kind) || !inFortBounds(s, d.Point, span, h) {
			continue
		}
		if d.Faction == s.Faction && s.Faction != factionNone {
			pres.defenders++
			continue
		}
		if isSurfaceFaction(d.Faction) && (s.Faction == factionNone || factionsHostile(s.Faction, d.Faction)) {
			pres.raiders++
			counts[d.Faction]++
			pres.raiderPos = d.Point
		}
	}
	pres.domFac = dominantRaiderFaction(counts)
	return pres
}

func inFortBounds(s *Site, pt Point, span, h float64) bool {
	return math.Abs(pt.X-s.X) <= span && pt.Y >= s.Y-h && pt.Y <= s.Y+6
}

func isSurfaceFaction(f uint8) bool {
	return f >= factionSyndicate && f <= factionReclaimers
}

func dominantRaiderFaction(counts [4]int) uint8 {
	best, dom := 0, factionNone
	for fac := factionSyndicate; fac <= factionReclaimers; fac++ {
		if counts[fac] > best {
			best, dom = counts[fac], fac
		}
	}
	return dom
}

func (r *Raid) updateFortControl(s *Site, pres fortPresence) {
	if pres.defenders > 0 || pres.turrets > 0 {
		s.hadDefenders = true
	}
	if pres.raiders == 0 {
		s.Contested = false
		s.captureTick = 0
		s.captureFac = factionNone
		if s.hadDefenders && pres.defenders == 0 && pres.turrets == 0 && s.Faction != factionNone {
			s.Faction = factionNone
			s.Alarm = 0
		}
		return
	}
	if pres.defenders > 0 {
		s.Contested = true
		s.captureTick = 0
		s.captureFac = factionNone
		r.triggerFortAlarm(s, pres.raiderPos)
		return
	}
	if pres.domFac == factionNone {
		return
	}
	s.Contested = true
	if s.captureFac != pres.domFac {
		s.captureFac = pres.domFac
		s.captureTick = 0
	}
	s.captureTick++
	if s.captureTick >= fortCaptureTicks {
		r.completeFortTakeover(s, pres.domFac)
	}
}

func (r *Raid) completeFortTakeover(s *Site, newFac uint8) {
	s.Faction = newFac
	s.Contested = false
	s.captureTick = 0
	s.captureFac = factionNone
	s.Alarm = 0
	adoptRange := float64(s.effSpan()) + 18
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.HP <= 0 {
			continue
		}
		if d.homeSiteID == s.ID && d.Kind == "turret" {
			d.Faction = newFac
			d.targetDroneID = 0
			continue
		}
		if d.Faction == newFac && !isTurretKind(d.Kind) && d.distance(s.Point) <= adoptRange {
			d.homeSiteID = s.ID
			d.roamCenter = s.Point
			d.roamRadius = 48
		}
	}
}

func (r *Raid) rivalFortRaidTarget(b *Drone) (Point, bool) {
	if b.Faction < factionSyndicate || b.Faction > factionReclaimers || isTurretKind(b.Kind) {
		return Point{}, false
	}
	for _, s := range r.Sites {
		if s.Tier == 0 || s.Faction == b.Faction {
			continue
		}
		if b.distance(s.Point) <= 240 && r.safeRoamPoint(b, Point{s.X, s.Y - 2}) {
			return Point{s.X, s.Y - 2}, true
		}
	}
	return Point{}, false
}
