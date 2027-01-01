package main

import "testing"

func qualified(p Profile) Profile {
	p.Career.RealXP = workshop.Thresholds[maxLevel-1]
	p.Career.Stations = [stationCount]uint8{maxStationLv, maxStationLv, maxStationLv, maxStationLv}
	for i := range p.Career.Research {
		p.Career.Research[i] = true
	}
	return p
}

func TestRankCurve(t *testing.T) {
	var p Profile
	result := outcome{Report: RunReport{Real: true, Outcome: "extracted", Bonus: 3}}
	for i := range 2 {
		p.apply(reservation{Real: true}, result)
		if p.Career.level() != i+1 || p.XP != 0 {
			t.Fatal("incorrect rank")
		}
	}
}
