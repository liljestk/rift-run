// Item custody, death drops, profile accounting and room separation.
package main

import (
	"path/filepath"
	"testing"
)

func TestCustody(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gear.json")
	p := Profile{Bank: 50, Earned: 50}
	item := 16
	bought, err := p.purchase(path, item)
	if err != nil || bought.Bank != 50-tools[item].Price || bought.Stash[item] != 1 {
		t.Fatal(bought, err)
	}
	runner := deploy(Input{Gear: item}, bought)
	after, err := bought.checkout(path, item, outfit{})
	if err != nil || after.Stash[item] != 0 {
		t.Fatal(after)
	}
	r := newRaid(2)
	runner.Cargo = 9
	r.drop(&runner)
	if runner.Cargo != 0 || len(runner.Bag) != 0 {
		t.Fatal("loss kept gear")
	}
	rival := deploy(Input{}, Profile{})
	r.pickup(&rival)
	if rival.Gear != item || rival.Cargo != 9 {
		t.Fatal(rival)
	}
	next, err := deposit(filepath.Join(t.TempDir(), "other.json"), Profile{}, &rival)
	if err != nil || next.Stash[item] != 1 {
		t.Fatal(next)
	}
}
func TestRooms(t *testing.T) {
	h := hub{raid: newRaid(2), clients: map[string]*session{}}
	for i := range capacity {
		id := string(rune('a' + i))
		s := &session{id: id}
		h.clients[id] = s
		h.raid.Players[id] = &Pilot{Status: "ready"}
		h.command(s, Input{Join: true})
		if len(h.raid.snapshot(id, Profile{}).Players) != 1 {
			t.Fatal("overlap", id)
		}
	}
	s := h.clients["a"]
	h.raid.Players["a"].Status = "lost"
	h.command(s, Input{Join: true, Mode: 1})
	if !s.compact || h.raid.Players["a"] != nil || h.vault.Players["a"] == nil {
		t.Fatal("wrong room")
	}
	s.profile.Bank = 40
	h.command(s, Input{Buy: 2})
	if s.profile.Bank != 40 {
		t.Fatal("purchase in combat")
	}
}
func TestGravity(t *testing.T) {
	for _, material := range []byte{'s', 'a'} {
		w := generate(2)
		w.Rows[7][6] = material
		w.Rows[8][6] = '#'
		w.dig(Point{6.5, 10.5})
		w.settle()
		if w.Rows[8][6] != material || w.Rows[7][6] != '.' {
			t.Fatal("material suspended")
		}
	}
}
