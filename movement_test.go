// Exercise anchor acquisition, release, falling and braking against known terrain.
package main

import "testing"

func TestHook(t *testing.T) {
	w := generate(11)
	p := Pilot{Point: Point{spawnX, spawnY}, HP: 100}
	p.input = Input{Hook: true, Aim: Point{spawnX + 22, spawnY - 38}}
	p.move(w)
	if p.Anchor == nil {
		t.Fatal("missed spawn anchor")
	}
	length := p.Length
	p.input.Up = true
	for range 5 {
		p.move(w)
	}
	if p.Length >= length || p.vy >= 0 {
		t.Fatal("reel failed")
	}
	w.dig(*p.Anchor)
	p.move(w)
	if p.Anchor != nil {
		t.Fatal("hung from destroyed rock")
	}
}

func TestPendulum(t *testing.T) {
	w := generate(7)
	a := Point{spawnX, spawnY + 4}
	p := Pilot{Point: Point{spawnX, spawnY - 10}, HP: 100}
	w.Rows[spawnY-24][spawnX] = '#'
	a.Y = spawnY - 24
	p.Anchor = &a
	p.hooked = true
	p.input.Hook = true
	p.Length = 14
	p.vx = 2
	p.vy = 4
	p.move(w)
	if p.vy > .1 || p.vx < 1.9 {
		t.Fatal("catch lost tangential speed", p)
	}
	p.input.Hook = false
	p.move(w)
	if p.Anchor != nil || p.vx < 1.9 {
		t.Fatal("release lost momentum")
	}
}

func TestLanding(t *testing.T) {
	w := generate(1)
	for _, speed := range []float64{1, 4} {
		p := Pilot{Point: Point{spawnX, spawnY + 2.4}, HP: 100}
		p.vy = speed
		p.move(w)
		if !p.Grounded || (p.HP < 100) != (speed > safeImpact) {
			t.Fatal(speed, p)
		}
		p.input.Jump = true
		p.move(w)
		if p.Grounded || p.vy >= 0 {
			t.Fatal("failed to jump")
		}
	}
}

func TestClimbIndependentOfFire(t *testing.T) {
	r := rig()
	p := Pilot{Point: Point{40, 50}, HP: 100}
	for x := 20; x < 65; x++ {
		r.Rows[30][x] = '#'
	}
	aim := Point{10, 55}
	p.input = Input{Aim: aim, Fire: true, Right: true, Climb: true}
	p.controls(r.World)
	if p.Anchor != nil {
		t.Fatal("unassisted climb")
	}
	p.input.Assist = true
	p.controls(r.World)
	if p.Anchor == nil || p.Anchor.X <= p.X || p.Anchor.Y >= 31 || p.input.Aim != aim {
		t.Fatal("climb interfered with aim", p.Anchor)
	}
	length := p.Length
	p.input.Down = true
	p.tension()
	if p.Length <= length {
		t.Fatal("did not pay out rope")
	}
	p.input.Climb = false
	p.controls(r.World)
	if p.Anchor != nil {
		t.Fatal("stick release failed")
	}
	p.input.Climb = true
	p.input.Right = false
	p.controls(r.World)
	if p.Anchor == nil || p.Anchor.X != p.X {
		t.Fatal("vertical climb missed")
	}
}

func TestClimbOpenSky(t *testing.T) {
	r := rig()
	p := Pilot{Point: Point{40, 50}}
	p.input = Input{Assist: true, Climb: true}
	p.controls(r.World)
	if p.Anchor != nil {
		t.Fatal("attached to boundary")
	}
}

func makeUnevenCaveWorld(real bool, floor []int, ceilingGap int) World {
	w := World{W: len(floor), H: 80, Real: real, Rows: make([][]byte, 80)}
	for y := range w.H {
		w.Rows[y] = make([]byte, w.W)
		for x := range w.W {
			if y >= floor[x] || (ceilingGap > 0 && y < floor[x]-ceilingGap) {
				w.Rows[y][x] = '#'
			} else {
				w.Rows[y][x] = '.'
			}
		}
	}
	return w
}

