// Verify stratified rock hardness, vault alloy seals, blast/beam caps, and fracture anchoring.
package main

import (
	"bytes"
	"testing"
)

func tallRig(real bool) *Raid {
	w := World{W: 120, H: 1000, Real: real, anchors: make(map[cell]bool), Rows: make([][]byte, 1000), Starts: []Point{{60, 195}}}
	for y := range w.H {
		w.Rows[y] = bytes.Repeat([]byte("."), w.W)
	}
	return &Raid{World: w, Players: make(map[string]*Pilot), Hz: hz, Ticks: 1000}
}

func standardBlastGear() int {
	for i, t := range tools {
		if t.Blast >= 4 && i != landlordID && i != lastAvalancheID {
			return i
		}
	}
	return 0
}

func beamGearByBase(base int) int {
	for i, t := range tools {
		if t.Clip == 0 && t.Base == base {
			return i
		}
	}
	return 0
}

func fillRect(r *Raid, x0, y0, x1, y1 int, m byte) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			r.Rows[y][x] = m
		}
	}
}

func TestRockHardnessTiersAndDay1CheeseBlocked(t *testing.T) {
	r := tallRig(true)
	fillRect(r, 40, 200, 46, 206, '#')
	fillRect(r, 40, 400, 46, 406, '#')
	r.Rows[400][50] = 'b'
	fillRect(r, 40, 700, 46, 706, '#')
	fillRect(r, 40, 950, 46, 956, '#')
	fillRect(r, 70, 200, 76, 206, vaultAlloy)

	cases := []struct {
		x, y, want int
	}{
		{42, 200, 1}, {42, 400, 2}, {50, 400, 3}, {42, 700, 3},
		{42, 950, 4}, {72, 200, 4}, {10, 950, 1}, {-1, 950, 1},
	}
	for _, tc := range cases {
		if got := r.cellHardness(tc.x, tc.y); got != tc.want {
			t.Fatalf("cellHardness(%d,%d) = %d, want %d", tc.x, tc.y, got, tc.want)
		}
	}
	fast, compact := tallRig(false), tallRig(true)
	compact.Compact = true
	fast.Rows[950][40], fast.Rows[200][70] = '#', vaultAlloy
	compact.Rows[950][40], compact.Rows[200][70] = '#', vaultAlloy
	if fast.cellHardness(40, 950) != 1 || fast.cellHardness(70, 200) != 1 ||
		compact.cellHardness(40, 950) != 1 || compact.cellHardness(70, 200) != 1 {
		t.Fatal("fast/compact mode must keep hardness 1")
	}
	testDigStrata1to3(t, r)
	testDigBouncesOnH4AndVault(t, r)
}

func testDigStrata1to3(t *testing.T, r *Raid) {
	t.Helper()
	p := &Pilot{Status: "live", HP: 100}
	r.Players["miner"] = p
	p.Point, p.input.Aim = Point{42.5, 196}, Point{42.5, 200.5}
	r.excavate(p)
	if r.Rows[200][42] != '.' {
		t.Fatal("Mk I dig did not clear H1 in 1 pulse")
	}
	p.Point, p.input.Aim = Point{42.5, 396}, Point{42.5, 400.5}
	r.excavate(p)
	if r.Rows[400][42] == '.' {
		t.Fatal("Mk I dig cleared H2 in 1 pulse")
	}
	r.excavate(p)
	if r.Rows[400][42] != '.' {
		t.Fatal("Mk I dig did not clear H2 in 2 pulses")
	}
	near, far, approach := spawnDrone(Point{60, 700}, "scout"), spawnDrone(Point{80, 700}, "scout"), spawnDrone(Point{50, 700}, "scout")
	approach.zone = "approach"
	r.Drones = []Drone{near, far, approach}
	p.DigHint = ""
	p.Point, p.input.Aim = Point{42.5, 696}, Point{42.5, 700.5}
	for i := 1; i <= 3; i++ {
		r.excavate(p)
		if r.Rows[700][42] == '.' {
			t.Fatalf("Mk I dig cleared H3 early on pulse %d", i)
		}
	}
	if p.DigHint == "" || p.digHintTicks <= 0 {
		t.Fatal("expected DigHint when digging H3 with Mk I")
	}
	if r.Drones[0].memory <= 0 || r.Drones[1].memory != 0 || r.Drones[2].memory != 0 {
		t.Fatalf("unexpected H3 dig alerts: near=%d far=%d approach=%d", r.Drones[0].memory, r.Drones[1].memory, r.Drones[2].memory)
	}
	r.excavate(p)
	if r.Rows[700][42] != '.' {
		t.Fatal("Mk I dig did not clear H3 in 4 pulses")
	}
}

