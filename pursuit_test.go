// Check hunter lock, evasion window, interception and dash reset.
package main

import "testing"

func TestCore(t *testing.T) {
	r := newRaid(5)
	p := deploy(Input{Mission: 2}, Profile{})
	p.Point = r.Cores[0]
	r.collect(&p)
	r.collect(&p)
	if p.Cores != 1 || p.Bonus != contracts[2].Bonus || p.Cargo != coreValue {
		t.Fatal(p)
	}
	p.pursue(r.W)
	r.Players["1"] = &p
	p.Dash = 30
	if !r.intercept(&p, p.Hunter.Point) || p.Hunter != nil || p.Dash != 0 || p.Kills != 1 {
		t.Fatal(p)
	}
}

func TestDive(t *testing.T) {
	r := newRaid(9)
	for _, dodge := range []bool{false, true} {
		p := deploy(Input{}, Profile{})
		p.Cores = 1
		p.pursue(r.W)
		for range chargeTicks {
			p.pursue(r.W)
		}
		if p.Hunter.Dive != diveTicks {
			t.Fatal("missing dive")
		}
		if dodge {
			p.Evade = 1
		}
		for range diveTicks {
			p.pursue(r.W)
		}
		if (p.HP == 100) != dodge {
			t.Fatal(dodge, p)
		}
	}
}

func TestDash(t *testing.T) {
	p := deploy(Input{}, Profile{})
	p.input.Dash = true
	p.input.Aim = Point{spawnX + 10, spawnY}
	p.dash()
	if p.vx != maxSpeed || p.Evade != dashTicks {
		t.Fatal(p)
	}
	left := p.Dash
	p.dash()
	if p.Dash != left-1 {
		t.Fatal("dash repeated")
	}
}
