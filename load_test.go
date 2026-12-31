// CPU-only fixed-step workload with twenty active clients and serialized local views.
package main

import (
	"strconv"
	"testing"
)

func BenchmarkFrontier(b *testing.B) { benchPilots(b, false) }
func BenchmarkElements(b *testing.B) { benchPilots(b, true) }
func benchPilots(b *testing.B, elements bool) {
	h := hub{store: testLedger(b), pool: newRooms(42), clients: make(map[string]*session)}
	for i := range capacity {
		id := strconv.Itoa(i)
		s := &session{id: id, key: id}
		h.clients[id] = s
		h.pool.lobby.Players[id] = &Pilot{Status: "ready"}
		h.command(s, Input{Join: true, Fire: true, Posting: news(h.currentTime()).Current.ID,
			Aim: Point{float64(spawnX + i%defaultDistricts*district + 50), spawnY}})
		if elements {
			h.roomFor(s).Players[id].input.Element = 1 + i%4
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.tick()
	}
}
