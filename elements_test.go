package main

import (
	"reflect"
	"slices"
	"testing"
)

func lab() *Raid {
	r := rig()
	r.matterField = newMatter()
	r.Players = map[string]*Pilot{}
	return r
}
func TestThermalSurvival(t *testing.T) {
	r := lab()
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{30, 56}
	r.change(cell{30, 54}, water, 0)
	r.change(cell{30, 56}, water, 0)
	r.change(cell{30, 57}, water, 0)
	p.Burn = 100
	for range airTicks {
		r.tick++
		r.exposure(&p)
	}
	if p.HP >= 100 || p.Burn > 0 || p.lastCause != "drowning" {
		t.Fatal(p.HP, p.AirUsed, p.lastCause)
	}
	p.input.Up = true
	p.drag(r.World)
	if p.vy >= 0 {
		t.Fatal("swim")
	}
	p.Point = Point{35, 56}
	for range hz * 2 {
		r.exposure(&p)
	}
	if p.AirUsed != 0 {
		t.Fatal("no breath recovery")
	}
	hp := p.HP
	r.change(cell{35, 57}, lava, 0)
	r.exposure(&p)
	if p.HP >= hp || p.lastCause != "lava" {
		t.Fatal("no heat damage")
	}
}

func TestElementOrder(t *testing.T) {
	for i := 1; i <= gust; i++ {
		for j := i; j <= gust; j++ {
			a, b := lab(), lab()
			for _, r := range []*Raid{a, b} {
				r.basin(35, 60, 14, 4, water)
				r.change(cell{34, 59}, flame, 90)
			}
			for _, v := range []int{i, j} {
				a.hitElement(cell{35, 59}, v, 1)
			}
			for _, v := range []int{j, i} {
				b.hitElement(cell{35, 59}, v, 1)
			}
			a.react()
			b.react()
			if !reflect.DeepEqual(a.volume, b.volume) || !reflect.DeepEqual(a.Rows, b.Rows) {
				t.Fatal("order", i, j)
			}
		}
	}
}
func TestElementPairs(t *testing.T) {
	r := lab()
	pt := cell{35, 59}
	r.change(pt, flame, hz)
	for i := 1; i < 16; i++ {
		r.fuel[pt.offset(i, 0)] = true
	}
	r.hitElement(pt, gust, 1)
	r.react()
	if r.substance(pt.offset(8, 0)) != flame || r.substance(pt.offset(9, 0)) != 0 {
		t.Fatal("unbounded wind spread")
	}
	r.hitElement(pt, water, 1)
	r.react()
	if r.substance(pt) != steam {
		t.Fatal("flame not quenched")
	}
	p := deploy(Input{}, Profile{})
	p.Point = pt.center()
	r.Players["1"] = &p
	r.hitElement(pt, gust, 1)
	r.react()
	if p.vy != -2.7 {
		t.Fatal("no thermal lift")
	}
	q := cell{18, 59}
	r.change(q, lava, 0)
	r.change(q.offset(1, 0), water, 0)
	r.react()
	if !r.solid(18, 59) || r.substance(q) != 0 || r.substance(q.offset(1, 0)) != steam {
		t.Fatal("crust")
	}
	r.dig(q.center())
	if r.solid(18, 59) {
		t.Fatal("crust not diggable")
	}
}
func TestIceCrossing(t *testing.T) {
	r := lab()
	r.basin(35, 60, 18, 4, water)
	pt := cell{35, 60}
	r.hitElement(pt, frost, 1)
	r.react()
	p := deploy(Input{}, Profile{})
	p.Point = Point{24, 58.5}
	p.input.Right = true
	for range 130 {
		p.move(r.World)
		if p.Y > 59 {
			t.Fatal("fell through ice", p.Point)
		}
		if p.X > 45 {
			break
		}
	}
	if p.X <= 45 {
		t.Fatal("could not cross")
	}
	p.Point = Point{35, 58}
	r.Players["1"] = &p
	r.hitElement(pt, gust, 1)
	r.react()
	if p.HP != 88 {
		t.Fatal("one hail burst", p.HP)
	}
	r.hitElement(pt, flame, 1)
	r.react()
	if r.solid(35, 60) || r.substance(pt) != water {
		t.Fatal("bridge didn't thaw")
	}
	for range content.Elements.IceTicks {
		r.react()
	}
	for _, v := range r.volume {
		if v.kind == frost {
			t.Fatal("ice survived expiry")
		}
	}
}

func TestDrainageAndBoundedWork(t *testing.T) {
	r := lab()
	r.basin(35, 60, 18, 4, water)
	r.clearBox(34, 36, 64, 69)
	r.beam(10, 69, 74)
	r.breach(Point{35, 64}, 2)
	for range 35 {
		r.react()
	}
	if len(r.volume) != 72 || r.substance(cell{35, 73}) != water {
		t.Fatal("drain", len(r.volume))
	}
	for x := 1; x <= 60; x++ {
		for y := 1; y <= 45; y++ {
			r.change(cell{x, y}, steam, 2)
		}
	}
	if len(r.queue) < maxActive {
		t.Fatal("queue not exercised")
	}
	for range 10 {
		r.react()
	}
	if len(r.volume) != 72 || len(r.queue) > maxActive {
		t.Fatal("queue did not recover", len(r.volume), len(r.queue))
	}
}
func TestElementInputAndLateJoin(t *testing.T) {
	r := room(26, true)
	a := deploy(Input{}, Profile{})
	a.Point = Point{120, 84}
	a.input = Input{Fire: true, Element: frost, Aim: Point{120, 105}}
	r.Players["1"] = &a
	r.fire(&a)
	r.fire(&a)
	if len(r.shots) != 1 || r.shots[0].Element != frost {
		t.Fatal("cooldown")
	}
	for range 5 {
		r.advanceShots()
		r.react()
	}
	b := deploy(Input{}, Profile{})
	b.Point = a.Point
	r.Players["2"] = &b
	first, second := r.snapshot("1"), r.snapshot("2")
	if !slices.Equal(first.Fluids, second.Fluids) || !slices.ContainsFunc(second.Fluids, func(v strip) bool { return v.Kind == frost && v.Life > 0 }) {
		t.Fatal("late view", second.Fluids)
	}
	src := r.emitters[0]
	if !r.hitSource(src.Point, 1) || r.hitSource(src.Point, 1) {
		t.Fatal("device cooldown")
	}
	r.Real = true
	if r.elementFire(&a) {
		t.Fatal("Real armed an element")
	}
}
func TestFloodedBunkers(t *testing.T) {
	r := gameRoom(8, false, true)
	for _, g := range r.Gates {
		r.change(tile(g.Point), water, 0)
	}
	p := deploy(Input{Real: true}, Profile{})
	p.Point = r.Starts[0]
	r.Players["1"] = &p
	r.checkRecovery()
	g := r.exits[len(r.exits)-1]
	if g.Kind != recoveryExit || !r.safePad(g.Point) {
		t.Fatal("no dry exit", g)
	}
	r.crater(g.Point, 5)
	r.checkRecovery()
	if next := r.exits[len(r.exits)-1]; next.Point == g.Point || !r.safePad(next.Point) {
		t.Fatal("pad not relocated", next)
	}
}
