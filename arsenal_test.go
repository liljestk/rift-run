// Exercise every generated item, rare rotations, terrain effects and ammo custody.
package main

import (
	"testing"
)

func TestCatalog(t *testing.T) {
	names := map[string]bool{}
	for id, v := range tools {
		if names[v.Name] {
			t.Fatal("duplicate", v.Name)
		}
		names[v.Name] = true
		if id == handgunID {
			if v.Kind != "pistol" || v.Price != 0 || v.Blast != 0 || v.Clip != 0 {
				t.Fatal("invalid handgun", v)
			}
			continue
		}
		if v.Base < legacy {
			continue
		}
		if v.Clip < 1 || v.Reload < 1 || v.Price != 0 || v.Blast < 1 {
			t.Fatal(v)
		}
		p := Profile{Bank: 100}
		bought := p.order(Input{Buy: id})
		if bought != p {
			t.Fatal("exclusive purchased")
		}
	}
	if len(names) != storageSize {
		t.Fatal(len(names))
	}
}

func TestRotation(t *testing.T) {
	seen := map[int]bool{}
	for seed := range uint64(72) {
		w := landscape(seed, true)
		pool := map[int]bool{}
		gold := 0
		for _, c := range w.Caches {
			if c.Gear < 0 {
				continue
			}
			pool[c.Gear] = true
			seen[c.Gear] = true
			if tools[c.Gear].Grade == "Legendary" {
				gold++
			}
		}
		if gold > 1 || len(pool) > 12 {
			t.Fatal(seed)
		}
	}
	if len(seen) < 60 {
		t.Fatal("not enough variety")
	}
}

func TestReloadAndDrop(t *testing.T) {
	r := newRaid(7)
	p := deploy(Input{}, Profile{})
	id := legacy + 9*patterns*perks
	p.pack(id, nil)
	p.input = Input{Fire: true, Aim: Point{100, 214}}
	r.fire(&p)
	r.fire(&p)
	m := p.Ammo[0]
	if m.Loaded != 0 || m.Wait != tools[id].Reload || len(r.shots) != 1 {
		t.Fatal(m)
	}
	p.input = Input{Select: 1}
	r.fire(&p)
	if p.Gear != 0 {
		t.Fatal("backup missing")
	}
	p.input.Select = 2
	r.fire(&p)
	r.drop(&p)
	rival := deploy(Input{}, Profile{})
	r.pickup(&rival)
	if rival.Ammo[0].Wait != m.Wait-1 {
		t.Fatal("lost reload state")
	}
	for range m.Wait {
		r.fire(&rival)
	}
	if rival.Ammo[0].Loaded != 1 || rival.Ammo[0].Reserve != 2 {
		t.Fatal(rival.Ammo)
	}
}

func TestAllShotsExpire(t *testing.T) {
	r := newRaid(1)
	for id := legacy; id <= handgunID; id++ {
		p := deploy(Input{}, Profile{})
		p.Point = Point{120, 12}
		p.pack(id, nil)
		p.input = Input{Fire: true, Aim: Point{190, 15}}
		r.fire(&p)
		if len(r.shots) == 0 {
			t.Fatal(id)
		}
		for range 90 {
			r.advanceShots()
		}
		if len(r.shots) > 0 {
			t.Fatal("orphaned", id)
		}
	}
}

func TestBlastAndBounce(t *testing.T) {
	r := newRaid(3)
	p := deploy(Input{}, Profile{})
	s := Shot{Point: Point{spawnX, spawnY}, VY: 1, Gear: legacy, owner: &p}
	s.reflect(r.World, Point{spawnX, spawnY + 4})
	if s.VY >= 0 {
		t.Fatal("no bounce")
	}
	s.Gear = legacy + 9*patterns*perks
	r.detonate(&s)
	if r.solid(spawnX, spawnY+10) {
		t.Fatal("missing crater")
	}
}
