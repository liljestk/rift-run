package main

import (
	"errors"
	"testing"
)

func TestSkillExpansionCatalogAndRespec(t *testing.T) {
	if skillCount != 15 {
		t.Fatalf("skillCount=%d want 15", skillCount)
	}
	defs := catalogSkills()
	if len(defs) != 15 {
		t.Fatalf("catalogSkills len=%d want 15", len(defs))
	}
	wantIDs := []string{
		"cutting_edge", "reinforced_suit", "demolition",
		"rope_handling", "sure_footing", "ascender",
		"quick_hands", "reinforcement", "targeting",
		"deep_auger", "ore_vein", "silent_tread",
		"rebreather", "recoil_damp", "field_medic",
	}
	for i, id := range wantIDs {
		if defs[i].Index != i || defs[i].ID != id || defs[i].MaxRank != 3 {
			t.Fatalf("skill[%d]=%+v want id=%s max=3", i, defs[i], id)
		}
	}
	checkSkillPointTable(t)
	checkSkillRespecBoundary(t)
}

func checkSkillPointTable(t *testing.T) {
	t.Helper()
	cases := [][2]int{{1, 0}, {2, 0}, {3, 1}, {4, 1}, {5, 2}, {6, 2}, {10, 4}, {25, 12}, {40, 19}, {49, 24}, {50, 24}, {99, 24}}
	for _, tc := range cases {
		if got := skillPoints(tc[0]); got != tc[1] {
			t.Fatalf("skillPoints(%d)=%d want %d", tc[0], got, tc[1])
		}
	}
}

func checkSkillRespecBoundary(t *testing.T) {
	t.Helper()
	lFree := fundedLedger(t, Profile{Bank: 0, Career: career{RealXP: workshop.Thresholds[14], Skills: [skillCount]uint8{9: 2}}})
	gotFree, err := lFree.shop("test", order("skill", "reset", "r15-free"))
	if err != nil || gotFree.Bank != 0 || spentSkillPoints(gotFree.Career.Skills) != 0 {
		t.Fatalf("rank 15 free respec failed: bank=%d skills=%+v err=%v", gotFree.Bank, gotFree.Career.Skills, err)
	}
	lBroke := fundedLedger(t, Profile{Bank: 14, Career: career{RealXP: workshop.Thresholds[15], Skills: [skillCount]uint8{14: 1}}})
	if _, err := lBroke.shop("test", order("skill", "reset", "r16-broke")); !errors.Is(err, errUnavailable) {
		t.Fatalf("rank 16 respec succeeded with 14 amber: %v", err)
	}
	lPaid := fundedLedger(t, Profile{Bank: 15, Career: career{RealXP: workshop.Thresholds[15], Skills: [skillCount]uint8{14: 1}}})
	gotPaid, err := lPaid.shop("test", order("skill", "reset", "r16-paid"))
	if err != nil || gotPaid.Bank != 0 || spentSkillPoints(gotPaid.Career.Skills) != 0 {
		t.Fatalf("rank 16 paid respec failed: bank=%d skills=%+v err=%v", gotPaid.Bank, gotPaid.Career.Skills, err)
	}
}

func TestSkillNewEffectsLive(t *testing.T) {
	checkExcavatorNewSkills(t)
	checkRangerNewSkills(t)
	checkEnforcerNewSkills(t)
	checkNewSkillsNilIsolation(t)
}

