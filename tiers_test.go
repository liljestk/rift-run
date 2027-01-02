package main

import (
	"os"
	"slices"
	"testing"
)

func TestTierAdmission(t *testing.T) {
	pool := newRooms(51)
	r11, r25 := workshop.Thresholds[10], workshop.Thresholds[24]
	periods := []struct{ xp, minutes, tier int }{
		{0, 0, 1}, {r11, 14, 1}, {r11 - 1, 15, 1}, {r11, 15, 2}, {r25, 44, 2}, {r25 - 1, 45, 2}, {r25, 45, 3},
	}
	groups := map[int]*Raid{}
	for i, tc := range periods {
		p := deploy(Input{Real: true}, Profile{Career: career{RealXP: tc.xp, ActiveTicks: tc.minutes * minutesInTicks}})
		id := string(rune('a' + i))
		pool.join(id, &p, Input{Real: true})
		room := pool.locate(id)
		if room.Tier != tc.tier || groups[tc.tier] != nil && groups[tc.tier] != room {
			t.Fatal("incorrect tier", i, room.Tier)
		}
		groups[tc.tier] = room
	}
	if len(pool.active) != 3 {
		t.Fatal("mixed tiers")
	}
	ch4 := deploy(Input{Real: true}, Profile{Career: career{RealXP: workshop.Thresholds[39], ActiveTicks: 45 * minutesInTicks}})
	if ch4.permit.tier() != 4 || ch4.districtTier(true) != depths {
		t.Fatalf("chapter 4 tier=%d districtTier=%d", ch4.permit.tier(), ch4.districtTier(true))
	}
	assertTierRooms(t, &pool)
}

func assertTierRooms(t *testing.T, pool *roomPool) {
	t.Helper()
	for _, r := range pool.active {
		if r.SectorID != "" {
			if len(r.Chart) != sectorZones || len(r.Gates) != 2 || len(r.Gates)+len(r.exits) < 7 {
				t.Fatal("missing sector zones or exits", r.SectorID, len(r.Chart), len(r.Gates), len(r.exits))
			}
		} else if len(r.layers) != len(r.Chart)*r.Tier || len(r.Gates)*2 != len(r.Chart) {
			t.Fatal("missing strata or bunkers")
		}
		for _, p := range r.Players {
			p.Status = "lost"
		}
	}
	pool.prune()
	if len(pool.active) > 0 {
		t.Fatal("world retained")
	}
}

// Set RIFT_MAP_SWEEP=1 for the complete 3,000-world admission sweep.
func TestTierRoutes(t *testing.T) {
	limit := 4
	if os.Getenv("RIFT_MAP_SWEEP") == "1" {
		limit = 1000
	}
	for tier := 1; tier <= 3; tier++ {
		counts := [5]int{}
		for seed := 0; seed < limit; seed++ {
			size := 4 + 2*(seed%3)
			w := buildRegion(uint64(seed), roomKey{true, false, tier, "", 0}, size)
			if w.Tier != tier || !w.validRoutes() {
				t.Fatalf("invalid tier %d seed %d", tier, seed)
			}
			for _, c := range w.Caches {
				grade := cacheGrade(c)
				if c.Armor > 0 && grade > w.rewardGrade(4) {
					t.Fatal("armor grade escaped ceiling", grade, tier)
				}
				if c.Gear >= 0 && grade > realWeaponMaxGrade(tier) {
					t.Fatal("weapon grade escaped ceiling", grade, tier)
				}
				counts[grade]++
			}
			for _, s := range w.Starts {
				testStarterRoute(t, w, s)
			}
			testEntryCut(t, w)
		}
		t.Log("tier", tier, "seeds", limit, "grades", counts)
	}
}
func testStarterRoute(t *testing.T, w World, start Point) {
	t.Helper()
	g := w.escapeFor(start)
	r := Raid{World: w}
	r.Caches = slices.Clone(w.Caches)
	r.exits = slices.Clone(w.exits)
	p := deploy(Input{Real: true}, Profile{})
	p.Point = start
	p.input = Input{Assist: true, Boost: true, Right: start.X < g.X, Left: start.X > g.X, Use: true}
	for range routeTicks {
		if g.Kind == emergencyLift && p.distance(g.Point) < 2 {
			p.input.Right, p.input.Left = false, false
		}
		if !r.extracting(&p) {
			p.move(w)
		}
		if p.Finds == 0 {
			r.equipment(&p)
		}
		if g.Kind == emergencyLift {
			r.operate(&p)
			for i := range r.exits {
				if r.exits[i].Wait > 0 {
					r.exits[i].Wait--
				}
			}
		}
		r.holdExit(&p)
		if p.Hold == holdTicks && r.stillExtracting(&p) && p.HP == 100 && p.Parts.Scrap > 0 {
			return
		}
	}
	t.Fatalf("no safe exit at tier %d seed %d starting %v toward %v, stopped %v", w.Tier, w.Seed, start, g, p.Point)
}

func testEntryCut(t *testing.T, w World) {
	t.Helper()
	p := deploy(Input{Real: true}, Profile{})
	x := w.layers[0].Left
	p.Point = Point{float64(x) + .5, roadY + practiceDepth - bodyHeight}
	p.input = Input{Dig: true, Aim: Point{p.X, p.Y + 10}}
	r := Raid{World: w}
	r.excavate(&p)
	if r.solid(p.X, p.Y+2) || r.solid(p.X, p.Y+3) {
		t.Fatal("sealed shaft", w.Seed)
	}
}

func cacheGrade(c Cache) int {
	grade := 0
	if c.Gear >= 0 {
		grade = tools[c.Gear].Pattern
	} else if c.Armor > 0 {
		grade = (c.Armor - 1) % 5
	}
	return grade
}
