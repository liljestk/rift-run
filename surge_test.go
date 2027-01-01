package main

import (
	"slices"
	"testing"
)

func newSectorRaid(t *testing.T, seed uint64, sectorID string) *Raid {
	t.Helper()
	w, ok := buildSectorWorld(seed, sectorID)
	if !ok {
		t.Fatalf("buildSectorWorld(%d, %q) failed", seed, sectorID)
	}
	limit := formatForRule(false, true).Seconds * hz
	r := &Raid{
		World: w, weather: newEnvironment(w.Seed, false, limit),
		Players: make(map[string]*Pilot), Ticks: limit, HoldTicks: holdTicks, Hz: hz,
	}
	r.exits = slices.Clone(w.exits)
	r.weather.Condition = "normal"
	return r
}

func countOpenSurgeExits(r *Raid) (total, surface, deep int) {
	line := deepStratumY
	if r.SectorID != "" {
		line = sectorDeepStratumY
	}
	for _, group := range [][]Gate{r.Gates, r.exits} {
		for _, g := range group {
			if g.Sealed || g.hidden {
				continue
			}
			if g.Kind != emergencyLift && g.Wait != 0 {
				continue
			}
			total++
			if g.ID >= deepLiftBaseID || g.Y >= line {
				deep++
			} else {
				surface++
			}
		}
	}
	return total, surface, deep
}

func TestSurgePhasesAndExitSealingInvariant(t *testing.T) {
	for _, sectorID := range []string{"outer_ridge", "blackout_citadel"} {
		t.Run(sectorID, func(t *testing.T) {
			runSectorSurgeLifecycle(t, sectorID)
		})
	}
}

func runSectorSurgeLifecycle(t *testing.T, sectorID string) {
	t.Helper()
	r := newSectorRaid(t, 3, sectorID)
	r.Drones = nil
	surf := &Pilot{Point: Point{600, roadY - bodyHeight}, Status: "live", HP: 100, Cargo: 5}
	deep := &Pilot{Point: Point{1460, 686}, Status: "live", HP: 100, Cargo: 5}
	r.Players["surf"] = surf
	r.Players["deep"] = deep

	checkPhase1(t, r)
	checkPhase2(t, r, surf)
	checkPhase3AndOvertime(t, r, surf, deep)
}

func checkPhase1(t *testing.T, r *Raid) {
	t.Helper()
	r.step()
	snap := r.snapshot("surf")
	if snap.Surge != nil {
		t.Fatalf("expected nil Surge in Phase 1, got %+v", snap.Surge)
	}
	for _, g := range snap.Gates {
		if g.Sealed || g.SealSec != 0 {
			t.Fatalf("unexpected sealed/countdown gate in Phase 1: %+v", g)
		}
	}
}

func checkPhase2(t *testing.T, r *Raid, surf *Pilot) {
	t.Helper()
	r.Ticks = 7*60*hz + 1
	r.step()
	snap := r.snapshot("surf")
	if snap.Surge == nil || snap.Surge.Phase != 2 {
		t.Fatalf("expected Phase 2 at 7:00, got %+v", snap.Surge)
	}
	if r.weather.Condition == "normal" {
		t.Fatal("expected weather to intensify from normal in Phase 2")
	}
	checkBunkerCountdowns(t, snap.Gates)
	checkWaveSpawnSafety(t, r)

	r.Ticks = 330*hz + 1
	r.step()
	checkSealedCountAndRejection(t, r, surf, 1)

	r.Ticks = 210*hz + 1
	r.step()
	checkSealedCountAndRejection(t, r, surf, 2)
}

func checkBunkerCountdowns(t *testing.T, gates []Gate) {
	t.Helper()
	countdowns := 0
	for _, g := range gates {
		if g.Kind == "" && g.SealSec > 0 {
			countdowns++
		}
	}
	if countdowns != 2 {
		t.Fatalf("expected 2 outer bunkers counting down at 7:00, got %d", countdowns)
	}
}

func checkWaveSpawnSafety(t *testing.T, r *Raid) {
	t.Helper()
	surgeUnits := 0
	for _, d := range r.Drones {
		if d.Kind != "sweeper" && d.Kind != "stalker" {
			continue
		}
		surgeUnits++
		for _, p := range r.Players {
			if p.Status == "live" && d.distance(p.Point) < directorPilotSafeRadius {
				t.Fatalf("surge %s spawned within %.1f tiles of pilot: dist=%.2f",
					d.Kind, directorPilotSafeRadius, d.distance(p.Point))
			}
		}
	}
	if surgeUnits == 0 {
		t.Fatal("expected initial sweeper/stalker surge wave at 7:00")
	}
}

func checkSealedCountAndRejection(t *testing.T, r *Raid, surf *Pilot, wantSealed int) {
	t.Helper()
	open, _, _ := countOpenSurgeExits(r)
	if open < 2 {
		t.Fatalf("open exit invariant violated: open=%d < 2", open)
	}
	sealed := 0
	var sealedGate Gate
	for _, g := range r.Gates {
		if g.Sealed {
			sealed++
			sealedGate = g
		}
	}
	if sealed != wantSealed {
		t.Fatalf("expected %d sealed outer bunkers, got %d", wantSealed, sealed)
	}
	prev := surf.Point
	surf.Point = sealedGate.Point
	surf.input.Use = true
	if r.atGate(surf) || r.extracting(surf) {
		t.Fatalf("sealed bunker %d allowed extraction", sealedGate.ID)
	}
	if r.nearest(sealedGate.Point).ID == sealedGate.ID {
		t.Fatalf("nearest() selected sealed bunker %d", sealedGate.ID)
	}
	surf.Point = prev
	surf.input.Use = false
	r.checkRecovery()
	for _, g := range r.exits {
		if g.Kind == recoveryExit {
			t.Fatal("checkRecovery spawned recovery pad for surge-sealed bunker")
		}
	}
}

