package main

import (
	"testing"
	"time"
)

func TestAnomalyRotationAndYield(t *testing.T) {
	checkAnomalyHourlyRotation(t)
	checkAnomalyMaterialYieldAndProtocol(t)
	checkAnomalyEnvironmentalTicks(t)
}

func checkAnomalyHourlyRotation(t *testing.T) {
	t.Helper()
	highSectors := map[string]bool{"fungal_abyss": true, "cinder_caldera": true, "blackout_citadel": true}
	validTypes := map[string]bool{"seismic_overload": true, "deep_whiteout": true, "volatile_spores": true}
	seenSectors := map[string]bool{}
	seenTypes := map[string]bool{}
	base := time.Date(2027, 1, 1, 0, 15, 0, 0, time.UTC)
	for h := range 24 {
		now := base.Add(time.Duration(h) * time.Hour)
		got := activeAnomaliesAt(now)
		again := activeAnomaliesAt(now.Add(10 * time.Minute))
		if len(got) < 1 || len(got) > 2 || len(got) != len(again) {
			t.Fatalf("hour %d invalid anomaly count or non-determinism: %d/%d", h, len(got), len(again))
		}
		wantEnd := now.Truncate(time.Hour).Add(time.Hour).Unix()
		for secID, av := range got {
			if !highSectors[secID] || !validTypes[av.ID] || av.YieldPct != 40 || av.EndsUnix != wantEnd {
				t.Fatalf("hour %d bad anomaly sec=%s val=%+v wantEnd=%d", h, secID, av, wantEnd)
			}
			if again[secID] != av {
				t.Fatalf("hour %d non-deterministic within hour: %+v vs %+v", h, av, again[secID])
			}
			seenSectors[secID] = true
			seenTypes[av.ID] = true
		}
	}
	if len(seenSectors) < 3 || len(seenTypes) < 3 {
		t.Fatalf("anomalies did not rotate across all Ch3-4 sectors/types: sectors=%v types=%v", seenSectors, seenTypes)
	}
}

func checkAnomalyMaterialYieldAndProtocol(t *testing.T) {
	t.Helper()
	r := rig()
	r.Real, r.SectorID = true, "fungal_abyss"
	r.containers = []lootContainer{
		{ID: 1, Kind: "ore_seam", Items: []packItem{
			makeLootPackItem("basalt_ore", 3),
			makeLootPackItem("medkit", 1),
		}},
		{ID: 2, Kind: "pilot_pack", Corpse: true, Items: []packItem{makeLootPackItem("basalt_ore", 3)}},
	}
	av := anomalyView{ID: "seismic_overload", Name: "Seismic Overload", YieldPct: 40}
	applyRaidAnomaly(r, &av)
	if r.raidM3.anomaly == nil || r.containers[0].Items[0].Qty != 5 || r.containers[0].Items[1].Qty != 1 {
		t.Fatalf("anomaly yield mismatch: c0=%+v", r.containers[0].Items)
	}
	if r.containers[1].Items[0].Qty != 3 {
		t.Fatalf("anomaly mutated corpse container: %+v", r.containers[1].Items)
	}
	if r.weather.Condition != "seismic" {
		t.Fatalf("seismic_overload did not enable seismic weather: %+v", r.weather)
	}
	// Verify protocol emits Anomalies on both "enter" and "lobby" transitions, never steady-state "raid".
	prof := Profile{Name: "Scout"}
	p := deploy(Input{Real: false}, prof)
	p.Status = "live"
	r.Starts = []Point{{30, 40}}
	r.Players = map[string]*Pilot{"p": &p}
	var f feed
	enterBatch := f.publish(r, "p", &prof, false, false)
	if len(enterBatch) == 0 || enterBatch[len(enterBatch)-1].Type != "enter" || len(enterBatch[len(enterBatch)-1].Anomalies) == 0 {
		t.Fatalf("expected Anomalies on enter transition: %+v", enterBatch)
	}
	raidBatch := f.publish(r, "p", &prof, false, false)
	if len(raidBatch) != 1 || raidBatch[0].Type != "raid" || len(raidBatch[0].Anomalies) != 0 {
		t.Fatalf("expected no Anomalies on steady-state raid frame: %+v", raidBatch)
	}
	p.Status = "lost"
	lobbyBatch := f.publish(r, "p", &prof, false, false)
	if len(lobbyBatch) == 0 || lobbyBatch[len(lobbyBatch)-1].Type != "lobby" || len(lobbyBatch[len(lobbyBatch)-1].Anomalies) == 0 {
		t.Fatalf("expected Anomalies on lobby transition: %+v", lobbyBatch)
	}
}

func checkAnomalyEnvironmentalTicks(t *testing.T) {
	t.Helper()
	checkWhiteoutColdTick(t)
	checkVolatileSporesTick(t)
}