func checkExcavatorNewSkills(t *testing.T) {
	t.Helper()
	p0 := realPilotWith(9, 0)
	p2 := realPilotWith(9, 2)
	p3 := realPilotWith(9, 3)
	p0.pilotM2.pack.CutterTier, p2.pilotM2.pack.CutterTier, p3.pilotM2.pack.CutterTier = 1, 1, 1
	if pw, breach := cutterPower(&p0); pw != 1 || breach {
		t.Fatalf("deep_auger r0 cutter=(%d,%v) want (1,false)", pw, breach)
	}
	if pw, _ := cutterPower(&p2); pw != 1 {
		t.Fatalf("deep_auger r2 cutter=%d want 1", pw)
	}
	if pw, breach := cutterPower(&p3); pw != 2 || breach {
		t.Fatalf("deep_auger r3 cutter=(%d,%v) want (2,false)", pw, breach)
	}
	p3.pilotM2.pack.CutterTier = 3
	if pw, breach := cutterPower(&p3); pw != 3 || !breach {
		t.Fatalf("deep_auger r3 + mk3 cutter=(%d,%v) want (3,true)", pw, breach)
	}
	if !near(skillYieldScale(&p3), 1.36) {
		t.Fatalf("deep_auger r3 yield scale=%v want 1.36", skillYieldScale(&p3))
	}
	checkDeepAugerContainerBonus(t)
	checkOreVeinPickup(t)
}

func checkDeepAugerContainerBonus(t *testing.T) {
	t.Helper()
	p := realPilotWith(9, 3)
	p.Point = Point{20, 20}
	p.pilotM2.pack = initPilotPack(career{}, false, [3]packItem{}, nil)
	r := rig()
	r.Real = true
	r.Rows[20][20] = '.'
	r.containers = []lootContainer{{
		ID: 1, Kind: "toolbox", Point: p.Point,
		Items: []packItem{makeLootPackItem("scrap_steel", 3)},
	}}
	if !r.lootTake(&p, 1, 0) {
		t.Fatal("lootTake failed")
	}
	// ceil(3 * 0.36) = 2 bonus -> total 5 scrap_steel
	if len(p.pilotM2.pack.Items) != 1 || p.pilotM2.pack.Items[0].Qty != 5 {
		t.Fatalf("deep_auger container yield got %+v want qty 5", p.pilotM2.pack.Items)
	}
	// Dropping into pilot_pack and re-taking must NOT duplicate bonus materials.
	if !r.lootDrop(&p, 0) || !r.lootTake(&p, r.containers[0].ID, 0) {
		t.Fatal("pilot_pack round-trip failed")
	}
	if p.pilotM2.pack.Items[0].Qty != 5 {
		t.Fatalf("pilot_pack re-take duplicated yield: %+v", p.pilotM2.pack.Items)
	}
	checkDeepAugerSwapAndPartialTake(t)
}

func checkDeepAugerSwapAndPartialTake(t *testing.T) {
	t.Helper()
	for _, kind := range []string{"toolbox", "ore_seam"} {
		p := realPilotWith(9, 3)
		p.Point = Point{20, 20}
		p.pilotM2.pack = initPilotPack(career{}, false, [3]packItem{}, nil)
		p.pilotM2.pack.Items = []packItem{makeLootPackItem("scrap_steel", 3)}
		r := rig()
		r.Real, r.Rows[20][20] = true, '.'
		r.containers = []lootContainer{{ID: 2, Kind: kind, Point: p.Point, Items: []packItem{makeLootPackItem("medkit", 1)}}}
		if !r.lootSwap(&p, 2, 0, 0) || !r.lootTake(&p, 2, 0) {
			t.Fatalf("%s swap+take failed", kind)
		}
		if len(p.pilotM2.pack.Items) != 2 || p.pilotM2.pack.Items[1].Qty != 3 {
			t.Fatalf("%s lootSwap+lootTake duplicated material: %+v", kind, p.pilotM2.pack.Items)
		}
	}
	checkDeepAugerPartialAndOverflow(t)
}

