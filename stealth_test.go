package main

import (
	"math"
	"testing"
)

func stealthLab(biome string, compact bool) *Raid {
	r := auditLab(120, height)
	r.Compact = compact
	r.Biomes = []string{biome}
	floor := content.Caves.cavernLine() + 22
	for x := 0; x < r.W; x++ {
		r.Rows[floor][x] = '#'
	}
	return r
}

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestCaveDarknessSightReduction(t *testing.T) {
	caveY := float64(content.Caves.cavernLine() + 20)
	walker := spawnDrone(Point{30, caveY}, "walker")
	drifter := spawnDrone(Point{30, caveY}, "drifter")
	base := specFor("walker").SightRange

	alpine := stealthLab(biomeAlpine, false)
	vanguard := &Pilot{Point: Point{50, caveY}, Status: "live", HP: 100, Suit: vanguardSuit}
	scout := &Pilot{Point: Point{50, caveY}, Status: "live", HP: 100, Suit: 0}
	if got := alpine.sightReach(&walker, vanguard, base); !approxEqual(got, base*darkSightScale) {
		t.Fatalf("underground vanguard sight=%v want %v", got, base*darkSightScale)
	}
	if got := alpine.sightReach(&walker, scout, base); !approxEqual(got, base*scoutSightScale*darkSightScale) {
		t.Fatalf("underground scout sight=%v want %v", got, base*scoutSightScale*darkSightScale)
	}
	if got := alpine.sightReach(&drifter, vanguard, base); !approxEqual(got, base) {
		t.Fatalf("neutral drifter sight should ignore darkness: got %v want %v", got, base)
	}

	alpine.Players["v"] = vanguard
	vanguard.Point = Point{walker.X + base*0.7, caveY}
	if target, _ := alpine.acquire(&walker); target != nil {
		t.Fatalf("hostile acquired unlit underground pilot outside dark sight reach")
	}
	vanguard.Point = Point{walker.X + base*0.45, caveY}
	if target, _ := alpine.acquire(&walker); target != vanguard {
		t.Fatalf("hostile failed to acquire underground pilot inside dark sight reach")
	}

	surface := &Pilot{Point: Point{50, float64(roadY - 10)}, Status: "live", HP: 100, Suit: vanguardSuit}
	if got := alpine.sightReach(&walker, surface, base); !approxEqual(got, base) {
		t.Fatalf("surface alpine sight=%v want %v", got, base)
	}
	vault := stealthLab(biomeAlpine, true)
	if vault.inDarkZone(Point{50, caveY}) || !approxEqual(vault.sightReach(&walker, vanguard, base), base) {
		t.Fatalf("vault room should stay fully lit")
	}

	cavern := stealthLab(biomeCavern, false)
	cavernLow := &Pilot{Point: Point{50, float64(roadY - 10)}, Status: "live", HP: 100, Suit: vanguardSuit}
	cavernHigh := &Pilot{Point: Point{50, float64(roadY - 25)}, Status: "live", HP: 100, Suit: vanguardSuit}
	if got := cavern.sightReach(&walker, cavernLow, base); !approxEqual(got, base*darkSightScale) {
		t.Fatalf("cavern roadY-10 sight=%v want %v", got, base*darkSightScale)
	}
	if got := cavern.sightReach(&walker, cavernHigh, base); !approxEqual(got, base) {
		t.Fatalf("cavern roadY-25 sight=%v want %v", got, base)
	}
}

func assertLightBreaksStealth(t *testing.T, r *Raid, b *Drone, p *Pilot, base float64, label string) {
	t.Helper()
	if got := r.sightReach(b, p, base); !approxEqual(got, base) {
		t.Fatalf("%s failed to restore full sight: got %v want %v", label, got, base)
	}
}

