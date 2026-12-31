package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestIdleLobbyTraffic(t *testing.T) {
	h := hub{pool: newRooms(1), store: testLedger(t), clients: make(map[string]*session)}
	idle := &session{key: "idle", updates: make(chan []byte, 12)}
	playing := &session{key: "playing", updates: make(chan []byte, 12)}
	h.add(idle)
	h.add(playing)
	h.tick()
	if len(idle.updates) == 0 {
		t.Fatal("missing initial lobby")
	}
	for len(idle.updates) > 0 {
		<-idle.updates
	}
	h.command(playing, Input{Join: true, Posting: playing.feed.post})
	for range hz {
		h.tick()
	}
	if len(idle.updates) != 0 {
		t.Fatal("another raid repeated lobby inventory")
	}
}

func TestWireCommands(t *testing.T) {
	for _, raw := range []string{
		`{"V":2,"Type":"move","Left":true}`, `{"V":2,"Type":"shop","Buy":2}`,
		`{"V":2,"Type":"watch","Leave":true}`, `{"V":2,"Type":"join","Join":true,"Mode":1,"Gear":5,"Real":true}`,
	} {
		if _, err := decodeCommand([]byte(raw)); err != nil {
			t.Fatal(raw, err)
		}
	}
	for _, raw := range []string{
		`{"Join":true}`, `{"V":1,"Type":"move"}`, `{"V":2,"Type":"move","Join":true}`,
		`{"V":2,"Type":"join","Join":true,"Buy":2}`, `{"V":2,"Type":"move","Bank":9}`,
		`{"V":2,"Type":"shop","Buy":2,"BuyArmor":1}`, `{"V":2,"Type":"watch","Watch":2}`,
		`{"V":2,"Type":"shop","Buy":2}` + strings.Repeat(" ", 80),
		`{"V":2,"Type":"move"}` + strings.Repeat(" ", 512),
	} {
		if _, err := decodeCommand([]byte(raw)); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}

func TestFeedTransitions(t *testing.T) {
	var f feed
	r := newRaid(3)
	p := &Pilot{Status: "ready"}
	r.Players["p"] = p
	profile := Profile{IP: "private", Name: "Pilot"}
	emit := func() []wireMessage { return f.publish(r, "p", &profile, false, false) }
	first := emit()
	if len(first) != 2 || first[0].Type != "profile" || first[1].Type != "lobby" {
		t.Fatal("initial sync")
	}
	raw, err := encodeBatch(first)
	if err != nil || bytes.Contains(raw[0], []byte("private")) {
		t.Fatal("private data on wire")
	}
	profile.Bank++
	if len(emit()) != 2 || len(emit()) != 0 {
		t.Fatal("inventory delta")
	}
	p.Status = "live"
	enter := emit()
	live := emit()
	if enter[0].Type != "enter" || live[0].Type != "raid" || live[0].Revision != enter[0].Revision {
		t.Fatal("raid transition")
	}
	checkPayload(t, live)
	p.Status = "banked"
	recordExtract(p)
	end := emit()
	if len(end) != 2 || end[0].Type != "receipt" || end[1].Type != "lobby" || len(emit()) != 0 {
		t.Fatal("receipt")
	}
}

func checkPayload(t *testing.T, live []wireMessage) {
	t.Helper()
	raw, err := encodeBatch(live)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"ArmorShop", "Formats", "Stash", "Contracts", "Locker", "Profile", "Suits"} {
		if bytes.Contains(raw[0], []byte(field)) {
			t.Fatal("repeated field", field)
		}
	}
}

func TestInputCoalescing(t *testing.T) {
	s := &session{inputs: make(chan Input, 16)}
	s.inputs <- Input{Right: true, Aim: Point{10, 10}}
	s.inputs <- Input{Right: true, Aim: Point{20, 10}}
	s.inputs <- Input{Right: true, Jump: true, Aim: Point{30, 10}}
	s.inputs <- Input{Right: true, Jump: false, Aim: Point{40, 10}}
	s.inputs <- Input{Leave: true}
	first, ok := s.nextInput()
	if !ok || !first.Jump || first.Aim.X != 30 {
		t.Fatalf("expected coalesced jump at aim 30, got %+v", first)
	}
	second, ok := s.nextInput()
	if !ok || second.Jump || second.Aim.X != 40 {
		t.Fatalf("expected release on next tick at aim 40, got %+v", second)
	}
	third, ok := s.nextInput()
	if !ok || !third.Leave {
		t.Fatalf("expected discrete leave command preserved, got %+v", third)
	}
}