func checkDeepAugerPartialAndOverflow(t *testing.T) {
	t.Helper()
	// Rank 1 (+12%) on a 4-unit ore_seam stack grants ceil(4*0.12)=+1 ONCE even when taken 1 unit at a time.
	p := realPilotWith(9, 1)
	p.Point = Point{20, 20}
	p.pilotM2.pack = initPilotPack(career{}, false, [3]packItem{}, nil)
	for range p.pilotM2.pack.Capacity - 1 {
		p.pilotM2.pack.Items = append(p.pilotM2.pack.Items, packItem{DefID: "relic_compass", Category: "relic", Qty: 1})
	}
	p.pilotM2.pack.Items = append(p.pilotM2.pack.Items, makeLootPackItem("scrap_steel", 7))
	r := rig()
	r.Real, r.Rows[20][20] = true, '.'
	r.containers = []lootContainer{{ID: 3, Kind: "ore_seam", Point: p.Point, Items: []packItem{makeLootPackItem("scrap_steel", 4)}}}
	taken := 0
	for len(r.containers) > 0 {
		p.pilotM2.pack.Items[len(p.pilotM2.pack.Items)-1].Qty = 7
		if !r.lootTake(&p, 3, 0) {
			t.Fatalf("partial take %d failed", taken)
		}
		taken++
		if taken > 10 {
			t.Fatal("partial take loop exceeded expected count")
		}
	}
	if taken != 5 {
		t.Fatalf("partial 1-unit takes yielded %d want 5 (4 + 1 once)", taken)
	}
	// Overflow beyond stackMax (8 + ceil(8*0.36)=3 -> 8 + 3) must stay in container, never silently dropped.
	p3 := realPilotWith(9, 3)
	p3.Point = Point{20, 20}
	p3.pilotM2.pack = initPilotPack(career{}, false, [3]packItem{}, nil)
	r.containers = []lootContainer{{ID: 4, Kind: "ore_seam", Point: p3.Point, Items: []packItem{makeLootPackItem("scrap_steel", 8)}}}
	if !r.lootTake(&p3, 4, 0) {
		t.Fatal("overflow container take failed")
	}
	if p3.pilotM2.pack.Items[0].Qty != 8 || len(r.containers) != 1 || len(r.containers[0].Items) != 1 || r.containers[0].Items[0].Qty != 3 {
		t.Fatalf("overflow bonus lost: pack=%+v containers=%+v", p3.pilotM2.pack.Items, r.containers)
	}
	if !r.lootTake(&p3, 4, 0) || p3.pilotM2.pack.Items[1].Qty != 3 || len(r.containers) != 0 {
		t.Fatalf("remaining overflow slot not cleanly lootable: pack=%+v containers=%+v", p3.pilotM2.pack.Items, r.containers)
	}
}

func checkOreVeinPickup(t *testing.T) {
	t.Helper()
	p0 := realPilotWith(10, 0)
	p1 := realPilotWith(10, 1)
	p3 := realPilotWith(10, 3)
	r := rig()
	r.Real = true
	p0.Point, p1.Point, p3.Point = Point{20, 20}, Point{20, 20}, Point{20, 20}
	r.Ore = []Point{{20, 20}}
	r.collect(&p0)
	r.Ore = []Point{{20, 20}}
	r.collect(&p1)
	if p0.Cargo != 1 || p1.Cargo != 2 {
		t.Fatalf("ore_vein live pickup p0=%d p1=%d want 1/2", p0.Cargo, p1.Cargo)
	}
	if skillOreValue(&p3, 10) != 15 || skillOreValue(&p1, 10) != 12 {
		t.Fatalf("ore_vein scaling mismatch: r1=%d r3=%d", skillOreValue(&p1, 10), skillOreValue(&p3, 10))
	}
}

