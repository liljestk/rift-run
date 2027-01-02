// Subterranean Operation Facility placement and defense guards for Operation Sectors.
package main

import "math/rand/v2"

const (
	opWorldStream uint64 = 0x4f50464143494c31
	opRoomHalfW          = 5
	opRoomHeight         = 5
)

func initOperationRaid(r *Raid) {
	if r == nil || !r.Real || r.Compact || r.SectorID == "" {
		return
	}
	if _, ok := operationBySector(r.SectorID); !ok {
		return
	}
	rng := rand.New(rand.NewPCG(r.Seed, opWorldStream))
	pt := pickOpFacilitySpot(r, rng)
	carveOpFacilityChamber(r, pt)
	r.worldM5.opFacility = pt
	r.worldM5.opHasTarget = true
	r.worldM5.opDefensesUp = true
	spawnOpFacilityGuards(r, pt)
}

func pickOpFacilitySpot(r *Raid, rng *rand.Rand) Point {
	if len(r.Entryways) > 0 {
		ew := r.Entryways[rng.IntN(len(r.Entryways))]
		x := max(40, min(r.W-40, ew.BottomX+12))
		y := max(stratum2Y+40, min(stratum3Y+80, ew.BottomY-2))
		return Point{float64(x) + 0.5, float64(y)}
	}
	x := r.W/3 + rng.IntN(max(1, r.W/3))
	y := stratum2Y + 90 + rng.IntN(120)
	return Point{float64(x) + 0.5, float64(y)}
}

func carveOpFacilityChamber(r *Raid, pt Point) {
	cx, cy := int(pt.X), int(pt.Y)
	r.clearBox(cx-opRoomHalfW, cx+opRoomHalfW, cy-opRoomHeight, cy)
	for x := max(1, cx-opRoomHalfW-1); x <= min(r.W-2, cx+opRoomHalfW+1); x++ {
		if cy+1 >= 0 && cy+1 < r.H {
			r.Rows[cy+1][x] = 'b'
		}
		if cy+2 >= 0 && cy+2 < r.H {
			r.Rows[cy+2][x] = '#'
		}
	}
	r.Torches = append(r.Torches,
		Point{float64(cx - opRoomHalfW + 1), float64(cy - 2)},
		Point{float64(cx + opRoomHalfW - 1), float64(cy - 2)},
	)
}

func spawnOpFacilityGuards(r *Raid, pt Point) {
	if ordinaryHostileCount(r.Drones) >= maxOrdinaryHostiles-2 {
		return
	}
	budget := fortifiedSiteBudget
	for _, spec := range []struct {
		kind string
		dx   float64
	}{
		{"striker", -3.0},
		{"shield_carrier", 3.0},
	} {
		spot := Point{pt.X + spec.dx, pt.Y - 1}
		if !r.nearSpawn(spot) {
			r.trySpawnBudgeted(spot, spec.kind, "operation", &budget)
		}
	}
}
