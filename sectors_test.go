package main

import (
	"slices"
	"strings"
	"testing"
)

func TestSectorsCatalogValid(t *testing.T) {
	want := []string{
		"outer_ridge", "frostbite_railworks", "red_mesa",
		"sunken_quarry", "fungal_abyss", "cinder_caldera", "blackout_citadel",
	}
	if len(content.Sectors.Entries) != 7 {
		t.Fatalf("got %d sectors, want 7", len(content.Sectors.Entries))
	}
	for i, id := range want {
		sec := content.Sectors.Entries[i]
		if sec.ID != id {
			t.Fatalf("sector[%d].ID = %q, want %q", i, sec.ID, id)
		}
		if !slices.Contains(content.Biomes, sec.Biome) || !slices.Contains(content.Biomes, sec.SecondaryBiome) {
			t.Fatalf("sector %s has invalid biome %q/%q", id, sec.Biome, sec.SecondaryBiome)
		}
		if len(sec.POIs) < 6 || len(sec.Materials) == 0 {
			t.Fatalf("sector %s missing POIs (%d) or Materials (%d)", id, len(sec.POIs), len(sec.Materials))
		}
		if sec.MapX < 0 || sec.MapX > 100 || sec.MapY < 0 || sec.MapY > 100 {
			t.Fatalf("sector %s map coords out of bounds: (%d,%d)", id, sec.MapX, sec.MapY)
		}
	}
	for _, kind := range []string{"sweeper", "stalker"} {
		if _, ok := enemySpecs[kind]; !ok {
			t.Fatalf("missing additive enemy spec %q", kind)
		}
	}
	checkInvalidSectors(t)
}

func checkInvalidSectors(t *testing.T) {
	t.Helper()
	for name, edit := range map[string]func(*entries[sectorDef]){
		"version":    func(s *entries[sectorDef]) { s.Version = 2 },
		"count":      func(s *entries[sectorDef]) { s.Entries = s.Entries[:6] },
		"duplicate":  func(s *entries[sectorDef]) { s.Entries[1].ID = s.Entries[0].ID },
		"bad biome":  func(s *entries[sectorDef]) { s.Entries[0].Biome = "swamp" },
		"few pois":   func(s *entries[sectorDef]) { s.Entries[0].POIs = s.Entries[0].POIs[:5] },
		"empty mats": func(s *entries[sectorDef]) { s.Entries[0].Materials = nil },
		"bad mapx":   func(s *entries[sectorDef]) { s.Entries[0].MapX = 101 },
		"bad tier":   func(s *entries[sectorDef]) { s.Entries[0].Tier = 4 },
	} {
		copySec := entries[sectorDef]{Version: content.Sectors.Version, Entries: slices.Clone(content.Sectors.Entries)}
		edit(&copySec)
		if validateSectors(copySec, content.Biomes) == nil {
			t.Errorf("validateSectors accepted invalid %s", name)
		}
	}
}

func TestSectorUnlockAndSpoofGuard(t *testing.T) {
	lvl1 := career{RealXP: 0}
	if ok, reason := sectorUnlocked(lvl1, "outer_ridge", false); !ok || reason != "" {
		t.Fatalf("level 1 outer_ridge = (%v, %q)", ok, reason)
	}
	if ok, reason := sectorUnlocked(lvl1, "blackout_citadel", false); ok || !strings.Contains(reason, "Level 8") {
		t.Fatalf("level 1 blackout_citadel = (%v, %q)", ok, reason)
	}
	if ok, _ := sectorUnlocked(lvl1, "no_such_sector", true); ok {
		t.Fatal("unknown sector unlocked even in p2p")
	}
	lvl10 := career{RealXP: workshop.Thresholds[9]}
	for _, sec := range content.Sectors.Entries {
		if ok, reason := sectorUnlocked(lvl10, sec.ID, false); !ok {
			t.Fatalf("level 10 locked out of %s: %s", sec.ID, reason)
		}
		if ok, reason := sectorUnlocked(lvl1, sec.ID, true); !ok {
			t.Fatalf("p2p locked out of %s: %s", sec.ID, reason)
		}
	}
	checkSectorRoutingAndPop(t)
}

