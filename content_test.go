package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
)

// Pin stable catalog IDs, weapon pattern tuning, armor shop and base 12 enemy specs.
func TestContentParity(t *testing.T) {
	baseEnemies := make(map[string]enemySpec, 12)
	for _, k := range []string{"mite", "scout", "leaper", "walker", "digger", "sentry", "striker", "sniper", "turret", "colossus", "drifter", "leviathan"} {
		baseEnemies[k] = enemySpecs[k]
	}
	raw, err := json.Marshal([]any{tools[:inventorySize], armorShop, baseEnemies})
	if err != nil {
		t.Fatal(err)
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(raw))
	if sum != "572902ddd746c517c7a480b5b62592efbe4ae41254c800d859c4b49cc0ec6cd9" {
		t.Fatal("catalog or enemy tuning changed", sum)
	}
}
func TestInvalidDefinitions(t *testing.T) {
	for name, edit := range map[string]func(*gameContent){
		"version":         func(c *gameContent) { c.Version = 2 },
		"forecast":        func(c *gameContent) { c.Conditions[2].ID = "normal" },
		"negative weight": func(c *gameContent) { c.Conditions[0].Weight = -1 },
		"tremor timing":   func(c *gameContent) { c.Conditions[2].WarningSeconds = 45 },
		"storm timing":    func(c *gameContent) { c.Conditions[1].IntervalSeconds = 10 },
		"landmark":        func(c *gameContent) { c.Districts.Entries[0].Sites[0].ID = "fake" },
		"action":          func(c *gameContent) { c.Districts.Entries[0].Sites[0].Action = "" },
		"district":        func(c *gameContent) { c.Districts.Entries[0].ID = "pass" },
		"missing biome":   func(c *gameContent) { c.Biomes[0] = "unknown" },
		"duplicate biome": func(c *gameContent) { c.Biomes[0] = c.Biomes[1] },
		"guardian":        func(c *gameContent) { c.Guardian = "unknown" },
		"contract":        func(c *gameContent) { c.Missions.Entries[1].ID = "salvage" },
		"objective":       func(c *gameContent) { c.Missions.Entries[2].Objective = "grant" },
		"negative":        func(c *gameContent) { c.Missions.Entries[0].Bonus = -1 },
		"site":            func(c *gameContent) { c.Missions.Entries[3].Site = "fake" },
		"site target":     func(c *gameContent) { c.Missions.Entries[3].Target = 2 },
		"fallback":        func(c *gameContent) { c.Missions.Entries[3].Fallback = "site" },
		"stray site":      func(c *gameContent) { c.Missions.Entries[0].Site = "relay_station" },
		"projectile":      func(c *gameContent) { c.Families.Entries[0].Kind = "egg" },
		"speed":           func(c *gameContent) { c.Families.Entries[1].Speed = 0 },
		"enemy":           func(c *gameContent) { c.Enemies.Entries[0].ID = "scout" },
		"missing":         func(c *gameContent) { c.Enemies.Entries = nil },
		"format":          func(c *gameContent) { c.Formats[0].Capacity = 11 },
		"clock":           func(c *gameContent) { c.Formats[1].AdmitSeconds = 91 },
		"cave version":    func(c *gameContent) { c.Caves.Version = 2 },
		"cavern offset":   func(c *gameContent) { c.Caves.CavernOffset = 10 },
		"cave worms":      func(c *gameContent) { c.Caves.Worms.MinSteps = c.Caves.Worms.MaxSteps + 1 },
		"cave cabin":      func(c *gameContent) { c.Caves.Cabin.DoorHeight = c.Caves.Cabin.Height },
		"cave light":      func(c *gameContent) { c.Caves.Lighting.MaxDarkness = 0.99 },
		"cave hex":        func(c *gameContent) { c.Caves.Lighting.TorchStem = "brown" },
		"cave biome":      func(c *gameContent) { delete(c.Caves.Biomes, "alpine") },
		"cave biome hex": func(c *gameContent) {
			b := c.Caves.Biomes["cavern"]
			b.Torch = "#12345"
			c.Caves.Biomes["cavern"] = b
		},
	} {
		c := mustLoadContent()
		edit(&c)
		if c.validate() == nil {
			t.Error("accepted invalid", name)
		}
	}
	for _, raw := range []string{"{}{}", `{"typo":1}`} {
		if decodeDefinition([]byte(raw), &regionDefinition{}) == nil {
			t.Fatal("malformed definition")
		}
	}
}

func TestAdditionalContract(t *testing.T) {
	old := contracts
	defer func() { contracts = old }()
	extra := Contract{ID: "salvage_two", Objective: "finds", Name: "Double", Goal: "Recover two", Target: 2, Bonus: 5}
	contracts = append(contracts, extra)
	if err := validateMissions(contracts, siteIDs(content.Districts.Entries)); err != nil {
		t.Fatal(err)
	}
	p := deploy(Input{Mission: len(old)}, Profile{})
	p.Finds = 2
	r := Raid{}
	r.equipment(&p)
	if p.Progress != 2 || p.Bonus != 5 {
		t.Fatal("added contract ignored")
	}
}
