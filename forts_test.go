// Tests for 4-tier compositional dwellings/forts, H3 reinforced walls, BreachPts, alarms, and faction takeovers.
package main

import (
	"math/rand/v2"
	"testing"
)

func TestCompositionalFortVarietyAndBounds(t *testing.T) {
	seenSpan := map[int]bool{}
	seenStyle := map[uint8]bool{}
	for tier := uint8(1); tier <= 4; tier++ {
		for s := uint64(1); s <= 6; s++ {
			w := makeFlatFortWorld(260, 120)
			rng := rand.New(rand.NewPCG(s*31+uint64(tier), 77))
			site := w.buildFort(rng, 130, 80, tier, factionSyndicate, false)
			if site.Tier != tier || site.Faction != factionSyndicate {
				t.Fatalf("tier %d site metadata mismatch: %+v", tier, site)
			}
			seenSpan[site.Span] = true
			seenStyle[site.Style] = true
			if tier >= 3 {
				if site.AlarmPos == (Point{}) {
					t.Fatalf("tier %d fort missing AlarmPos", tier)
				}
				if len(site.BreachPts) < 2 {
					t.Fatalf("tier %d fort has %d BreachPts, want >= 2", tier, len(site.BreachPts))
				}
			}
		}
	}
	if len(seenSpan) < 5 {
		t.Fatalf("expected varied fort spans across tiers/seeds, got only %d distinct spans", len(seenSpan))
	}
	if len(seenStyle) < 3 {
		t.Fatalf("expected varied architectural styles, got only %d distinct styles", len(seenStyle))
	}
}

func TestSectorFortProgressionTurrets(t *testing.T) {
	ch1, ok1 := buildSectorWorld(11, "outer_ridge")
	if !ok1 {
		t.Fatal("failed to generate outer_ridge")
	}
	hasFort := false
	for _, s := range ch1.Sites {
		if s.Tier >= 1 && s.Faction >= factionSyndicate {
			hasFort = true
		}
	}
	if !hasFort {
		t.Fatal("Ch 1 outer_ridge generated no compositional faction Sites")
	}
	for _, d := range ch1.Drones {
		if d.Kind == "turret" {
			t.Fatalf("Ch 1 outer_ridge must not spawn armored fort turrets, found %+v", d)
		}
	}
	ch2, ok2 := buildSectorWorld(11, "red_mesa")
	if !ok2 {
		t.Fatal("failed to generate red_mesa")
	}
	turrets := 0
	for _, d := range ch2.Drones {
		if d.Kind == "turret" {
			turrets++
		}
	}
	if turrets == 0 {
		t.Fatal("Ch 2 red_mesa expected at least 1 fort turret")
	}
}

