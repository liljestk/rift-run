// Tests for Encounter Director budgets/caps, tier gating and Frontier dynamic events.
package main

import (
	"slices"
	"testing"
)

func droneKindCounts(drones []Drone) map[string]int {
	counts := make(map[string]int)
	for _, d := range drones {
		counts[d.Kind]++
	}
	return counts
}

func TestDirectorBudgetsAndCap(t *testing.T) {
	want := map[string]int{
		"mite": 1, "scout": 2, "walker": 3, "leaper": 3,
		"digger": 4, "sentry": 4, "sniper": 5, "repair_drone": 5,
		"turret": 5, "striker": 6, "shield_carrier": 6, "colossus": 12,
	}
	for kind, cost := range want {
		if enemyBudgetCost(kind, false) != cost || enemyBudgetCost(kind, true) != cost*2 {
			t.Fatalf("cost mismatch for %s: base=%d elite=%d", kind, enemyBudgetCost(kind, false), enemyBudgetCost(kind, true))
		}
	}
	if enemyBudgetCost("drifter", false)+enemyBudgetCost(leviathan, false)+enemyBudgetCost(warden, false) != 0 {
		t.Fatal("neutral or guardian should have zero ordinary budget cost")
	}
	if standardEncounterBudget != 10 || fortifiedSiteBudget != 24 || maxOrdinaryHostiles != 96 {
		t.Fatal("unexpected director budget constants")
	}
	w := buildWorld(7, false, false, 8)
	if ordinaryHostileCount(w.Drones) > maxOrdinaryHostiles || len(w.deferred) == 0 {
		t.Fatalf("invalid cap/overflow: ordinary=%d deferred=%d", ordinaryHostileCount(w.Drones), len(w.deferred))
	}
	counts := droneKindCounts(w.Drones)
	if counts["shield_carrier"] == 0 || counts["repair_drone"] == 0 {
		t.Fatalf("missing support enemies in Fast Frontier: %v", counts)
	}
}

func TestDirectorDeferredDrain(t *testing.T) {
	r := sizedRaid(7, false, false, 8)
	beforeDeferred := len(r.deferred)
	r.step()
	if ordinaryHostileCount(r.Drones) > maxOrdinaryHostiles {
		t.Fatalf("director exceeded cap on step: %d", ordinaryHostileCount(r.Drones))
	}
	removed := 0
	r.Drones = slices.DeleteFunc(r.Drones, func(d Drone) bool {
		if removed < 5 && isOrdinaryHostile(d) {
			removed++
			return true
		}
		return false
	})
	for range 3 {
		r.step()
	}
	if len(r.deferred) >= beforeDeferred || ordinaryHostileCount(r.Drones) > maxOrdinaryHostiles {
		t.Fatalf("unexpected drain result: deferred=%d->%d ordinary=%d", beforeDeferred, len(r.deferred), ordinaryHostileCount(r.Drones))
	}
	for _, d := range r.Drones {
		if (d.zone != "approach" && r.quietRoad(d.Point)) || (!r.Compact && r.nearSpawn(d.Point)) {
			t.Fatalf("director spawned %s in forbidden zone at %v", d.Kind, d.Point)
		}
	}
}

func TestDirectorTierGating(t *testing.T) {
	foot := buildRegion(7, roomKey{true, false, foothills, "", 0}, 4)
	fc := droneKindCounts(foot.Drones)
	if fc["shield_carrier"] > 0 || fc["repair_drone"] > 0 || len(foot.deferred) > 0 {
		t.Fatalf("Foothills included support or deferred spawns: counts=%v deferred=%d", fc, len(foot.deferred))
	}
	mine := buildRegion(7, roomKey{true, false, mines, "", 0}, 4)
	mc := droneKindCounts(mine.Drones)
	if mc["shield_carrier"] == 0 || mc["repair_drone"] == 0 || mc["colossus"] > 0 || mc[leviathan] > 0 {
		t.Fatalf("unexpected Mines roster: %v", mc)
	}
	deep := buildRegion(7, roomKey{true, false, depths, "", 0}, 4)
	dc := droneKindCounts(deep.Drones)
	if dc["shield_carrier"] == 0 || dc["repair_drone"] == 0 || dc["colossus"] == 0 {
		t.Fatalf("Depths missing full roster: %v", dc)
	}
}

func TestDynamicEventsFrontierLifecycle(t *testing.T) {
	vault := room(7, true)
	vault.Ticks = 10
	vault.step()
	if len(vault.events) != 0 || len(hookVisibleEvents(vault)) != 0 {
		t.Fatalf("Vault Run should have zero dynamic events: %+v", vault.events)
	}
	r := sizedRaid(11, false, true, 4)
	limit := formatForRule(false, r.Real).Seconds * hz
	r.Ticks = limit*3/4 + 2
	r.step()
	if len(hookVisibleEvents(r)) != 0 {
		t.Fatalf("event activated early: %+v", r.events)
	}
	r.Ticks = limit*3/4 + 1
	r.step()
	if len(hookVisibleEvents(r)) != 1 {
		t.Fatalf("expected 1 active event at 25%%, got %+v", r.events)
	}
	r.Ticks = limit*2/5 + 1
	r.step()
	if len(r.events) != 2 || !r.events[1].Activated || r.events[0].Kind == r.events[1].Kind {
		t.Fatalf("expected 2 distinct events at 60%%, got %+v", r.events)
	}
	for _, ev := range r.events {
		if r.quietRoad(ev.Point) || r.nearSpawn(ev.Point) {
			t.Fatalf("event %s inside protected zone at %v", ev.Kind, ev.Point)
		}
	}
	r2 := sizedRaid(11, false, true, 4)
	r2.Ticks = limit*2/5 + 1
	r2.step()
	if r2.events[0].Kind != r.events[0].Kind || r2.events[1].Kind != r.events[1].Kind {
		t.Fatalf("non-deterministic events: %+v vs %+v", r.events, r2.events)
	}
}

