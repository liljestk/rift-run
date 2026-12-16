// Verify scrolling window bounds and every public extraction location.
package main

import "testing"

func TestWindow(t *testing.T) {
	r := newRaid(8)
	p := &Pilot{Status: "live"}
	r.Players["1"] = p
	for _, pos := range []Point{{0, 0}, {width - 1, height - 1}, {width / 2, height / 2}} {
		p.Point = pos
		f := r.snapshot("1", Profile{})
		if len(f.Rows) != viewHeight || len(f.Rows[0]) != viewWidth {
			t.Fatal("unexpected dimensions")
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
		if r.snapshot("1", Profile{}).Exit != gate || r.solid(gate.X, gate.Y) {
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
