package main

import (
	"strconv"
	"testing"
)

func TestChaptersObjectiveProgression(t *testing.T) {
	cases := []struct {
		name  string
		stage int
		setup func(*Raid, *Pilot)
	}{
		{"loot_weapon", 0, func(_ *Raid, p *Pilot) { p.Finds = 1 }},
		{"collect_amber", 1, func(_ *Raid, p *Pilot) { p.Cargo = 6 }},
		{"kill_enemies", 2, func(_ *Raid, p *Pilot) { p.Kills = 5 }},
		{"loot_armor", 3, func(_ *Raid, p *Pilot) { p.PackedArmor = []int{1} }},
		{"visit_site", 4, func(_ *Raid, p *Pilot) { p.credits.site = 1 }},
		{"extract_core", 5, func(_ *Raid, p *Pilot) { p.Cores = 1 }},
		{"extract_sector", 6, func(*Raid, *Pilot) {}},
		{"survive_deep", 10, func(_ *Raid, p *Pilot) { p.Y = float64(stratum3Y) }},
		{"kill_boss", 17, func(_ *Raid, p *Pilot) { p.credits.guardian = true }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := content.Chapters.Entries[tc.stage]
			prof := Profile{Career: career{ChapterStage: uint8(tc.stage)}}
			r := &Raid{World: World{Real: true, SectorID: "outer_ridge"}}
			p := deploy(Input{Real: true, SectorID: m.SectorID}, prof)
			tc.setup(r, &p)
			// Wrong sector must never complete mission (except when mission itself is outer_ridge).
			if m.SectorID != "outer_ridge" {
				hookStepChapter(r, &p)
				if p.chapterDone {
					t.Fatalf("%s completed in wrong sector outer_ridge", m.ID)
				}
			}
			r.SectorID = m.SectorID
			hookStepChapter(r, &p)
			if !p.chapterDone {
				t.Fatalf("%s failed to complete in %s", m.ID, m.SectorID)
			}
			// Sticky even if pilot climbs back up from Stratum 3.
			p.Y = 100
			hookStepChapter(r, &p)
			if !p.chapterDone {
				t.Fatalf("%s lost sticky chapterDone", m.ID)
			}
		})
	}
	// Deployed checkout weapon must not satisfy loot_weapon.
	prof := Profile{Career: career{ChapterStage: 0}}
	r := &Raid{World: World{Real: true, SectorID: "outer_ridge"}}
	p := deploy(Input{Real: true, SectorID: "outer_ridge"}, prof)
	p.Bag = []int{pulseCopy}
	p.copies = &copyBook{weapons: [bagLimit]copyRef{{Token: "t1", Source: "checkout"}}}
	hookStepChapter(r, &p)
	if p.chapterDone {
		t.Fatal("checkout weapon satisfied loot_weapon")
	}
}

func TestChaptersSettleAndIdempotency(t *testing.T) {
	l := testLedger(t)
	m := content.Chapters.Entries[0]
	beginEmpty(t, l, "ch", "r1")
	lost := outcome{Report: RunReport{Real: true, Outcome: "lost", SectorID: m.SectorID, ChapterStage: 0, ChapterDone: true}}
	afterLost, _, err := l.settle("ch", "r1", lost)
	if err != nil || afterLost.Career.ChapterStage != 0 || afterLost.Career.SectorsVisited != 0 {
		t.Fatalf("loss mutated chapter state: %+v err=%v", afterLost.Career, err)
	}
	stale := outcome{Report: RunReport{Real: true, Outcome: "extracted", SectorID: "outer_ridge", ChapterStage: 3, ChapterDone: true}}
	afterStale := settleChapterRun(t, l, "r2", afterLost, stale)
	if afterStale.Career.ChapterStage != 0 || afterStale.Career.SectorsVisited&1 == 0 {
		t.Fatalf("stale stage wrong settle: %+v", afterStale.Career)
	}
	win := outcome{Report: RunReport{Real: true, Outcome: "extracted", SectorID: m.SectorID, ChapterStage: 0, ChapterDone: true}}
	saved := settleChapterRun(t, l, "r3", afterStale, win)
	if saved.Career.ChapterStage != 1 || saved.Bank != m.RewardAmber || saved.Career.RealXP < m.RewardXP {
		t.Fatalf("chapter win wrong settle: stage=%d bank=%d xp=%d", saved.Career.ChapterStage, saved.Bank, saved.Career.RealXP)
	}
	replay, _, err := l.settle("ch", "r3", win)
	if err != nil || replay != saved {
		t.Fatalf("receipt replay double-rewarded chapter: err=%v", err)
	}
	checkChapterXPCap(t)
	checkExtractSectorNotRetreat(t)
}

