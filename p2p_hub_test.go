package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestP2PCapacityLimit(t *testing.T) {
	h := newP2PHub(100)
	for i := 0; i < p2pCapacity; i++ {
		id := "p" + string(rune('a'+i))
		if err := h.addPeer(id, "Pilot"); err != nil {
			t.Fatalf("peer %d failed: %v", i, err)
		}
	}
	err := h.addPeer("overflow", "Extra")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "full") {
		t.Fatalf("expected room full error, got %v", err)
	}
	h.removePeer("pa")
	if err := h.addPeer("overflow", "Extra"); err != nil {
		t.Fatalf("expected join after remove, got %v", err)
	}
}

func TestP2PShopDisabled(t *testing.T) {
	h := newP2PHub(101)
	if err := h.addPeer("p1", "Scout"); err != nil {
		t.Fatal(err)
	}
	h.peers["p1"].profile.Bank = 100
	h.submit("p1", Input{Buy: 2})
	h.submit("p1", Input{BuyArmor: 1})
	h.step()
	p := h.peers["p1"].profile
	if p.Stash[2] != 0 || p.Locker[0] != 0 {
		t.Fatalf("shop should be disabled in p2p: stash=%d locker=%d", p.Stash[2], p.Locker[0])
	}
}

func TestP2PNoProgressionOnExtract(t *testing.T) {
	h := newP2PHub(102)
	if err := h.addPeer("p1", "Runner"); err != nil {
		t.Fatal(err)
	}
	h.submit("p1", Input{Join: true, Gear: 5, Suit: 1, Armor: outfit{1, 0, 0}})
	h.step()
	r := h.pool.locate("p1")
	pilot := r.Players["p1"]
	if pilot == nil || pilot.Status != "live" {
		t.Fatalf("expected live pilot, got %+v", pilot)
	}
	if pilot.Gear >= 2 || pilot.Armor != (outfit{}) {
		t.Fatalf("p2p must deploy loaners only: gear=%d armor=%v", pilot.Gear, pilot.Armor)
	}
	pilot.Cargo = 7
	pilot.Bag = []int{4}
	pilot.Ammo = []Magazine{{Loaded: 6, Reserve: 12}}
	pilot.Point = r.Gates[0].Point
	pilot.Hold = holdTicks - 1
	h.submit("p1", Input{Use: true})
	frames := h.step()
	if len(frames) == 0 {
		t.Fatal("expected snapshot frame after extraction")
	}
	if pilot.Status != "banked" || pilot.Report == nil {
		t.Fatalf("expected banked with report, got status=%s report=%+v", pilot.Status, pilot.Report)
	}
	prof := h.peers["p1"].profile
	if prof.Bank != 0 || prof.Earned != 0 || prof.Runs != 0 || prof.Stash[4] != 0 {
		t.Fatalf("p2p must not persist progression: %+v", prof)
	}
	var snap map[string]any
	if err := json.Unmarshal(frames["p1"][len(frames["p1"])-1], &snap); err != nil {
		t.Fatalf("invalid snapshot json: %v", err)
	}
}

func TestP2PDisconnectDropsPack(t *testing.T) {
	h := newP2PHub(103)
	if err := h.addPeer("p1", "Host"); err != nil {
		t.Fatal(err)
	}
	if err := h.addPeer("p2", "Guest"); err != nil {
		t.Fatal(err)
	}
	h.submit("p1", Input{Join: true})
	h.submit("p2", Input{Join: true})
	h.step()
	r := h.pool.locate("p2")
	guest := r.Players["p2"]
	guest.Cargo = 3
	guest.Bag = []int{4}
	guest.Ammo = []Magazine{{Loaded: 6, Reserve: 12}}
	cachesBefore := len(r.Caches)
	h.removePeer("p2")
	if r.Players["p2"] != nil {
		t.Fatal("expected disconnected peer removed")
	}
	if len(r.Caches) <= cachesBefore {
		t.Fatal("expected disconnected peer pack dropped as cache")
	}
}

func TestP2PLootQueueIsolation(t *testing.T) {
	h := newP2PHub(104)
	if err := h.addPeer("p1", "Looter"); err != nil {
		t.Fatal(err)
	}
	h.submit("p1", Input{Join: true, Real: true, SectorID: "outer_ridge"})
	h.step()
	r := h.pool.locate("p1")
	p := r.Players["p1"]
	r.containers = []lootContainer{{
		ID: 55, Kind: "toolbox", Point: p.Point,
		Items: []packItem{makeLootPackItem("scrap_steel", 1), makeLootPackItem("copper_wiring", 1)},
	}}
	// Queue more than p2pLootLimit clicks; bounded FIFO drains slot 0 twice.
	for range p2pLootLimit + 3 {
		h.submit("p1", Input{LootAction: "take", LootContainer: 55, LootSlot: 0})
	}
	if len(h.peers["p1"].loot) != p2pLootLimit {
		t.Fatalf("loot queue exceeded bound: got %d want %d", len(h.peers["p1"].loot), p2pLootLimit)
	}
	h.step()
	if len(p.pilotM2.pack.Items) != 2 || len(r.containers) != 0 {
		t.Fatalf("rapid loot clicks did not drain cleanly: pack=%+v cont=%+v", p.pilotM2.pack.Items, r.containers)
	}
	// LootAction submitted after Leave must NOT clobber Leave.
	h.submit("p1", Input{Leave: true})
	h.submit("p1", Input{LootAction: "drop", PackSlot: 0})
	if h.peers["p1"].action == nil || !h.peers["p1"].action.Leave {
		t.Fatalf("LootAction clobbered Leave action: %+v", h.peers["p1"].action)
	}
}
