package main

import (
	"slices"
	"testing"
)

func TestCareerCurve(t *testing.T) {
	if maxLevel != 50 {
		t.Fatalf("maxLevel = %d, want 50", maxLevel)
	}
	if len(workshop.Thresholds) != 50 || workshop.Thresholds[0] != 0 || workshop.Thresholds[1] != 120 {
		t.Fatalf("unexpected threshold anchors: len=%d t0=%d t1=%d",
			len(workshop.Thresholds), workshop.Thresholds[0], workshop.Thresholds[1])
	}
	for i := 1; i < maxLevel; i++ {
		if workshop.Thresholds[i] <= workshop.Thresholds[i-1] {
			t.Fatalf("thresholds not strictly increasing at %d: %d <= %d",
				i, workshop.Thresholds[i], workshop.Thresholds[i-1])
		}
	}
	checkCurveBandsAndRemap(t)
	checkTierAndNamedGates(t)
	checkPartsAndMatsFallback(t)
	checkSectorsAndDefaultHooks(t)
}

func checkCurveBandsAndRemap(t *testing.T) {
	t.Helper()
	bands := []struct{ rank, lo, hi int }{
		{10, 1750, 2100}, {24, 10000, 12000}, {39, 32000, 36000}, {50, 56000, 65000},
	}
	for _, b := range bands {
		xp := workshop.Thresholds[b.rank-1]
		if xp < b.lo || xp > b.hi {
			t.Errorf("rank %d XP = %d, want [%d, %d]", b.rank, xp, b.lo, b.hi)
		}
	}
	for oldLv := 1; oldLv <= 10; oldLv++ {
		want := (oldLv-1)*4 + 1
		if got := remapRank(oldLv); got != want {
			t.Fatalf("remapRank(%d) = %d, want %d", oldLv, got, want)
		}
	}
	if remapRank(0) != 1 || remapRank(-3) != 1 {
		t.Fatal("remapRank failed lower clamp")
	}
	var c career
	for i := range stationCount {
		if c.stationLv(i) != 1 {
			t.Fatalf("fresh station %d level = %d, want 1", i, c.stationLv(i))
		}
	}
	c.Stations = [stationCount]uint8{3, 9, 0, 5}
	if c.stationLv(0) != 3 || c.stationLv(1) != 5 || c.stationLv(2) != 1 || c.stationLv(3) != 5 {
		t.Fatalf("stationLv clamp mismatch: %+v", c.Stations)
	}
}

func checkTierAndNamedGates(t *testing.T) {
	t.Helper()
	ticks := 45 * minutesInTicks
	for _, tc := range []struct{ rank, mins, want int }{
		{1, 0, 1}, {10, 45, 1}, {11, 14, 1}, {11, 15, 2}, {24, 45, 2}, {25, 44, 2}, {25, 45, 3}, {39, 45, 3}, {40, 45, 4}, {50, 45, 4},
	} {
		c := career{RealXP: workshop.Thresholds[tc.rank-1], ActiveTicks: tc.mins * minutesInTicks}
		if got := c.tier(); got != tc.want {
			t.Fatalf("rank %d mins %d tier() = %d, want %d", tc.rank, tc.mins, got, tc.want)
		}
	}
	high := career{RealXP: workshop.Thresholds[38], ActiveTicks: ticks}
	if high.eligible(weaponKey(namedStart)) {
		t.Fatal("named weapon unlocked before rank 40")
	}
	high.RealXP = workshop.Thresholds[39]
	if !high.eligible(weaponKey(namedStart)) {
		t.Fatal("named weapon locked at rank 40")
	}
	if namedMinRank != 40 {
		t.Fatalf("namedMinRank = %d, want 40", namedMinRank)
	}
	var a, b Profile
	if a != b {
		t.Fatal("zero Profiles not equal")
	}
}

func checkPartsAndMatsFallback(t *testing.T) {
	t.Helper()
	low := recipeMatCost(2, parts{Scrap: 2, Circuits: 1})
	hi := recipeMatCost(10, parts{Scrap: 3, Circuits: 4, Alloy: 3})
	if low[0] != 2 || low[1] != 1 {
		t.Fatalf("low recipeMatCost = %+v", low)
	}
	if hi[0] != 3 || hi[4]+hi[5]+hi[6]+hi[7] < 7 {
		t.Fatalf("high recipeMatCost = %+v", hi)
	}
	r := recipe{Amber: 1, parts: parts{Scrap: 2, Circuits: 1}, Mats: low}
	legacy := career{parts: parts{Scrap: 2, Circuits: 1}}
	if !legacy.hasParts(r) || !legacy.spendParts(r) || legacy.Scrap != 0 || legacy.Circuits != 0 {
		t.Fatalf("legacy parts spend failed: %+v", legacy)
	}
	modern := career{MatBank: [matCount]int{2, 1}}
	if !modern.hasParts(r) || !modern.spendParts(r) || modern.MatBank != ([matCount]int{}) {
		t.Fatalf("MatBank spend failed: %+v", modern.MatBank)
	}
	short := career{MatBank: [matCount]int{2, 0}, parts: parts{Scrap: 1}}
	if short.hasParts(r) || short.spendParts(r) {
		t.Fatal("short career passed hasParts/spendParts")
	}
	checkRecipeMats(t)
}

