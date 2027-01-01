// Seeded Frontier dynamic events on independent RNG stream 107: supply drop, exposed vault and escaped elite.
package main

import (
	"math/rand/v2"
	"strconv"
)

const (
	eventSupplyDrop   = "supply_drop"
	eventExposedVault = "exposed_vault"
	eventEscapedElite = "escaped_elite"
	eventJournalRange = 24.0
)

var eventMeta = map[string]struct {
	title string
	bit   uint32
}{
	eventSupplyDrop:   {"Crashed Supply Transport", 1 << 0},
	eventExposedVault: {"Exposed Underground Vault", 1 << 1},
	eventEscapedElite: {"Escaped Elite Machine", 1 << 2},
}

func init() {
	hookStepEvents = stepEvents
	hookVisibleEvents = visibleEvents
}

func initEvents(r *Raid) {
	r.eventsInit = true
	if r.Compact {
		return
	}
	rng := rand.New(rand.NewPCG(r.Seed, eventStream))
	pool := []string{eventSupplyDrop, eventExposedVault, eventEscapedElite}
	order := rng.Perm(len(pool))
	limit := formatForRule(false, r.Real).Seconds * hz
	triggers := [2]int{limit * 3 / 4, limit * 2 / 5}
	dur := max(45*hz, limit/4)
	r.events = make([]worldEvent, 0, 2)
	for i := range 2 {
		kind := pool[order[i]]
		r.events = append(r.events, worldEvent{
			ID:          kind + "_" + strconv.Itoa(i+1),
			Kind:        kind,
			Title:       eventMeta[kind].title,
			Radius:      eventJournalRange,
			State:       "scheduled",
			TriggerTick: triggers[i],
			EndTick:     max(0, triggers[i]-dur),
		})
	}
}

func stepEvents(r *Raid) {
	if r.Compact {
		return
	}
	if !r.eventsInit {
		initEvents(r)
	}
	for i := range r.events {
		ev := &r.events[i]
		if !ev.Activated && r.Ticks <= ev.TriggerTick {
			r.activateEvent(ev, rand.New(rand.NewPCG(r.Seed, eventStream+uint64(i+1))))
		}
		if ev.Activated && ev.State == "active" {
			r.stepActiveEvent(ev)
		}
	}
}

func (r *Raid) stepActiveEvent(ev *worldEvent) {
	if ev.Kind == eventEscapedElite {
		r.updateEscapedElite(ev)
	} else if ev.EndTick > 0 && r.Ticks <= ev.EndTick {
		ev.State = "ended"
	}
	if ev.State != "active" {
		return
	}
	bit := eventMeta[ev.Kind].bit
	for _, p := range r.Players {
		if p.Status == "live" && p.HP > 0 && p.distance(ev.Point) <= eventJournalRange {
			p.runJournal.Events |= bit
		}
	}
}

func visibleEvents(r *Raid) []DynamicEventView {
	if r.Compact || len(r.events) == 0 {
		return nil
	}
	var out []DynamicEventView
	for _, ev := range r.events {
		if ev.Activated && ev.State == "active" {
			out = append(out, DynamicEventView{
				ID: ev.ID, Kind: ev.Kind, Title: ev.Title, Point: ev.Point,
				Radius: ev.Radius, State: ev.State, Timer: max(0, r.Ticks-ev.EndTick),
			})
		}
	}
	return out
}

func (r *Raid) triggerEventKind(kind string) worldEvent {
	ev := worldEvent{ID: kind + "_test", Kind: kind, Title: eventMeta[kind].title, Radius: eventJournalRange, State: "scheduled"}
	r.activateEvent(&ev, rand.New(rand.NewPCG(r.Seed, eventStream+9)))
	return ev
}

func (r *Raid) activateEvent(ev *worldEvent, rng *rand.Rand) {
	var ok bool
	switch ev.Kind {
	case eventSupplyDrop:
		ev.Point, ok = r.spawnSupplyDrop(rng)
	case eventExposedVault:
		ev.Point, ok = r.spawnExposedVault(rng)
	case eventEscapedElite:
		ev.Point, ok = r.spawnEscapedElite(rng)
	}
	ev.Activated = true
	ev.State = "skipped"
	if ok {
		ev.State = "active"
	}
}

func (r *Raid) nearExit(pt Point, radius float64) bool {
	for _, gates := range [][]Gate{r.Gates, r.exits} {
		for _, g := range gates {
			if g.distance(pt) < radius {
				return true
			}
		}
	}
	return false
}

func (r *Raid) eventDistrictOrder(rng *rand.Rand) []int {
	n := max(1, len(r.Chart))
	if n == 1 {
		return []int{0}
	}
	out := make([]int, 0, n)
	for _, d := range rng.Perm(n - 1) {
		out = append(out, d+1)
	}
	return append(out, 0)
}

func (r *Raid) findSurfaceEventSpot(rng *rand.Rand) (Point, bool) {
	for _, d := range r.eventDistrictOrder(rng) {
		for _, off := range []float64{385, 412, 430, 560, 588, 610} {
			spot, ok := r.groundSpot(float64(d*district)+off, float64(roadY)-4)
			if ok && !r.quietRoad(spot) && !r.nearSpawn(spot) && !r.nearExit(spot, 18) {
				return spot, true
			}
		}
	}
	return Point{}, false
}

