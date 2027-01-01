package main

import "testing"

func TestPackAmmoBoxesAndCutterTiers(t *testing.T) {
	verifyAmmoBoxesAndDeploy(t)
	verifyMismatchedAndZeroStockDeploy(t)
	verifyPrimaryBackupAndSwap(t)
	verifyCutterTiers(t)
}

func verifyMismatchedAndZeroStockDeploy(t *testing.T) {
	t.Helper()
	const rifle = legacy + 3*patterns*perks
	kin := ammoIndex(toolCaliber(rifle))
	side := ammoIndex("sidearm")
	stock := qualified(Profile{})
	stock.Stash[rifle] = 1
	stock.Career.AmmoStock[kin] = 0
	stock.Career.AmmoStock[side] = 2
	// Mismatched DeployAmmo (sidearm only) on non-Sector kinetic rifle must not report matching ammo.
	if hasDeployAmmoFor(Input{Real: true, Gear: rifle, DeployAmmo: [4]uint8{1, 0, 0, 0}}, stock.Career, rifle) {
		t.Fatal("hasDeployAmmoFor matched wrong caliber")
	}
	// Real Sector deploy with zero matching stock starts dry (1 loaded mag, Reserve 0), never free reserve.
	p := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: rifle, DeployAmmo: [4]uint8{0, 0, 0, 0}}, stock)
	if p.Ammo[0].Loaded != tools[rifle].Clip || p.Ammo[0].Reserve != 0 || len(p.pilotM2.pack.Items) != 0 {
		t.Fatalf("expected dry Real Sector deploy with zero stock, got ammo=%+v pack=%+v", p.Ammo[0], p.pilotM2.pack.Items)
	}
	// Zero explicit DeployAmmo with owned stock must NOT deduct an ammo box (dry Sector deploy).
	stock.Career.AmmoStock[kin] = 3
	pDry := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: rifle, DeployAmmo: [4]uint8{0, 0, 0, 0}}, stock)
	if got := resolveDeployAmmo(Input{Real: true, SectorID: "outer_ridge", Gear: rifle}, stock.Career); got != ([4]uint8{}) {
		t.Fatalf("resolveDeployAmmo silently deducted boxes: %v", got)
	}
	if pDry.Ammo[0].Loaded != tools[rifle].Clip || pDry.Ammo[0].Reserve != 0 || len(pDry.pilotM2.pack.Items) != 0 {
		t.Fatalf("expected dry Real Sector deploy with explicit 0 DeployAmmo, got ammo=%+v pack=%+v", pDry.Ammo[0], pDry.pilotM2.pack.Items)
	}
	stock.Career.AmmoStock[kin] = 0
	pSide := deploy(Input{Real: true, SectorID: "outer_ridge", Gear: rifle, DeployAmmo: [4]uint8{1, 0, 0, 0}}, stock)
	if pSide.Ammo[0].Loaded != tools[rifle].Clip || pSide.Ammo[0].Reserve != 0 {
		t.Fatalf("expected dry Real Sector deploy on mismatched caliber, got ammo=%+v", pSide.Ammo[0])
	}
}

func verifyAmmoBoxesAndDeploy(t *testing.T) {
	t.Helper()
	const rifle = legacy + 3*patterns*perks
	stock := qualified(Profile{})
	stock.Stash[rifle] = 1
	cal := ammoIndex(toolCaliber(rifle))
	stock.Career.AmmoStock[cal] = 3
	var req [4]uint8
	req[cal] = 1
	p := deploy(Input{Real: true, Gear: rifle, DeployAmmo: req}, stock)
	clip := tools[rifle].Clip
	if p.Ammo[0].Loaded != clip || p.Ammo[0].Reserve != 0 || len(p.pilotM2.pack.Items) != 1 {
		t.Fatalf("expected 1 loaded mag + packed ammo box, got ammo=%+v pack=%+v", p.Ammo[0], p.pilotM2.pack.Items)
	}
	if got := resolveDeployAmmo(Input{Real: true, Gear: rifle}, stock.Career); got != ([4]uint8{}) {
		t.Fatalf("non-sector deploy with zero DeployAmmo silently deducted boxes: %v", got)
	}
	r := newContainerTestRaid("outer_ridge")
	p.Point = r.Starts[0]
	r.Players["p1"] = &p
	verifyHandgunInfinite(t, r, &p)
	verifyPackReloadAndDrain(t, &p, rifle, cal, clip)
}

func verifyHandgunInfinite(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	p.Slot, p.Gear = 0, p.Backup
	p.input = Input{Fire: true, Aim: Point{p.X + 10, p.Y}}
	r.fire(p)
	if p.Gear != handgunID || p.Fired != 1 || p.pilotM2.pack.Items[0].Qty != 1 {
		t.Fatalf("handgun should stay infinite: gear=%d fired=%d pack=%+v", p.Gear, p.Fired, p.pilotM2.pack.Items)
	}
}