func checkRecipeMats(t *testing.T) {
	t.Helper()
	matOnly := recipe{Amber: 1, Mats: [matCount]int{0, 0, 2}}
	if (career{}).hasParts(matOnly) || (&career{}).spendParts(matOnly) {
		t.Fatal("zero-legacy recipe bypassed MatBank check")
	}
	funded := career{MatBank: [matCount]int{0, 0, 2}}
	if !funded.hasParts(matOnly) || !funded.spendParts(matOnly) || funded.MatBank[2] != 0 {
		t.Fatalf("zero-legacy recipe failed MatBank spend: %+v", funded.MatBank)
	}
	for key, rec := range workshop.Recipes {
		sum := 0
		for _, n := range rec.Mats {
			if n < 0 {
				t.Fatalf("recipe %s negative mat cost: %+v", key, rec.Mats)
			}
			sum += n
		}
		if sum != rec.Scrap+rec.Circuits+rec.Alloy {
			t.Fatalf("recipe %s Mats sum %d != parts sum", key, sum)
		}
	}
}

func checkSectorsAndDefaultHooks(t *testing.T) {
	t.Helper()
	wantLv := []int{1, 4, 10, 14, 22, 30, 40}
	wantSurvey := []int{1, 1, 2, 2, 3, 3, 4}
	for i, sec := range content.Sectors.Entries {
		if sec.MinLevel != wantLv[i] || sec.MinSurveyLv != wantSurvey[i] {
			t.Fatalf("sector %s minLevel=%d minSurvey=%d, want %d/%d",
				sec.ID, sec.MinLevel, sec.MinSurveyLv, wantLv[i], wantSurvey[i])
		}
	}
	cat := gameCatalog()
	if len(cat.Hideout.Stations) != stationCount || len(cat.Chapters) != chapterMissionCount {
		t.Fatalf("catalog missing M3 data: stations=%d chapters=%d", len(cat.Hideout.Stations), len(cat.Chapters))
	}
	var p Profile
	if len(hookActiveAnomalies()) < 1 || len(hookActiveAnomalies()) > 2 || hookRaidAnomaly(&Raid{}) != nil ||
		hookSectorSurveyLock(career{}, content.Sectors.Entries[0]) != "" || hookApplyM3Work(&p, Input{}) ||
		hookWeaponModDamage(nil, 10) != 10 || hookWeaponModReload(nil, 20) != 20 ||
		hookWeaponModNoise(nil, 12) != 12 || hookArmorLiningResist(nil, "cold", 15) != 15 {
		t.Fatal("M3 hooks unexpected baseline")
	}
	hookStepChapter(&Raid{}, &Pilot{})
	hookSettleM3(&p, &RunReport{})
}
func TestHideoutCatalog(t *testing.T) {
	h := content.Hideout
	if h.Version != 1 || len(h.Stations) != stationCount {
		t.Fatalf("invalid hideout version=%d stations=%d", h.Version, len(h.Stations))
	}
	wantIDs := []string{"research_lab", "armory", "fabrication_bench", "survey_command"}
	wantRanks := [stationCount][maxStationLv]int{
		{1, 8, 18, 28, 40}, {1, 6, 15, 26, 38}, {1, 5, 14, 25, 36}, {1, 10, 22, 36, 44},
	}
	wantSchem := [maxStationLv]int{0, 1, 2, 3, 5}
	wantStash := [maxStationLv]int{40, 65, 95, 130, 180}
	for i, st := range h.Stations {
		if st.ID != wantIDs[i] || len(st.Levels) != maxStationLv {
			t.Fatalf("station[%d] mismatch: id=%q levels=%d", i, st.ID, len(st.Levels))
		}
		checkStationLevels(t, i, st, wantRanks[i], wantSchem, wantStash)
	}
	checkHideoutRecipesAndInvalid(t, h)
}

func checkStationLevels(t *testing.T, idx int, st stationDef, ranks, schem, stash [maxStationLv]int) {
	t.Helper()
	for lv, def := range st.Levels {
		if def.Level != lv+1 || def.MinRank != ranks[lv] {
			t.Fatalf("station %s lv %d rank=%d want %d", st.ID, lv+1, def.MinRank, ranks[lv])
		}
		if idx == stationResearch && def.SchematicsReq != schem[lv] {
			t.Fatalf("research_lab lv %d schem=%d want %d", lv+1, def.SchematicsReq, schem[lv])
		}
		if idx == stationArmory && def.StashCap != stash[lv] {
			t.Fatalf("armory lv %d stashCap=%d want %d", lv+1, def.StashCap, stash[lv])
		}
		if idx == stationArmory && lv >= 2 && def.MatCost[3]+def.MatCost[4]+def.MatCost[5]+def.MatCost[6]+def.MatCost[7] == 0 {
			t.Fatalf("armory lv %d must require Ch 2-4 materials", lv+1)
		}
		if idx == stationSurvey && lv > 0 {
			checkSurveyReachable(t, def)
		}
	}
}

