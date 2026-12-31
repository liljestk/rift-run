// Site contracts: idempotent credit, shared nearby credit and fallbacks.
package main

import "testing"

func siteContract(t *testing.T, id string) int {
	t.Helper()
	for i, c := range contracts {
		if c.ID == id {
			return i
		}
	}
	t.Fatal("missing contract", id)
	return 0
}

func holdSite(r *Raid, p *Pilot) {
	for range stationTicks {
		r.stepPilot(p)
	}
}

func TestSiteContractShared(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	mission := siteContract(t, "dead_frequency")
	relay := stationByID(t, r, "relay_station")
	worker := operator(relay.Panel)
	worker.Mission = mission
	helper := deploy(Input{Mission: mission}, Profile{})
	helper.Point = Point{relay.Panel.X + shareRadius - 1, relay.Panel.Y}
	late := deploy(Input{Mission: mission}, Profile{})
	late.Point = Point{relay.Panel.X + shareRadius + 40, relay.Panel.Y}
	r.Players = map[string]*Pilot{"1": worker, "2": &helper, "3": &late}
	for _, p := range r.Players {
		r.equipment(p)
		if p.Standby || p.Progress != 0 {
			t.Fatal("site contract started complete or on standby")
		}
	}
	holdSite(r, worker)
	holdSite(r, worker)
	for _, p := range []*Pilot{worker, &helper} {
		r.equipment(p)
		if p.Progress != 1 || p.Bonus != contracts[mission].Bonus || p.Standby {
			t.Fatalf("contributor missed credit %+v", p.kit)
		}
	}
	if worker.Cargo != stationAmber {
		t.Fatal("repeated hold paid twice", worker.Cargo)
	}
	// The far pilot cannot finish the relay anymore and switches to the fallback.
	r.equipment(&late)
	if !late.Standby || late.Bonus != 0 {
		t.Fatal("late pilot blocked or credited", late.kit)
	}
	late.Finds = 1
	r.equipment(&late)
	if late.Mission != 0 || late.Bonus != contracts[0].Bonus || !late.Standby {
		t.Fatal("fallback did not complete")
	}
}

func TestSiteContractWithoutChart(t *testing.T) {
	mission := siteContract(t, "demolition")
	p := deploy(Input{Mission: mission}, Profile{})
	r := newRaid(4)
	r.Chart = nil
	r.equipment(&p)
	if !p.Standby || p.Bonus != 0 {
		t.Fatal("missing site did not use fallback")
	}
	for range contracts[1].Target {
		p.reward()
	}
	r.equipment(&p)
	if p.Mission != 1 || p.Bonus != contracts[1].Bonus {
		t.Fatal("fallback kill ignored", p.kit)
	}
}

// Eight-district Frontiers repeat each landmark. Any copy credits the
// contract, and finishing one copy leaves the objective open elsewhere.
func TestRepeatedLandmarksShareObjective(t *testing.T) {
	r := sizedRaid(94, false, true, 8)
	var bits []uint16
	for _, d := range r.Chart {
		for _, s := range d.Sites {
			if s.ID == "relay_station" {
				bits = append(bits, s.Bit)
			}
		}
	}
	if len(bits) < 2 {
		t.Fatal("expected repeated relay stations", len(bits))
	}
	r.stations.CompletedSites = bits[0]
	if progress, open := r.landmarkState("relay_station", 0, r.stations.CompletedSites); progress != 0 || !open {
		t.Fatal("one finished copy closed the objective")
	}
	if progress, _ := r.landmarkState("relay_station", bits[1], r.stations.CompletedSites); progress != 1 {
		t.Fatal("second copy gave no credit")
	}
	var all uint16
	for _, b := range bits {
		all |= b
	}
	if _, open := r.landmarkState("relay_station", 0, all); open {
		t.Fatal("objective open after every copy finished")
	}
}
