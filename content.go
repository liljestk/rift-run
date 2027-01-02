// The same versioned definitions compile into the host and the offline worker.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

//go:embed content/*.json
var definitions embed.FS

type regionDefinition struct {
	Version                  int
	ID, Guardian             string
	Tier, MinLevel, MaxLevel int
	Biomes                   []string
	Formats                  []raidFormat
	Conditions               []condition
	Elites                   []string
}

type raidFormat struct {
	ID, Name                        string
	Seconds, AdmitSeconds, Capacity int
	RealSeconds                     int `json:",omitempty"`
}

type entries[T any] struct {
	Version int
	Entries []T
}

type enemyDefinition struct {
	ID string
	enemySpec
}

type gameContent struct {
	regionDefinition
	Districts entries[districtDef]
	Sectors   entries[sectorDef]
	Loot      lootCatalog
	Hideout   hideoutCatalog
	Chapters  entries[chapterMission]
	Endgame   endgameCatalog
	Missions  entries[Contract]
	Campaign  entries[campaignStage]
	Families  entries[family]
	Enemies   entries[enemyDefinition]
	Caves     caveConfig
	Elements  elementConfig
}

var content = mustLoadContent()

func mustLoadContent() gameContent {
	var c gameContent
	files := map[string]any{"frostline": &c.regionDefinition, "missions": &c.Missions, "families": &c.Families, "enemies": &c.Enemies}
	files["districts"] = &c.Districts
	files["sectors"] = &c.Sectors
	files["loot"] = &c.Loot
	files["hideout"] = &c.Hideout
	files["chapters"] = &c.Chapters
	files["endgame"] = &c.Endgame
	files["campaign"] = &c.Campaign
	files["caves"] = &c.Caves
	files["elements"] = &c.Elements
	for name, target := range files {
		raw, err := definitions.ReadFile("content/" + name + ".json")
		if err != nil {
			panic(err)
		}
		if err = decodeDefinition(raw, target); err != nil {
			panic(fmt.Errorf("%s: %w", name, err))
		}
	}
	if err := c.validate(); err != nil {
		panic(err)
	}
	return c
}