func (r *Raid) spawnSupplyDrop(rng *rand.Rand) (Point, bool) {
	spot, ok := r.findSurfaceEventSpot(rng)
	if !ok {
		return Point{}, false
	}
	cx, cy := int(spot.X), int(spot.Y)
	r.clearBox(cx-3, cx+3, cy-4, cy-1)
	if len(r.Caches) < maxDrops {
		r.Caches = append(r.Caches, r.makeEventCache(rng, Point{spot.X, spot.Y - 0.5}, eventSupplyDrop))
	}
	for k := range 4 {
		r.dropOre(spot, (float64(k)-1.5)*oreDropSpacing)
	}
	r.spawnDirectorSquad(spot, eventEscortEntries(eventSupplyDrop, r.Real, r.Tier), "event", standardEncounterBudget)
	return spot, true
}

func (r *Raid) spawnExposedVault(rng *rand.Rand) (Point, bool) {
	minY, maxY := content.Caves.cavernLine()+18, r.H-content.Caves.FloorMargin-16
	if maxY <= minY {
		return Point{}, false
	}
	for _, d := range r.eventDistrictOrder(rng) {
		for _, off := range []int{380, 415, 565, 595} {
			cx, cy := d*district+off, minY+rng.IntN(maxY-minY)
			pt := Point{float64(cx) + 0.5, float64(cy) + 0.5}
			if r.quietRoad(pt) || r.nearSpawn(pt) || r.nearExit(pt, 24) {
				continue
			}
			r.carveVaultPocket(cx, cy)
			if len(r.Caches) < maxDrops {
				r.Caches = append(r.Caches, r.makeEventCache(rng, Point{float64(cx) - 2, float64(cy) + 1}, eventExposedVault))
			}
			r.Cores = append(r.Cores, Point{float64(cx) + 2, float64(cy) + 1})
			r.spawnDirectorSquad(pt, eventEscortEntries(eventExposedVault, r.Real, r.Tier), "event", standardEncounterBudget)
			return pt, true
		}
	}
	return Point{}, false
}

func (r *Raid) carveVaultPocket(cx, cy int) {
	r.clearBox(cx-6, cx+6, cy-4, cy+1)
	for x := max(1, cx-6); x <= min(r.W-2, cx+6); x++ {
		r.Rows[cy+2][x] = 'b'
	}
	r.Torches = append(r.Torches, Point{float64(cx-4) + 0.5, float64(cy-2) + 0.5}, Point{float64(cx+4) + 0.5, float64(cy-2) + 0.5})
}

func (r *Raid) spawnEscapedElite(rng *rand.Rand) (Point, bool) {
	spot, ok := r.findSurfaceEventSpot(rng)
	if !ok || len(content.Elites) == 0 {
		return Point{}, false
	}
	kind := r.escapedEliteKind(rng)
	if kind == "sentry" || kind == "striker" {
		spot.Y -= 7
	}
	d, ok := r.prepareEnemy(spot, kind, "event_elite")
	if !ok {
		return Point{}, false
	}
	d.ID = r.nextDroneID()
	d.Elite = content.Elites[rng.IntN(len(content.Elites))]
	d.HP *= eliteHealth
	d.MaxHP *= eliteHealth
	r.Drones = append(r.Drones, d)
	return d.Point, true
}

func (r *Raid) updateEscapedElite(ev *worldEvent) {
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.zone != "event_elite" {
			continue
		}
		ev.Point = d.Point
		if d.State == "patrol" && r.Ticks%10 == 0 {
			next := Point{d.home.X + d.Facing*1.8, d.home.Y}
			if next.X < 24 || next.X >= float64(r.W-24) || r.quietRoad(next) || r.nearSpawn(next) {
				d.Facing = -d.Facing
			} else {
				d.home.X = next.X
			}
		}
		return
	}
	ev.State = "cleared"
}

func (r *Raid) onEliteKilled(pos Point, zone string) {
	if zone != "event_elite" || len(r.Caches) >= maxDrops {
		return
	}
	p := parts{Alloy: 1}
	if r.Real && r.Tier == foothills {
		p = parts{Scrap: 1}
	} else if r.Real && r.Tier == mines {
		p = parts{Circuits: 1}
	}
	r.Caches = append(r.Caches, Cache{Gear: -1, Point: pos, Parts: p})
}

func (r *Raid) topLiveCareerLevel() int {
	best := 1
	for _, p := range r.Players {
		if p.Status == "live" && p.permit != nil {
			best = max(best, p.permit.level())
		}
	}
	return best
}

func (r *Raid) makeEventCache(rng *rand.Rand, at Point, kind string) Cache {
	grade := r.eventCacheGrade(rng, kind)
	p := r.eventCacheParts(kind)
	if rng.IntN(3) == 0 {
		armorGrade := min(grade, r.rewardGrade(4))
		id := armorID(rng.IntN(armorSlots), armorGrade+1)
		return Cache{ref: r.newCopy(), Point: at, Gear: -1, Armor: id, Strength: armorShop[id-1].Strength, Amber: 2 + armorGrade, Parts: p}
	}
	if r.Real {
		bonus := pilotLevelBonus(r.topLiveCareerLevel(), r.Tier)
		if bonus > 0 && grade < realWeaponMaxGrade(r.Tier) && rng.IntN(100) < bonus {
			grade++
		}
	}
	gear := legacy + rng.IntN(len(families))*patterns*perks + grade*perks + rng.IntN(perks)
	return Cache{ref: r.newCopy(), Point: at, Gear: gear, Amber: 2 + grade, Parts: p}
}
