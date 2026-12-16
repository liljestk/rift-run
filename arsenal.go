// Stable fictional gear IDs. Append new families after the existing twenty legacy items.
package main

import "math/rand/v2"

const (
	legacy        = 20
	patterns      = 5
	perks         = 4
	inventorySize = legacy + 16*patterns*perks
)

type family struct {
	name, kind, action                              string
	speed, weight                                   float64
	cycle, damage, clip, reload, blast, banks, life int
}

// Tuning in tiles and simulation ticks. The name describes the base projectile behavior.
var families = []family{
	{"Pocket Riot", "pistol", "Rapid pistol", 4.4, 0, 4, 18, 12, 24, 1, 0, 24},
	{"Moon Bus", "rocket", "Accelerating rocket", 1.3, 0, 24, 65, 2, 68, 11, 0, 42},
	{"Glass Choir", "laser", "Straight laser", 7, 0, 6, 26, 10, 35, 2, 0, 14},
	{"Briar", "arrow", "Arcing arrows", 3.9, .072, 12, 42, 6, 34, 2, 0, 48},
	{"Mother Clucker", "chicken", "Flapping explosive chicken", 1.6, .02, 16, 46, 4, 44, 7, 1, 49},
	{"Doom Plum", "grenade", "Timed bouncing grenade", 2.3, .12, 19, 55, 3, 56, 9, 5, 39},
	{"Bank Holiday", "orb", "Elastic plasma", 3, 0, 8, 24, 8, 30, 3, 5, 56},
	{"Out & Back", "disc", "Returning saw", 3.1, 0, 14, 34, 5, 42, 4, 1, 44},
	{"Bad Forecast", "hail", "Five pellets", 3.4, .046, 16, 15, 4, 40, 2, 0, 15},
	{"Solar Whale", "meteor", "Huge falling star", 2, .08, 34, 92, 1, 90, 16, 0, 46},
	{"Yolk's On You", "egg", "Eggs hatch into chicks", 2.7, .1, 18, 31, 3, 48, 4, 0, 28},
	{"Firefly", "swarm", "Seeks nearby drones", 2.3, 0, 6, 21, 9, 31, 3, 0, 49},
	{"Bath Bomb", "bubble", "Rises and pops", 1.55, -.052, 10, 39, 7, 39, 6, 2, 35},
	{"Pinwheel", "spiral", "Wavy plasma", 2.9, 0, 5, 20, 10, 33, 3, 0, 31},
	{"Ice Pick", "borer", "Tunnels through rock", 2.6, .018, 16, 38, 5, 45, 4, 0, 33},
	{"Disco Inferno", "prism", "Splits mid-flight", 3.5, 0, 20, 32, 4, 52, 4, 0, 25},
}
var patternNames = []string{"Solo", "Skipper", "Duet", "Titan", "Carnival"}
var patternInfo = []string{"single", "extra bounces", "twin shot", "huge blast", "triple shot"}

func variants(out []Tool) {
	for i := legacy; i < len(out); i++ {
		n := i - legacy
		familyID := n / (patterns * perks)
		v := families[familyID]
		grade := (n / perks) % patterns
		mod := affixes[n%perks]
		t := Tool{Name: mod.name + " " + patternNames[grade] + " " + v.name,
			Detail: v.action + " · " + patternInfo[grade] + " · " + mod.detail,
			Grade:  grades[grade], Color: colors[grade], Base: legacy + familyID,
			Reach: v.speed * float64(v.life), Interval: v.cycle, Damage: v.damage + grade*2, Effect: mod.effect,
			Kind: v.kind, Clip: v.clip, Reload: v.reload, Blast: v.blast, Pattern: grade}
		if grade == 3 {
			t.Blast += 5
			t.Interval += 6
			t.Reload += 12
		}
		out[i] = t
	}
}

// Only the selected rotation appears in fresh caches. Carried gear can cross worlds.
func (w *World) rotateLoot(rng *rand.Rand) {
	order := rng.Perm(len(families))
	pool := make([]int, 12)
	for i := range pool {
		grade := min(4, i/3)
		if i == 11 {
			grade = 4
		}
		pool[i] = legacy + order[i]*patterns*perks + grade*perks + rng.IntN(perks)
	}
	w.rotation = pool
	jackpot := rng.IntN(len(w.Starts))
	if w.Compact {
		jackpot = 0
	}
	base := 0
	for i := range w.Caches {
		c := &w.Caches[i]
		if c.Armor > 0 {
			continue
		}
		if c.Amber == 1 {
			c.Gear = pool[rng.IntN(6)]
			continue
		}
		c.Gear = pool[6+rng.IntN(5)]
		if base == jackpot*2+1 && rng.IntN(3) == 0 {
			c.Gear = pool[11]
		}
		base++
	}
}
