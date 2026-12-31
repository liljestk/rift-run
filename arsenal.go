// Stable fictional gear IDs. Append new families after the existing twenty legacy items.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	legacy = 20
	// loanerWeapons are the free starter tools at IDs 0 and 1. They never enter custody.
	loanerWeapons = 2
	patterns      = 5
	perks         = 4
	inventorySize = legacy + 16*patterns*perks
)

type family struct {
	Name, Kind, Action                              string
	Speed, Weight                                   float64
	Cycle, Damage, Clip, Reload, Blast, Banks, Life int
}

// Tuning in tiles and simulation ticks. The name describes the base projectile behavior.
var families = content.Families.Entries
var patternNames = []string{"Solo", "Skipper", "Duet", "Titan", "Carnival"}
var patternInfo = []string{"single", "ricochet +25%", "twin shot", "heavy blast", "triple shot"}

func variants(out []Tool) {
	for i := legacy; i < len(out); i++ {
		n := i - legacy
		familyID := n / (patterns * perks)
		v := families[familyID]
		grade := (n / perks) % patterns
		mod := affixes[n%perks]
		dmg := v.Damage + grade*2
		t := Tool{Name: mod.name + " " + patternNames[grade] + " " + v.Name,
			Detail: v.Action + " · " + patternInfo[grade] + " · " + mod.detail,
			Grade:  grades[grade], Color: colors[grade], Base: legacy + familyID,
			Reach: v.Speed * float64(v.Life), Interval: v.Cycle, Damage: dmg, Effect: mod.effect,
			Kind: v.Kind, Clip: v.Clip, Reload: v.Reload, Blast: v.Blast, Pattern: grade}
		switch grade {
		case 2:
			t.Damage = max(1, int(math.Round(float64(dmg)*0.78)))
		case 3:
			t.Damage = max(1, int(math.Round(float64(dmg)*1.55)))
			if v.Kind == "hail" {
				t.Blast += 2
			} else {
				t.Blast = min(18, t.Blast+5)
			}
			if t.Clip > 2 {
				t.Clip = max(2, (t.Clip+1)/2)
			}
			t.Interval += max(5, v.Cycle*2/3)
			t.Reload += max(10, v.Reload/3)
		case 4:
			t.Damage = max(1, int(math.Round(float64(dmg)*0.68)))
		}
		out[i] = t
	}
}

// Rotation layout: commonRotation Common/Uncommon entries, then rareRotation
// Rare/Epic entries, then one Legendary at legendarySlot.
const (
	commonRotation = 6
	rareRotation   = 5
	legendarySlot  = commonRotation + rareRotation
	rotationSize   = legendarySlot + 1
)

// Only the selected rotation appears in fresh caches. Carried gear can cross worlds.
func (w *World) rotateLoot(rng *rand.Rand) {
	order := rng.Perm(len(families))
	pool := make([]int, rotationSize)
	for i := range pool {
		grade := min(4, i/3)
		if i == legendarySlot {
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
			c.Gear = pool[rng.IntN(commonRotation)]
			continue
		}
		c.Gear = pool[commonRotation+rng.IntN(rareRotation)]
		if base == jackpot*2+1 && rng.IntN(3) == 0 {
			c.Gear = pool[legendarySlot]
		}
		base++
	}
}