func testDigBouncesOnH4AndVault(t *testing.T, r *Raid) {
	t.Helper()
	p := r.Players["miner"]
	for _, tc := range []struct {
		name      string
		px, py    float64
		cx, cy    int
		wantSolid byte
	}{
		{"H4 basalt", 42.5, 946, 42, 950, '#'},
		{"vaultAlloy", 72.5, 196, 72, 200, vaultAlloy},
	} {
		p.DigHint, p.digHintTicks = "", 0
		p.Point, p.input.Aim = Point{tc.px, tc.py}, Point{float64(tc.cx) + .5, float64(tc.cy) + .5}
		for range 20 {
			r.excavate(p)
		}
		if r.Rows[tc.cy][tc.cx] != tc.wantSolid || p.DigHint == "" || p.digHintTicks <= 0 {
			t.Fatalf("%s broke or missed hint: cell=%q hint=%q ticks=%d", tc.name, r.Rows[tc.cy][tc.cx], p.DigHint, p.digHintTicks)
		}
	}
}

func TestBlastsAndDrillBeamsRespectHardness(t *testing.T) {
	testStandardAndBreachBlasts(t)
	testDrillBeamCaps(t)
	testFractureProtectsHardRock(t)
	testFastModeUnchanged(t)
}

func testStandardAndBreachBlasts(t *testing.T) {
	t.Helper()
	r := tallRig(true)
	std := standardBlastGear()
	p := &Pilot{Status: "live", HP: 100, Point: Point{20, 195}}
	r.Players["p"] = p
	r.Rows[200][40], r.Rows[400][40], r.Rows[700][40] = '#', '#', '#'
	r.Rows[701][40], r.anchors[cell{40, 701}] = '#', true
	r.Rows[950][40], r.Rows[200][70] = '#', vaultAlloy

	r.detonate(&Shot{Point: Point{40.5, 200.5}, Gear: std, owner: p})
	r.detonate(&Shot{Point: Point{40.5, 400.5}, Gear: std, owner: p})
	if r.Rows[200][40] != '.' || r.Rows[400][40] != '.' {
		t.Fatal("standard blast must break H1 and H2 in 1 hit")
	}
	r.detonate(&Shot{Point: Point{40.5, 700.5}, Gear: std, owner: p})
	if r.Rows[700][40] == '.' {
		t.Fatal("standard blast must chip H3 instead of breaking in 1 hit")
	}
	r.detonate(&Shot{Point: Point{40.5, 700.5}, Gear: std, owner: p})
	if r.Rows[700][40] != '.' {
		t.Fatal("standard blast must break H3 on 2nd hit")
	}
	for range 5 {
		r.detonate(&Shot{Point: Point{40.5, 950.5}, Gear: std, owner: p})
		r.detonate(&Shot{Point: Point{70.5, 200.5}, Gear: std, owner: p})
	}
	if r.Rows[950][40] != '#' || r.Rows[200][70] != vaultAlloy {
		t.Fatalf("standard blast broke H4/vaultAlloy: basalt=%q vault=%q", r.Rows[950][40], r.Rows[200][70])
	}
	for i, gear := range []int{landlordID, lastAvalancheID} {
		x := 70 + i*10
		r.Rows[200][x], r.Rows[950][x] = vaultAlloy, '#'
		r.detonate(&Shot{Point: Point{float64(x) + .5, 200.5}, Gear: gear, owner: p})
		r.detonate(&Shot{Point: Point{float64(x) + .5, 950.5}, Gear: gear, owner: p})
		if r.Rows[200][x] != '.' || r.Rows[950][x] != '.' {
			t.Fatalf("legendary gear %d failed to breach vaultAlloy/H4", gear)
		}
	}
	r.Rows[200][95] = vaultAlloy
	p.Point, p.input.Aim = Point{95.5, 196}, Point{95.5, 200.5}
	if !r.throwCharge(p) {
		t.Fatal("failed to stick remote charge to vault seal")
	}
	r.detonateCharge(p, 0)
	if r.Rows[200][95] != '.' {
		t.Fatal("remote charge failed to breach vaultAlloy")
	}
}

