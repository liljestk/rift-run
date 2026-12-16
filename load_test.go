// CPU-only fixed-step workload with twenty active clients and serialized local views.
package main

import (
	"strconv"
	"testing"
)

func BenchmarkFrontier(b *testing.B) {
	h := hub{raid: newRaid(42), clients: make(map[string]*session)}
	for i := range capacity {
		id := strconv.Itoa(i)
		s := &session{id: id}
		h.clients[id] = s
		h.raid.Players[id] = &Pilot{Status: "ready"}
		h.command(s, Input{Join: true, Fire: true, Aim: Point{float64(spawnX + i*district + 50), spawnY}})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.tick()
	}
}
