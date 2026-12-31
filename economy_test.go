// Item custody, death drops, profile accounting and room separation.
package main

import (
	"testing"
)

func TestCustody(t *testing.T) {
	l := testLedger(t)
	p := qualified(Profile{Bank: 50, Earned: 50})
	item := 2
	if err := l.create("player", p); err != nil {
		t.Fatal(err)
	}
	bought, err := l.shop("player", Input{Buy: item})
	if err != nil || bought.Bank != 50-workshop.Supply[weaponKey(item)] || bought.Stash[item] != 1 {
		t.Fatal(bought, err)
	}
	runner := deploy(Input{Gear: item}, bought)
	after, err := l.begin("player", "deploy", bought, reservation{Real: true, Gear: item})
	if err != nil || after.Stash[item] != 0 {
		t.Fatal(after)
	}
	r := newRaid(2)
	r.track(&runner, "deploy")
	runner.Cargo = 9
	commitDrop(t, l, r, &runner, "player", "deploy")
	if runner.Cargo != 0 || len(runner.Bag) != 0 {
		t.Fatal("loss kept gear")
	}
	rival := deploy(Input{}, Profile{})
	r.track(&rival, "receive")
	r.pickup(&rival)
	if rival.Gear != item || rival.Cargo != 9 {
		t.Fatal(rival)
	}
	if _, err = l.begin("other", "receive", Profile{}, reservation{Real: true}); err != nil {
		t.Fatal(err)
	}
	recordExtract(&rival)
	next, _, err := l.settle("other", "receive", outcome{Report: *rival.Report, Moves: rival.transfers()})
	if err != nil || next.Stash[item] != 1 {
		t.Fatal(next)
	}
}
func TestRooms(t *testing.T) {
	h := hub{store: testLedger(t), pool: newRooms(2), clients: map[string]*session{}}
	for i := range capacity {
		id := string(rune('a' + i))
		s := &session{id: id, key: id}
		h.clients[id] = s
		h.pool.lobby.Players[id] = &Pilot{Status: "ready"}
		h.command(s, Input{Join: true, Posting: news(h.currentTime()).Current.ID})
		if len(h.roomFor(s).snapshot(id).Players) != 1 {
			t.Fatal("overlap", id)
		}
	}
	s := h.clients["a"]
	first := h.roomFor(s)
	if len(h.pool.active) != 2 || first.occupancy() != 10 {
		t.Fatal("capacity")
	}
	first.Players["a"].Status = "lost"
	first.recordLoss(first.Players["a"], "timeout")
	h.publish()
	h.command(s, Input{Join: true, Mode: 1, Posting: s.feed.post})
	if !s.compact || first.Players["a"] != nil || !h.roomFor(s).Compact {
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