func checkSectorRoutingAndPop(t *testing.T) {
	t.Helper()
	if got := defaultSectorForTier(0); got != "outer_ridge" {
		t.Fatalf("tier 0 -> %q", got)
	}
	if got := defaultSectorForTier(1); got != "outer_ridge" {
		t.Fatalf("tier 1 -> %q", got)
	}
	if got := defaultSectorForTier(2); got != "red_mesa" {
		t.Fatalf("tier 2 -> %q", got)
	}
	if got := defaultSectorForTier(3); got != "blackout_citadel" {
		t.Fatalf("tier 3 -> %q", got)
	}
	pool := newRooms(7)
	a, _ := pool.destination(roomKey{true, false, 1, "outer_ridge"}, "")
	b, _ := pool.destination(roomKey{true, false, 1, "frostbite_railworks"}, "")
	if a == b || a.SectorID != "outer_ridge" || b.SectorID != "frostbite_railworks" {
		t.Fatalf("distinct sectors merged: a=%q b=%q same=%v", a.SectorID, b.SectorID, a == b)
	}
	a.Players["p1"] = &Pilot{Status: "live"}
	a2, _ := pool.destination(roomKey{true, false, 1, "outer_ridge"}, "")
	if a2 != a {
		t.Fatal("same sector failed to reuse compatible active room")
	}
	for pilots, want := range map[int]string{0: "Quiet", 1: "Quiet", 2: "Active", 4: "Active", 5: "Contested", 9: "Contested"} {
		if got := fuzzyPopBand(pilots); got != want {
			t.Fatalf("fuzzyPopBand(%d) = %q, want %q", pilots, got, want)
		}
	}
	bands := pool.sectorPopBands()
	if bands["outer_ridge"] != "Quiet" || bands["frostbite_railworks"] != "Quiet" {
		t.Fatalf("unexpected bands: %+v", bands)
	}
	b.Players["p2"] = &Pilot{Status: "live"}
	b.Players["p3"] = &Pilot{Status: "live"}
	if got := pool.sectorPopBands()["frostbite_railworks"]; got != "Active" {
		t.Fatalf("frostbite_railworks band = %q, want Active", got)
	}
	checkSectorCommandAndHubGuard(t)
}

func checkSectorCommandAndHubGuard(t *testing.T) {
	t.Helper()
	if len(gameCatalog().Sectors) != 7 {
		t.Fatalf("catalog sectors = %d, want 7", len(gameCatalog().Sectors))
	}
	cmd, err := decodeCommand([]byte(`{"V":2,"Type":"join","Join":true,"Real":true,"SectorID":"outer_ridge"}`))
	if err != nil || cmd.SectorID != "outer_ridge" {
		t.Fatalf("join with SectorID failed: cmd=%+v err=%v", cmd, err)
	}
	if _, err := decodeCommand([]byte(`{"V":2,"Type":"move","SectorID":"outer_ridge"}`)); err == nil {
		t.Fatal("move packet accepted SectorID")
	}
	s := &session{id: "1", key: "pilot", profile: Profile{Name: "Test"}}
	h := hub{store: testLedger(t), pool: newRooms(9), clients: map[string]*session{"1": s}}
	h.pool.lobby.Players["1"] = &Pilot{Status: "ready"}
	h.deploy(s, h.pool.lobby.Players["1"], Input{Join: true, Real: true, SectorID: "blackout_citadel"})
	if !strings.Contains(s.feed.failure, "Level 8") || len(h.pool.active) != 0 {
		t.Fatalf("hub failed to guard locked sector: err=%q rooms=%d", s.feed.failure, len(h.pool.active))
	}
	r := regionalRaid(5, roomKey{true, false, 1, "outer_ridge"}, 4)
	p := &Pilot{Status: "live", DigHint: "Hard Rock", digHintTicks: 2}
	r.Players["1"] = p
	snap := r.snapshot("1")
	if snap.SectorID != "outer_ridge" || snap.DigHint != "Hard Rock" {
		t.Fatalf("snapshot missing sector/hint fields: %+v", snap)
	}
}
