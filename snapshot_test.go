// Verify scrolling window bounds and every public extraction location.
package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestWindow(t *testing.T) {
	if viewWidth != 172 || viewHeight != 98 {
		t.Fatalf("expected 172x98 overscan window, got %dx%d", viewWidth, viewHeight)
	}
	r := newRaid(8)
	p := &Pilot{Status: "live"}
	r.Players["1"] = p
	for _, pos := range []Point{{0, 0}, {float64(r.W - 1), height - 1}, {float64(r.W / 2), height / 2}} {
		p.Point = pos
		f := r.snapshot("1")
		if len(f.Rows) != 98 || len(f.Rows[0]) != 172 {
			t.Fatalf("unexpected dimensions: %dx%d", len(f.Rows[0]), len(f.Rows))
		}
		x, y := int(pos.X-f.Origin.X), int(pos.Y-f.Origin.Y)
		if f.Rows[y][x] != r.Rows[int(pos.Y)][int(pos.X)] {
			t.Fatal("misaligned terrain")
		}
		for _, o := range f.Ore {
			if o.distance(pos) > viewWidth+viewHeight {
				t.Fatal("distant pickup")
			}
		}
	}
	for _, gate := range r.Gates {
		p.Point = gate.Point
		if r.snapshot("1").Exit != gate || r.solid(gate.X, gate.Y) {
			t.Fatal(gate)
		}
	}
}

func TestCallsign(t *testing.T) {
	if got := callsign("Valkyrie", "profiles/abcd1234.json"); got != "Valkyrie" {
		t.Fatalf("named profile = %q", got)
	}
	if got := callsign("", "profiles/6e8ef18c.json"); got != "Pilot 6e8e" {
		t.Fatalf("unnamed profile = %q", got)
	}
	if got := callsign("", "short.json"); got != "Pilot shor" {
		t.Fatalf("short profile = %q", got)
	}
	if got := callsign("", "ab.json"); got != "Pilot" {
		t.Fatalf("tiny profile = %q", got)
	}
}

func TestSnapshotInventory(t *testing.T) {
	r := newRaid(4)
	p := &Pilot{Status: "live"}
	r.Players["p"] = p

	for _, status := range []string{"live", "spectating", "ready", "banked"} {
		p.Status = status
		raw, err := json.Marshal(r.snapshot("p"))
		if err != nil || bytes.Contains(raw, []byte("private")) {
			t.Fatal("profile leaked", err)
		}

		for _, field := range []string{"Stash", "Locker"} {
			if bytes.Contains(raw, []byte(field)) {
				t.Fatal(status, field)
			}
		}
	}
}

func TestSessionDeliverPipelining(t *testing.T) {
	s := session{updates: make(chan []byte, updateQueue)}
	s.deliver([]wireMessage{{Type: "raid"}})
	s.deliver([]wireMessage{{Type: "raid"}})
	if s.stalled || len(s.updates) != 2 {
		t.Fatalf("expected 1-frame deflate overlap to queue both raid frames, stalled=%v len=%d", s.stalled, len(s.updates))
	}
	s.deliver([]wireMessage{{Type: "raid"}})
	if s.stalled || len(s.updates) != 2 {
		t.Fatalf("expected 3rd queued raid frame to drop under backpressure, stalled=%v len=%d", s.stalled, len(s.updates))
	}
	s.deliver([]wireMessage{{Type: "receipt"}, {Type: "lobby"}})
	if s.stalled || len(s.updates) != 4 {
		t.Fatalf("expected reliable control frames to queue cleanly, stalled=%v len=%d", s.stalled, len(s.updates))
	}
}

func TestSnapshotSkyMask(t *testing.T) {
	r := auditLab(240, 420)
	r.Starts = []Point{{120, 60}}
	for y := 120; y < 140; y++ {
		for x := 0; x < r.W; x++ {
			r.Rows[y][x] = '#'
		}
	}
	p := &Pilot{Status: "live", Point: Point{120, 60}}
	r.Players["p"] = p
	surface := r.snapshot("p")
	if len(surface.Sky) != viewWidth || bytes.Contains([]byte(surface.Sky), []byte{'0'}) {
		t.Fatalf("expected open surface sky mask, got len=%d", len(surface.Sky))
	}

	p.Point = Point{120, 260}
	sealed := r.snapshot("p")
	if len(sealed.Sky) != viewWidth || bytes.Contains([]byte(sealed.Sky), []byte{'1'}) {
		t.Fatalf("expected sealed underground sky mask to be all 0, got %q", sealed.Sky)
	}

	breachX := int(sealed.Origin.X) + 40
	for y := 120; y < 140; y++ {
		r.Rows[y][breachX] = '.'
		r.Rows[y][breachX+1] = '.'
	}
	opened := r.snapshot("p")
	if opened.Sky[40] != '1' || opened.Sky[41] != '1' || opened.Sky[39] != '0' || opened.Sky[42] != '0' {
		t.Fatalf("expected only breached shaft columns open, got %q", opened.Sky[38:44])
	}

	r.Compact = true
	if compact := r.snapshot("p"); compact.Sky != "" {
		t.Fatalf("expected compact vault room to omit Sky mask, got len=%d", len(compact.Sky))
	}
}
