// Hourly rotating Mutated Anomaly Sectors (Ch 3-4) with zero queue splitting.
package main

import (
	"math"
	"math/rand/v2"
	"time"
)

const (
	anomalyStream        uint64 = 0x414e4f4d414c5931
	anomalyYieldPct             = 40
	anomalyChipDamage           = 2
	anomalyTremorTicks          = 20 * hz
	anomalyTremorWarning        = 5 * hz
	anomalyColdInterval         = 4 * hz
	anomalySporeInterval        = 5 * hz
	anomalyRoofCheck            = 12
)

var (
	anomalySectors = []string{"fungal_abyss", "cinder_caldera", "blackout_citadel"}
	anomalyDefs    = []anomalyView{
		{
			ID:       "seismic_overload",
			Name:     "Seismic Overload",
			Detail:   "Frequent tremors shake loose subterranean rock and boost ore/alloy yields by +40%.",
			YieldPct: anomalyYieldPct,
		},
		{
			ID:       "deep_whiteout",
			Name:     "Deep Whiteout",
			Detail:   "Blinding cryo squalls chill exposed pilots (mitigated by Cold Lining) with +40% Sector yield.",
			YieldPct: anomalyYieldPct,
		},
		{
			ID:       "volatile_spores",
			Name:     "Volatile Spores",
			Detail:   "Drifting subterranean spore pockets corrode lungs (mitigated by Toxic Lining) with +40% Sector yield.",
			YieldPct: anomalyYieldPct,
		},
	}
)

func init() {
	hookActiveAnomalies = func() map[string]anomalyView { return activeAnomaliesAt(time.Now()) }
	hookRaidAnomaly = func(r *Raid) *anomalyView {
		if r == nil {
			return nil
		}
		return r.raidM3.anomaly
	}
	hookStepM3World = stepRaidAnomaly
	hookInitM3Raid = initRaidAnomaly
}

func activeAnomaliesAt(now time.Time) map[string]anomalyView {
	hourSlot := now.UTC().Unix() / 3600
	endsUnix := (hourSlot + 1) * 3600
	rng := rand.New(rand.NewPCG(uint64(hourSlot), anomalyStream))
	count := 1 + rng.IntN(2)
	secPerm := rng.Perm(len(anomalySectors))
	typePerm := rng.Perm(len(anomalyDefs))
	out := make(map[string]anomalyView, count)
	for i := range count {
		def := anomalyDefs[typePerm[i%len(typePerm)]]
		def.EndsUnix = endsUnix
		out[anomalySectors[secPerm[i]]] = def
	}
	return out
}

func sectorAnomalyAt(sectorID string, now time.Time) *anomalyView {
	if sectorID == "" {
		return nil
	}
	active := activeAnomaliesAt(now)
	av, ok := active[sectorID]
	if !ok {
		return nil
	}
	return &av
}

func initRaidAnomaly(r *Raid) {
	if r == nil || !r.Real || r.Compact || r.SectorID == "" {
		return
	}
	applyRaidAnomaly(r, sectorAnomalyAt(r.SectorID, time.Now()))
	hookInitM5Raid(r)
}

func applyRaidAnomaly(r *Raid, anomaly *anomalyView) {
	if r == nil || anomaly == nil {
		return
	}
	cp := *anomaly
	r.raidM3.anomaly = &cp
	for i := range r.containers {
		if r.containers[i].Corpse || r.containers[i].Kind == "pilot_pack" {
			continue
		}
		r.containers[i].Items = applyAnomalyYield(r.containers[i].Items, &cp)
	}
	if r.Compact || !r.Real {
		return
	}
	switch cp.ID {
	case "deep_whiteout":
		r.weather.Condition = "blizzard"
	case "seismic_overload":
		r.weather.Condition = "seismic"
		r.weather.interval = anomalyTremorTicks
		r.weather.warning = anomalyTremorWarning
		r.weather.next = max(1, r.Ticks-anomalyTremorTicks)
	}
}

func applyAnomalyYield(items []packItem, anomaly *anomalyView) []packItem {
	if anomaly == nil || anomaly.YieldPct <= 0 {
		return items
	}
	scale := float64(100+anomaly.YieldPct) / 100.0
	for i := range items {
		it := &items[i]
		if it.Category != "material" || it.Qty <= 0 {
			continue
		}
		qty := int(math.Ceil(float64(it.Qty) * scale))
		if def, ok := lootByID(it.DefID); ok && def.StackMax > 0 {
			qty = min(def.StackMax, qty)
		}
		it.Qty = qty
	}
	return items
}

func stepRaidAnomaly(r *Raid) {
	if r == nil || !r.Real || r.Compact || r.Ticks <= 0 {
		return
	}
	stepSingleAnomaly(r, r.raidM3.anomaly)
	stepSingleAnomaly(r, r.raidM5.extraAnomaly)
}

func stepSingleAnomaly(r *Raid, av *anomalyView) {
	if av == nil {
		return
	}
	switch av.ID {
	case "deep_whiteout":
		if r.Ticks%anomalyColdInterval == 0 {
			stepWhiteoutExposure(r)
		}
	case "volatile_spores":
		if r.Ticks%anomalySporeInterval == 0 {
			stepSporeExposure(r)
		}
	}
}

func stepWhiteoutExposure(r *Raid) {
	for _, p := range r.Players {
		if p.Status != "live" || !r.surfaceExposed(p.Point) || r.isOverheadSheltered(p.Point) {
			continue
		}
		p.markHit("blizzard", "", 0)
		p.hurt(r.coldExposureDamage(p, anomalyChipDamage))
	}
}

func stepSporeExposure(r *Raid) {
	for _, p := range r.Players {
		if p.Status != "live" || p.Y < float64(stratum3Y) {
			continue
		}
		p.markHit("toxic spores", "", 0)
		p.hurt(hazardElementDamage(p, "toxic", anomalyChipDamage))
	}
}

func (r *Raid) isOverheadSheltered(at Point) bool {
	x := int(at.X)
	if x < 0 || x >= r.W {
		return false
	}
	top := max(0, int(at.Y)-anomalyRoofCheck)
	for y := int(at.Y) - 1; y >= top; y-- {
		if y >= 0 && y < r.H && r.Rows[y][x] != '.' {
			return true
		}
	}
	return false
}