func testDrillBeamCaps(t *testing.T) {
	t.Helper()
	r := tallRig(true)
	p := &Pilot{Status: "live", HP: 100, Gear: beamGearByBase(0)}
	r.Players["p"] = p
	r.Rows[950][40], r.Rows[200][70] = '#', vaultAlloy
	for _, tc := range []struct {
		cx, cy int
		want   byte
	}{{40, 950, '#'}, {70, 200, vaultAlloy}} {
		p.DigHint = ""
		p.Point, p.input.Aim = Point{float64(tc.cx) + .5, float64(tc.cy) - 5}, Point{float64(tc.cx) + .5, float64(tc.cy) + .5}
		for range 20 {
			r.pulse(p)
		}
		if r.Rows[tc.cy][tc.cx] != tc.want || p.DigHint == "" {
			t.Fatalf("Pulse beam broke (%d,%d) or missed hint: cell=%q hint=%q", tc.cx, tc.cy, r.Rows[tc.cy][tc.cx], p.DigHint)
		}
	}
	p.Gear = beamGearByBase(3)
	r.Rows[400][40], r.Rows[700][40] = '#', '#'
	r.Rows[701][40], r.anchors[cell{40, 701}] = '#', true
	p.Point, p.input.Aim = Point{40.5, 395}, Point{40.5, 400.5}
	r.pulse(p)
	if r.Rows[400][40] != '.' {
		t.Fatal("Nova must break H2 in 1 pulse")
	}
	p.Point, p.input.Aim = Point{40.5, 695}, Point{40.5, 700.5}
	r.pulse(p)
	if r.Rows[700][40] == '.' {
		t.Fatal("Nova must chip H3 before breaking")
	}
	r.pulse(p)
	if r.Rows[700][40] != '.' {
		t.Fatal("Nova must break H3 in 2 pulses")
	}
	for _, tc := range []struct {
		cx, cy int
		want   byte
	}{{40, 950, '#'}, {70, 200, vaultAlloy}} {
		p.DigHint = ""
		p.Point, p.input.Aim = Point{float64(tc.cx) + .5, float64(tc.cy) - 5}, Point{float64(tc.cx) + .5, float64(tc.cy) + .5}
		r.pulse(p)
		if r.Rows[tc.cy][tc.cx] != tc.want || p.DigHint == "" {
			t.Fatalf("Nova broke (%d,%d) or missed hint: cell=%q hint=%q", tc.cx, tc.cy, r.Rows[tc.cy][tc.cx], p.DigHint)
		}
	}
}

func testFractureProtectsHardRock(t *testing.T) {
	t.Helper()
	r := tallRig(true)
	r.Rows[950][40], r.Rows[950][41] = '#', '#'
	r.Rows[200][40], r.Rows[200][41] = vaultAlloy, vaultAlloy
	r.Rows[879][45], r.Rows[880][45] = '#', '#'
	if cells := r.island(cell{40, 950}, make(map[cell]int)); len(cells) != 0 {
		t.Fatal("island detached H4 basalt")
	}
	if cells := r.island(cell{45, 879}, make(map[cell]int)); len(cells) != 0 {
		t.Fatal("island detached H3 resting on H4 basalt")
	}
	r.releaseBy([]cell{{40, 950}, {40, 200}}, nil)
	if r.Rows[950][40] != '#' || r.Rows[200][40] != vaultAlloy {
		t.Fatal("releaseBy removed H4 basalt or vaultAlloy")
	}
}

func testFastModeUnchanged(t *testing.T) {
	t.Helper()
	r := tallRig(false)
	std := standardBlastGear()
	r.Rows[950][40], r.Rows[200][70] = '#', vaultAlloy
	r.detonate(&Shot{Point: Point{40.5, 950.5}, Gear: std})
	r.detonate(&Shot{Point: Point{70.5, 200.5}, Gear: std})
	if r.Rows[950][40] != '.' || r.Rows[200][70] != '.' {
		t.Fatal("fast mode blasts must still break all cells freely")
	}
}

func TestSnapshotMapsVaultAlloyToSolidRow(t *testing.T) {
	r := tallRig(true)
	r.Rows[200][50] = vaultAlloy
	p := &Pilot{Status: "live", HP: 100, Point: Point{50.5, 200.5}}
	r.Players["p"] = p
	f := r.snapshot("p")
	if x, y := int(50-f.Origin.X), int(200-f.Origin.Y); f.Rows[y][x] != vaultAlloy {
		t.Fatalf("snapshot lost vaultAlloy byte: got %q want %q", f.Rows[y][x], vaultAlloy)
	}
	if !r.solid(50.5, 200.5) {
		t.Fatal("world.solid must treat vaultAlloy as solid")
	}
}
