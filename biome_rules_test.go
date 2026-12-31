// Verify per-biome systemic gameplay rules across all five biomes.
package main

import (
	"math"
	"slices"
	"testing"
)

func biomeLab(biomes ...string) *Raid {
	r := lab()
	r.Biomes = biomes
	r.anchors[cell{15, 65}] = true
	return r
}

func toolIDByKind(t *testing.T, kind string) int {
	t.Helper()
	for id := legacy; id < inventorySize; id++ {
		if tools[id].Kind == kind && tools[id].Pattern == 0 {
			return id
		}
	}
	t.Fatalf("missing tool kind %s", kind)
	return 0
}

func TestCanyonCrosswindAndFireSpread(t *testing.T) {
	w := World{Biomes: []string{biomeCanyon, biomeCanyon, biomeAlpine}}
	d0, d1, d2 := w.canyonWindDir(100), w.canyonWindDir(float64(district+100)), w.canyonWindDir(float64(2*district+100))
	if d0 != 1 || d1 != -1 || d2 != 0 {
		t.Fatalf("unexpected canyon wind dirs: %v %v %v", d0, d1, d2)
	}

	arrowID := toolIDByKind(t, "arrow")
	laserID := toolIDByKind(t, "laser")
	for _, tc := range []struct {
		name  string
		biome string
		shot  Shot
		drift float64
	}{
		{"canyon arrow", biomeCanyon, Shot{Point: Point{20, 30}, Gear: arrowID, VX: 1.0}, canyonShotDrift},
		{"alpine arrow", biomeAlpine, Shot{Point: Point{20, 30}, Gear: arrowID, VX: 1.0}, 0},
		{"canyon laser", biomeCanyon, Shot{Point: Point{20, 30}, Gear: laserID, VX: 1.0}, 0},
		{"canyon mini", biomeCanyon, Shot{Point: Point{20, 30}, Gear: arrowID, Mini: true, VX: 1.0}, 0},
		{"canyon element", biomeCanyon, Shot{Point: Point{20, 30}, Element: water, VX: 1.0}, canyonShotDrift},
		{"alpine element", biomeAlpine, Shot{Point: Point{20, 30}, Element: water, VX: 1.0}, 0},
	} {
		r := biomeLab(tc.biome)
		s := tc.shot
		r.advance(&s)
		if math.Abs(s.VX-(1.0+tc.drift)) > 1e-9 {
			t.Fatalf("%s: got VX=%v, want %v", tc.name, s.VX, 1.0+tc.drift)
		}
	}

	canyon := biomeLab(biomeCanyon)
	pt := cell{30, 59}
	canyon.change(pt, flame, hz)
	for i := 1; i <= 16; i++ {
		canyon.fuel[pt.offset(i, 0)] = true
	}
	canyon.hitElement(pt, gust, 1)
	canyon.react()
	if canyon.substance(pt.offset(12, 0)) != flame || canyon.substance(pt.offset(13, 0)) != 0 {
		t.Fatalf("canyon fire reach mismatch: c12=%d c13=%d",
			canyon.substance(pt.offset(12, 0)), canyon.substance(pt.offset(13, 0)))
	}
}

func TestCavernEchoesExpandAlertRadius(t *testing.T) {
	cav := biomeLab(biomeCavern)
	alp := biomeLab(biomeAlpine)
	if cav.biomeEchoScale(Point{40, 40}) != cavernEchoScale || alp.biomeEchoScale(Point{40, 40}) != 1.0 {
		t.Fatalf("echo scale mismatch: cav=%v alp=%v",
			cav.biomeEchoScale(Point{40, 40}), alp.biomeEchoScale(Point{40, 40}))
	}

	origin := Point{10, 40}
	threat := Point{12, 40}
	for _, r := range []*Raid{cav, alp} {
		r.Drones = []Drone{
			spawnDrone(Point{36, 40}, "scout"),
			spawnDrone(Point{41, 40}, "scout"),
		}
		r.alertNearby(origin, threat, 20)
	}
	if cav.Drones[0].memory == 0 || cav.Drones[0].lastSeen != threat || cav.Drones[1].memory != 0 {
		t.Fatalf("cavern alertNearby unexpected: near=%d far=%d", cav.Drones[0].memory, cav.Drones[1].memory)
	}
	if alp.Drones[0].memory != 0 {
		t.Fatalf("alpine alertNearby reached too far: memory=%d", alp.Drones[0].memory)
	}

	for _, r := range []*Raid{cav, alp} {
		r.Drones = []Drone{spawnDrone(Point{70, 40}, "scout")}
		r.blasts = []Blast{{Point: Point{10, 40}, Radius: 4, Age: 1}}
		r.reactToBlasts()
	}
	if cav.Drones[0].memory == 0 || alp.Drones[0].memory != 0 {
		t.Fatalf("blast echo mismatch: cav=%d alp=%d", cav.Drones[0].memory, alp.Drones[0].memory)
	}
}