func checkRangerNewSkills(t *testing.T) {
	t.Helper()
	r := rig()
	r.Real = true
	bot := spawnDrone(Point{10, 10}, "scout")
	s0, s3 := realPilotWith(11, 0), realPilotWith(11, 3)
	s0.Point, s3.Point = Point{20, 10}, Point{20, 10}
	d0, d3 := r.sightReach(&bot, &s0, 50), r.sightReach(&bot, &s3, 50)
	if !near(d3, d0*0.64) {
		t.Fatalf("silent_tread sightReach r0=%v r3=%v want ratio 0.64", d0, d3)
	}
	b0, b3 := realPilotWith(12, 0), realPilotWith(12, 3)
	if b0.breathLimit() != airTicks || b3.breathLimit() != 432 {
		t.Fatalf("rebreather breathLimit r0=%d r3=%d want %d/432", b0.breathLimit(), b3.breathLimit(), airTicks)
	}
	b0.pilotM2.pack.Belt[0] = makeLootPackItem("medkit", 1)
	b3.pilotM2.pack.Belt[0] = makeLootPackItem("medkit", 1)
	b0.HP, b3.HP = 50, 50
	if !startMedkitChannel(&b0, 0) || !startMedkitChannel(&b3, 0) {
		t.Fatal("startMedkitChannel failed")
	}
	if b0.pilotM2.pack.MedTicks != 75 || b3.pilotM2.pack.MedTicks != 53 {
		t.Fatalf("rebreather MedTicks r0=%d r3=%d want 75/53", b0.pilotM2.pack.MedTicks, b3.pilotM2.pack.MedTicks)
	}
}

func checkEnforcerNewSkills(t *testing.T) {
	t.Helper()
	wantHeals := []int{45, 52, 59, 65}
	for rank := uint8(0); rank <= 3; rank++ {
		fm := realPilotWith(14, rank)
		fm.HP = 20
		fm.pilotM2.pack.Belt[0] = makeLootPackItem("medkit", 1)
		if !startMedkitChannel(&fm, 0) {
			t.Fatal("startMedkitChannel failed")
		}
		fm.pilotM2.pack.MedTicks = 1
		stepMedkitChannel(&fm, fm.Point, fm.HP, fm.Fired)
		if fm.HP != 20+wantHeals[rank] {
			t.Fatalf("field_medic r%d heal=%d want %d", rank, fm.HP-20, wantHeals[rank])
		}
		if !near(fm.reviveSpeedScale(), 1+0.15*float64(rank)) {
			t.Fatalf("field_medic r%d reviveSpeedScale=%v", rank, fm.reviveSpeedScale())
		}
	}
	r0, r3 := rig(), rig()
	rc0, rc3 := realPilotWith(13, 0), realPilotWith(13, 3)
	rc0.Gear, rc3.Gear = 20, 20
	rc0.input.Aim, rc3.input.Aim = Point{rc0.X + 20, rc0.Y}, Point{rc3.X + 20, rc3.Y}
	duet := Tool{Base: legacy, Pattern: 2, Kind: "pulse", Damage: 10}
	r0.launch(&rc0, duet)
	r3.launch(&rc3, duet)
	if len(r0.shots) != 2 || len(r3.shots) != 2 {
		t.Fatalf("recoil_damp launch shots=%d/%d want 2", len(r0.shots), len(r3.shots))
	}
	dy0 := r0.shots[1].VY - r0.shots[0].VY
	dy3 := r3.shots[1].VY - r3.shots[0].VY
	if dy3 >= dy0*0.75 {
		t.Fatalf("recoil_damp did not tighten spread: dy0=%v dy3=%v", dy0, dy3)
	}
}

func checkNewSkillsNilIsolation(t *testing.T) {
	t.Helper()
	prof := maxSkillProfile()
	fast := deploy(Input{Real: false, Suit: vanguardSuit}, prof)
	fast.skills = prof.Career.Skills
	if !near(skillYieldScale(&fast), 1) || skillOreValue(&fast, 10) != 10 || !near(silentTreadScale(&fast), 1) {
		t.Fatal("fast pilot leaked excavator/stealth skill")
	}
	if fast.breathLimit() != airTicks || medkitTicksFor(&fast) != medkitChannelTicks || medkitHealAmount(&fast) != medkitHeal {
		t.Fatal("fast pilot leaked rebreather/medic skill")
	}
	if !near(recoilSpreadScale(&fast), 1) || !near(fast.reviveSpeedScale(), 1) {
		t.Fatal("fast pilot leaked recoil/revive skill")
	}
}
