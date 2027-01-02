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
	if ok, reason := sectorUnlocked(lvl1, "blackout_citadel", false); ok || !strings.Contains(reason, "Level 40") {
		t.Fatalf("level 1 blackout_citadel = (%v, %q)", ok, reason)
	}
	if ok, _ := sectorUnlocked(lvl1, "no_such_sector", true); ok {
		t.Fatal("unknown sector unlocked even in p2p")
	}
	lvl50 := career{RealXP: workshop.Thresholds[maxLevel-1]}
	if ok, reason := sectorUnlocked(lvl50, "red_mesa", false); ok || !strings.Contains(reason, "Survey Command Lv 2") {
		t.Fatalf("level 50 Survey Lv 1 red_mesa = (%v, %q)", ok, reason)
	}
	lvl50.Stations[stationSurvey] = maxStationLv
	for _, sec := range content.Sectors.Entries {
		if ok, reason := sectorUnlocked(lvl50, sec.ID, false); !ok {
			t.Fatalf("level 50 locked out of %s: %s", sec.ID, reason)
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
	a, _ := pool.destination(roomKey{true, false, 1, "outer_ridge", 0}, "")
	b, _ := pool.destination(roomKey{true, false, 1, "frostbite_railworks", 0}, "")
	if a == b || a.SectorID != "outer_ridge" || b.SectorID != "frostbite_railworks" {
		t.Fatalf("distinct sectors merged: a=%q b=%q same=%v", a.SectorID, b.SectorID, a == b)
	}
	a.Players["p1"] = &Pilot{Status: "live"}
	a2, _ := pool.destination(roomKey{true, false, 1, "outer_ridge", 0}, "")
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
	if !strings.Contains(s.feed.failure, "Level 40") || len(h.pool.active) != 0 {
		t.Fatalf("hub failed to guard locked sector: err=%q rooms=%d", s.feed.failure, len(h.pool.active))
	}
	r := regionalRaid(5, roomKey{true, false, 1, "outer_ridge", 0}, 4)
	p := &Pilot{Status: "live", DigHint: "Hard Rock", digHintTicks: 2}
	r.Players["1"] = p
	snap := r.snapshot("1")
	if snap.SectorID != "outer_ridge" || snap.DigHint != "Hard Rock" {
		t.Fatalf("snapshot missing sector/hint fields: %+v", snap)
	}
}

func TestDefaultSectorForCareer(t *testing.T) {
	cases := []struct {
		level int
		want  string
	}{
		{1, "outer_ridge"},
		{9, "outer_ridge"},
		{10, "red_mesa"},
		{21, "red_mesa"},
		{22, "fungal_abyss"},
		{39, "fungal_abyss"},
		{40, "blackout_citadel"},
		{50, "blackout_citadel"},
	}
	for _, tc := range cases {
		c := career{RealXP: workshop.Thresholds[tc.level-1], Stations: [stationCount]uint8{1, 1, 1, maxStationLv}}
		if got := defaultSectorForCareer(c); got != tc.want {
			t.Fatalf("level %d defaultSectorForCareer = %q, want %q", tc.level, got, tc.want)
		}
		if ok, reason := sectorUnlocked(c, tc.want, false); !ok {
			t.Fatalf("level %d default %q is locked: %s", tc.level, tc.want, reason)
		}
	}
}

func TestHubRejectsLockedAndDefaultsCareerSector(t *testing.T) {
	lvl22 := Profile{Name: "Test", Career: career{RealXP: workshop.Thresholds[21], Stations: [stationCount]uint8{1, 1, 1, maxStationLv}}}
	s := &session{id: "1", key: "test", profile: lvl22}
	h := hub{store: fundedLedger(t, lvl22), pool: newRooms(9), clients: map[string]*session{"1": s}}
	h.pool.lobby.Players["1"] = &Pilot{Status: "ready"}
	h.deploy(s, h.pool.lobby.Players["1"], Input{Join: true, Real: true, SectorID: "not_a_sector"})
	if !strings.Contains(s.feed.failure, "Unknown") || len(h.pool.active) != 0 {
		t.Fatalf("unknown sector accepted: err=%q rooms=%d", s.feed.failure, len(h.pool.active))
	}
	s.feed.failure = ""
	h.deploy(s, h.pool.lobby.Players["1"], Input{Join: true, Real: true, SectorID: "blackout_citadel"})
	if !strings.Contains(s.feed.failure, "Level 40") || len(h.pool.active) != 0 {
		t.Fatalf("level 22 entered blackout_citadel: err=%q rooms=%d", s.feed.failure, len(h.pool.active))
	}
	// Empty SectorID for Level 22 resolves to fungal_abyss and passes sectorUnlocked.
	s.feed.failure = ""
	h.deploy(s, h.pool.lobby.Players["1"], Input{Join: true, Real: true, SectorID: ""})
	if s.feed.failure != "" || h.roomFor(s).SectorID != "fungal_abyss" {
		t.Fatalf("level 22 empty SectorID err=%q sector=%q", s.feed.failure, h.roomFor(s).SectorID)
	}
	checkP2PSectorSanitizeAndValidDeploy(t, lvl22)
}

func checkP2PSectorSanitizeAndValidDeploy(t *testing.T, lvl6 Profile) {
	t.Helper()
	ph := newP2PHub(3)
	if err := ph.addPeer("p1", "Scout"); err != nil {
		t.Fatal(err)
	}
	ph.deployPeer(ph.peers["p1"], Input{Join: true, Real: true, SectorID: "bogus_sector"})
	if got := ph.roomFor(ph.peers["p1"]).SectorID; got != "outer_ridge" {
		t.Fatalf("p2p bogus SectorID resolved to %q, want outer_ridge", got)
	}
	s2 := &session{id: "2", key: "test", profile: lvl6}
	h2 := hub{store: fundedLedger(t, lvl6), pool: newRooms(12), clients: map[string]*session{"2": s2}}
	h2.pool.lobby.Players["2"] = &Pilot{Status: "ready"}
	h2.deploy(s2, h2.pool.lobby.Players["2"], Input{Join: true, Real: true, SectorID: "fungal_abyss"})
	if s2.feed.failure != "" || h2.roomFor(s2).SectorID != "fungal_abyss" {
		t.Fatalf("level 6 fungal_abyss err=%q sector=%q", s2.feed.failure, h2.roomFor(s2).SectorID)
	}
}