func TestFortReinforcedH3WallsAndBreachPts(t *testing.T) {
	r := auditLab(240, 140)
	r.Real = true
	r.Compact = false
	for y := 90; y < 130; y++ {
		for x := 10; x < 230; x++ {
			r.Rows[y][x] = '#'
		}
	}
	rng := rand.New(rand.NewPCG(42, 99))
	site := r.buildFort(rng, 120, 90, 3, factionSyndicate, false)
	site.ID = 1
	r.Sites = append(r.Sites, site)

	// Add a fort turret tied to this site.
	turret := spawnDrone(Point{site.X - 6, site.Y - float64(site.Height) - 1}, "turret")
	turret.ID, turret.Faction, turret.homeSiteID = 10, factionSyndicate, site.ID
	r.Drones = []Drone{turret}

	// Find a non-breach masonry wall cell on the outer perimeter -> must be Hardness 3.
	wallX, wallY := int(site.X)-site.Span, int(site.Y)-site.Height/2
	if r.Rows[wallY][wallX] != 'b' {
		t.Fatalf("expected outer fort wall 'b' at (%d,%d), got %q", wallX, wallY, r.Rows[wallY][wallX])
	}
	if h := r.cellHardness(wallX, wallY); h != 3 {
		t.Fatalf("expected Tier 3 fort wall hardness 3, got %d", h)
	}
	// Single Mk I cutter hit must not break H3 wall and must emit hardRockHint.
	p := deploy(Input{}, Profile{})
	p.Point = Point{float64(wallX) - 2, float64(wallY)}
	broken, _, hint := r.hitCell(wallX, wallY, 1, false)
	if broken || hint != hardRockHint {
		t.Fatalf("expected Mk I hit to bounce off H3 fort wall with hardRockHint, got broken=%v hint=%q", broken, hint)
	}

	// Soft BreachPt[0] (power junction) evaluates as H1 and disables fort turrets on destruction.
	bp0 := site.BreachPts[0]
	if h := r.cellHardness(int(bp0.X), int(bp0.Y)); h != 1 {
		t.Fatalf("expected soft BreachPt hardness 1, got %d", h)
	}
	r.hitFortFeatures(bp0, 2.0, &p)
	if len(r.Drones) != 0 {
		t.Fatalf("breaching fort power junction did not disable/destroy fort turret (remaining=%d)", len(r.Drones))
	}

	// Shooting AlarmPos beforehand clears the relay so intrusion cannot raise an alarm.
	alarmPt := r.Sites[0].AlarmPos
	r.hitFortFeatures(alarmPt, 2.0, &p)
	if r.Sites[0].AlarmPos != (Point{}) {
		t.Fatalf("expected AlarmPos to be destroyed on hit, still %+v", r.Sites[0].AlarmPos)
	}
}

func TestFactionDwellingRaidAndTakeover(t *testing.T) {
	r := auditLab(240, 140)
	r.Real = true
	for y := 90; y < 130; y++ {
		for x := 10; x < 230; x++ {
			r.Rows[y][x] = '#'
		}
	}
	rng := rand.New(rand.NewPCG(7, 13))
	site := r.buildFort(rng, 120, 90, 3, factionSyndicate, false)
	site.ID = 1
	r.Sites = append(r.Sites, site)

	p := deploy(Input{}, Profile{})
	p.Point = Point{120, 40}
	r.Players["p"] = &p

	def1 := spawnDrone(Point{116, 87}, "walker")
	def1.ID, def1.Faction, def1.homeSiteID = 1, factionSyndicate, 1
	tur := spawnDrone(Point{126, 87}, "turret")
	tur.ID, tur.Faction, tur.homeSiteID = 2, factionSyndicate, 1
	raider1 := spawnDrone(Point{112, 87}, "walker")
	raider1.ID, raider1.Faction = 3, factionReclaimers
	raider2 := spawnDrone(Point{114, 87}, "walker")
	raider2.ID, raider2.Faction = 4, factionReclaimers
	r.Drones = []Drone{def1, tur, raider1, raider2}

	r.stepForts()
	if !r.Sites[0].Contested || r.Sites[0].Alarm == 0 {
		t.Fatalf("expected contested fort with active alarm when raiders enter: contested=%v alarm=%d", r.Sites[0].Contested, r.Sites[0].Alarm)
	}
	// Defenders fall; only surviving turret and raiders remain.
	r.Drones = r.Drones[1:]
	for range 5*hz + 5 {
		r.stepForts()
	}
	if r.Sites[0].Faction != factionReclaimers {
		t.Fatalf("expected fort faction to flip to Reclaimers (%d), got %d", factionReclaimers, r.Sites[0].Faction)
	}
	if r.Drones[0].Faction != factionReclaimers {
		t.Fatalf("expected surviving fort turret to reprogram to Reclaimers (%d), got %d", factionReclaimers, r.Drones[0].Faction)
	}
	if r.Drones[1].homeSiteID != site.ID {
		t.Fatalf("expected conquering raider to adopt fort homeSiteID=%d, got %d", site.ID, r.Drones[1].homeSiteID)
	}
}

func makeFlatFortWorld(w, h int) *World {
	r := auditLab(w, h)
	r.Real = true
	for y := 80; y < h-4; y++ {
		for x := 0; x < w; x++ {
			r.Rows[y][x] = '#'
		}
	}
	return &r.World
}
