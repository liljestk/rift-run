package main

import (
	"math"
	"testing"
)

func TestRealHangingLine(t *testing.T) {
	r := rig()
	r.Real = true
	r.Rows[42][40] = '#'
	p := Pilot{Point: Point{31, 58.5}, Grounded: true, HP: 100}
	p.input = Input{Hook: true, Aim: Point{40.5, 42.5}, Up: true}
	for range 40 {
		p.move(r.World)
	}
	if p.Tail == nil || p.OnRope || p.X != 31 || p.Y < 58 || p.Tail.Y >= 60 {
		t.Fatal("distant rope pulled pilot or went through ground", p.Point, p.Tail)
	}
	p.input.Right = true
	for range 65 {
		p.move(r.World)
	}
	if !p.OnRope || math.Abs(p.X-p.Tail.X) > .01 || p.Y > 56 {
		t.Fatal("walk to line and climb", p.Point, p.Tail)
	}
	checkRopeHold(t, r, &p)
}

func checkRopeHold(t *testing.T, r *Raid, p *Pilot) {
	t.Helper()
	at := p.Point
	p.input.Up = false
	for range 30 {
		p.move(r.World)
	}
	if p.Point != at {
		t.Fatal("horizontal input moved an idle climber", at, p.Point)
	}
	r.Rows[42][40] = '.'
	p.move(r.World)
	if p.OnRope || p.Tail != nil || p.Anchor != nil || p.Y <= at.Y {
		t.Fatal("missing fall on anchor loss")
	}
}

func TestRealThrowCollision(t *testing.T) {
	r := rig()
	r.Real = true
	p := Pilot{Point: Point{30, 58}, HP: 100}
	p.input = Input{Hook: true, Aim: Point{30, 40}}
	r.Rows[40][30] = '#'
	p.move(r.World)
	r.Rows[49][30] = '#'
	for range 20 {
		p.move(r.World)
	}
	if p.Anchor == nil || int(p.Anchor.Y) != 49 || p.Throw != nil {
		t.Fatal("ignored new solid surface during flight", p.Anchor)
	}
	p.input.Hook = false
	p.move(r.World)
	if p.Anchor != nil || p.OnRope {
		t.Fatal("release failed")
	}
	p.input = Input{Hook: true, Down: true}
	p.move(r.World)
	if p.Anchor != nil {
		t.Fatal("pinned without an edge")
	}
}
