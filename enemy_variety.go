// Per-unit deterministic scale & visual variant diversity, intelligence tiers, and biome rosters.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	intelInstinctive uint8 = 0
	intelSquad       uint8 = 1
	intelTactical    uint8 = 2
)

func intelTierFor(kind string, elite bool) uint8 {
	if elite {
		return intelTactical
	}
	switch kind {
	case "mite", "skitter", "drifter", "digger", "leaper":
		return intelInstinctive
	case "sniper", "striker", "sweeper", "stalker", "wraith":
		return intelTactical
	default:
		return intelSquad
	}
}

func scaleRangeFor(kind string, role uint8) (float64, float64) {
	if role == roleLeader {
		return 1.10, 1.20
	}
	switch kind {
	case "mite", "skitter":
		return 0.78, 1.18
	case "colossus", "striker", "wraith", "wyrm":
		return 0.90, 1.20
	default:
		return 0.86, 1.16
	}
}

func applyEnemyVariety(w *World, d *Drone, seed uint64, role uint8) {
	if d == nil || isGuardian(d.Kind) || d.Kind == outpostTurretKind {
		return
	}
	h := (seed ^ uint64(d.ID)*2654435761 ^ uint64(int(d.X)*31+int(d.Y)*97)) * 73856093
	d.Variant = uint8((h >> 8) % 8)
	d.role = role
	d.intelTier = intelTierFor(d.Kind, d.Elite != "")
	if role == roleLeader && d.Elite == "" {
		d.HP = int(math.Round(float64(d.HP) * 1.2))
		d.MaxHP = d.HP
	}
	if isTurretKind(d.Kind) {
		return
	}
	lo, hi := scaleRangeFor(d.Kind, role)
	frac := float64((h>>16)&0x3ff) / 1023.0
	mult := lo + (hi-lo)*frac
	origScale, origRadius := d.Scale, d.Radius
	d.Scale = math.Round(origScale*mult*100) / 100
	d.Radius = math.Round(origRadius*mult*100) / 100
	if w != nil && d.Kind != "digger" && d.Kind != "wyrm" {
		if !w.fitsEnemy(hullFor(d), d.X, d.Y) && !w.clearEnemy(d, hullFor(d)) {
			d.Scale, d.Radius = origScale, origRadius
		}
	}
}

func biomeFaction(biome string, zoneIdx int, seed uint64) uint8 {
	pick := int((seed + uint64(zoneIdx)) % 3)
	switch biome {
	case biomeAlpine:
		return []uint8{factionRemnant, factionSyndicate, factionReclaimers}[pick]
	case biomeCanyon:
		return []uint8{factionSyndicate, factionRemnant, factionReclaimers}[pick]
	case biomeVolcanic:
		return []uint8{factionSyndicate, factionReclaimers, factionRemnant}[pick]
	case biomeCavern:
		return []uint8{factionReclaimers, factionSyndicate, factionRemnant}[pick]
	default:
		return []uint8{factionRemnant, factionReclaimers, factionSyndicate}[pick]
	}
}

func biomeRoamKind(rng *rand.Rand, biome string, chapter int, aerial bool) string {
	if aerial {
		return biomeAirRoamKind(rng, biome, chapter)
	}
	if chapter >= 3 && (biome == biomeCavern || biome == biomeVolcanic) && rng.IntN(3) == 0 {
		return "stalker"
	}
	if chapter >= 2 && (biome == biomeAlpine || biome == biomeCanyon) && rng.IntN(3) == 0 {
		return "sniper"
	}
	if rng.IntN(3) == 0 {
		return "leaper"
	}
	return "walker"
}

func biomeAirRoamKind(rng *rand.Rand, biome string, chapter int) string {
	if chapter >= 3 && rng.IntN(3) == 0 {
		return "sweeper"
	}
	if chapter >= 2 && (biome == biomeCanyon || biome == biomeRuins) && rng.IntN(2) == 0 {
		return "sentry"
	}
	return "scout"
}
