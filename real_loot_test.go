package main

import "testing"

type tierStats struct {
	nonStarter, thinned, weapons int
	ordTotal, ordThin            int
	deepTotal, deepWeapons       int
	grades                       [5]int
	earlyFam, famTotal           int
	vaultWeapons, vaultEpicPlus  int
}

func TestRealWeaponScarcityAndScaling(t *testing.T) {
	for _, tier := range []int{foothills, mines, depths} {
		checkTierScarcity(t, tier)
	}
	for _, tier := range []int{foothills, mines, depths} {
		w := regionLayout(7, true, true, defaultDistricts, tier)
		weapons := 0
		for _, c := range w.Caches {
			if c.Gear >= 0 {
				weapons++
			}
		}
		if weapons < 2 {
			t.Fatalf("real vault tier %d lost central weapons: %d", tier, weapons)
		}
	}
}

func checkTierScarcity(t *testing.T, tier int) {
	t.Helper()
	const seeds = 12
	var st tierStats
	for seed := uint64(1); seed <= seeds; seed++ {
		w := regionLayout(seed, false, true, defaultDistricts, tier)
		checkStarterAndRecorder(t, w)
		collectTierStats(t, w, &st)
	}
	thinPct := st.thinned * 100 / max(1, st.nonStarter)
	ordThinPct := st.ordThin * 100 / max(1, st.ordTotal)
	ordKeep := float64(st.ordTotal-st.ordThin) / float64(max(1, st.ordTotal))
	deepKeep := float64(st.deepWeapons) / float64(max(1, st.deepTotal))
	avgWeapons := float64(st.weapons) / seeds
	t.Logf("tier=%d thin=%d%% ordThin=%d%% avgWep=%.1f deepKeep=%.2f ordKeep=%.2f grades=%v",
		tier, thinPct, ordThinPct, avgWeapons, deepKeep, ordKeep, st.grades)
	if thinPct < 65 || ordThinPct < 68 {
		t.Fatalf("tier %d insufficient thinning: total=%d%% ord=%d%%", tier, thinPct, ordThinPct)
	}
	if st.deepTotal > 0 && st.ordTotal > 0 && deepKeep <= ordKeep {
		t.Fatalf("tier %d deep keep %.2f <= surface %.2f", tier, deepKeep, ordKeep)
	}
	assertTierDistributions(t, tier, avgWeapons, st)
}

func checkStarterAndRecorder(t *testing.T, w World) {
	t.Helper()
	recorders := 0
	for _, c := range w.Caches {
		if c.Recorder && c.buried {
			recorders++
		}
		if c.Armor > 0 && cacheGrade(c) > w.rewardGrade(4) {
			t.Fatalf("tier %d armor escaped strict cap: %+v", w.Tier, c)
		}
	}
	if recorders != 1 {
		t.Fatalf("tier %d seed %d recorders=%d want 1", w.Tier, w.Seed, recorders)
	}
	for _, s := range w.Starts {
		found := false
		for _, c := range w.Caches {
			if c.Point.distance(s) > starterCacheRadius {
				continue
			}
			if c.Gear >= 0 {
				t.Fatalf("tier %d seed %d spawned free weapon near start %v: gear=%d", w.Tier, w.Seed, s, c.Gear)
			}
			if w.isStarterCache(c) && c.Parts.Scrap >= 1 {
				found = true
			}
		}
		if !found {
			t.Fatalf("tier %d seed %d missing starter salvage crate near %v", w.Tier, w.Seed, s)
		}
	}
}

func collectTierStats(t *testing.T, w World, st *tierStats) {
	t.Helper()
	maxWepGrade := realWeaponMaxGrade(w.Tier)
	for _, c := range w.Caches {
		if c.Armor > 0 || c.Gadget > 0 || c.Recorder || c.Gear >= namedStart || w.isStarterCache(c) {
			continue
		}
		if c.Gear < 0 && c.Parts == (parts{}) {
			continue
		}
		highVal := c.buried || c.gallery || c.Y > 450
		st.nonStarter++
		if highVal {
			st.deepTotal++
		} else {
			st.ordTotal++
		}
		if c.Gear < 0 {
			st.thinned++
			if !highVal {
				st.ordThin++
			}
			checkSalvageParts(t, w.Tier, c)
			continue
		}
		recordWeaponCache(t, w, c, highVal, maxWepGrade, st)
	}
}

