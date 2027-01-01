// Automated Outpost Turrets: safe-hub spawning and Standing-aware Friend-or-Foe targeting.
package main

import "math/rand/v2"

const (
	outpostTurretKind    = "outpost_turret"
	outpostDefenseRadius = 44.0
)

var outpostTurretAnchors = [...]float64{112, 1560, 2920}

func init() {
	hookTurretTarget = outpostTurretTarget
	hookSpawnOutpostTurrets = spawnOutpostTurrets
}

func spawnOutpostTurrets(w *World, _ *rand.Rand, _ sectorDef) {
	if w == nil || !w.Real || w.SectorID == "" || w.Compact {
		return
	}
	for _, anchorX := range outpostTurretAnchors {
		d, ok := w.groundOutpostTurret(anchorX)
		if !ok {
			continue
		}
		d.ID = w.nextDroneID()
		w.Drones = append(w.Drones, d)
	}
}

func (w *World) groundOutpostTurret(anchorX float64) (Drone, bool) {
	for _, dx := range [...]float64{0, 10, -10, 20, -20, 30, -30, 40, -40} {
		x := anchorX + dx
		if x < 16 || x >= float64(w.W-16) {
			continue
		}
		spot, ok := w.groundSpot(x, roadY-2)
		if !ok || w.nearSpawn(spot) {
			continue
		}
		d := spawnDrone(spot, outpostTurretKind)
		d.zone = "outpost"
		if !w.placeEnemy(&d) || w.nearSpawn(d.Point) {
			continue
		}
		if !w.solid(d.X, d.Y+hullFor(&d).sole+contactEpsilon) {
			continue
		}
		return d, true
	}
	return Drone{}, false
}

func isTurretKind(kind string) bool {
	return kind == "turret" || kind == outpostTurretKind
}

func (r *Raid) handleSpecialWreck(pos Point, kind string) bool {
	if kind == outpostTurretKind {
		return true
	}
	hookEnemyWreck(r, pos, kind)
	if isGuardian(kind) {
		r.bossWreckKind(pos, kind)
		return true
	}
	return false
}

func (r *Raid) resolveTurretTarget(b *Drone, target *Pilot, dist float64) (*Pilot, float64) {
	if b.Kind != outpostTurretKind {
		return target, dist
	}
	t := hookTurretTarget(r, b)
	if t == nil {
		return nil, 0
	}
	return t, b.distance(t.Point)
}

func outpostTurretTarget(r *Raid, d *Drone) *Pilot {
	if r == nil || d == nil || !isTrackedPvPRaid(r) || d.Kind != outpostTurretKind {
		return nil
	}
	spec := specFor(d.Kind)
	var best *Pilot
	bestDist := spec.SightRange + 1
	for _, id := range r.liveIDs() {
		p := r.Players[id]
		if !outpostTurretHostile(r, d, id, p) {
			continue
		}
		dist := d.distance(p.Point)
		if dist > spec.SightRange || !r.clearLine(d.Point, p.Point) {
			continue
		}
		if dist < bestDist {
			best, bestDist = p, dist
		}
	}
	return best
}

func outpostTurretHostile(r *Raid, d *Drone, pID string, p *Pilot) bool {
	if p == nil || p.Status != "live" || p.pilotM4.downedTicks > 0 {
		return false
	}
	if p.permit != nil && p.permit.Standing <= standingRenegade {
		return true
	}
	for _, tID := range r.liveIDs() {
		if tID == pID {
			continue
		}
		trusted := r.Players[tID]
		if trusted == nil || trusted.permit == nil || trusted.permit.Standing < standingTrusted {
			continue
		}
		if d.distance(trusted.Point) <= outpostDefenseRadius && r.isAggressorAgainst(pID, tID) {
			return true
		}
	}
	return false
}