func TestUnevenCaveFloorSmoothness(t *testing.T) {
	floor := make([]int, 90)
	for x := range floor {
		floor[x] = 50
	}
	// Realistic uneven cave floor: 1-tile bump, 1-tile dip, 45-degree uphill ramp, plateau, downhill ramp.
	profile := []int{50, 49, 50, 51, 50, 49, 48, 47, 47, 48, 49, 50, 49, 50}
	for i, fy := range profile {
		floor[15+i] = fy
	}
	// 4-tile cave ceiling clearance over every floor cell.
	for _, tc := range []struct {
		name    string
		real    bool
		boost   bool
		ceiling int
	}{
		{"real-walk-cave", true, false, 4},
		{"real-sprint-cave", true, true, 4},
		{"real-walk-open", true, false, 0},
		{"fast-walk-cave", false, false, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := makeUnevenCaveWorld(tc.real, floor, tc.ceiling)
			p := Pilot{Point: Point{10, 50 - bodyHeight}, Grounded: true, HP: 100}
			p.input = Input{Right: true, Boost: tc.boost}
			for tick := range 120 {
				prevX, prevY := p.X, p.Y
				p.move(w)
				if p.X >= 40 {
					return
				}
				if p.X <= prevX+0.01 {
					t.Fatalf("tick %d stalled on uneven cave floor at (%.2f, %.2f) vx=%.3f grounded=%v", tick, p.X, p.Y, p.vx, p.Grounded)
				}
				if !p.Grounded {
					t.Fatalf("tick %d lost Grounded on 1-tile cave unevenness at (%.2f, %.2f)", tick, p.X, p.Y)
				}
				if prevY-p.Y > 1.05 {
					t.Fatalf("tick %d overshot upward by %.2f tiles on 1-tile step at x=%.2f", tick, prevY-p.Y, p.X)
				}
			}
			t.Fatalf("did not traverse uneven cave floor, stopped at x=%.2f", p.X)
		})
	}
}

func TestStepUpTwoTilesAndWallBlock(t *testing.T) {
	floor := make([]int, 70)
	for x := range floor {
		floor[x] = 50
	}
	for x := 20; x <= 30; x++ {
		floor[x] = 48
	}
	for x := 42; x <= 50; x++ {
		floor[x] = 47
	}
	w := makeUnevenCaveWorld(true, floor, 0)
	p := Pilot{Point: Point{14, 50 - bodyHeight}, Grounded: true, HP: 100}
	p.input = Input{Right: true, Boost: true}
	minY, maxYAfter := 99.0, 0.0
	for range 80 {
		p.move(w)
		if p.X < 40 && !p.Grounded {
			t.Fatalf("lost Grounded during 2-tile step at (%.2f, %.2f)", p.X, p.Y)
		}
		if p.X > 22 && p.X < 28 {
			minY = min(minY, p.Y)
		}
		if p.X > 33 && p.X < 40 {
			maxYAfter = max(maxYAfter, p.Y)
		}
	}
	if minY > 48-bodyHeight+0.05 || maxYAfter < 50-bodyHeight-0.05 || p.X >= 42 {
		t.Fatalf("bad 2-tile step/wall behavior: minY=%.2f maxYAfter=%.2f pos=(%.2f,%.2f)", minY, maxYAfter, p.X, p.Y)
	}
}

func TestThreeTileDropEntersFreeFall(t *testing.T) {
	cliff := make([]int, 50)
	for x := range cliff {
		cliff[x] = 50
		if x >= 20 {
			cliff[x] = 53
		}
	}
	w := makeUnevenCaveWorld(true, cliff, 0)
	p := Pilot{Point: Point{18, 50 - bodyHeight}, Grounded: true, HP: 100}
	p.input = Input{Right: true}
	for range 20 {
		p.move(w)
		if p.X > 20.5 && !p.Grounded {
			return
		}
	}
	t.Fatalf("expected 3-tile drop to enter free-fall, got pos=(%.2f,%.2f) grounded=%v", p.X, p.Y, p.Grounded)
}

func TestRealWalkAndSprintSpeeds(t *testing.T) {
	floor := make([]int, 120)
	for x := range floor {
		floor[x] = 50
	}
	w := makeUnevenCaveWorld(true, floor, 0)
	walk := Pilot{Point: Point{10, 50 - bodyHeight}, Grounded: true, HP: 100}
	walk.input = Input{Right: true}
	sprint := Pilot{Point: Point{10, 50 - bodyHeight}, Grounded: true, HP: 100}
	sprint.input = Input{Right: true, Boost: true}
	van := Pilot{Point: Point{10, 50 - bodyHeight}, Grounded: true, HP: 100, Suit: vanguardSuit}
	van.input = Input{Right: true, Boost: true}
	for range 30 {
		walk.move(w)
		sprint.move(w)
		van.move(w)
	}
	if walk.vx < 0.52 || walk.vx > 0.55 {
		t.Fatalf("expected Real walk speed ~0.54 tiles/tick, got %.4f", walk.vx)
	}
	if sprint.vx < 0.79 || sprint.vx > 0.82 {
		t.Fatalf("expected Real sprint speed ~0.81 tiles/tick (1.5x walk), got %.4f", sprint.vx)
	}
	if van.vx <= walk.vx || van.vx >= sprint.vx {
		t.Fatalf("expected Vanguard sprint between walk and Scout sprint, got walk=%.3f van=%.3f sprint=%.3f", walk.vx, van.vx, sprint.vx)
	}
}