func recordWeaponCache(t *testing.T, w World, c Cache, highVal bool, maxWepGrade int, st *tierStats) {
	t.Helper()
	st.weapons++
	if highVal {
		st.deepWeapons++
	}
	g := tools[c.Gear].Pattern
	if g > maxWepGrade {
		t.Fatalf("tier %d weapon grade %d > %d (id=%d)", w.Tier, g, maxWepGrade, c.Gear)
	}
	st.grades[g]++
	if c.Gear >= legacy && c.Gear < inventorySize {
		fam := (c.Gear - legacy) / (patterns * perks)
		st.famTotal++
		lv := workshop.Projects[4+fam].Level
		if w.Tier == foothills && lv >= remapRank(5) {
			t.Fatalf("foothills spawned late-tier weapon family lv=%d (id=%d, name=%s)", lv, c.Gear, tools[c.Gear].Name)
		}
		if lv <= remapRank(4) {
			st.earlyFam++
		}
	}
	if w.Tier == depths && isSealedVaultCache(w, c) {
		st.vaultWeapons++
		if g >= 3 {
			st.vaultEpicPlus++
		}
	}
}

func checkSalvageParts(t *testing.T, tier int, c Cache) {
	t.Helper()
	if c.Amber <= 0 {
		t.Fatalf("tier %d salvage crate missing amber: %+v", tier, c)
	}
	if tier == foothills && (c.Parts.Scrap == 0 || c.Parts.Circuits > 0 || c.Parts.Alloy > 0) {
		t.Fatalf("foothills salvage crate wrong parts: %+v", c.Parts)
	}
	if tier == mines && (c.Parts.Scrap+c.Parts.Circuits == 0 || c.Parts.Alloy > 0) {
		t.Fatalf("mines salvage crate wrong parts: %+v", c.Parts)
	}
	if tier == depths && c.Parts.Circuits+c.Parts.Alloy == 0 {
		t.Fatalf("depths salvage crate missing circuits/alloy: %+v", c.Parts)
	}
}

func assertTierDistributions(t *testing.T, tier int, avgWeapons float64, st tierStats) {
	t.Helper()
	if tier == foothills && (avgWeapons > 8 || st.grades[0]*100/max(1, st.weapons) < 70 || st.earlyFam != st.famTotal) {
		t.Fatalf("foothills distribution off: avg=%.1f grades=%v earlyFam=%d/%d", avgWeapons, st.grades, st.earlyFam, st.famTotal)
	}
	if tier == mines && avgWeapons > 10 {
		t.Fatalf("mines too many non-starter weapons: avg=%.1f", avgWeapons)
	}
	if tier == depths && (st.grades[4] == 0 || (st.vaultWeapons > 0 && st.vaultEpicPlus != st.vaultWeapons)) {
		t.Fatalf("depths distribution off: grades=%v vault=%d/%d", st.grades, st.vaultEpicPlus, st.vaultWeapons)
	}
}

func TestFieldFoundWeaponLifecycle(t *testing.T) {
	const rareLaser = legacy + 2*patterns*perks + 2*perks
	const commonPistol = legacy
	l := testLedger(t)
	beginEmpty(t, l, "field", "run1")
	r := gameRoom(17, false, true)
	p := deploy(Input{Real: true}, Profile{})
	r.Players["field"] = &p
	r.Caches = []Cache{
		{Point: p.Point, Gear: rareLaser, Amber: 3, Parts: parts{Scrap: 1}},
		{Point: p.Point, Gear: commonPistol, Amber: 1, Parts: parts{Scrap: 1}},
	}
	r.track(&p, "run1")
	r.pickup(&p)
	verifyFieldFiring(t, r, &p, rareLaser)
	r.pickup(&p)
	pistolClip := tools[commonPistol].Clip
	if p.Ammo[1].Loaded != pistolClip || p.Ammo[1].Reserve != pistolClip {
		t.Fatalf("common field find wrong ammo: %+v want %d/%d", p.Ammo[1], pistolClip, pistolClip)
	}
	camp := landmark{landmarkDef: landmarkDef{ID: "mining_camp"}}
	r.applyFieldResupply(&p, &camp, p.Point)
	if p.Ammo[0].Reserve != 0 || p.Ammo[1].Reserve != pistolClip {
		t.Fatalf("station resupply leaked ammo to unresearched weapons: %+v", p.Ammo)
	}
	verifyFieldSlotSwitching(t, &p, rareLaser)
	verifyExtractAndStashLock(t, l, &p, rareLaser)
	verifyResearchedFullAmmoAndDrop(t, rareLaser)
}

