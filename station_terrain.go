package main

import "math"

// Panel positions and weak points are fixed when the district is built.
// Keep a pilot-height corridor under both suspended platforms.
func (w *World) installStation(s *landmark) {
	x := int(s.X)
	s.Panel = s.Point
	switch s.ID {
	case "relay_station", "mining_camp":
		w.clearBox(x-8, x+8, roadY+4, roadY+8)
		w.beam(x-9, x+9, roadY+9)
		w.beam(x-8, x+8, roadY+3)
		w.strut(x-9, roadY+3, roadY+9)
		w.strut(x+9, roadY+3, roadY+9)
		s.Backup = &Point{s.X, roadY + 7.5}
	case "research_bunker":
		s.Panel = Point{s.X - 13, roadY - 1.5}
		s.Backup = &Point{s.X, s.Y}
		// Steps to the left hatch leave the center clear for a drilled shaft.
		for i := range 5 {
			left := x - 12 + i*2
			w.beam(left, left+1, roadY+5+i*2)
		}
	case "freight_bridge", "machine_depot":
		deck := int(s.Y + 1.5)
		for _, dx := range []int{-6, 6} {
			w.strut(x+dx, deck-10, deck)
			s.Cuts = append(s.Cuts, Point{s.X + float64(dx), float64(deck) - 5.5})
		}
		s.Backup = &Point{s.X, roadY - 1.5}
	}
}

// Retract a five-tile hatch without creating solid cells inside pilots or loot.
func (w *World) openHatch(x int) {
	w.clearBox(x-11, x-7, roadY, roadY+3)
}

func (r *Raid) cutStations(p Point, radius int) {
	r.cutStationsBy(p, radius, nil)
}

func (r *Raid) cutStationsBy(p Point, radius int, owner *Pilot) {
	cutter := owner
	lookedUp := owner != nil
	for _, d := range r.Chart {
		for _, s := range d.Sites {
			if len(s.Cuts) == 0 || r.stations.FallenSites&s.Bit != 0 || s.distance(p) > float64(radius+16) {
				continue
			}
			if !r.suspended(s) {
				if !lookedUp {
					cutter = r.findCutter(p)
					lookedUp = true
				}
				r.collapseDeckBy(s, cutter)
			}
		}
	}
}

func (w World) suspended(s landmark) bool {
	deck := int(s.Y + 1.5)
	for _, c := range s.Cuts {
		intact := true
		for y := deck - 10; y <= deck; y++ {
			if w.Rows[y][int(c.X)] != 'b' {
				intact = false
				break
			}
		}
		if intact {
			return true
		}
	}
	return false
}

// The existing loot solver drops uncollected weapons and resolves impacts.
func (r *Raid) collapseDeck(s landmark) {
	r.collapseDeckBy(s, nil)
}

func (r *Raid) collapseDeckBy(s landmark, cutter *Pilot) {
	r.stations.FallenSites |= s.Bit
	r.creditNear(s.Point, collapseRadius, func(p *Pilot) { p.credits.fallen |= s.Bit })
	r.creditCutter(s, cutter)
	x, deck := int(s.X), int(s.Y+1.5)
	for _, c := range s.Cuts {
		r.clearBox(int(c.X), int(c.X), deck-10, deck-1)
	}
	r.clearBox(x-7, x+7, deck, deck)
	for _, dx := range []int{-5, 0, 5} {
		r.fragment(Point{s.X + float64(dx), s.Y}, Point{float64(dx) * .08, .2}, "panel", 1.3)
	}
}

// creditCutter awards collapse credit to the live pilot who severed the final
// support even when they fired from outside collapseRadius.
func (r *Raid) creditCutter(s landmark, cutter *Pilot) {
	if cutter != nil && cutter.Status == "live" && cutter.HP > 0 {
		cutter.credits.fallen |= s.Bit
	}
}

// findCutter resolves the authoritative pilot behind an excavation or blast at p
// from live projectiles, beams, armed charges, or falling debris chunks.
func (r *Raid) findCutter(p Point) *Pilot {
	if owner := r.shotCutter(p); owner != nil {
		return owner
	}
	if owner := r.beamOrChargeCutter(p); owner != nil {
		return owner
	}
	for _, b := range r.rubble {
		if b.owner == nil || b.owner.Status != "live" || b.owner.HP <= 0 {
			continue
		}
		reach := max(6.0, math.Hypot(b.velocity.X, b.velocity.Y)+b.Size+2)
		if b.Point.distance(p) <= reach {
			return b.owner
		}
	}
	return nil
}

func (r *Raid) shotCutter(p Point) *Pilot {
	if n := len(r.blasts); n > 0 && r.blasts[n-1].Point == p {
		blastID := r.blasts[n-1].ID
		for _, s := range r.shots {
			if s.ID == blastID && !s.Hostile && s.owner != nil {
				return s.owner
			}
		}
	}
	for _, s := range r.shots {
		if s.Hostile || s.owner == nil {
			continue
		}
		reach := max(6.0, math.Hypot(s.VX, s.VY)+2.5)
		next := Point{s.X + s.VX, s.Y + s.VY}
		if s.Point.distance(p) <= reach || next.distance(p) <= reach {
			return s.owner
		}
	}
	return nil
}

func (r *Raid) beamOrChargeCutter(p Point) *Pilot {
	for _, id := range r.liveIDs() {
		pilot := r.Players[id]
		if pilot.Beam != nil && (*pilot.Beam == p || pilot.Beam.distance(p) <= 1.5) {
			return pilot
		}
	}
	for _, c := range r.charges {
		if c.Point.distance(p) <= 2.5 {
			if pilot := r.Players[c.Owner]; pilot != nil && pilot.Status == "live" && pilot.HP > 0 {
				return pilot
			}
		}
	}
	return nil
}
