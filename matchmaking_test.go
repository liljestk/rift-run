package main

import (
	"strconv"
	"testing"
)

func TestAdmissionWindow(t *testing.T) {
	for _, mode := range []int{0, 1} {
		pool := newRooms(30)
		in := Input{Mode: mode}
		pool.join("a", &Pilot{Status: "live"}, in)
		first := pool.locate("a")
		first.Ticks = formatFor(mode == 1).AdmitSeconds * hz
		pool.join("b", &Pilot{Status: "live"}, in)
		if pool.locate("b") != first {
			t.Fatal("refused exact deadline", mode)
		}
		first.Ticks--
		pool.join("c", &Pilot{Status: "live"}, in)
		second := pool.locate("c")
		if second == first || second.Ticks != formatFor(mode == 1).Seconds*hz {
			t.Fatal("late arrival", mode)
		}
		first.Ticks++
		pool.join("d", &Pilot{Status: "live"}, in)
		if pool.locate("d") != first {
			t.Fatal("did not prefer populated room")
		}
		pool.join("e", &Pilot{Status: "live"}, Input{Mode: mode, Real: true})
		if !pool.locate("e").Real || pool.locate("e") == first {
			t.Fatal("mixed rules")
		}
	}
}

func TestRoomCapacityAndDisposal(t *testing.T) {
	for _, mode := range []int{0, 1} {
		pool := newRooms(50)
		count := formatFor(mode == 1).Capacity
		for i := range count + 1 {
			pool.join(strconv.Itoa(i), &Pilot{Status: "live"}, Input{Mode: mode})
		}
		if len(pool.active) != 2 || pool.active[0].occupancy() != count {
			t.Fatal("capacity", mode)
		}
		if mode == 0 && (pool.active[0].W != 6*district || pool.active[1].W != 8*district) {
			t.Fatal("sizing")
		}
		r := pool.active[0]
		for _, p := range r.Players {
			p.Status = "lost"
		}
		r.Players["0"].Status = "spectating"
		pool.prune()
		if pool.locate("0") != r || pool.locate("1") != pool.lobby {
			t.Fatal("watcher or debrief evicted")
		}
		r.Players["0"].Status = "lost"
		pool.prune()
		if len(pool.active) != 1 || pool.locate("0") != pool.lobby {
			t.Fatal("idle room retained")
		}
	}
}

func TestOfflineLateArrival(t *testing.T) {
	h := newP2PHub(2)
	for _, id := range []string{"a", "b"} {
		if err := h.addPeer(id, id); err != nil {
			t.Fatal(err)
		}
		h.submit(id, Input{Join: true, Real: true})
		h.step()
		r := h.pool.locate(id)
		if r.Ticks != 1500*hz-1 || !r.Real {
			t.Fatal("incorrect offline timer")
		}
		r.Ticks = 1199 * hz
	}
	if len(h.pool.active) != 2 {
		t.Fatal("late offline player joined old raid")
	}
}
