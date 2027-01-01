package main

import (
	"slices"
	"testing"
)

func TestSurgeWestBorderAndCosts(t *testing.T) {
	if got := enemyBudgetCost("sweeper", false); got != 6 {
		t.Fatalf("sweeper cost=%d want 6", got)
	}
	if got := enemyBudgetCost("stalker", false); got != 5 {
		t.Fatalf("stalker cost=%d want 5", got)
	}
	if got := enemyBudgetCost("sweeper", true); got != 12 {
		t.Fatalf("elite sweeper cost=%d want 12", got)
	}
	if got := enemyBudgetCost("stalker", true); got != 10 {
		t.Fatalf("elite stalker cost=%d want 10", got)
	}
	r := newSectorRaid(t, 3, "outer_ridge")
	r.Drones = nil
	r.Players["mid"] = &Pilot{Point: Point{1400, roadY - bodyHeight}, Status: "live", HP: 100}
	r.Ticks = surgeWarningTicks
	r.spawnSurgeWave()
	sawWest := false
	for _, d := range r.Drones {
		if d.zone == "surge" && d.X < 100 {
			sawWest = true
		}
		if d.Kind == "stalker" {
			h := hullFor(&d)
			if !d.Grounded || !r.solid(d.X, d.Y+h.sole+contactEpsilon) {
				t.Fatalf("surge stalker spawned ungrounded at %v (grounded=%v)", d.Point, d.Grounded)
			}
		}
	}
	if !sawWest {
		t.Fatalf("expected west-border surge spawn (X < 100), drones=%+v", r.Drones)
	}
}

func TestSurgeExitOpenChecksWetAndSolid(t *testing.T) {
	r := newSectorRaid(t, 3, "outer_ridge")
	if len(r.Gates) == 0 {
		t.Fatal("missing sector gates")
	}
	g := r.Gates[0]
	if !r.exitOpenForSurge(g) {
		t.Fatalf("expected initial gate %d open for surge", g.ID)
	}
	r.Rows[int(g.Y)][int(g.X)] = '#'
	if r.exitOpenForSurge(g) {
		t.Fatalf("buried gate %d must not count as open for surge", g.ID)
	}
	r.Rows[int(g.Y)][int(g.X)] = '.'
	r.seedFluid(tile(g.Point), water)
	if r.exitOpenForSurge(g) {
		t.Fatalf("flooded gate %d must not count as open for surge", g.ID)
	}
}

func TestSurgePhase3SealsDiscoveredRoofedHatch(t *testing.T) {
	r := newSectorRaid(t, 3, "outer_ridge")
	r.Drones = nil
	r.Players["p1"] = &Pilot{Point: Point{600, roadY - bodyHeight}, Status: "live", HP: 100}
	var target int = -1
	for i := range r.exits {
		if r.exits[i].Kind == maintenanceExit {
			r.exits[i].hidden = false
			r.exits[i].Wait = inactive
			target = i
			break
		}
	}
	if target < 0 {
		t.Fatal("missing maintenanceExit hatch")
	}
	r.Ticks = surgeFinalTicks + 1
	r.step()
	hatch := r.exits[target]
	if slices.Contains(r.surge.finalIDs, hatch.ID) {
		t.Fatalf("unexpected final hatch %d", hatch.ID)
	}
	if !hatch.Sealed {
		t.Fatalf("discovered roofed non-final hatch %d was not sealed in Phase 3", hatch.ID)
	}
	for y := roadY; y <= roadY+3; y++ {
		for dx := -1; dx <= 1; dx++ {
			r.Rows[y][int(hatch.X)+dx] = '.'
		}
	}
	r.stepExits()
	if !r.exits[target].Sealed || r.openExitCount() != 2 {
		t.Fatalf("drilling sealed hatch opened 3rd exit: sealed=%v open=%d",
			r.exits[target].Sealed, r.openExitCount())
	}
}

func TestBlastSetsDigHintOnVaultAlloy(t *testing.T) {
	r := newSectorRaid(t, 3, "blackout_citadel")
	r.Rows[320][500] = vaultAlloy
	owner := &Pilot{Point: Point{496, 320}, Status: "live", HP: 100}
	gear := 0
	for i, tool := range tools {
		if tool.Blast >= 3 && i != landlordID && i != lastAvalancheID {
			gear = i
			break
		}
	}
	shot := &Shot{Point: Point{500, 320}, Gear: gear, owner: owner}
	r.detonate(shot)
	if owner.DigHint != vaultSealHint || owner.digHintTicks != digHintDuration {
		t.Fatalf("expected vault DigHint=%q ticks=%d, got %q ticks=%d",
			vaultSealHint, digHintDuration, owner.DigHint, owner.digHintTicks)
	}
	if r.Rows[320][500] != vaultAlloy {
		t.Fatal("standard blast broke vaultAlloy")
	}
}