func checkExtractSectorNotRetreat(t *testing.T) {
	t.Helper()
	const stage = 6 // ch2_mesa_entry (extract_sector)
	m := content.Chapters.Entries[stage]
	prof := Profile{Career: career{ChapterStage: stage}}
	r := &Raid{World: World{Real: true, SectorID: m.SectorID}}
	p := deploy(Input{Real: true, SectorID: m.SectorID}, prof)
	hookStepChapter(r, &p)
	if !p.chapterDone || !p.canExtractLoot() {
		t.Fatalf("extract_sector failed to arm completion: done=%v canExtract=%v", p.chapterDone, p.canExtractLoot())
	}
	recordExtract(&p)
	rep := prof.apply(reservation{Real: true}, outcome{Report: *p.Report, MissionID: contracts[p.Mission].ID})
	if rep.Retreat || prof.Runs != 1 || prof.Career.ChapterStage != stage+1 || prof.Bank != m.RewardAmber {
		t.Fatalf("extract_sector flagged retreat or skipped credit: retreat=%v runs=%d stage=%d bank=%d",
			rep.Retreat, prof.Runs, prof.Career.ChapterStage, prof.Bank)
	}
}

func settleChapterRun(t *testing.T, l *ledger, id string, base Profile, out outcome) Profile {
	t.Helper()
	if _, err := l.begin("ch", id, base, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	next, _, err := l.settle("ch", id, out)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func checkChapterXPCap(t *testing.T) {
	t.Helper()
	capped := Profile{Career: career{ChapterStage: 23, RealXP: workshop.Thresholds[maxLevel-1] - 10}}
	rep := RunReport{Real: true, Outcome: "extracted", SectorID: "blackout_citadel", ChapterStage: 23, ChapterDone: true}
	hookSettleM3(&capped, &rep)
	if capped.Career.ChapterStage != 24 || capped.Career.RealXP != workshop.Thresholds[maxLevel-1] {
		t.Fatalf("chapter cap failed: stage=%d xp=%d", capped.Career.ChapterStage, capped.Career.RealXP)
	}
}

func TestChaptersCodexMilestones(t *testing.T) {
	var p Profile
	for i := range 8 {
		if p.craft(order("claim_codex", strconv.Itoa(i), "early"+strconv.Itoa(i))) {
			t.Fatalf("claimed codex milestone %d before unlocked", i)
		}
	}
	for _, bad := range []string{"-1", "8", "00", "x"} {
		if p.craft(order("claim_codex", bad, "bad"+bad)) {
			t.Fatalf("accepted invalid codex target %q", bad)
		}
	}
	p.Career.SectorsVisited = (1 << 7) - 1
	p.Career.RelicMask = (1 << 14) - 1
	p.Career.DecodedMask = 1 | 2 | 4
	p.Career.ChapterStage = 24
	for i := range 8 {
		bankBefore, xpBefore := p.Bank, p.Career.RealXP
		if !p.craft(order("claim_codex", strconv.Itoa(i), "c"+strconv.Itoa(i))) {
			t.Fatalf("failed to claim codex milestone %d", i)
		}
		if p.Bank <= bankBefore || p.Career.RealXP <= xpBefore {
			t.Fatalf("codex milestone %d awarded nothing", i)
		}
		if p.craft(order("claim_codex", strconv.Itoa(i), "dup"+strconv.Itoa(i))) {
			t.Fatalf("double-claimed codex milestone %d", i)
		}
	}
}