func checkWhiteoutColdTick(t *testing.T) {
	t.Helper()
	r := rig()
	r.Real, r.SectorID = true, "cinder_caldera"
	r.Ticks = 4 * hz
	av := anomalyView{ID: "deep_whiteout", Name: "Deep Whiteout", YieldPct: 40}
	applyRaidAnomaly(r, &av)
	if r.weather.Condition != "blizzard" {
		t.Fatalf("deep_whiteout did not enable blizzard weather: %+v", r.weather)
	}
	plain := realPilotWith(0, 0)
	lined := realPilotWith(0, 0)
	sheltered := realPilotWith(0, 0)
	plain.Point, lined.Point, sheltered.Point = Point{20, 40}, Point{25, 40}, Point{30, 40}
	lined.Armor[1], lined.Plates[1], lined.pilotM3.armorLinings[1] = 7, 20, "cold"
	r.Rows[35][30] = '#'
	r.Players = map[string]*Pilot{"plain": &plain, "lined": &lined, "sheltered": &sheltered}
	stepRaidAnomaly(r)
	if plain.HP != 133 || lined.Plates[1] != 19 || sheltered.HP != 135 {
		t.Fatalf("whiteout tick mismatch: plainHP=%d linedPlate=%d shelteredHP=%d", plain.HP, lined.Plates[1], sheltered.HP)
	}
}

func checkVolatileSporesTick(t *testing.T) {
	t.Helper()
	r := rig()
	r.Real, r.SectorID = true, "fungal_abyss"
	r.Ticks = 5 * hz
	av := anomalyView{ID: "volatile_spores", Name: "Volatile Spores", YieldPct: 40}
	applyRaidAnomaly(r, &av)
	plain := realPilotWith(0, 0)
	lined := realPilotWith(0, 0)
	surface := realPilotWith(0, 0)
	plain.Point, lined.Point, surface.Point = Point{20, float64(stratum3Y + 20)}, Point{25, float64(stratum3Y + 20)}, Point{30, 40}
	lined.Armor[1], lined.Plates[1], lined.pilotM3.armorLinings[1] = 7, 20, "toxic"
	r.Players = map[string]*Pilot{"plain": &plain, "lined": &lined, "surface": &surface}
	stepRaidAnomaly(r)
	if plain.HP != 133 || lined.Plates[1] != 19 || surface.HP != 135 {
		t.Fatalf("volatile_spores tick mismatch: plainHP=%d linedPlate=%d surfaceHP=%d", plain.HP, lined.Plates[1], surface.HP)
	}
}

func TestFourWeekProgressionSimulation(t *testing.T) {
	checkCh1FarmAntiExploit(t)
	checkOrdinaryFourWeekCareer(t)
}

func checkCh1FarmAntiExploit(t *testing.T) {
	t.Helper()
	p := Profile{Bank: 2000, Career: career{RealXP: workshop.Thresholds[maxLevel-1], Cores: 100, SchematicMask: 0x3f, DecodedMask: 0x3f}}
	for range 60 {
		// Ch 1 only drops scrap_steel (0), copper_wiring (1), cryo_cells (2).
		p.Career.MatBank[0] += 8
		p.Career.MatBank[1] += 6
		p.Career.MatBank[2] += 4
		p.Bank += 25
		p.Career.Cores += 1
	}
	if upgradeStation(&p, stationArmory) && p.Career.stationLv(stationArmory) != 2 {
		t.Fatalf("unexpected armory lv after first upgrade: %d", p.Career.stationLv(stationArmory))
	}
	if upgradeStation(&p, stationArmory) {
		t.Fatalf("Ch 1 farming unlocked Armory Lv %d", p.Career.stationLv(stationArmory))
	}
	if !upgradeStation(&p, stationSurvey) || p.Career.stationLv(stationSurvey) != 2 {
		t.Fatalf("expected Survey Command Lv 2 from Ch 1 resources, got %d", p.Career.stationLv(stationSurvey))
	}
	if upgradeStation(&p, stationSurvey) {
		t.Fatalf("Ch 1 farming unlocked Survey Command Lv %d", p.Career.stationLv(stationSurvey))
	}
	for _, id := range []string{"fungal_abyss", "cinder_caldera", "blackout_citadel"} {
		if ok, _ := sectorUnlocked(p.Career, id, false); ok {
			t.Fatalf("Ch 1 farmer unlocked high-tier sector %s", id)
		}
	}
}