func TestDynamicEventSupplyDrop(t *testing.T) {
	foot := regionalRaid(5, roomKey{true, false, foothills, "", 0}, 4)
	cb, ob := len(foot.Caches), len(foot.Ore)
	ev := foot.triggerEventKind(eventSupplyDrop)
	if !ev.Activated || foot.quietRoad(ev.Point) || foot.nearSpawn(ev.Point) {
		t.Fatalf("invalid Foothills supply_drop placement: %+v", ev)
	}
	if len(foot.Caches) <= cb || len(foot.Ore) < ob+4 {
		t.Fatalf("supply_drop missing loot: caches=%d->%d ore=%d->%d", cb, len(foot.Caches), ob, len(foot.Ore))
	}
	drop := foot.Caches[len(foot.Caches)-1]
	if drop.Parts.Scrap == 0 || drop.Parts.Circuits != 0 || cacheGrade(drop) > 0 {
		t.Fatalf("Foothills supply_drop escaped tier cap: %+v", drop)
	}
	mine := regionalRaid(5, roomKey{true, false, mines, "", 0}, 4)
	mev := mine.triggerEventKind(eventSupplyDrop)
	mdrop := mine.Caches[len(mine.Caches)-1]
	if mdrop.Parts.Scrap == 0 || mdrop.Parts.Circuits == 0 || cacheGrade(mdrop) > 2 {
		t.Fatalf("Mines supply_drop tier mismatch: %+v", mdrop)
	}
	p := &Pilot{Point: Point{mev.X + 8, mev.Y}, Status: "live", HP: 100}
	mine.Players["p"], mine.events, mine.eventsInit = p, []worldEvent{mev}, true
	hookStepEvents(mine)
	if p.runJournal.Events&(1<<0) == 0 {
		t.Fatalf("supply_drop journal bit not marked: %b", p.runJournal.Events)
	}
}

func TestDynamicEventExposedVault(t *testing.T) {
	deep := regionalRaid(5, roomKey{true, false, depths, "", 0}, 4)
	coresB, cachesB := len(deep.Cores), len(deep.Caches)
	vev := deep.triggerEventKind(eventExposedVault)
	if !vev.Activated || int(vev.Y) <= content.Caves.cavernLine() {
		t.Fatalf("exposed_vault not below cavernLine: %+v", vev)
	}
	if len(deep.Cores) <= coresB || len(deep.Caches) <= cachesB {
		t.Fatal("exposed_vault missing core or cache")
	}
	if cacheGrade(deep.Caches[len(deep.Caches)-1]) < 3 || !deep.standardRoute(deep.Gates[0]) {
		t.Fatal("exposed_vault failed Epic+ grade floor or broke exit reachability")
	}
	p := &Pilot{Point: Point{vev.X + 5, vev.Y}, Status: "live", HP: 100}
	deep.Players["p"], deep.events, deep.eventsInit = p, []worldEvent{vev}, true
	hookStepEvents(deep)
	if p.runJournal.Events&(1<<1) == 0 {
		t.Fatalf("exposed_vault journal bit not marked: %b", p.runJournal.Events)
	}
}

func TestDynamicEventEscapedEliteAndJournal(t *testing.T) {
	r := regionalRaid(9, roomKey{true, false, depths, "", 0}, 4)
	ev := r.triggerEventKind(eventEscapedElite)
	idx := len(r.Drones) - 1
	elite := r.Drones[idx]
	if !ev.Activated || elite.Elite == "" || !slices.Contains(content.Elites, elite.Elite) || elite.MaxHP != specFor(elite.Kind).HP*eliteHealth {
		t.Fatalf("invalid escaped elite: %+v", elite)
	}
	near := &Pilot{Point: Point{ev.X + 10, ev.Y}, Status: "live", HP: 100}
	far := &Pilot{Point: Point{ev.X + 50, ev.Y}, Status: "live", HP: 100}
	r.Players = map[string]*Pilot{"near": near, "far": far}
	r.events = []worldEvent{ev}
	r.eventsInit = true
	hookStepEvents(r)
	if near.runJournal.Events&(1<<2) == 0 || far.runJournal.Events&(1<<2) != 0 {
		t.Fatalf("unexpected journal bits: near=%b far=%b", near.runJournal.Events, far.runJournal.Events)
	}
	oreB, cachesB := len(r.Ore), len(r.Caches)
	r.damageDroneDirect(idx, elite.HP+500, 0, 0, near, true, true)
	hookStepEvents(r)
	if !near.credits.elite || len(r.Ore) < oreB+4 || r.events[0].State != "cleared" {
		t.Fatalf("escaped elite kill mismatch: credit=%v ore=%d->%d state=%s", near.credits.elite, oreB, len(r.Ore), r.events[0].State)
	}
	if !slices.ContainsFunc(r.Caches[cachesB:], func(c Cache) bool { return c.Parts.Alloy > 0 }) {
		t.Fatalf("Depths escaped elite missed alloy part: %+v", r.Caches[cachesB:])
	}
}
