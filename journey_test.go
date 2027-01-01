//go:build !js

package main

import "testing"

func TestPinnedHookJourney(t *testing.T) {
	c := career{RealXP: workshop.Thresholds[remapRank(4)-1] - 60, ActiveTicks: 15 * minutesInTicks, Cores: 1, parts: parts{Scrap: 1}}
	c.Stations[stationSurvey] = 2
	l := fundedLedger(t, Profile{Career: c})
	h := hub{store: l, pool: newRooms(11), clients: map[string]*session{}}
	s := &session{key: "test"}
	h.add(s)
	h.command(s, order("pin", "hook", "goal"))
	if s.profile.Career.level() != 12 || s.profile.Career.Pinned != "hook" {
		t.Fatal("level 12 target")
	}
	runHookRedline(t, &h, s)
	h.command(s, order("research", "hook", "learn"))
	if !s.profile.Career.eligible("hook") || s.profile.Career.Cores != 0 {
		t.Fatal("research")
	}
	h.command(s, order("build", "hook", "early"))
	if s.profile.Career.Hooks != 0 {
		t.Fatal("missing circuit")
	}
	runHookDepot(t, &h, s)
	h.command(s, order("build", "hook", "make"))
	if s.profile.Career.Hooks != 1 || s.profile.Career.Circuits != 0 {
		t.Fatal("craft")
	}
	h.command(s, Input{Join: true, Real: true, Grapple: true})
	r := h.roomFor(s)
	p := r.Players[s.id]
	if !p.Grapple || s.profile.Career.Hooks != 0 {
		t.Fatal("deploy")
	}
	r.eliminate(p)
	h.publish()
	if s.profile.Career.Hooks != 0 || !s.profile.Career.eligible("hook") {
		t.Fatal("loss invalidated research")
	}
}

func runHookRedline(t *testing.T, h *hub, s *session) {
	t.Helper()
	h.command(s, Input{Join: true, Real: true, Mission: 2})
	r := h.roomFor(s)
	p := r.Players[s.id]
	p.input = Input{Boost: true, Right: true, Assist: true}
	for range hz * 30 {
		if p.Status != "live" {
			break
		}
		if p.Cores > 0 {
			p.input = Input{Boost: true, Left: true, Use: true}
		}
		h.tick()
	}
	if p.Status != "banked" || s.profile.Career.level() != 13 || s.profile.Career.Cores != 2 || s.profile.Career.Scrap < 2 {
		t.Fatal("Redline", p.Status, p.Point, s.profile.Career)
	}
}
func runHookDepot(t *testing.T, h *hub, s *session) {
	t.Helper()
	h.command(s, Input{Join: true, Real: true, Mission: 1})
	r := h.roomFor(s)
	p := r.Players[s.id]
	for _, district := range r.Chart {
		for _, site := range district.Sites {
			if site.ID == "machine_depot" {
				p.Point = site.Panel
			}
		}
	}
	p.input = Input{Use: true}
	for range stationTicks {
		r.operate(p)
	}
	if p.Parts.Circuits != 1 || r.Tier != mines {
		t.Fatal("depot")
	}
	p.Point = r.Gates[0].Point
	for range holdTicks {
		h.tick()
	}
	if p.Status != "banked" || s.profile.Career.Circuits != 1 {
		t.Fatal("lost circuit", p.Status)
	}
}
