// Deep Frontier raid initialization: elite patrols, Guardian HP boost, dual anomalies,
// restricted outer exits (>= 2 open invariant), and Rank III/V bonus Relic vaults.
package main

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

const (
	deepInitStream  uint64 = 0x4445455052494654
	deepRelicStream uint64 = 0x52454c4943564c54
	deepEliteHPMult        = 2.2
)

func initM5Raid(r *Raid) {
	if r == nil || !r.Real || r.Compact {
		return
	}
	r.raidM5.earlySurge = hookCommunityEarly()
	if hookCommunityTremor() && r.weather.Condition == "normal" {
		r.weather.Condition = "seismic"
		r.weather.interval = anomalyTremorTicks * 2
		r.weather.warning = anomalyTremorWarning
		r.weather.next = max(1, r.Ticks-r.weather.interval)
	}
	r.raidM5.riftRank = r.worldM5.riftRank
	initOperationRaid(r)
	def, ok := riftRankDefByNum(r.raidM5.riftRank)
	if !ok {
		return
	}
	rng := rand.New(rand.NewPCG(r.Seed^uint64(def.Rank*97), deepInitStream))
	applyDeepYieldAndRelics(r, def, rng)
	applyDeepDualAnomalies(r, def)
	applyDeepElites(r, def, rng)
	applyDeepWardenHP(r, def)
	if def.RestrictExits {
		applyDeepExitRestriction(r)
	}
}

func applyDeepYieldAndRelics(r *Raid, def riftRankDef, rng *rand.Rand) {
	boost := anomalyView{YieldPct: def.YieldPct}
	for i := range r.containers {
		if r.containers[i].Corpse || r.containers[i].Kind == "pilot_pack" {
			continue
		}
		r.containers[i].Items = applyAnomalyYield(r.containers[i].Items, &boost)
	}
	if def.BonusRelics <= 0 {
		return
	}
	rRng := rand.New(rand.NewPCG(r.Seed^uint64(def.Rank*313), deepRelicStream))
	for i := range def.BonusRelics {
		relicID := pickApexRelic(r.SectorID, rRng)
		if relicID == "" {
			continue
		}
		pt := deepRelicSpot(r, i, rng)
		r.worldM2.nextContainerID++
		r.containers = append(r.containers, lootContainer{
			ID:    r.worldM2.nextContainerID,
			Kind:  "vault_safe",
			Point: pt,
			Items: []packItem{
				{DefID: relicID, Category: "relic", Qty: 1},
				{DefID: "rift_shards", Category: "material", Qty: 1 + def.Rank/3},
			},
		})
	}
}

func deepRelicSpot(r *Raid, idx int, rng *rand.Rand) Point {
	if len(r.Entryways) > 0 {
		ew := r.Entryways[idx%len(r.Entryways)]
		if spot, ok := r.groundSpot(float64(ew.BottomX+4-idx*3), float64(ew.BottomY-2)); ok {
			return spot
		}
	}
	x := float64(r.W/4 + ((idx+1)*r.W)/(3+rng.IntN(2))%(r.W/2))
	if spot, ok := r.groundSpot(x, float64(stratum3Y+40)); ok {
		return spot
	}
	return Point{float64(r.W / 2), float64(roadY - 2)}
}

func pickApexRelic(sectorID string, rng *rand.Rand) string {
	var apex, any []string
	for _, it := range content.Loot.Entries {
		if it.Category != "relic" {
			continue
		}
		matches := len(it.Sectors) == 0 || slices.Contains(it.Sectors, sectorID)
		if matches && it.Apex {
			apex = append(apex, it.ID)
		} else if matches {
			any = append(any, it.ID)
		}
	}
	if len(apex) > 0 {
		return apex[rng.IntN(len(apex))]
	}
	if len(any) > 0 {
		return any[rng.IntN(len(any))]
	}
	return ""
}

func applyDeepDualAnomalies(r *Raid, def riftRankDef) {
	now := time.Now()
	endsUnix := (now.UTC().Unix()/3600 + 1) * 3600
	if r.raidM3.anomaly == nil {
		idx := int((r.Seed + uint64(def.Rank)) % uint64(len(anomalyDefs)))
		av := anomalyDefs[idx]
		av.EndsUnix = endsUnix
		applyRaidAnomaly(r, &av)
	}
	if def.Anomalies < 2 || r.raidM3.anomaly == nil {
		return
	}
	firstID := r.raidM3.anomaly.ID
	for i := range anomalyDefs {
		cand := anomalyDefs[(int(r.Seed)+def.Rank+i)%len(anomalyDefs)]
		if cand.ID == firstID {
			continue
		}
		cand.EndsUnix = endsUnix
		r.raidM5.extraAnomaly = &cand
		applyExtraAnomalyWeather(r, cand)
		return
	}
}

func applyExtraAnomalyWeather(r *Raid, av anomalyView) {
	switch av.ID {
	case "deep_whiteout":
		if r.weather.Condition == "normal" {
			r.weather.Condition = "blizzard"
		}
	case "seismic_overload":
		if r.weather.interval == 0 || r.weather.interval > anomalyTremorTicks {
			r.weather.interval = anomalyTremorTicks
			r.weather.warning = anomalyTremorWarning
			r.weather.next = max(1, r.Ticks-anomalyTremorTicks)
		}
	}
}

func applyDeepElites(r *Raid, def riftRankDef, rng *rand.Rand) {
	promoted := 0
	for i := range r.Drones {
		d := &r.Drones[i]
		if promoted >= def.ExtraElites {
			break
		}
		if d.Elite != "" || isGuardian(d.Kind) || specFor(d.Kind).Neutral || d.Kind == "outpost_turret" || d.Kind == "turret" {
			continue
		}
		if r.nearSpawn(d.Point) {
			continue
		}
		d.Elite = deepEliteName(promoted, rng)
		hp := int(math.Round(float64(d.MaxHP) * deepEliteHPMult))
		d.HP, d.MaxHP = hp, hp
		promoted++
	}
}

func deepEliteName(idx int, rng *rand.Rand) string {
	if len(content.Elites) > 0 {
		return content.Elites[(idx+rng.IntN(len(content.Elites)))%len(content.Elites)]
	}
	return "Rift Vanguard"
}

func applyDeepWardenHP(r *Raid, def riftRankDef) {
	if def.BossHPMult <= 1 {
		return
	}
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.Kind != warden {
			continue
		}
		hp := int(math.Round(float64(d.MaxHP) * def.BossHPMult))
		d.HP, d.MaxHP = hp, hp
	}
}

func applyDeepExitRestriction(r *Raid) {
	var idxs []int
	for i, g := range r.Gates {
		if g.Kind == "" && !g.Sealed {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) == 0 {
		return
	}
	slices.SortFunc(idxs, func(a, b int) int {
		return cmp.Compare(r.Gates[a].X, r.Gates[b].X)
	})
	outer := []int{idxs[0]}
	if len(idxs) > 1 {
		outer = append(outer, idxs[len(idxs)-1])
	}
	for _, gi := range outer {
		if r.openExitCount() <= 2 {
			break
		}
		r.Gates[gi].Sealed = true
		r.Gates[gi].sealTick = 0
	}
}