func checkPhase3AndOvertime(t *testing.T, r *Raid, surf, deep *Pilot) {
	t.Helper()
	r.Ticks = 2*60*hz + 1
	r.step()
	snap := r.snapshot("surf")
	if snap.Surge == nil || snap.Surge.Phase != 3 || snap.Surge.OvertimeSec != 0 {
		t.Fatalf("expected Phase 3 pre-overtime at 2:00, got %+v", snap.Surge)
	}
	open, sOpen, dOpen := countOpenSurgeExits(r)
	if open != 2 || sOpen != 1 || dOpen != 1 {
		t.Fatalf("expected 2 final exits (1 surface + 1 deep), got total=%d surf=%d deep=%d", open, sOpen, dOpen)
	}
	for _, g := range r.exits {
		if !g.Sealed && g.Kind == emergencyLift && g.Wait != 0 {
			t.Fatalf("expected final lift %d ready (Wait=0), got %d", g.ID, g.Wait)
		}
	}
	checkOvertimeChipsAndCollapse(t, r, surf, deep)
}

func checkOvertimeChipsAndCollapse(t *testing.T, r *Raid, surf, deep *Pilot) {
	t.Helper()
	surf.HP, deep.HP = 100, 100
	r.Ticks = 1
	r.step()
	snap := r.snapshot("surf")
	if snap.Surge == nil || snap.Surge.OvertimeSec != 90 {
		t.Fatalf("expected OvertimeSec=90 at 0:00, got %+v", snap.Surge)
	}
	if surf.HP != 96 || deep.HP != 100 {
		t.Fatalf("expected surface chip=4 and deep chip=0 at 0:00, got surf=%d deep=%d", surf.HP, deep.HP)
	}
	r.Ticks = -45*hz + 1
	r.step()
	snap = r.snapshot("surf")
	if snap.Surge.OvertimeSec != 45 {
		t.Fatalf("expected OvertimeSec=45 at -0:45, got %d", snap.Surge.OvertimeSec)
	}
	if surf.HP != 92 || deep.HP != 94 {
		t.Fatalf("expected surface -4 and deep -6 at -0:45, got surf=%d deep=%d", surf.HP, deep.HP)
	}
	r.Ticks = -90*hz + 1
	r.step()
	if surf.Status != "lost" || surf.Report == nil || surf.Report.Cause != "collapse" {
		t.Fatalf("expected collapse loss at -1:30, got status=%q report=%+v", surf.Status, surf.Report)
	}
}

func TestSurgeWaveSkipsPilotOnBorder(t *testing.T) {
	r := newSectorRaid(t, 5, "outer_ridge")
	r.Drones = nil
	r.Players["west"] = &Pilot{Point: Point{24, roadY - bodyHeight}, Status: "live", HP: 100}
	r.Players["east"] = &Pilot{Point: Point{float64(r.W - 24), roadY - bodyHeight}, Status: "live", HP: 100}
	r.Ticks = 7*60*hz + 1
	r.step()
	for _, d := range r.Drones {
		for _, p := range r.Players {
			if d.distance(p.Point) < directorPilotSafeRadius {
				t.Fatalf("surge spawn %s at %v violated pilot safety near %v", d.Kind, d.Point, p.Point)
			}
		}
	}
}

func TestSurgeCollapseChipClearsKiller(t *testing.T) {
	r := newSectorRaid(t, 3, "outer_ridge")
	r.Drones = nil
	p := &Pilot{Point: Point{600, roadY - bodyHeight}, Status: "live", HP: 2, Cargo: 1}
	p.markHit("pilot", "rival", 7)
	r.Players["p1"] = p
	r.Ticks = 1
	r.step()
	if p.Report == nil || p.Report.Cause != "collapse" || p.Report.KillerID != "" || p.Report.KillerGear != 0 {
		t.Fatalf("expected collapse loss with cleared killer, got %+v", p.Report)
	}
}

func TestSurgePhase3SealsHiddenHatches(t *testing.T) {
	r := newSectorRaid(t, 3, "outer_ridge")
	r.Drones = nil
	r.Players["p1"] = &Pilot{Point: Point{600, roadY - bodyHeight}, Status: "live", HP: 100}
	r.Ticks = 2*60*hz + 1
	r.step()
	for _, g := range r.exits {
		if g.Kind == maintenanceExit && !slices.Contains(r.surge.finalIDs, g.ID) && !g.Sealed {
			t.Fatalf("non-final hidden hatch %d left unsealed in Phase 3", g.ID)
		}
	}
}

func TestSurgeDisabledInFastAndVault(t *testing.T) {
	cases := []struct {
		name          string
		compact, real bool
	}{{"fast_frontier", false, false}, {"fast_vault", true, false}, {"real_vault", true, true}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gameRoom(11, tc.compact, tc.real)
			r.Drones = nil
			p := &Pilot{Point: r.Starts[0], Status: "live", HP: 100, Cargo: 2}
			r.Players["p1"] = p
			r.Ticks = 2*60*hz + 1
			r.step()
			snap := r.snapshot("p1")
			if snap.Surge != nil {
				t.Fatalf("%s: expected nil Surge, got %+v", tc.name, snap.Surge)
			}
			for _, g := range snap.Gates {
				if g.Sealed {
					t.Fatalf("%s: gate unexpectedly sealed: %+v", tc.name, g)
				}
			}
			r.Ticks = 1
			r.step()
			if p.Status != "lost" || p.Report == nil || p.Report.Cause != "timeout" {
				t.Fatalf("%s: expected timeout at 0:00, got status=%q report=%+v", tc.name, p.Status, p.Report)
			}
		})
	}
}