func verifyPackReloadAndDrain(t *testing.T, p *Pilot, rifle, cal, clip int) {
	t.Helper()
	p.Slot, p.Gear = 1, rifle
	p.Ammo[0] = Magazine{Loaded: 0, Reserve: 0}
	p.input = Input{Reload: true, Aim: Point{p.X + 10, p.Y}}
	p.charge(tools[rifle])
	if p.Ammo[0].Wait == 0 {
		t.Fatal("expected reload to start from pack ammo box when reserve is 0")
	}
	for range tools[rifle].Reload + 5 {
		p.charge(tools[rifle])
	}
	if p.Ammo[0].Loaded != clip || p.Ammo[0].Reserve != 0 {
		t.Fatalf("expected full reload from pack ammo box, got %+v", p.Ammo[0])
	}
	def, _ := lootByID(ammoDefs[cal])
	rem := packAmmoRounds(p, def)
	if rem != def.Power-clip {
		t.Fatalf("expected %d leftover rounds in pack box, got %d (%+v)", def.Power-clip, rem, p.pilotM2.pack.Items)
	}
	if got := hookConsumePackAmmo(p, toolCaliber(rifle), 100); got != rem || len(p.pilotM2.pack.Items) != 0 {
		t.Fatalf("expected full drain %d with empty pack, got %d pack=%+v", rem, got, p.pilotM2.pack.Items)
	}
}

func packAmmoRounds(p *Pilot, def lootItemDef) int {
	rem := 0
	for _, it := range p.pilotM2.pack.Items {
		if it.DefID != def.ID {
			continue
		}
		top := it.Loaded
		if top == 0 {
			top = def.Power
		}
		rem += top + (it.Qty-1)*def.Power
	}
	return rem
}

func verifyPrimaryBackupAndSwap(t *testing.T) {
	t.Helper()
	r := newContainerTestRaid("outer_ridge")
	p := newRealTestPilot(r.Starts[0])
	r.Players["p1"] = p
	r.track(p, "pb1")
	const w1 = legacy
	const w2 = legacy + patterns*perks
	r.Caches = []Cache{
		{Point: p.Point, Gear: w1, ref: r.newCopy()},
		{Point: p.Point, Gear: w2, Remaining: &Magazine{Loaded: 3, Reserve: 2}, ref: r.newCopy()},
	}
	r.pickup(p)
	r.pickup(p)
	if len(p.Bag) != 1 || p.Bag[0] != w1 || len(p.pilotM2.pack.Items) != 1 {
		t.Fatalf("expected Primary+Backup enforcement storing 2nd weapon in pack, got bag=%v pack=%+v", p.Bag, p.pilotM2.pack.Items)
	}
	stored := p.pilotM2.pack.Items[0]
	if stored.ToolID != w2 || !stored.HasAmmo || stored.Loaded != 3 || stored.Reserve != 2 {
		t.Fatalf("stored weapon lost ammo/id: %+v", stored)
	}
	if !hookHandleLootAction(r, p, Input{LootAction: "equip_pack", PackSlot: 0}) {
		t.Fatal("equip_pack swap failed")
	}
	if len(p.Bag) != 1 || p.Bag[0] != w2 || p.Ammo[0].Loaded != 3 || p.pilotM2.pack.Items[0].ToolID != w1 {
		t.Fatalf("swap mismatch: bag=%v ammo=%+v pack=%+v", p.Bag, p.Ammo, p.pilotM2.pack.Items)
	}
}

func verifyCutterTiers(t *testing.T) {
	t.Helper()
	r := newContainerTestRaid("cinder_caldera")
	p := newRealTestPilot(Point{100, 900})
	r.Rows[900][105], r.Rows[900][108] = '#', vaultAlloy

	assertCutterBounce(t, r, p, 105, 900)
	assertCutterDigArea(t, r, p, 2, 105, 900, 4, true)
	r.Rows[900][108] = vaultAlloy
	assertCutterDigArea(t, r, p, 2, 108, 900, 2, false)
	if p.DigHint != vaultSealHint {
		t.Fatalf("Mk II digArea should set vault seal hint, got %q", p.DigHint)
	}
	assertCutterDigArea(t, r, p, 3, 108, 900, 3, true)
}

func assertCutterBounce(t *testing.T, r *Raid, p *Pilot, x, y int) {
	t.Helper()
	p.pilotM2.pack.CutterTier = 1
	r.digArea(p, Point{float64(x) + 0.5, float64(y) + 0.5}, 1, false, true)
	if r.Rows[y][x] != '#' || p.DigHint != deepBasaltHint {
		t.Fatalf("Mk I should bounce on H4 basalt: cell=%c hint=%q", r.Rows[y][x], p.DigHint)
	}
}

func assertCutterDigArea(t *testing.T, r *Raid, p *Pilot, tier, x, y, hits int, wantBreak bool) {
	t.Helper()
	p.pilotM2.pack.CutterTier = tier
	pw, vault := cutterPower(p)
	for range hits {
		r.digArea(p, Point{float64(x) + 0.5, float64(y) + 0.5}, pw, vault, false)
	}
	broken := r.Rows[y][x] == '.'
	if broken != wantBreak {
		t.Fatalf("Mk %d digArea at (%d,%d) after %d hits: broken=%v want=%v cell=%c", tier, x, y, hits, broken, wantBreak, r.Rows[y][x])
	}
}
