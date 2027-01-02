// Authoritative mission events: buried cache exposure, the named elite and
// power cell delivery. Each event sets per-pilot credit once and never pays loot.
package main

import (
	"errors"
	"strings"
)

const (
	// eliteHealth multiplies the chosen garrison enemy's health.
	eliteHealth = 3
	// cellRange is the pickup distance for a personal power cell token.
	cellRange = 3
	// collapseRadius credits pilots near a collapsing landmark, including shooters.
	collapseRadius = 48
	maxElites      = 8
)

func init() {
	hookPlaceRecorder = placeRecorder
}

// placeRecorder marks the first buried cache in Frontier as the authored
// recorder deterministically per seed, without consuming any RNG stream.
func placeRecorder(w *World) {
	if w == nil || w.Compact {
		return
	}
	for i := range w.Caches {
		if w.Caches[i].buried {
			w.Caches[i].Recorder = true
			return
		}
	}
}

// powerCell is a non-consumable source and a receiver. Each pilot carries a
// personal token, so one pilot can never take the only cell from another.
type powerCell struct {
	Cell, Receiver Point
}

func validateElites(names []string) error {
	if len(names) == 0 || len(names) > maxElites {
		return errors.New("invalid elite roster")
	}
	for _, n := range names {
		if strings.TrimSpace(n) == "" || len(n) > 18 {
			return errors.New("invalid elite name")
		}
	}
	return nil
}

// durable enemies cannot be removed instantly by debris, gates or chain kills.
func (d Drone) durable() bool {
	return isGuardian(d.Kind) || d.Elite != "" || d.Kind == "wyrm"
}

// crownElite picks the first non-turret garrison enemy without consuming the
// layout stream, so adding the elite cannot change validated terrain or loot.
func (w *World) crownElite() {
	if w.Compact || len(content.Elites) == 0 {
		return
	}
	for i := range w.Drones {
		d := &w.Drones[i]
		if d.zone == "base" && d.Kind != "turret" && d.Kind != outpostTurretKind && !isGuardian(d.Kind) {
			d.Elite = content.Elites[w.Seed%uint64(len(content.Elites))]
			d.HP *= eliteHealth
			d.MaxHP *= eliteHealth
			return
		}
	}
}

func (w World) eliteAlive() bool {
	for _, d := range w.Drones {
		if d.Elite != "" {
			return true
		}
	}
	return false
}

func (w World) guardianAlive() bool {
	for _, d := range w.Drones {
		if isGuardian(d.Kind) {
			return true
		}
	}
	return false
}

func (r *Raid) creditElite(at Point, source *Pilot) {
	r.creditEliteID(0, at, source)
}

func (r *Raid) creditEliteID(eliteID int, at Point, source *Pilot) {
	if source != nil && source.Status == "live" && source.HP > 0 {
		source.credits.elite = true
	}
	r.creditNear(at, shareRadius, func(p *Pilot) { p.credits.elite = true })
	r.sharePactEliteCredit(eliteID, at, source)
	for k := range 4 {
		r.dropOre(at, (float64(k)-1.5)*oreDropSpacing)
	}
}

func (w *World) markBuried() {
	for i := range w.Caches {
		w.Caches[i].buried = w.solid(w.Caches[i].X, w.Caches[i].Y)
	}
}

func (w World) buriedLeft() bool {
	for _, c := range w.Caches {
		if c.buried {
			return true
		}
	}
	return false
}

// placePower uses the first excavation pit drill as the source and the first
// research bunker as the receiver. Larger Frontiers repeat both sites; the
// first pair is closest to the starts. Both panels pass the traversal checks.
func (w *World) placePower() {
	var source, sink *landmark
	for i := range w.Chart {
		for j := range w.Chart[i].Sites {
			s := &w.Chart[i].Sites[j]
			if s.ID == "excavation_pit" && source == nil {
				source = s
			}
			if s.ID == "research_bunker" && sink == nil {
				sink = s
			}
		}
	}
	if source != nil && sink != nil {
		w.power = &powerCell{Cell: source.Panel, Receiver: sink.Panel}
	}
}

// exposeCache credits nearby pilots once when a buried cache is dug free.
// Pickup calls it too, so grabbing a cache within the one-second scan keeps credit.
func (r *Raid) exposeCache(c *Cache) {
	if !c.buried {
		return
	}
	c.buried = false
	r.creditNear(c.Point, shareRadius, func(p *Pilot) { p.credits.exposed++ })
}

func (r *Raid) stepMissions() {
	if r.Ticks%hz == 0 {
		for i := range r.Caches {
			if c := &r.Caches[i]; c.buried && !r.solid(c.X, c.Y) {
				r.exposeCache(c)
			}
		}
	}
	if r.power == nil {
		return
	}
	for _, p := range r.Players {
		if p.Status == "live" && p.HP > 0 && contracts[p.Mission].Objective == "delivery" {
			r.carryCell(p)
		}
	}
}

// powerFor shows the cell route only to pilots running High Voltage.
func (r *Raid) powerFor(p *Pilot) *powerCell {
	if r.power == nil || p.credits.delivered || contracts[p.Mission].Objective != "delivery" {
		return nil
	}
	return r.power
}

func (r *Raid) carryCell(p *Pilot) {
	switch {
	case p.credits.delivered:
		return
	case !p.Cell && p.distance(r.power.Cell) < cellRange:
		p.Cell = true
	case p.Cell && r.canReach(p, r.power.Receiver):
		p.Cell = false
		p.credits.delivered = true
		r.openHatch(int(r.power.Receiver.X) + 13)
		if r.Real && r.Tier >= mines {
			p.Parts.Circuits++
		}
	}
}