func decodeDefinition(raw []byte, target any) error {
	if !json.Valid(raw) {
		return errors.New("invalid content JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(target)
}

func (c gameContent) validate() error {
	if c.Version != 1 || c.Missions.Version != 1 || c.Enemies.Version != 1 || c.Families.Version != 1 {
		return errors.New("unsupported content version")
	}
	if c.ID != "frostline" || c.Tier != 1 || c.MinLevel != 1 || c.MaxLevel < c.MinLevel || !isGuardian(c.Guardian) {
		return errors.New("invalid Frostline configuration")
	}
	sites := siteIDs(c.Districts.Entries)
	for _, check := range []func() error{
		c.validateWorld,
		c.Elements.validate,
		func() error { return validateConditions(c.Conditions) },
		func() error { return validateDistricts(c.Districts) },
		func() error { return validateSectors(c.Sectors, c.Biomes) },
		func() error { return validateLoot(c.Loot, c.Sectors.Entries) },
		func() error { return validateHideout(c.Hideout, c.Loot) },
		func() error { return validateChapters(c.Chapters, c.Sectors.Entries) },
		func() error { return validateEndgame(c.Endgame, c.Sectors.Entries) },
		func() error { return validateMissions(c.Missions.Entries, sites) },
		func() error { return validateCampaign(c.Campaign, sites) },
		func() error { return validateElites(c.Elites) },
		func() error { return validateFamilies(c.Families.Entries) },
		func() error { return validateEnemies(c.Enemies.Entries) },
		func() error { return validateCaves(c.Caves, c.Biomes) },
	} {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

const (
	minRaidSeconds    = 60
	maxRaidSeconds    = 3599
	maxFrontierPilots = 10
)

func (c gameContent) validateWorld() error {
	if len(c.Formats) != 2 || c.Formats[0].ID != "frontier" || c.Formats[1].ID != "vault" {
		return errors.New("expected Frontier then Vault Run")
	}
	for _, f := range c.Formats {
		if !f.valid() {
			return fmt.Errorf("invalid format %q", f.ID)
		}
	}
	biomes := []string{biomeAlpine, biomeCavern, biomeCanyon, biomeVolcanic, biomeRuins}
	if len(c.Biomes) < 2 {
		return errors.New("need multiple Frontier biomes")
	}
	for i, b := range c.Biomes {
		if !slices.Contains(biomes, b) || slices.Contains(c.Biomes[:i], b) {
			return fmt.Errorf("unknown or duplicate biome %q", b)
		}
	}
	return nil
}

func (f raidFormat) valid() bool {
	return strings.TrimSpace(f.Name) != "" && f.Seconds >= minRaidSeconds && f.Seconds <= maxRaidSeconds &&
		f.AdmitSeconds > holdTicks/hz && f.AdmitSeconds <= f.Seconds && f.Capacity > 0 && f.Capacity <= maxFrontierPilots
}

func validateMissions(missions []Contract, sites map[string]bool) error {
	// Completion records use stable IDs. Profiles keep up to maxMissionRecords entries.
	fixed := []string{"salvage", "blackout", "redline"}
	if len(missions) < len(fixed) || len(missions) > maxMissionRecords {
		return errors.New("invalid contract count")
	}
	seen := map[string]bool{}
	for i, m := range missions {
		if m.ID == "" || seen[m.ID] || i < len(fixed) && m.ID != fixed[i] {
			return fmt.Errorf("invalid or reordered contract %q", m.ID)
		}
		if i < len(countedObjectives) && m.Objective != countedObjectives[i] {
			return fmt.Errorf("invalid backup objective for %s", m.ID)
		}
		seen[m.ID] = true
		if !m.valid() || !m.validGoal(sites) {
			return fmt.Errorf("invalid contract %q", m.ID)
		}
	}
	return nil
}

func (m Contract) valid() bool {
	return strings.TrimSpace(m.Name) != "" && strings.TrimSpace(m.Goal) != "" && m.Bonus > 0 && m.Bonus <= 1000
}

func validateFamilies(families []family) error {
	// Position is part of every saved projectile ID.
	kinds := strings.Fields("pistol rocket laser arrow chicken grenade orb disc hail meteor egg swarm bubble spiral borer prism")
	if len(families) != len(kinds) {
		return errors.New("invalid projectile family count")
	}
	for i, f := range families {
		if f.Kind != kinds[i] || f.Name == "" || f.Action == "" || !f.valid() {
			return fmt.Errorf("invalid projectile family %d (%s)", i, f.Kind)
		}
	}
	return nil
}

func (f family) valid() bool {
	return f.Speed > 0 && f.Speed <= 10 && f.Weight >= -1 && f.Weight <= 1 && f.Banks >= 0 && f.Banks <= 10 &&
		min(f.Cycle, f.Damage, f.Clip, f.Reload, f.Blast, f.Life) > 0 && max(f.Cycle, f.Damage, f.Clip, f.Reload, f.Life) <= 300 && f.Blast <= 20
}

func validateEnemies(enemies []enemyDefinition) error {
	base := "mite scout leaper walker digger sentry striker sniper turret colossus drifter leviathan shield_carrier repair_drone warden"
	kinds := strings.Fields(base + " sweeper stalker outpost_turret skitter wraith wyrm")
	if len(enemies) != len(kinds) {
		return errors.New("missing enemy definitions")
	}
	seen := map[string]bool{}
	for _, e := range enemies {
		if !slices.Contains(kinds, e.ID) || seen[e.ID] || !e.valid() {
			return fmt.Errorf("invalid enemy %q", e.ID)
		}
		seen[e.ID] = true
	}
	return nil
}

func (e enemyDefinition) valid() bool {
	if e.HP <= 0 || e.HP > 10000 || e.MemoryTicks <= 0 || e.MemoryTicks > hz*60 {
		return false
	}
	if min(e.Radius, e.Scale, e.Mass, e.SightRange, e.AttackRange) <= 0 || max(e.Radius, e.Scale, e.Mass, e.SightRange, e.AttackRange, e.AlertRadius) > 200 {
		return false
	}
	return min(e.Speed, e.Accel, e.LeadFactor, e.AlertRadius, e.MinRange) >= 0 && max(e.Speed, e.Accel, e.LeadFactor) <= 1 && e.MinRange <= e.AttackRange
}
