// Rift Surge border sweeper/stalker waves and overtime exposure damage.
package main

const surgeBorderMargin = 24 // West/east border spawn offset from map edge

func (r *Raid) surgeWaveParity() int {
	if r.Ticks <= surgeFinalTicks {
		return ((surgeFinalTicks - r.Ticks) / surgeFinalWaveInterval) & 1
	}
	return ((surgeWarningTicks - r.Ticks) / surgeWaveInterval) & 1
}

func (r *Raid) spawnSurgeWave() {
	if ordinaryHostileCount(r.Drones) >= maxOrdinaryHostiles {
		return
	}
	westX, eastX := surgeBorderMargin, r.W-surgeBorderMargin
	if r.surgeWaveParity() == 1 {
		westX, eastX = eastX, westX
	}
	budget := fortifiedSiteBudget
	r.trySpawnSurgeUnit("sweeper", westX, false, &budget)
	if ordinaryHostileCount(r.Drones) < maxOrdinaryHostiles {
		r.trySpawnSurgeUnit("stalker", eastX, true, &budget)
	}
}

func (r *Raid) trySpawnSurgeUnit(kind string, edgeX int, tryTunnel bool, budget *int) {
	if tryTunnel {
		if pt, ok := r.findSurgeTunnelSpot(kind, edgeX); ok && r.trySpawnBudgeted(pt, kind, "surge", budget) {
			return
		}
	}
	for _, x := range []int{edgeX, r.W - edgeX} {
		if pt, ok := r.findSurgeBorderSpot(kind, x); ok && r.trySpawnBudgeted(pt, kind, "surge", budget) {
			return
		}
	}
}

func (r *Raid) surgeFits(kind string, pt Point) bool {
	if pt.X < 4 || pt.X >= float64(r.W-4) || pt.Y < 4 || pt.Y >= float64(r.H-4) {
		return false
	}
	if r.nearLivePilot(pt, directorPilotSafeRadius) {
		return false
	}
	d := spawnDrone(pt, kind)
	if kind == "stalker" {
		return r.placeEnemy(&d)
	}
	return r.fitsEnemy(hullFor(&d), pt.X, pt.Y)
}

func (r *Raid) findSurgeBorderSpot(kind string, edgeX int) (Point, bool) {
	dir := 1
	if edgeX > r.W/2 {
		dir = -1
	}
	for _, dx := range []int{0, 6, 12} {
		if pt, ok := r.findColumnBorderSpot(kind, edgeX+dir*dx); ok {
			return pt, true
		}
	}
	return Point{}, false
}

func (r *Raid) findColumnBorderSpot(kind string, x int) (Point, bool) {
	for y := 20; y < min(r.H-8, stratum2Y); y++ {
		if !r.solid(float64(x), float64(y)) {
			continue
		}
		lifts := []int{3, 5, 8}
		if kind == "stalker" {
			lifts = []int{1}
		}
		for _, lift := range lifts {
			pt := Point{float64(x) + 0.5, float64(y - lift)}
			if r.surgeFits(kind, pt) {
				return pt, true
			}
		}
		return Point{}, false
	}
	return Point{}, false
}

func (r *Raid) findSurgeTunnelSpot(kind string, edgeX int) (Point, bool) {
	dir := 1
	if edgeX > r.W/2 {
		dir = -1
	}
	maxY := min(r.H-12, int(r.surgeStratumLine())+120)
	for step := 96; step <= 420; step += 36 {
		x := edgeX + dir*step
		if x < 8 || x >= r.W-8 {
			continue
		}
		for y := stratum2Y + 40; y < maxY; y += 20 {
			pt := Point{float64(x) + 0.5, float64(y) + 0.5}
			if kind == "stalker" {
				spot, ok := r.groundSpot(pt.X, pt.Y)
				if !ok {
					continue
				}
				pt = spot
			}
			if r.surgeFits(kind, pt) {
				return pt, true
			}
		}
	}
	return Point{}, false
}

func (r *Raid) applyOvertimeChip() {
	for _, p := range r.Players {
		if p.Status != "live" || p.HP <= 0 {
			continue
		}
		dmg := 0
		if p.Y < float64(stratum2Y) {
			dmg = surgeSurfaceChip
		} else if r.Ticks <= surgeDeepChipStart {
			dmg = surgeDeepChip
		}
		if dmg == 0 {
			continue
		}
		p.HP = max(0, p.HP-dmg)
		if p.HP == 0 {
			p.markHit("collapse", "", 0)
		}
		r.bleed(p, 0, -0.5, dmg, false)
	}
}
