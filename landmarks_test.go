package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestFrontierSurvey(t *testing.T) {
	for seed := range uint64(1000) {
		n := []int{4, 6, 8}[seed%3]
		w := buildWorld(seed, false, true, n)
		if w.Seed != seed {
			t.Fatal("unexpected retry", seed, w.Seed)
		}
		if len(w.Chart) != n {
			t.Fatal("missing districts", seed)
		}
		seen := map[string]bool{}
		for i, area := range w.Chart {
			seen[area.Name] = true
			checkSupplies(t, w, i, area)
		}
		if len(seen) != 4 {
			t.Fatal("missing template", seed)
		}
		checkStarts(t, w)
		checkApproaches(t, w)
		for _, g := range w.Gates {
			if w.solid(g.X, g.Y) {
				t.Fatal("blocked exit", seed)
			}
		}
	}
}

func checkSupplies(t *testing.T, w World, i int, area districtSurvey) {
	t.Helper()
	for _, site := range area.Sites {
		if int(site.X)/district != i || w.solid(site.X, site.Y) || !w.solid(site.X, site.Y+1.5) {
			t.Fatal("bad landmark", w.Seed, site)
		}
		found := slices.ContainsFunc(w.Caches, func(c Cache) bool {
			if c.Point != site.Point || c.Amber <= 0 {
				return false
			}
			if c.Gear == -1 {
				return c.Parts != (parts{})
			}
			return c.Gear >= legacy && c.Gear < storageSize && tools[c.Gear].Pattern <= realWeaponMaxGrade(w.Tier)
		})
		if !found {
			t.Fatal("missing supply", w.Seed, site)
		}
	}
}

func TestSurveyIndependentOfLoot(t *testing.T) {
	a := newRaid(44)
	b := gameRoom(44, false, true)
	if !reflect.DeepEqual(a.Chart, b.Chart) || reflect.DeepEqual(a.Chart, newRaid(5).Chart) {
		t.Fatal("unexpected layout rotation")
	}
	if room(44, true).Chart != nil {
		t.Fatal("Frontier sites in Vault")
	}
	var f feed
	p := deploy(Input{}, Profile{})
	a.Players["1"] = &p
	first := f.publish(a, "1", &Profile{}, false, false)
	if len(first[1].Chart) != defaultDistricts || f.publish(a, "1", &Profile{}, false, false)[0].Chart != nil {
		t.Fatal("map delivery")
	}
}

func TestExcavationReward(t *testing.T) {
	r := gameRoom(5, false, true)
	for _, area := range r.Chart {
		for _, site := range area.Sites {
			if site.ID != "research_bunker" {
				continue
			}
			for y := roadY; y <= roadY+3; y++ {
				if !r.solid(site.X, float64(y)) {
					t.Fatal("unsealed roof")
				}
			}
			r.dig(Point{site.X, float64(roadY) + 1.5})
			r.dig(Point{site.X, float64(roadY) + 3.5})
			for y := roadY; y <= roadY+3; y++ {
				if r.solid(site.X, float64(y)) {
					t.Fatal("breach stayed closed")
				}
			}
			p := deploy(Input{}, Profile{})
			p.Point = site.Point
			r.pickup(&p)
			if p.Cargo < 3 || (p.Gear < legacy && p.Parts == (parts{})) {
				t.Fatal("no bunker reward")
			}
			return
		}
	}
	t.Fatal("no bunker")
}
