// Verify untrusted choices, single-use finds and the durable extraction boundary.
package main

import (
	"testing"
)

func TestLoadout(t *testing.T) {
	for _, id := range []int{-1, 2, 3, 200} {
		p := deploy(Input{Gear: id, Mission: 100, Suit: 9}, Profile{})
		if p.Gear != 0 || p.Mission != 0 || p.HP != 100 {
			t.Fatal(p)
		}
	}
	p := deploy(Input{Gear: 1, Mission: 1, Suit: 1}, Profile{})
	if p.Gear != 1 || p.Mission != 1 || p.HP != 135 {
		t.Fatal(p)
	}
}

func TestRecovery(t *testing.T) {
	r := gameRoom(40, false, true)

	p := deploy(Input{}, Profile{})
	r.track(&p, "run")
	idx := -1
	for i, c := range r.Caches {
		if c.Gear >= 0 && !r.solid(c.X, c.Y) {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("missing open field weapon cache")
	}
	item := r.Caches[idx].Gear
	p.Point = r.Caches[idx].Point
	p.input.Pick = true
	r.collect(&p)
	r.collect(&p)
	if p.Finds != 1 || p.Bonus != contracts[0].Bonus || p.Gear != item {
		t.Fatal(p)
	}

	r.Players["1"] = &p
	s := &session{id: "1", key: "test", real: true}
	h := hub{pool: testRooms(r), clients: map[string]*session{"1": s}}
	activeProfile(t, &h, s)
	p.Status = "lost"
	h.publish()
	if s.profile != (Profile{}) {
		t.Fatal("loss granted rewards")
	}
	p.Status = "secured"
	h.publish()
	h.publish()
	saved, err := h.store.load(s.key)
	if err != nil || saved.Bank != p.Cargo+p.Bonus || saved.missionCount("salvage") != 1 || saved.Runs != 1 {
		t.Fatal(saved, err)
	}
	if deploy(Input{Gear: item}, saved).Gear != item {
		t.Fatal("missing recovery")
	}
}

func TestBlackout(t *testing.T) {
	p := deploy(Input{Mission: 1}, Profile{})
	r := newRaid(4)
	for range contracts[1].Target {
		p.reward()
	}
	r.equipment(&p)
	if p.Bonus != contracts[1].Bonus {
		t.Fatal(p)
	}
}

func TestAssistRecovery(t *testing.T) {
	r := newRaid(40)
	p := deploy(Input{}, Profile{})
	p.Point = r.Caches[0].Point
	p.input.Assist = true
	r.Caches = []Cache{{Point: p.Point, Gear: 20}, {Point: p.Point, Gear: 21}}
	r.equipment(&p)
	if p.Gear != 20 || p.Finds != 1 {
		t.Fatal("first find was not equipped", p)
	}
	r.equipment(&p)
	if p.Gear != 20 || p.Finds != 2 || p.Slot != 1 {
		t.Fatal("second find interrupted active slot", p)
	}
	p.Ammo[0] = Magazine{Reserve: 1}
	r.fire(&p)
	if p.Slot != 1 || p.Ammo[0].Wait == 0 {
		t.Fatal("reserve should reload", p)
	}
	p.Ammo[0] = Magazine{}
	r.fire(&p)
	if p.Gear != p.Backup || p.Slot != 0 {
		t.Fatal("empty magazine without reserve should fall back", p)
	}
}
