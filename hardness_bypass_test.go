// Verify borer projectiles, digger worms, and colossus breaches respect Real-mode hardness.
package main

import "testing"

func borerGear(t *testing.T) int {
	t.Helper()
	for i, tool := range tools {
		if tool.Kind == "borer" && i != landlordID && i != lastAvalancheID {
			return i
		}
	}
	t.Fatal("no standard borer weapon found in catalog")
	return 0
}

func TestBorerAndEnemyHardnessGuards(t *testing.T) {
	testBorerHardnessGuard(t)
	testDiggerHardnessGuard(t)
	testColossusHardnessGuard(t)
}

func testBorerHardnessGuard(t *testing.T) {
	t.Helper()
	borer := borerGear(t)
	r := tallRig(true)
	p := &Pilot{Status: "live", HP: 100}
	r.Players["p"] = p
	for _, tc := range []struct {
		name string
		y    int
		mat  byte
	}{
		{"vaultAlloy", 200, vaultAlloy},
		{"H4 basalt", 950, '#'},
	} {
		r.Rows[tc.y][40] = tc.mat
		p.DigHint = ""
		s := Shot{Point: Point{39.2, float64(tc.y) + .5}, VX: 1.5, Gear: borer, Age: 1, owner: p}
		if !r.advance(&s) {
			t.Fatalf("borer did not stop on %s", tc.name)
		}
		if r.Rows[tc.y][40] != tc.mat || s.X >= 40 || p.DigHint == "" {
			t.Fatalf("borer bypassed %s: cell=%q s.X=%.2f hint=%q", tc.name, r.Rows[tc.y][40], s.X, p.DigHint)
		}
	}
	// Borer still clears H1 rock and keeps tunneling through.
	r.Rows[200][60] = '#'
	s := Shot{Point: Point{59.2, 200.5}, VX: 1.2, Gear: borer, Age: 1, owner: p}
	if r.advance(&s) || r.Rows[200][60] != '.' {
		t.Fatalf("borer failed to tunnel through H1: cell=%q", r.Rows[200][60])
	}
	// Fast mode stays unfiltered.
	fast := tallRig(false)
	fast.Rows[200][40] = vaultAlloy
	fs := Shot{Point: Point{39.2, 200.5}, VX: 1.2, Gear: borer, Age: 1}
	if fast.advance(&fs) || fast.Rows[200][40] != '.' {
		t.Fatalf("fast-mode borer blocked on vaultAlloy: cell=%q", fast.Rows[200][40])
	}
}

func testDiggerHardnessGuard(t *testing.T) {
	t.Helper()
	r := tallRig(true)
	r.Ticks = 3
	for _, tc := range []struct {
		name string
		y    int
		mat  byte
	}{
		{"vaultAlloy", 200, vaultAlloy},
		{"H4 basalt", 950, '#'},
	} {
		r.Rows[tc.y][40] = tc.mat
		d := spawnDrone(Point{39.4, float64(tc.y) + .5}, "digger")
		d.Angle = 0
		r.stepDiggerMove(&d, Point{45, float64(tc.y) + .5}, 1.0, true)
		if r.Rows[tc.y][40] != tc.mat || d.X >= 40 {
			t.Fatalf("digger bypassed %s: cell=%q d.X=%.2f", tc.name, r.Rows[tc.y][40], d.X)
		}
	}
	// H1 directly adjacent to vaultAlloy breaks only H1.
	r.Rows[200][59], r.Rows[200][60] = '#', vaultAlloy
	h1 := spawnDrone(Point{58.4, 200.5}, "digger")
	h1.Angle = 0
	r.stepDiggerMove(&h1, Point{65, 200.5}, 1.0, true)
	if r.Rows[200][59] != '.' || r.Rows[200][60] != vaultAlloy || h1.X < 59 {
		t.Fatalf("digger H1+vault neighbor failed: h1=%q vault=%q d.X=%.2f", r.Rows[200][59], r.Rows[200][60], h1.X)
	}
	// Anchored H3 blocks movement on chip 1, breaks and advances on hit 2.
	r.Rows[700][40], r.Rows[701][40], r.anchors[cell{40, 701}] = '#', '#', true
	h3 := spawnDrone(Point{39.4, 700.5}, "digger")
	h3.Angle = 0
	r.stepDiggerMove(&h3, Point{45, 700.5}, 1.0, true)
	if r.Rows[700][40] != '#' || h3.X >= 40 {
		t.Fatalf("digger entered unbreached H3: cell=%q d.X=%.2f", r.Rows[700][40], h3.X)
	}
	r.stepDiggerMove(&h3, Point{45, 700.5}, 1.0, true)
	if r.Rows[700][40] != '.' || h3.X < 40 {
		t.Fatalf("digger failed to finish H3 on 2nd hit: cell=%q d.X=%.2f", r.Rows[700][40], h3.X)
	}
}

func testColossusHardnessGuard(t *testing.T) {
	t.Helper()
	r := tallRig(true)
	r.Ticks = 10
	for _, tc := range []struct {
		name string
		y    int
		mat  byte
	}{
		{"vaultAlloy", 200, vaultAlloy},
		{"H4 basalt", 950, '#'},
	} {
		r.Rows[tc.y][40] = tc.mat
		c := spawnDrone(Point{40 - specFor("colossus").Radius - 0.2, float64(tc.y) + .5}, "colossus")
		r.colossusCrushEnv(&c, 1)
		if r.Rows[tc.y][40] != tc.mat {
			t.Fatalf("colossus broke %s: cell=%q", tc.name, r.Rows[tc.y][40])
		}
	}
	// 1-tile H1 wall over vaultAlloy: colossus breaks H1 while leaving vaultAlloy intact.
	r.Rows[200][60], r.Rows[201][60] = '#', vaultAlloy
	col := spawnDrone(Point{60 - specFor("colossus").Radius - 0.2, 200.5}, "colossus")
	r.colossusCrushEnv(&col, 1)
	if r.Rows[200][60] != '.' || r.Rows[201][60] != vaultAlloy {
		t.Fatalf("colossus H1+vault failed: h1=%q vault=%q", r.Rows[200][60], r.Rows[201][60])
	}
}
