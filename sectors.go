// Named unlockable Sectors, natural entryway records, and Rift Surge view/state types.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type sectorDef struct {
	ID, Name                    string
	Chapter                     int
	MinLevel, MinSurveyLv, Tier int
	Biome                       string
	SecondaryBiome              string
	Threat                      string
	Materials                   []string
	POIs                        []string
	MapX, MapY                  int
	HasMagma                    bool
	HasGuardian                 bool
	Detail                      string
}

type entryway struct {
	Kind               string
	SurfaceX, SurfaceY int
	BottomX, BottomY   int
}

type surgeView struct {
	Phase       int
	Label       string `json:",omitempty"`
	OvertimeSec int    `json:",omitempty"`
	Sealing     []int  `json:",omitempty"`
	Final       []int  `json:",omitempty"`
}

type surgeState struct {
	phase       int
	nextWave    int
	nextChip    int
	sealingIDs  []int
	finalIDs    []int
	initialized bool
}

const (
	expectedSectorCount = 7
	minSectorPOIs       = 6
)

func validateSectors(s entries[sectorDef], validBiomes []string) error {
	if s.Version != 1 {
		return errors.New("unsupported sectors version")
	}
	if len(s.Entries) != expectedSectorCount {
		return fmt.Errorf("expected %d sectors, got %d", expectedSectorCount, len(s.Entries))
	}
	seen := make(map[string]bool, len(s.Entries))
	for _, sec := range s.Entries {
		if seen[sec.ID] || !validSector(sec, validBiomes) {
			return fmt.Errorf("invalid or duplicate sector %q", sec.ID)
		}
		seen[sec.ID] = true
	}
	return nil
}

func validSector(sec sectorDef, validBiomes []string) bool {
	if !validSectorRanks(sec) {
		return false
	}
	if !slices.Contains(validBiomes, sec.Biome) || !slices.Contains(validBiomes, sec.SecondaryBiome) {
		return false
	}
	if len(sec.Materials) == 0 || len(sec.POIs) < minSectorPOIs {
		return false
	}
	return sec.MapX >= 0 && sec.MapX <= 100 && sec.MapY >= 0 && sec.MapY <= 100
}

func validSectorRanks(sec sectorDef) bool {
	if strings.TrimSpace(sec.ID) == "" || strings.TrimSpace(sec.Name) == "" || strings.TrimSpace(sec.Threat) == "" {
		return false
	}
	return sec.Chapter >= 1 && sec.MinLevel >= 1 && sec.MinSurveyLv >= 1 &&
		sec.MinSurveyLv <= maxStationLv && sec.Tier >= foothills && sec.Tier <= depths
}

func sectorByID(id string) (sectorDef, bool) {
	for _, sec := range content.Sectors.Entries {
		if sec.ID == id {
			return sec, true
		}
	}
	return sectorDef{}, false
}

func defaultSectorForTier(tier int) string {
	switch {
	case tier <= foothills:
		return "outer_ridge"
	case tier == mines:
		return "red_mesa"
	default:
		return "blackout_citadel"
	}
}

// Default empty SectorID Real Frontier deploys to the highest unlocked tier anchor
// so career level and Survey Command gates are never bypassed by an omitted SectorID.
func defaultSectorForCareer(c career) string {
	for _, id := range []string{"blackout_citadel", "fungal_abyss", "red_mesa"} {
		if ok, _ := sectorUnlocked(c, id, false); ok {
			return id
		}
	}
	return "outer_ridge"
}

func sectorUnlocked(c career, sectorID string, p2p bool) (bool, string) {
	sec, ok := sectorByID(sectorID)
	if !ok {
		return false, "Unknown sector"
	}
	if p2p {
		return true, ""
	}
	if c.level() < sec.MinLevel {
		return false, fmt.Sprintf("Requires Real Level %d", sec.MinLevel)
	}
	if reason := hookSectorSurveyLock(c, sec); reason != "" {
		return false, reason
	}
	return true, ""
}

func fuzzyPopBand(pilots int) string {
	switch {
	case pilots <= 1:
		return "Quiet"
	case pilots <= 4:
		return "Active"
	default:
		return "Contested"
	}
}
