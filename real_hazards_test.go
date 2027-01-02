package main

import (
	"slices"
	"testing"
)

func verifyRealEmitters(t *testing.T, w World, label string) {
	t.Helper()
	if len(w.emitters) == 0 {
		t.Fatalf("%s: expected real emitters, got 0", label)
	}
	for i, e := range w.emitters {
		if e.X < 4 || e.X >= float64(w.W-4) || e.Y < 4 || e.Y >= float64(w.H-4) {
			t.Fatalf("%s: emitter %d out of bounds: %+v", label, i, e)
		}
		if w.solid(e.X, e.Y) {
			t.Fatalf("%s: emitter %d inside solid terrain: %+v", label, i, e)
		}
		if !w.solid(e.X, e.Y+1) {
			t.Fatalf("%s: emitter %d floating above floor: %+v", label, i, e)
		}
		if w.wet(e.Point) {
			t.Fatalf("%s: emitter %d submerged in fluid: %+v", label, i, e)
		}
		if w.quietRoad(e.Point) {
			t.Fatalf("%s: emitter %d placed on quietRoad: %+v", label, i, e)
		}
		for j := i + 1; j < len(w.emitters); j++ {
			if e.distance(w.emitters[j].Point) < 3 {
				t.Fatalf("%s: duplicate emitters too close: %+v and %+v", label, e, w.emitters[j])
			}
		}
	}
}

func checkRealVaultHazards(t *testing.T) {
	t.Helper()
	for _, tier := range []int{foothills, depths} {
		a := buildRegion(17, roomKey{true, true, tier, "", 0}, defaultDistricts)
		b := buildRegion(17, roomKey{true, true, tier, "", 0}, defaultDistricts)
		verifyRealEmitters(t, a, "real vault")
		if !slices.Equal(a.emitters, b.emitters) {
			t.Fatalf("real vault tier %d emitters not deterministic", tier)
		}
		want := []emitter{
			{Point: Point{140.5, 94.5}, Kind: water},
			{Point: Point{162.5, 94.5}, Kind: frost},
			{Point: Point{198.5, 94.5}, Kind: flame},
			{Point: Point{220.5, 94.5}, Kind: gust},
		}
		if !slices.Equal(a.emitters, want) {
			t.Fatalf("real vault tier %d emitters = %+v, want %+v", tier, a.emitters, want)
		}
		for col := 193; col <= 203; col++ {
			if !a.fuel[cell{col, 94}] {
				t.Fatalf("real vault missing fuel strip at col=%d y=94", col)
			}
		}
	}
}

func countDeepEmitters(w World) (frostN, waterN, gustN int) {
	for _, e := range w.emitters {
		if e.Y <= float64(roadY+65) {
			continue
		}
		switch e.Kind {
		case frost:
			frostN++
		case water:
			waterN++
		case gust:
			gustN++
		}
	}
	return frostN, waterN, gustN
}

func checkRealFrontierHazards(t *testing.T) {
	t.Helper()
	for _, tier := range []int{foothills, mines, depths} {
		a := buildRegion(23, roomKey{true, false, tier, "", 0}, defaultDistricts)
		b := buildRegion(23, roomKey{true, false, tier, "", 0}, defaultDistricts)
		verifyRealEmitters(t, a, "real frontier")
		if !slices.Equal(a.emitters, b.emitters) {
			t.Fatalf("tier %d emitters not deterministic", tier)
		}
		frostN, waterN, gustN := countDeepEmitters(a)
		if tier == foothills && (frostN+waterN+gustN) != 0 {
			t.Fatalf("foothills should not place gallery emitters, got %d/%d/%d", frostN, waterN, gustN)
		}
		if tier == mines && frostN == 0 {
			t.Fatalf("mines missing deep water-pool frost emitters")
		}
		if tier == depths && (frostN == 0 || waterN == 0 || gustN == 0) {
			t.Fatalf("depths missing gallery emitters: frost=%d water=%d gust=%d", frostN, waterN, gustN)
		}
		hasFuel := false
		for _, e := range a.emitters {
			if e.Kind == flame && a.fuel[cell{int(e.X), int(e.Y)}] {
				hasFuel = true
			}
		}
		if !hasFuel {
			t.Fatalf("tier %d missing fuel strip beneath flame emitter", tier)
		}
	}
}

func checkPlaceHazardGuards(t *testing.T) {
	t.Helper()
	w := buildRegion(5, roomKey{true, false, foothills, "", 0}, defaultDistricts)
	before := len(w.emitters)
	w.placeHazard(2, 100, water)
	w.placeHazard(w.W-3, 100, water)
	w.placeHazard(327, roadY, water)
	w.placeHazard(spawnX+10, roadY-2, water)
	if len(w.emitters) != before {
		t.Fatalf("placeHazard accepted guarded position: before=%d after=%d", before, len(w.emitters))
	}
	first := w.emitters[0]
	w.placeHazard(int(first.X)+1, int(first.Y), gust)
	if len(w.emitters) != before {
		t.Fatalf("placeHazard accepted duplicate within 3 tiles")
	}
}

func TestRealHazardsPlacement(t *testing.T) {
	checkRealVaultHazards(t)
	checkRealFrontierHazards(t)
	checkPlaceHazardGuards(t)
}

