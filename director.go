// Budgeted encounter director: site cost caps, 96-hostile Frontier limit and deferred replenishment.
package main

import (
	"math"
	"slices"
)

const (
	standardEncounterBudget = 10
	fortifiedSiteBudget     = 24
	maxOrdinaryHostiles     = 96
	directorDrainBatch      = 4
	directorPilotSafeRadius = 18.0
)

var enemyCosts = map[string]int{
	"mite":           1,
	"scout":          2,
	"walker":         3,
	"leaper":         3,
	"digger":         4,
	"sentry":         4,
	"sniper":         5,
	"stalker":        5,
	"repair_drone":   5,
	"turret":         5,
	"outpost_turret": 0,
	"striker":        6,
	"sweeper":        6,
	"shield_carrier": 6,
	"colossus":       12,
	"skitter":        2,
	"wraith":         6,
	"wyrm":           0,
}

func init() {
	hookStepDirector = stepDirector
}

func enemyBudgetCost(kind string, elite bool) int {
	cost := enemyCosts[kind]
	if elite {
		return cost * 2
	}
	return cost
}

func isOrdinaryKind(kind string) bool {
	return !specFor(kind).Neutral && !isGuardian(kind) && kind != "wyrm"
}

func isOrdinaryHostile(d Drone) bool {
	return !d.Neutral && !isGuardian(d.Kind) && d.Kind != "wyrm"
}

func ordinaryHostileCount(drones []Drone) int {
	total := 0
	for _, d := range drones {
		if isOrdinaryHostile(d) {
			total++
		}
	}
	return total
}

func tierAllowsKind(real bool, tier int, kind string) bool {
	if !real || tier >= depths {
		return !isGuardian(kind)
	}
	switch kind {
	case "mite", "scout", "walker", "leaper", "digger", "drifter", "skitter":
		return true
	case "sentry", "shield_carrier", "repair_drone", "wraith":
		return tier >= mines
	default:
		return false
	}
}

func (w *World) nextDroneID() int {
	best := 0
	for _, d := range w.Drones {
		if d.ID > best {
			best = d.ID
		}
	}
	return best + 1
}

func (w *World) prepareEnemy(p Point, kind, zone string) (Drone, bool) {
	if zone != "approach" && zone != "surge" && w.quietRoad(p) {
		return Drone{}, false
	}
	if p.X < 4 || p.X >= float64(w.W-4) || p.Y < 4 || p.Y >= float64(w.H-4) {
		return Drone{}, false
	}
	if kind != "digger" && w.solid(p.X, p.Y) {
		return Drone{}, false
	}
	d := spawnDrone(p, kind)
	if kind == "shield_carrier" {
		h := hullFor(&d)
		d.Y = math.Floor(d.Y) + 1 - h.sole
		d.Grounded = true
		if !w.clearEnemy(&d, h) {
			return Drone{}, false
		}
	}
	if !w.placeEnemy(&d) || w.forbiddenSpawn(d.Point, zone) {
		return Drone{}, false
	}
	d.zone = zone
	return d, true
}

func (w *World) forbiddenSpawn(p Point, zone string) bool {
	if zone == "surge" {
		return false
	}
	return (!w.Compact && w.nearSpawn(p)) || (zone != "approach" && w.quietRoad(p))
}

func (w *World) trySpawnBudgeted(p Point, kind, zone string, budget *int) bool {
	_, placed, deferred := w.spawnBudgeted(p, kind, zone, budget)
	return placed || deferred
}

func (w *World) spawnLiveBudgeted(p Point, kind, zone string, budget *int) *Drone {
	d, _, _ := w.spawnBudgeted(p, kind, zone, budget)
	return d
}

func (w *World) spawnBudgeted(p Point, kind, zone string, budget *int) (*Drone, bool, bool) {
	cost := enemyBudgetCost(kind, false)
	if budget != nil && cost > *budget {
		return nil, false, false
	}
	d, ok := w.prepareEnemy(p, kind, zone)
	if !ok {
		return nil, false, false
	}
	if isOrdinaryKind(kind) && zone != "case" && ordinaryHostileCount(w.Drones) >= maxOrdinaryHostiles {
		q := queuedEncounter{at: d.Point, kind: kind, zone: zone, budget: cost, roamRadius: 85}
		if kind == "wraith" {
			q.cloak = 90
			q.faction = factionFauna
		} else if kind == "skitter" || d.Y >= float64(content.Caves.cavernLine()) {
			q.faction = factionFauna
		}
		w.deferred = append(w.deferred, q)
		if budget != nil {
			*budget -= cost
		}
		return nil, false, true
	}
	d.ID = w.nextDroneID()
	w.Drones = append(w.Drones, d)
	if budget != nil {
		*budget -= cost
	}
	return &w.Drones[len(w.Drones)-1], true, false
}

