package main

import (
	"testing"
)

func TestRealMovement(t *testing.T) {
	w := terrain(100, false, true)
	p := deploy(Input{}, Profile{})
	p.input = Input{Hook: true, Aim: Point{spawnX, spawnY - 40}}
	p.move(w)
	if p.Anchor != nil || p.Throw == nil {
		t.Fatal("throw must take time")
	}
	for range 24 {
		p.move(w)
	}
	if p.Anchor == nil || p.Length > shortReach {
		t.Fatal("missing overhead handhold")
	}
	y := p.Y
	p.input.Up = true
	for range 30 {
		p.move(w)
	}
	if p.Y >= y-1 {
		t.Fatal("failed to climb")
	}
	p.input = Input{Right: true, Boost: true, Dash: true}
	for range 30 {
		p.move(w)
	}
	if p.Anchor != nil || p.vx > humanSprint || p.Dash != 0 {
		t.Fatal("fast movement in Real")
	}
	w.clearBox(spawnX-30, spawnX+30, spawnY-30, spawnY+30)
	p.castRay(w, 0, -1)
	if p.Anchor != nil {
		t.Fatal("rope exceeded reach")
	}
}

func TestRealDescent(t *testing.T) {
	w := terrain(100, false, true)
	w.clearBox(61, 74, spawnY, spawnY+30)
	p := deploy(Input{}, Profile{})
	p.X = 60.5
	for range 30 {
		p.move(w)
	}
	p.input = Input{Hook: true, Down: true, Right: true}
	for range 100 {
		p.move(w)
	}
	if p.Tail == nil || p.Y < spawnY+10 || p.Y > spawnY+20 {
		t.Fatal("uncontrolled descent", p.Point)
	}
	p.input = Input{Hook: true, Up: true, Left: true}
	for range 135 {
		p.move(w)
	}
	if p.Y > spawnY+3 || p.X >= 61 {
		t.Fatal("failed return to ledge", p.Point)
	}
}

func TestModeCustody(t *testing.T) {
	s := &session{id: "1", key: "player", profile: Profile{Name: "Test", Bank: 10, Earned: 13, Runs: 2, Completed: 1}}
	s.profile = qualified(s.profile)
	s.profile.Stash[2] = 1
	s.profile.Locker[0] = 2
	s.profile.Stash[3] = 1
	before := s.profile
	l := testLedger(t)
	if err := l.create(s.key, s.profile); err != nil {
		t.Fatal(err)
	}
	h := hub{store: l, pool: newRooms(2), clients: map[string]*session{"1": s}}
	h.pool.lobby.Players["1"] = &Pilot{Status: "ready"}
	in := Input{Join: true, Gear: 2, Armor: outfit{1}, Posting: news(h.currentTime()).Current.ID}
	h.command(s, in)
	fast := h.roomFor(s)
	p := fast.Players["1"]
	p.Kills = 2
	p.Finds = 1
	p.Cargo = 9
	fast.eliminate(p)
	h.publish()
	h.publish()
	before.XP = 5
	if s.profile != before {
		t.Fatal("fast loss affected inventory or duplicated XP")
	}
	h.command(s, Input{Leave: true})
	in.Real = true
	h.command(s, in)
	r := h.roomFor(s)
	if !r.Real || r == fast || s.profile.Stash[2] != 0 {
		t.Fatal("wrong checkout")
	}
	h.command(s, Input{Real: false})
	p = r.Players["1"]
	p.Cargo = 9
	p.takeWeapon(Cache{Gear: 5, ref: r.newCopy()})
	r.eliminate(p)
	h.publish()
	h.publish()
	saved, err := h.store.load(s.key)
	before.Stash[2]--
	before.Locker[0]--
	if err != nil || saved != before || s.profile != before || s.pending != nil {
		t.Fatal("Real death should cost only carried gear and unbanked loot", err)
	}
}
