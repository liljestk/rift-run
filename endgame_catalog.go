// Startup validation for content/endgame.json (Rift Ranks I-V, Operations, Community Projects).
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func validateEndgame(e endgameCatalog, secs []sectorDef) error {
	if e.Version != 1 || len(e.RiftRanks) != maxRiftRank {
		return errors.New("invalid endgame version or rift rank count")
	}
	for i, rk := range e.RiftRanks {
		if rk.Rank != i+1 || strings.TrimSpace(rk.ID) == "" || rk.BossHPMult < 1 || rk.BossCoolScale <= 0 || rk.WaveScale <= 0 {
			return fmt.Errorf("invalid rift rank %d", i+1)
		}
	}
	if len(e.Operations) == 0 || len(e.Projects) == 0 {
		return errors.New("endgame requires operations and projects")
	}
	if err := validateOperations(e.Operations, secs); err != nil {
		return err
	}
	return validateProjects(e.Projects)
}

func validateOperations(ops []operationDef, secs []sectorDef) error {
	seen := make(map[string]bool, len(ops))
	for _, op := range ops {
		if seen[op.ID] || strings.TrimSpace(op.ID) == "" || strings.TrimSpace(op.Name) == "" {
			return fmt.Errorf("invalid operation %q", op.ID)
		}
		seen[op.ID] = true
		if !sectorHasGuardian(secs, op.SectorID) {
			return fmt.Errorf("operation %q references non-guardian sector %q", op.ID, op.SectorID)
		}
		for _, st := range op.Stages {
			if strings.TrimSpace(st) == "" {
				return fmt.Errorf("operation %q has empty stage", op.ID)
			}
		}
	}
	return nil
}

func sectorHasGuardian(secs []sectorDef, id string) bool {
	for _, s := range secs {
		if s.ID == id && s.HasGuardian {
			return true
		}
	}
	return false
}

func validateProjects(projs []projectDef) error {
	validEvents := []string{"relay", "kills", "salvage"}
	validCons := []string{"supply_fee", "early_surge", "tremor_drift"}
	seen := make(map[string]bool, len(projs))
	for _, pr := range projs {
		if seen[pr.ID] || strings.TrimSpace(pr.ID) == "" || pr.BasePerPilot <= 0 || pr.ConsequenceSec <= 0 {
			return fmt.Errorf("invalid community project %q", pr.ID)
		}
		if !slices.Contains(validEvents, pr.Event) || !slices.Contains(validCons, pr.ConsequenceKind) {
			return fmt.Errorf("invalid project event/consequence %q", pr.ID)
		}
		seen[pr.ID] = true
	}
	return nil
}