func (r *Raid) nearLivePilot(at Point, radius float64) bool {
	for _, p := range r.Players {
		if p.Status == "live" && p.HP > 0 && p.distance(at) < radius {
			return true
		}
	}
	return false
}

func stepDirector(r *Raid) {
	if len(r.deferred) == 0 {
		return
	}
	active := ordinaryHostileCount(r.Drones)
	if active >= maxOrdinaryHostiles {
		return
	}
	drained := 0
	keep := r.deferred[:0]
	for idx, q := range r.deferred {
		if active >= maxOrdinaryHostiles || drained >= directorDrainBatch {
			keep = append(keep, r.deferred[idx:]...)
			break
		}
		if (q.zone != "surge" && ((q.zone != "approach" && r.quietRoad(q.at)) || (!r.Compact && r.nearSpawn(q.at)))) || !r.directorAllowsKind(q.kind) {
			continue
		}
		if r.nearLivePilot(q.at, directorPilotSafeRadius) {
			keep = append(keep, q)
			continue
		}
		d, ok := r.prepareEnemy(q.at, q.kind, q.zone)
		if !ok {
			continue
		}
		r.hydrateDeferredDrone(&d, q)
		r.Drones = append(r.Drones, d)
		active++
		drained++
	}
	r.deferred = keep
}

func (r *Raid) hydrateDeferredDrone(d *Drone, q queuedEncounter) {
	d.ID = r.nextDroneID()
	d.Faction = q.faction
	d.Cloak = q.cloak
	d.homeSiteID = q.homeSiteID
	d.roamCenter = d.Point
	d.roamRadius = q.roamRadius
	if d.Faction == factionNone && (!r.Real || r.SectorID != "") && !r.Compact && !d.Neutral && !isGuardian(d.Kind) {
		d.Faction = biomeFaction(r.biomeAt(int(d.X)), max(0, int(d.X)/district), r.Seed)
	}
}

type squadEntry struct {
	dx, dy float64
	kind   string
	ground bool
}

func (r *Raid) spawnDirectorSquad(center Point, entries []squadEntry, zone string, budget int) int {
	rem := budget
	placed := 0
	for _, e := range entries {
		if !tierAllowsKind(r.Real, r.Tier, e.kind) {
			continue
		}
		pt := Point{center.X + e.dx, center.Y + e.dy}
		if e.ground {
			spot, ok := r.groundSpot(pt.X, pt.Y)
			if !ok {
				continue
			}
			pt = spot
		}
		if r.trySpawnBudgeted(pt, e.kind, zone, &rem) {
			placed++
		}
	}
	return placed
}

func (r *Raid) directorAllowsKind(kind string) bool {
	if r.SectorID != "" && r.Tier >= mines && (kind == "sniper" || kind == "turret") {
		return true
	}
	return tierAllowsKind(r.Real, r.Tier, kind)
}

func filterDeferredTier(deferred []queuedEncounter, real bool, tier int) []queuedEncounter {
	if !real || tier >= depths {
		return deferred
	}
	if tier == foothills {
		return nil
	}
	return slices.DeleteFunc(deferred, func(q queuedEncounter) bool {
		return !tierAllowsKind(real, tier, q.kind)
	})
}

func eventEscortEntries(kind string, real bool, tier int) []squadEntry {
	if kind == eventExposedVault {
		if real && tier == foothills {
			return []squadEntry{{-4, 0, "digger", false}, {4, 0, "digger", false}}
		}
		return []squadEntry{{-4, 0, "digger", false}, {3, -2, "sentry", false}, {0, -2, "scout", false}}
	}
	if real && tier == foothills {
		return []squadEntry{{-4, -1, "walker", true}, {4, -1, "leaper", true}, {-3, -8, "scout", false}, {3, -8, "scout", false}}
	}
	if real && tier == mines {
		return []squadEntry{{-3, -1, "shield_carrier", true}, {4, -9, "sentry", false}}
	}
	return []squadEntry{{-4, -9, "striker", false}, {4, -8, "sentry", false}}
}