func fireAndStepShot(r *Raid, p *Pilot, gear int, aim Point) {
	p.Gear = gear
	p.cooling = 0
	if gear != handgunID {
		p.Bag = []int{gear}
		p.Ammo = []Magazine{{Loaded: tools[gear].Clip, Reserve: tools[gear].Clip}}
		p.Slot = 1
	}
	p.input = Input{Real: true, Fire: true, Aim: aim}
	r.fire(p)
	for range 12 {
		r.advanceShots()
		r.react()
	}
}

func TestRealHazardDirectShotTriggers(t *testing.T) {
	nilRaid := rig()
	if nilRaid.emitterAt(Point{30.5, 58.5}) {
		t.Fatal("emitterAt returned true when matterField is nil")
	}
	gears := []struct {
		name string
		id   int
	}{
		{"handgun", handgunID},
		{"pistol", legacy},
		{"laser", legacy + 2*patterns*perks},
		{"arrow", legacy + 3*patterns*perks},
	}
	for _, tc := range gears {
		r := lab()
		r.Real = true
		r.placeHazard(40, 58, water)
		if len(r.emitters) != 1 {
			t.Fatalf("%s: failed to place hazard", tc.name)
		}
		target := r.emitters[0].Point
		if !r.emitterAt(Point{target.X - 1.5, target.Y}) || r.emitterAt(Point{target.X - 2.0, target.Y}) {
			t.Fatalf("%s: emitterAt radius check failed", tc.name)
		}
		p := deploy(Input{Real: true}, Profile{})
		p.Point = Point{20, 58.5}
		r.Players["p"] = &p
		aim := target
		if tc.name == "arrow" {
			aim.Y -= 2.2
		}
		fireAndStepShot(r, &p, tc.id, aim)
		if r.emitters[0].Wait == 0 {
			t.Fatalf("%s: shot did not trigger Real emitter", tc.name)
		}
		if r.emitterAt(target) {
			t.Fatalf("%s: emitterAt returned true while emitter on cooldown", tc.name)
		}
		if len(r.volume) == 0 {
			t.Fatalf("%s: triggered water emitter produced no fluid", tc.name)
		}
	}
}

type hazardSpec struct{ x, y, kind int }

func simulateHandgunFight(kind string, hazards []hazardSpec) (ticks, shots int, killed bool) {
	r := lab()
	r.Real = true
	for x := 5; x < r.W-5; x++ {
		r.Rows[60][x] = '#'
	}
	for _, h := range hazards {
		if h.y < 58 {
			r.beam(h.x-1, h.x+1, h.y+1)
		}
		r.placeHazard(h.x, h.y, h.kind)
	}
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{24, 58.5}
	p.Grounded = true
	r.Players["p"] = &p
	r.Drones = []Drone{spawnDrone(Point{50, 58}, kind)}
	for tick := 1; tick <= 240 && len(r.Drones) > 0; tick++ {
		aim := r.Drones[0].Point
		for _, e := range r.emitters {
			if e.Wait == 0 {
				aim = e.Point
				break
			}
		}
		p.input = Input{Real: true, Fire: true, Aim: aim}
		r.fire(&p)
		r.advanceShots()
		r.react()
		ticks = tick
	}
	return ticks, p.Fired, len(r.Drones) == 0
}

func TestRealHazardCombatAdvantage(t *testing.T) {
	rawTicks, rawShots, rawKilled := simulateHandgunFight("colossus", nil)
	if !rawKilled {
		t.Fatalf("raw handgun failed to defeat colossus within cap")
	}
	combo := []hazardSpec{{44, 59, flame}, {48, 59, gust}}
	hazTicks, hazShots, hazKilled := simulateHandgunFight("colossus", combo)
	if !hazKilled {
		t.Fatalf("handgun + fire/gust canisters failed to defeat colossus")
	}
	if hazTicks >= rawTicks || hazShots >= rawShots {
		t.Fatalf("expected fire+gust canisters to beat raw handgun: haz=(%d ticks, %d shots) raw=(%d ticks, %d shots)",
			hazTicks, hazShots, rawTicks, rawShots)
	}
	t.Logf("colossus: raw=(%d ticks, %d shots) fire+gust=(%d ticks, %d shots)", rawTicks, rawShots, hazTicks, hazShots)

	rawTTicks, rawTShots, rawTKilled := simulateHandgunFight("turret", nil)
	if !rawTKilled {
		t.Fatalf("raw handgun failed to defeat turret within cap")
	}
	wf := []hazardSpec{{45, 59, water}, {46, 55, frost}}
	wfTicks, wfShots, wfKilled := simulateHandgunFight("turret", wf)
	if !wfKilled {
		t.Fatalf("handgun + water/frost canisters failed to defeat turret")
	}
	if wfTicks >= rawTTicks || wfShots >= rawTShots {
		t.Fatalf("expected water+frost canisters to beat raw handgun vs turret: wf=(%d ticks, %d shots) raw=(%d ticks, %d shots)",
			wfTicks, wfShots, rawTTicks, rawTShots)
	}
	t.Logf("turret: raw=(%d ticks, %d shots) water+frost=(%d ticks, %d shots)", rawTTicks, rawTShots, wfTicks, wfShots)
}
