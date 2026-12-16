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
