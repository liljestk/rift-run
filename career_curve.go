// Rank 1-50 progression curve, Hideout station helpers, and 8-material recipe mapping.
package main

const (
	stationResearch     = 0
	stationArmory       = 1
	stationFabrication  = 2
	stationSurvey       = 3
	stationCount        = 4
	maxStationLv        = 5
	chapterMissionCount = 24
	namedMinRank        = 40
)

// buildThresholds builds a strictly increasing 50-rank curve calibrated around
// 60-90 hrs of play (~800 XP/hr): R2=120, R10=1,908, R24=11,036, R39=34,001, R50=60,005.
func buildThresholds() [maxLevel]int {
	var t [maxLevel]int
	for i := 1; i < maxLevel; i++ {
		t[i] = t[i-1] + rankStepXP(i)
	}
	return t
}

func rankStepXP(rank int) int {
	switch {
	case rank <= 9:
		return 120 + 23*(rank-1)
	case rank <= 23:
		return 340 + 48*(rank-10)
	case rank <= 38:
		return 1020 + 73*(rank-24)
	default:
		return 2114 + 50*(rank-39)
	}
}

func remapRank(oldLv int) int {
	return max(1, (oldLv-1)*4+1)
}

func (c career) stationLv(idx int) int {
	if idx < 0 || idx >= stationCount {
		return 1
	}
	return max(1, min(maxStationLv, int(c.Stations[idx])))
}

func recipeMatCost(oldLv int, p parts) [matCount]int {
	var out [matCount]int
	out[0] = p.Scrap
	if p.Circuits > 0 {
		out[circuitMatIndex(oldLv)] += p.Circuits
	}
	if p.Alloy > 0 {
		out[alloyMatIndex(oldLv)] += p.Alloy
	}
	return out
}

func circuitMatIndex(oldLv int) int {
	switch {
	case oldLv <= 3:
		return 1
	case oldLv <= 5:
		return 2
	case oldLv <= 7:
		return 3
	default:
		return 4
	}
}

func alloyMatIndex(oldLv int) int {
	switch {
	case oldLv <= 5:
		return 5
	case oldLv <= 8:
		return 6
	default:
		return 7
	}
}

func (c career) hasMats(cost [matCount]int) bool {
	for i, need := range cost {
		if c.MatBank[i] < need {
			return false
		}
	}
	return true
}

func (c *career) spendMats(cost [matCount]int) bool {
	if !c.hasMats(cost) {
		return false
	}
	for i, need := range cost {
		c.MatBank[i] -= need
	}
	return true
}

func (c career) hasParts(r recipe) bool {
	hasLegacy := r.Scrap > 0 || r.Circuits > 0 || r.Alloy > 0
	if hasLegacy && c.Scrap >= r.Scrap && c.Circuits >= r.Circuits && c.Alloy >= r.Alloy {
		return true
	}
	return c.hasMats(r.Mats)
}

func (c *career) spendParts(r recipe) bool {
	hasLegacy := r.Scrap > 0 || r.Circuits > 0 || r.Alloy > 0
	if hasLegacy && c.Scrap >= r.Scrap && c.Circuits >= r.Circuits && c.Alloy >= r.Alloy {
		c.Scrap -= r.Scrap
		c.Circuits -= r.Circuits
		c.Alloy -= r.Alloy
		return true
	}
	return c.spendMats(r.Mats)
}