func assertMuzzleFlashDecays(t *testing.T, r *Raid, b *Drone, p *Pilot, base float64, caveY float64) {
	t.Helper()
	p.input = Input{Fire: true, Aim: Point{70, caveY}}
	r.fire(p)
	if p.flashTicks != muzzleFlashTicks {
		t.Fatalf("weapon fire flashTicks=%d want %d", p.flashTicks, muzzleFlashTicks)
	}
	assertLightBreaksStealth(t, r, b, p, base, "weapon muzzle flash")

	p.input.Fire = false
	for range hz - 1 {
		r.stepPilot(p)
	}
	if p.flashTicks != 1 || !approxEqual(r.darknessSightScale(p), 1.0) {
		t.Fatalf("flashTicks should remain active through tick hz-1: ticks=%d", p.flashTicks)
	}
	r.stepPilot(p)
	if p.flashTicks != 0 || !approxEqual(r.darknessSightScale(p), darkSightScale) {
		t.Fatalf("flashTicks should decay to dark stealth after hz ticks: ticks=%d", p.flashTicks)
	}

	p.cooling = 0
	p.input = Input{Fire: true, Element: water, Aim: Point{70, caveY}}
	if !r.elementFire(p) || p.flashTicks != muzzleFlashTicks {
		t.Fatalf("element fire should trigger muzzle flash: ticks=%d", p.flashTicks)
	}
	p.flashTicks = 0
}

func TestLightSourcesBreakDarkStealth(t *testing.T) {
	caveY := float64(content.Caves.cavernLine() + 20)
	r := stealthLab(biomeAlpine, false)
	walker := spawnDrone(Point{20, caveY}, "walker")
	base := specFor("walker").SightRange
	p := &Pilot{Point: Point{45, caveY}, Status: "live", HP: 100, Suit: vanguardSuit, Gear: handgunID, Backup: handgunID}
	r.Players["1"] = p

	if got := r.darknessSightScale(p); !approxEqual(got, darkSightScale) {
		t.Fatalf("unlit pilot scale=%v want %v", got, darkSightScale)
	}

	p.Cores = 1
	if !r.pilotIlluminated(p) || !approxEqual(r.sightReach(&walker, p, base), base*1.5) {
		t.Fatalf("core carrier should be illuminated with 1.5x sight")
	}
	p.Cores = 0

	p.Burn = hz
	assertLightBreaksStealth(t, r, &walker, p, base, "burn")
	p.Burn = 0

	p.Heat = hz
	assertLightBreaksStealth(t, r, &walker, p, base, "heat")
	p.Heat = 0

	assertMuzzleFlashDecays(t, r, &walker, p, base, caveY)

	lightR := content.Caves.Lighting.TorchLight
	r.Torches = []Point{{p.X + lightR - 0.5, p.Y}}
	assertLightBreaksStealth(t, r, &walker, p, base, "nearby torch")
	r.Torches = []Point{{p.X + lightR + 1.0, p.Y}}
	if got := r.darknessSightScale(p); !approxEqual(got, darkSightScale) {
		t.Fatalf("distant torch should not illuminate pilot: scale=%v", got)
	}
}

func testExtinguishByShot(t *testing.T, caveY float64) {
	t.Helper()
	r := stealthLab(biomeAlpine, false)
	torch := Point{60, caveY}
	r.Torches = []Point{torch}
	shooter := &Pilot{Point: Point{45, caveY}, Status: "live", HP: 100, Suit: vanguardSuit, Gear: handgunID, Backup: handgunID}
	shooter.input = Input{Aim: Point{75, caveY}}
	bystander := &Pilot{Point: Point{torch.X, torch.Y - 4}, Status: "live", HP: 100, Suit: vanguardSuit}
	r.Players["s"], r.Players["b"] = shooter, bystander
	r.Drones = []Drone{spawnDrone(Point{66, caveY}, "walker")}
	hpBefore := r.Drones[0].HP
	if !approxEqual(r.darknessSightScale(bystander), 1.0) {
		t.Fatal("bystander at lit torch should be illuminated")
	}

	r.launch(shooter, tools[handgunID])
	for range 10 {
		r.advanceShots()
	}
	if len(r.Torches) != 0 {
		t.Fatalf("handgun shot failed to extinguish torch: remaining=%v", r.Torches)
	}
	if !approxEqual(r.darknessSightScale(bystander), darkSightScale) {
		t.Fatal("extinguishing torch should drop bystander into dark stealth")
	}
	if r.Drones[0].HP >= hpBefore {
		t.Fatal("handgun shot should pass through torch and still hit enemy behind it")
	}

	r.Torches = []Point{torch}
	shooter.Gear = 0
	r.pulse(shooter)
	if len(r.Torches) != 0 {
		t.Fatalf("pulse beam failed to extinguish torch: remaining=%v", r.Torches)
	}
}