func checkSurveyReachable(t *testing.T, def stationLevelDef) {
	t.Helper()
	for matIdx, need := range def.MatCost {
		if need <= 0 {
			continue
		}
		item, ok := lootByID(matIDByIndex(matIdx))
		if !ok || !slices.ContainsFunc(item.Sectors, func(secID string) bool {
			sec, found := sectorByID(secID)
			return found && sec.MinSurveyLv < def.Level
		}) {
			t.Fatalf("survey lv %d requires unreachable mat %s before lv %d", def.Level, matIDByIndex(matIdx), def.Level)
		}
	}
}

func checkHideoutRecipesAndInvalid(t *testing.T, h hideoutCatalog) {
	t.Helper()
	wantCrafts := []string{
		"pack_mk2", "pack_mk3", "pack_mk4", "cutter_mk2", "cutter_mk3", "secure_mk2", "headlamp",
		"medkit", "breaching_charge", "chem_flare", "o2_canister", "smoke_dampener",
		"ammo_sidearm", "ammo_kinetic", "ammo_energy", "ammo_ordnance",
	}
	if len(h.Crafts) != len(wantCrafts) || len(h.Mods) != 10 || len(h.Linings) != 3 {
		t.Fatalf("counts crafts=%d mods=%d linings=%d", len(h.Crafts), len(h.Mods), len(h.Linings))
	}
	for _, id := range wantCrafts {
		if !slices.ContainsFunc(h.Crafts, func(c craftDef) bool { return c.ID == id }) {
			t.Fatalf("missing craft %q", id)
		}
	}
	for _, modID := range []string{"silencer", "compensator", "long_barrel", "extended_mag", "fast_draw",
		"overcharge_cell", "thermal_optic", "low_light_optic", "focus_emitter", "masterwork_frame"} {
		if !slices.ContainsFunc(h.Mods, func(m modDef) bool { return m.ID == modID }) {
			t.Fatalf("missing mod %q", modID)
		}
	}
	for _, linID := range []string{"cold", "toxic", "thermal"} {
		if !slices.ContainsFunc(h.Linings, func(l liningDef) bool { return l.ID == linID }) {
			t.Fatalf("missing lining %q", linID)
		}
	}
	bad := h
	bad.Version = 2
	if validateHideout(bad, content.Loot) == nil {
		t.Fatal("accepted bad hideout version")
	}
	bad = h
	bad.Crafts = slices.Clone(h.Crafts)
	bad.Crafts[0].DefID = "not_in_loot"
	if validateHideout(bad, content.Loot) == nil {
		t.Fatal("accepted unknown craft DefID")
	}
	bad = h
	bad.Stations = slices.Clone(h.Stations)
	st := bad.Stations[stationArmory]
	st.Levels = slices.Clone(st.Levels)
	st.Levels[2].MatCost = [matCount]int{5, 5, 5}
	bad.Stations[stationArmory] = st
	if validateHideout(bad, content.Loot) == nil {
		t.Fatal("accepted Ch1-only armory level 3")
	}
}

func TestChaptersCatalog(t *testing.T) {
	ch := content.Chapters
	if ch.Version != 1 || len(ch.Entries) != chapterMissionCount {
		t.Fatalf("chapters version=%d len=%d", ch.Version, len(ch.Entries))
	}
	allowed := [4][]string{
		{"outer_ridge", "frostbite_railworks"},
		{"red_mesa", "sunken_quarry"},
		{"fungal_abyss", "cinder_caldera"},
		{"blackout_citadel"},
	}
	for i, m := range ch.Entries {
		wantCh, wantStep := i/6+1, i%6+1
		if m.Chapter != wantCh || m.Step != wantStep {
			t.Fatalf("mission[%d] (%s) chapter/step = %d/%d, want %d/%d", i, m.ID, m.Chapter, m.Step, wantCh, wantStep)
		}
		if !slices.Contains(allowed[m.Chapter-1], m.SectorID) {
			t.Fatalf("mission %s sector %q outside chapter %d", m.ID, m.SectorID, m.Chapter)
		}
		if !slices.Contains(validChapterObjectives, m.Objective) || m.Target <= 0 || m.RewardXP <= 0 || m.RewardAmber <= 0 {
			t.Fatalf("mission %s invalid fields: %+v", m.ID, m)
		}
	}
	bad := entries[chapterMission]{Version: 1, Entries: slices.Clone(ch.Entries)}
	bad.Entries[0].Objective = "bogus"
	if validateChapters(bad, content.Sectors.Entries) == nil {
		t.Fatal("accepted invalid chapter objective")
	}
	bad = entries[chapterMission]{Version: 1, Entries: slices.Clone(ch.Entries[:23])}
	if validateChapters(bad, content.Sectors.Entries) == nil {
		t.Fatal("accepted truncated chapter catalog")
	}
}
