// Mission events: buried exposure, the named elite, power cells, collapse and guardian credit.
package main

import "testing"

func missionPilot(t *testing.T, r *Raid, id, contract string, at Point) *Pilot {
	t.Helper()
	p := deploy(Input{Mission: siteContract(t, contract)}, Profile{})
	p.Point = at
	r.Players[id] = &p
	return &p
}

func TestBuriedExposure(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	var cache Cache
	for _, c := range r.Caches {
		if c.buried {
			cache = c
			break
		}
	}
	if !cache.buried {
		t.Fatal("no buried cache in Frontier")
	}
	// Keep one buried cache so the fallback rule is deterministic.
	r.Caches = []Cache{cache}
	digger := missionPilot(t, r, "1", "buried_treasure", Point{cache.X, cache.Y - 3})
	far := missionPilot(t, r, "2", "buried_treasure", Point{cache.X + shareRadius + 30, cache.Y})
	r.equipment(far)
	if far.Standby {
		t.Fatal("buried cache unavailable before exposure")
	}
	r.clearBox(int(cache.X)-1, int(cache.X)+1, int(cache.Y)-1, int(cache.Y)+1)
	for range 3 {
		r.Ticks = hz * 10
		r.stepMissions()
	}
	r.equipment(digger)
	if digger.credits.exposed != 1 || digger.Bonus != contracts[digger.Mission].Bonus {
		t.Fatal("exposure credit", digger.credits.exposed, digger.Bonus)
	}
	r.equipment(far)
	if !far.Standby || far.credits.exposed != 0 {
		t.Fatal("far pilot credited or blocked", far.kit)
	}
}

func TestEliteBounty(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	index := -1
	for i, d := range r.Drones {
		if d.Elite != "" {
			if index >= 0 {
				t.Fatal("more than one elite")
			}
			index = i
		}
	}
	if index < 0 || r.Drones[index].MaxHP != specFor(r.Drones[index].Kind).HP*eliteHealth {
		t.Fatal("missing or weak elite")
	}
	elite := r.Drones[index]
	r.crushUnderGate(Gate{Point: Point{elite.X, elite.Y - gateBaseY + .5}}, map[*Pilot]bool{})
	if !r.eliteAlive() {
		t.Fatal("gate crushed the elite")
	}
	hunter := missionPilot(t, r, "1", "bounty", Point{elite.X + 5, elite.Y})
	far := missionPilot(t, r, "2", "bounty", Point{elite.X + shareRadius + 60, elite.Y})
	for i, d := range r.Drones {
		if d.Elite != "" {
			r.damageDrone(i, d.HP, hunter)
			break
		}
	}
	r.equipment(hunter)
	r.equipment(far)
	if !hunter.credits.elite || hunter.Bonus != contracts[hunter.Mission].Bonus {
		t.Fatal("killer missed bounty")
	}
	if !far.Standby || far.Bonus != 0 {
		t.Fatal("far pilot should fall back to kills")
	}
	if room(94, true).eliteAlive() {
		t.Fatal("Vault Run crowned an elite")
	}
}

func TestPowerDelivery(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	if r.power == nil {
		t.Fatal("missing power cell route")
	}
	courier := missionPilot(t, r, "1", "high_voltage", r.power.Cell)
	other := missionPilot(t, r, "2", "salvage", r.power.Cell)
	if r.snapshot("1").Power == nil || r.snapshot("2").Power != nil {
		t.Fatal("power route shown to the wrong pilot")
	}
	r.stepMissions()
	if !courier.Cell || other.Cell {
		t.Fatal("cell pickup", courier.Cell, other.Cell)
	}
	courier.Point = r.power.Receiver
	r.stepMissions()
	r.stepMissions()
	r.equipment(courier)
	if courier.Cell || !courier.credits.delivered || courier.Bonus != contracts[courier.Mission].Bonus {
		t.Fatal("delivery", courier.kit)
	}
	if r.snapshot("1").Power != nil {
		t.Fatal("delivered pilot still sees the route")
	}
	vault := room(94, true)
	p := missionPilot(t, vault, "1", "high_voltage", vault.Starts[0])
	vault.equipment(p)
	if !p.Standby {
		t.Fatal("Vault Run delivery should use the fallback")
	}
}

func TestMissionOnlyCargoExtracts(t *testing.T) {
	r := sizedRaid(94, false, true, 4)
	p := missionPilot(t, r, "1", "high_voltage", r.Gates[0].Point)
	if r.exitID(p) != 0 {
		t.Fatal("empty pilot may extract")
	}
	p.Bonus = contracts[p.Mission].Bonus
	if r.exitID(p) == 0 {
		t.Fatal("mission-only progress blocked extraction")
	}
}

func TestCollapseAndGuardianCredit(t *testing.T) {
	r := regionalRaid(94, roomKey{true, false, depths, "", 0}, 4)
	depot := stationByID(t, r, "machine_depot")
	near := missionPilot(t, r, "1", "demolition", Point{depot.X + 10, depot.Y})
	far := missionPilot(t, r, "2", "demolition", Point{depot.X + collapseRadius + 30, depot.Y})
	r.collapseDeck(depot)
	r.equipment(near)
	r.equipment(far)
	if near.Bonus != contracts[near.Mission].Bonus || !far.Standby {
		t.Fatal("collapse credit", near.kit, far.kit)
	}
	near.Stage = 4
	r.creditBoss(near, 500)
	for i, d := range r.Drones {
		if isGuardian(d.Kind) {
			r.damageDrone(i, d.HP+2000, near)
			break
		}
	}
	r.equipment(near)
	if !near.credits.guardian || !near.StageDone || r.guardianAlive() {
		t.Fatal("guardian stage", near.campaignRun)
	}
}
