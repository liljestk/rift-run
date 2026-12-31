package main

import "testing"

func TestRedlineStarter(t *testing.T) {
	for seed := range uint64(12) {
		r := gameRoom(seed, false, true)
		p := deploy(Input{Real: true, Mission: 2}, Profile{})
		p.Point = r.Starts[0]
		r.Players["rookie"] = &p
		p.input = Input{Boost: true, Right: true, Assist: true}
		for tick := 0; tick < 30*hz && p.Status == "live"; tick++ {
			if p.Cores > 0 {
				p.input = Input{Boost: true, Left: true, Use: true}
			}
			r.step()
		}
		if p.Status != "secured" || p.Cores < 1 || p.Parts.Scrap < 1 || p.Bonus != 9 {
			t.Errorf("seed %d ended at %v, %s with %d cores, %d scrap, %d bonus. Closest core %v",
				seed, p.Point, p.Status, p.Cores, p.Parts.Scrap, p.Bonus, nearestPoint(r.Cores, p.Point))
		}
	}
}