func TestVolcanicThermalLiftAndCraterHeat(t *testing.T) {
	vol := biomeLab(biomeVolcanic)
	alp := biomeLab(biomeAlpine)
	pt := cell{35, 59}
	for _, r := range []*Raid{vol, alp} {
		p := deploy(Input{}, Profile{})
		p.Point = pt.center()
		r.Players["1"] = &p
		r.Drones = []Drone{spawnDrone(pt.center(), "scout")}
		r.change(pt, steam, hz)
		r.hitElement(pt, gust, 1)
		r.react()
	}
	scoutMass := specFor("scout").Mass
	if vol.Players["1"].vy != volcanicPilotLift || alp.Players["1"].vy != -2.7 {
		t.Fatalf("pilot lift mismatch: vol=%v alp=%v", vol.Players["1"].vy, alp.Players["1"].vy)
	}
	if math.Abs(vol.Drones[0].VY-volcanicEnemyLift/scoutMass) > 1e-9 ||
		math.Abs(alp.Drones[0].VY-(-2.4/scoutMass)) > 1e-9 {
		t.Fatalf("enemy lift mismatch: vol=%v alp=%v", vol.Drones[0].VY, alp.Drones[0].VY)
	}

	volSmall := biomeLab(biomeVolcanic)
	volSmall.crater(Point{40, 60}, 4)
	if countFlames(volSmall) != 0 {
		t.Fatalf("radius 4 crater should not ignite in volcanic, got %d", countFlames(volSmall))
	}

	volBig := biomeLab(biomeVolcanic)
	volBig.crater(Point{40, 60}, 5)
	if n := countFlames(volBig); n < 1 || n > 2 {
		t.Fatalf("expected 1..2 volcanic crater flames, got %d", n)
	}

	alpBig := biomeLab(biomeAlpine)
	alpBig.crater(Point{40, 60}, 5)
	if countFlames(alpBig) != 0 {
		t.Fatalf("alpine crater should not ignite, got %d", countFlames(alpBig))
	}
}

func countFlames(r *Raid) int {
	n := 0
	for _, ph := range r.volume {
		if ph.kind == flame {
			n++
		}
	}
	return n
}

func TestAlpineAvalancheAndRuinsFracture(t *testing.T) {
	checkAlpineAvalanche(t)
	checkRuinsFracture(t)
}

func checkAlpineAvalanche(t *testing.T) {
	t.Helper()
	alp := biomeLab(biomeAlpine)
	can := biomeLab(biomeCanyon)
	if alp.biomeWakeRadius(Point{40, 60}, 4) != alpineWakeRadius ||
		alp.biomeWakeRadius(Point{40, 60}, 3) != 1 ||
		can.biomeWakeRadius(Point{40, 60}, 4) != 1 {
		t.Fatal("unexpected biomeWakeRadius values")
	}
	// At (40,60) with radius 4, rock at (43,60) is carved while (44,60) stays solid.
	// Snow at (46,59) is dx=+3 from (43,60), within alpine wake radius 3 but outside 1.
	for _, r := range []*Raid{alp, can} {
		r.Rows[59][46] = 's'
		r.crater(Point{40, 60}, 4)
	}
	if !slices.Contains(alp.settling, cell{46, 59}) || slices.Contains(can.settling, cell{46, 59}) {
		t.Fatalf("alpine blast wake mismatch: alp=%v can=%v", alp.settling, can.settling)
	}

	alpTremor := biomeLab(biomeAlpine)
	canTremor := biomeLab(biomeCanyon)
	for _, r := range []*Raid{alpTremor, canTremor} {
		r.Rows[59][40] = 's'
		r.Rows[60][40] = '.'
		r.Rows[59][41] = 's'
		r.disturb(Point{40, 59})
	}
	if !slices.Contains(alpTremor.settling, cell{41, 59}) || slices.Contains(canTremor.settling, cell{41, 59}) {
		t.Fatalf("alpine tremor wake mismatch: alp=%v can=%v", alpTremor.settling, canTremor.settling)
	}
}

func checkRuinsFracture(t *testing.T) {
	t.Helper()
	ruins := biomeLab(biomeRuins)
	other := biomeLab(biomeAlpine)
	if ruins.biomeFractureRadius(Point{40, 40}, 3) != 5 ||
		ruins.biomeFractureRadius(Point{40, 40}, 2) != 2 ||
		other.biomeFractureRadius(Point{40, 40}, 3) != 3 {
		t.Fatal("unexpected biomeFractureRadius values")
	}
	for _, r := range []*Raid{ruins, other} {
		r.Rows[40][45] = '#'
		r.fracture(Point{40, 40}, 3)
	}
	if ruins.solid(45, 40) || !other.solid(45, 40) {
		t.Fatalf("ruins fracture mismatch: ruinsSolid=%v alpineSolid=%v", ruins.solid(45, 40), other.solid(45, 40))
	}
}