func testExtinguishByBlastAndElements(t *testing.T, caveY float64) {
	t.Helper()
	r := stealthLab(biomeAlpine, false)
	bystander := &Pilot{Point: Point{60, caveY}, Status: "live", HP: 100, Suit: vanguardSuit}
	shooter := &Pilot{Point: Point{20, caveY}, Status: "live", HP: 100, Suit: vanguardSuit}
	r.Players["s"], r.Players["b"] = shooter, bystander

	gear := legacy + 3*perks
	rad := float64(tools[gear].Blast)
	nearTorch := Point{60 + rad + 0.5, caveY}
	farTorch := Point{60 + rad + 15.0, caveY}
	bystander.Point = Point{nearTorch.X, nearTorch.Y - 9}
	r.Torches = []Point{nearTorch, farTorch}
	if !approxEqual(r.darknessSightScale(bystander), 1.0) {
		t.Fatal("bystander near blast torch should be illuminated before detonate")
	}
	r.detonate(&Shot{Point: Point{60, caveY}, Gear: gear, owner: shooter})
	if len(r.Torches) != 1 || r.Torches[0] != farTorch {
		t.Fatalf("detonate should extinguish near torch only: remaining=%v", r.Torches)
	}
	if !approxEqual(r.darknessSightScale(bystander), darkSightScale) {
		t.Fatal("detonate extinguishing near torch should drop bystander into dark stealth")
	}

	bystander.Point = Point{60, caveY - 8}
	r.Torches = []Point{{60, caveY}}
	if !approxEqual(r.darknessSightScale(bystander), 1.0) {
		t.Fatal("bystander should be illuminated before water splash")
	}
	r.hitElement(tile(Point{61, caveY}), water, 1)
	r.react()
	if len(r.Torches) != 0 || !approxEqual(r.darknessSightScale(bystander), darkSightScale) {
		t.Fatalf("water splash failed to extinguish torch and restore dark stealth: torches=%v", r.Torches)
	}

	r.Torches = []Point{{60, caveY}}
	r.hitElement(tile(Point{61, caveY}), flame, 1)
	r.react()
	if len(r.Torches) != 1 {
		t.Fatal("flame impact should not extinguish torch")
	}
	r.hitElement(tile(Point{61, caveY}), gust, 1)
	r.react()
	if len(r.Torches) != 0 || !approxEqual(r.darknessSightScale(bystander), darkSightScale) {
		t.Fatalf("gust failed to extinguish torch and restore dark stealth: torches=%v", r.Torches)
	}
}

func TestExtinguishTorchesByShotBlastAndElements(t *testing.T) {
	caveY := float64(content.Caves.cavernLine() + 20)
	testExtinguishByShot(t, caveY)
	testExtinguishByBlastAndElements(t, caveY)
}

func TestPilotHiddenFlagTracksDarknessAndLight(t *testing.T) {
	r := sizedRaid(19, false, true, 4)
	r.Drones = nil
	r.Torches = nil
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{spawnX + 10, float64(content.Caves.cavernLine() + 18)}
	r.clearBox(int(p.X)-4, int(p.X)+4, int(p.Y)-4, int(p.Y)+4)
	r.Players["p"] = &p
	r.stepPilot(&p)
	if !p.Hidden || !r.snapshot("p").Players["p"].Hidden {
		t.Fatal("expected unlit cave pilot to report Hidden=true")
	}
	r.Torches = []Point{{p.X + 3, p.Y}}
	r.stepPilot(&p)
	if p.Hidden {
		t.Fatal("expected torchlit pilot to clear Hidden")
	}
}
