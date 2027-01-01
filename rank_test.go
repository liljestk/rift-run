package main

import "testing"

func TestLevelAndFamily(t *testing.T) {
	const id = legacy + 2*patterns*perks + 2*perks
	key := weaponKey(id)
	recipe := workshop.Recipes[key]
	if recipe.Level != remapRank(6) || recipe.parts != (parts{0, 2, 1}) || recipe.Amber != 12 {
		t.Fatal("laser cost", recipe)
	}
	p := Profile{}
	p.Stash[id] = 1
	p.Career.Cores = 3
	p.Career.RealXP = workshop.Thresholds[remapRank(6)-1] - 1
	if p.craft(order("research", key, "early")) {
		t.Fatal("early research")
	}
	p.Career.Research[recipe.Project] = true
	assertLockedLaser(t, p, id)
	p.Career.RealXP++
	p.Career.Research[recipe.Project] = false
	p.Career.Stations[stationResearch] = 2
	assertLockedLaser(t, p, id)
	if !p.craft(order("research", key, "study")) || p.Career.Cores != 0 {
		t.Fatal("research cost")
	}
	pilot := deploy(Input{Real: true, Gear: id}, p)
	if pilot.Gear != id || pilot.Backup != handgunID || p.Career.eligible(weaponKey(id+perks)) {
		t.Fatal("grade checks")
	}
	if after, err := p.checkout(reservation{Real: true, Gear: id}); err != nil || after.Stash[id] != 0 {
		t.Fatal("owned laser", err)
	}
}

func assertLockedLaser(t *testing.T, p Profile, id int) {
	t.Helper()
	pilot := deploy(Input{Real: true, Gear: id}, p)
	if pilot.Gear != handgunID || pilot.packSize() != 0 {
		t.Fatal("bypassed loadout")
	}
	if _, err := p.checkout(reservation{Real: true, Gear: id}); err == nil {
		t.Fatal("bypassed checkout")
	}
	pilot.takeWeapon(Cache{Gear: id})
	pilot.input = Input{Assist: true, Fire: true, Select: 2}
	pilot.selectLoadedSlot()
	if pilot.Gear != id || pilot.Slot != 1 || pilot.packSize() != 1 {
		t.Fatal("field-found weapon should be usable in-run")
	}
	if pilot.Ammo[0].Loaded != tools[id].Clip || pilot.Ammo[0].Reserve != 0 {
		t.Fatal("unresearched rare weapon missed scarce field ammo", pilot.Ammo[0])
	}
	resupplyPilot(&pilot)
	if pilot.Ammo[0].Reserve != 0 {
		t.Fatal("station resupply refilled unresearched weapon", pilot.Ammo[0])
	}
}

func TestFrozenCareer(t *testing.T) {
	l := testLedger(t)
	beginEmpty(t, l, "test", "first")
	result := outcome{Report: RunReport{Real: true, Outcome: "extracted", Bonus: 9, Amber: 2, Cores: 1, Parts: parts{Scrap: 1}}}
	result.Report.ActiveTicks = hz * 20
	saved, rep, err := l.settle("test", "first", result)
	if err != nil || rep.XP != 60 || saved.Career.ActiveTicks != hz*20 || saved.Bank != 11 || saved.Career.Cores != 1 {
		t.Fatal("settlement", err)
	}
	again, replay, err := l.settle("test", "first", outcome{})
	if err != nil || again != saved || replay.XP != rep.XP {
		t.Fatal("receipt replay", err)
	}
	if _, err = l.begin("test", "second", saved, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	result.Report.Outcome = "lost"
	result.Report.Cause = "disconnect"
	result.Report.Kills = 9
	after, _, err := l.settle("test", "second", result)
	if err != nil || after != saved {
		t.Fatal("disconnect credit", err)
	}
}

func TestRankCaps(t *testing.T) {
	p := Profile{}
	result := outcome{StageDone: true, Report: RunReport{Real: true, Outcome: "lost", Kills: 50, Bonus: 9}}
	result.Report.fieldRecord = fieldRecord{ActiveTicks: 150, Guardian: true, EliteKills: 1, Discoveries: 6}
	if rep := p.apply(reservation{Real: true}, result); rep.XP != 42 || p.Career.ActiveTicks != 150 || p.Campaign != 0 {
		t.Fatal("failed run rewards", rep)
	}
	result.Report.Outcome = "extracted"
	if rep := p.apply(reservation{Real: true}, result); rep.XP != 430 || p.Campaign != 1 {
		t.Fatal("caps", rep)
	}
	p.Career.RealXP = workshop.Thresholds[maxLevel-1] - 1
	if rep := p.apply(reservation{Real: true}, result); rep.XP != 1 || p.Career.level() != maxLevel {
		t.Fatal("rank ceiling", rep)
	}
	if rep := p.apply(reservation{Real: true}, result); rep.XP != 0 {
		t.Fatal("promotion gate")
	}
}

func TestServerActivity(t *testing.T) {
	r := gameRoom(53, false, true)
	p := deploy(Input{Real: true}, Profile{})
	p.Point = r.Chart[0].Sites[0].Point
	p.input = Input{Aim: Point{100, 100}}
	for range hz {
		r.observeReal(&p, p.Point, 0)
	}
	if p.record.ActiveTicks != 0 || p.fieldReceipt().Discoveries != 1 {
		t.Fatal("idle XP")
	}
	p.input.Right = true
	r.observeReal(&p, p.Point, 0)
	r.observeReal(&p, Point{}, 0)
	if p.record.ActiveTicks != 1 {
		t.Fatal("movement requires actual displacement")
	}
}

func TestLockedHaul(t *testing.T) {
	l := testLedger(t)
	beginEmpty(t, l, "test", "first")
	r := gameRoom(9, false, true)
	p := deploy(Input{Real: true}, Profile{})
	r.Caches = []Cache{{Point: p.Point, Gear: -1, Armor: 6, Strength: 14}, {Point: p.Point, Gear: 22, Parts: parts{Scrap: 1}}}
	r.track(&p, "first")
	r.pickup(&p)
	r.pickup(&p)
	p.hurt(10)
	clip := tools[22].Clip
	if p.HP != 90 || p.Gear != 22 || p.Slot != 1 || p.packSize() != 2 || p.Finds != 1 || p.Capacity != 0 {
		t.Fatal("locked armor must stay inert while field weapon is usable")
	}
	if p.Ammo[0].Loaded != clip || p.Ammo[0].Reserve != clip {
		t.Fatal("unresearched common weapon wrong scarce ammo", p.Ammo[0])
	}
	recordExtract(&p)
	result := outcome{Report: *p.Report, Moves: p.transfers()}
	saved, _, err := l.settle("test", "first", result)
	if err != nil || saved.Locker[5] != 1 || saved.Stash[22] != 1 || saved.Career.Scrap != 1 {
		t.Fatal("locked custody", err)
	}
}

func TestResourceDrop(t *testing.T) {
	r := gameRoom(33, false, true)
	a := deploy(Input{Real: true}, Profile{})
	b := deploy(Input{Real: true}, Profile{})
	a.release = new(bool)
	a.Cores = 2
	a.Parts = parts{2, 1, 1}
	r.Caches = nil
	r.drop(&a)
	r.pickup(&b)
	if b.canExtractLoot() {
		t.Fatal("took pending drop")
	}
	*a.release = true
	r.pickup(&b)
	if b.Cores != 2 || b.Cargo != 0 || b.Parts != (parts{2, 1, 1}) || !b.canExtractLoot() {
		t.Fatal("lost recovered parts")
	}
}