func checkOrdinaryFourWeekCareer(t *testing.T) {
	t.Helper()
	p := Profile{}
	// 4 weeks × 7 days (80 hrs total, averaging ~750 XP/hr across escalating Ch 1 -> Ch 4 Sectors).
	simulateWeek(&p, 18, 250, 18, 1, [matCount]int{6, 5, 3, 0, 0, 0, 0, 0}, 1)
	if lv := p.Career.level(); lv < 10 || lv > 18 {
		t.Fatalf("week 1 rank=%d want 10..18 (xp=%d)", lv, p.Career.RealXP)
	}
	if !decodeSchematic(&p, "schematic_pistol") {
		t.Fatal("week 1 failed decoding schematic_pistol")
	}
	mustUpgrade(&p, stationFabrication, 2, t)
	mustUpgrade(&p, stationSurvey, 2, t)
	mustCraft(&p, "pack_mk2", t)
	mustCraft(&p, "cutter_mk2", t)
	if ok, _ := sectorUnlocked(p.Career, "red_mesa", false); !ok {
		t.Fatal("week 1 did not unlock Ch 2 (red_mesa)")
	}

	simulateWeek(&p, 20, 450, 28, 1, [matCount]int{5, 5, 4, 5, 2, 3, 0, 0}, 2)
	if lv := p.Career.level(); lv < 22 || lv > 32 {
		t.Fatalf("week 2 rank=%d want 22..32 (xp=%d)", lv, p.Career.RealXP)
	}
	decodeSchematic(&p, "schematic_rifle")
	mustUpgrade(&p, stationArmory, 3, t)
	mustUpgrade(&p, stationResearch, 3, t)
	mustUpgrade(&p, stationFabrication, 3, t)
	mustUpgrade(&p, stationSurvey, 3, t)
	if ok, _ := sectorUnlocked(p.Career, "fungal_abyss", false); !ok {
		t.Fatal("week 2 did not unlock Ch 3 (fungal_abyss)")
	}

	simulateWeek(&p, 20, 1150, 42, 2, [matCount]int{4, 5, 5, 5, 5, 5, 3, 0}, 3)
	if lv := p.Career.level(); lv < 36 || lv > 44 {
		t.Fatalf("week 3 rank=%d want 36..44 (xp=%d)", lv, p.Career.RealXP)
	}
	decodeSchematic(&p, "schematic_energy")
	mustUpgrade(&p, stationFabrication, 4, t)
	mustUpgrade(&p, stationSurvey, 4, t)
	mustCraft(&p, "secure_mk2", t)
	mustCraft(&p, "cutter_mk3", t)
	if ok, _ := sectorUnlocked(p.Career, "blackout_citadel", false); !ok {
		t.Fatal("week 3 did not unlock Ch 4 (blackout_citadel)")
	}

	simulateWeek(&p, 22, 1150, 60, 2, [matCount]int{4, 5, 6, 6, 6, 6, 5, 4}, 5)
	if p.Career.level() != maxLevel || skillPoints(p.Career.level()) != 24 {
		t.Fatalf("week 4 rank=%d pts=%d want 50/24 (xp=%d)", p.Career.level(), skillPoints(p.Career.level()), p.Career.RealXP)
	}
	decodeSchematic(&p, "schematic_ordnance")
	decodeSchematic(&p, "schematic_cutter")
	for _, st := range []int{stationResearch, stationArmory, stationFabrication, stationSurvey} {
		mustUpgrade(&p, st, maxStationLv, t)
	}
	if stashCapFor(p.Career.stationLv(stationArmory)) != 180 {
		t.Fatalf("week 4 stash cap=%d want 180", stashCapFor(p.Career.stationLv(stationArmory)))
	}
}

func simulateWeek(p *Profile, hours, xpPerHr, amberPerHr, coresPerHr int, matsPer2Hr [matCount]int, schemBitCount int) {
	addCappedRealXP(&p.Career, hours*xpPerHr)
	p.Bank += hours * amberPerHr
	p.Career.Cores += hours * coresPerHr
	batches := hours / 2
	for i, n := range matsPer2Hr {
		p.Career.MatBank[i] += batches * n
	}
	for i := range min(schemBitCount, len(schematicOrder)) {
		p.Career.SchematicMask |= uint32(1) << uint(i)
	}
}

func mustUpgrade(p *Profile, station, targetLv int, t *testing.T) {
	t.Helper()
	for p.Career.stationLv(station) < targetLv {
		if !upgradeStation(p, station) {
			t.Fatalf("failed upgrade station=%d from lv=%d to %d (rank=%d bank=%d cores=%d mats=%+v)",
				station, p.Career.stationLv(station), targetLv, p.Career.level(), p.Bank, p.Career.Cores, p.Career.MatBank)
		}
	}
}

func mustCraft(p *Profile, id string, t *testing.T) {
	t.Helper()
	if !craftM3Item(p, id) {
		t.Fatalf("failed craft %s (rank=%d bank=%d cores=%d mats=%+v)", id, p.Career.level(), p.Bank, p.Career.Cores, p.Career.MatBank)
	}
}
