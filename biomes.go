// Seeded biome selection and per-biome world layout dispatch.
package main

import "math/rand/v2"

const (
	biomeAlpine   = "alpine"
	biomeCavern   = "cavern"
	biomeCanyon   = "canyon"
	biomeVolcanic = "volcanic"
	biomeRuins    = "ruins"
)

var allBiomes = []string{
	biomeAlpine,
	biomeCavern,
	biomeCanyon,
	biomeVolcanic,
	biomeRuins,
}

func assignBiomes(rng *rand.Rand, compact bool) []string {
	if compact {
		return []string{allBiomes[rng.IntN(len(allBiomes))]}
	}
	count := width / district
	out := make([]string, 0, count)
	for len(out) < count {
		order := append([]string(nil), allBiomes...)
		rng.Shuffle(len(order), func(i, j int) {
			order[i], order[j] = order[j], order[i]
		})
		if len(out) > 0 && order[0] == out[len(out)-1] {
			order[0], order[1] = order[1], order[0]
		}
		for _, b := range order {
			if len(out) < count {
				out = append(out, b)
			}
		}
	}
	return out
}

func (w World) biomeAt(x int) string {
	if len(w.Biomes) == 0 {
		return biomeAlpine
	}
	if w.Compact {
		return w.Biomes[0]
	}
	idx := max(0, min(len(w.Biomes)-1, x/district))
	return w.Biomes[idx]
}