func verifyFieldFiring(t *testing.T, r *Raid, p *Pilot, rareLaser int) {
	t.Helper()
	clip := tools[rareLaser].Clip
	if p.Gear != rareLaser || p.Slot != 1 || p.Finds != 1 || p.Ammo[0].Loaded != clip || p.Ammo[0].Reserve != 0 {
		t.Fatalf("rare field find mismatch: gear=%d slot=%d finds=%d ammo=%+v", p.Gear, p.Slot, p.Finds, p.Ammo[0])
	}
	p.input = Input{Fire: true, Aim: Point{p.X + 20, p.Y}}
	r.fire(p)
	if p.Fired != 1 || p.Ammo[0].Loaded != clip-1 || len(r.shots) == 0 {
		t.Fatalf("field weapon failed to fire: fired=%d ammo=%+v shots=%d", p.Fired, p.Ammo[0], len(r.shots))
	}
}

func verifyFieldSlotSwitching(t *testing.T, p *Pilot, rareLaser int) {
	t.Helper()
	p.input = Input{Select: 1}
	p.selectSlot()
	if p.Gear != handgunID || p.Slot != 0 {
		t.Fatalf("failed switch to handgun: gear=%d slot=%d", p.Gear, p.Slot)
	}
	p.input = Input{Select: 2}
	p.selectSlot()
	if p.Gear != rareLaser || p.Slot != 1 {
		t.Fatalf("failed switch back to field weapon: gear=%d slot=%d", p.Gear, p.Slot)
	}
}

func verifyExtractAndStashLock(t *testing.T, l *ledger, p *Pilot, rareLaser int) {
	t.Helper()
	recordExtract(p)
	saved, _, err := l.settle("field", "run1", outcome{Report: *p.Report, Moves: p.transfers()})
	if err != nil || saved.Stash[rareLaser] != 1 {
		t.Fatalf("field weapon failed to bank cleanly: err=%v stash=%d", err, saved.Stash[rareLaser])
	}
	if redeploy := deploy(Input{Real: true, Gear: rareLaser}, saved); redeploy.Gear != handgunID || len(redeploy.Bag) != 0 {
		t.Fatalf("unresearched weapon deployed from stash: gear=%d bag=%v", redeploy.Gear, redeploy.Bag)
	}
	if _, err := saved.checkout(reservation{Real: true, Gear: rareLaser}); err == nil {
		t.Fatal("unresearched weapon bypassed stash checkout")
	}
	if saved.craft(order("build", weaponKey(rareLaser), "blocked-build")) {
		t.Fatal("unresearched weapon bypassed workshop build")
	}
}

func verifyResearchedFullAmmoAndDrop(t *testing.T, rareLaser int) {
	t.Helper()
	p := deploy(Input{Real: true}, qualified(Profile{}))
	p.pack(rareLaser, nil)
	clip := tools[rareLaser].Clip
	if p.Ammo[0].Loaded != clip || p.Ammo[0].Reserve != clip*3 {
		t.Fatalf("researched weapon missed full field ammo: %+v", p.Ammo[0])
	}
	p.Ammo[0].Reserve = 0
	resupplyPilot(&p)
	if p.Ammo[0].Reserve != clip {
		t.Fatalf("researched weapon missed station resupply: %+v", p.Ammo[0])
	}
	r := gameRoom(19, false, true)
	a, b := deploy(Input{Real: true}, Profile{}), deploy(Input{Real: true}, Profile{})
	a.Point, b.Point = Point{60, 214}, Point{60, 214}
	a.pack(rareLaser, nil)
	a.Ammo[0].Loaded = 2
	r.Caches = nil
	r.drop(&a)
	r.pickup(&b)
	if b.Gear != rareLaser || b.Ammo[0].Loaded != 2 || b.Ammo[0].Reserve != 0 {
		t.Fatalf("dropped field weapon refilled ammo: gear=%d ammo=%+v", b.Gear, b.Ammo)
	}
}

func TestPilotLevelBonus(t *testing.T) {
	if pilotLevelBonus(1, foothills) != 0 || pilotLevelBonus(3, foothills) != 4 ||
		pilotLevelBonus(11, mines) != 0 || pilotLevelBonus(13, mines) != 4 ||
		pilotLevelBonus(25, depths) != 0 || pilotLevelBonus(29, depths) != 8 {
		t.Fatal("pilot level bonus mismatch")
	}
}
