// Project only the local terrain and nearby objects into each pilot's feed.
package main

import "math"

const (
	viewWidth  = 160
	viewHeight = 90
)

type frame struct {
	Boss      *BossHUD
	Pines     []Pine
	Chunks    []Chunk
	ArmorShop []plate
	Shots     []Shot
	Blasts    []Blast
	Gore      []GoreEvent
	Compact   bool
	Biomes    []string
	Sites     []Site
	Online    int
	Contracts []Contract

	Suits []Suit

	Caches                            []Cache
	Reach                             float64
	Cores                             []Point
	CoreValue, ChargeTicks, DashDelay int
	Profile
	ID                   string
	Seed                 uint64
	Rows                 []string
	CoreHint, Carrier    *Point
	Drones               []Drone
	Ore                  []Point
	Players              map[string]*Pilot
	Exit                 Gate
	Origin, Size         Point
	Gates                []Gate
	Hz, HoldTicks, Ticks int
}

func (w World) nearest(p Point) Gate {
	if len(w.Gates) == 0 {
		return Gate{}
	}
	best := w.Gates[0]
	for _, g := range w.Gates[1:] {
		if p.distance(g.Point) < p.distance(best.Point) {
			best = g
		}
	}
	return best
}

func visible(points []Point, x, y int) []Point {
	out := make([]Point, 0, 16)
	for _, p := range points {
		if math.Abs(p.X-float64(x+viewWidth/2)) < viewWidth/2+4 && math.Abs(p.Y-float64(y+viewHeight/2)) < viewHeight/2+4 {
			out = append(out, p)
		}
	}
	return out
}

func (r *Raid) snapshot(id string, profile Profile) frame {
	me := r.Players[id]
	focus := r.Starts[0]
	switch me.Status {
	case "live":
		focus = me.Point
	case "spectating":
		focus = r.resolveWatch(me)
	}
	x := min(r.W-viewWidth, max(0, int(focus.X)-viewWidth/2))
	y := min(r.H-viewHeight, max(0, int(focus.Y)-viewHeight/2))
	rows := make([]string, viewHeight)
	for i, row := range r.Rows[y : y+viewHeight] {
		rows[i] = string(row[x : x+viewWidth])
	}
	var sites []Site
	for _, s := range r.Sites {
		if s.distance(focus) < 155 {
			sites = append(sites, s)
		}
	}
	local := map[string]*Pilot{id: r.Players[id]}
	online := 0
	for key, p := range r.Players {
		if p.Status == "live" {
			online++
			if focus.distance(p.Point) < 190 {
				local[key] = p
			}
		}
	}
	shots, blasts := r.visibleShots(focus)
	return frame{Boss: r.bossHUD(), Pines: r.forest(x, y), Chunks: r.localChunks(focus),
		ArmorShop: armorShop, Shots: shots, Blasts: blasts, Gore: r.visibleGore(focus),
		Sites: sites, Online: online, Compact: r.Compact, Biomes: r.Biomes, Contracts: contracts,
		Suits: suits, Caches: r.nearbyCaches(x, y), CoreHint: nearestPoint(r.Cores, focus), Carrier: r.nearestCarrier(id, focus),
		Reach: hookReach, Profile: profile, ID: id, Seed: r.Seed, Rows: rows, Origin: Point{float64(x), float64(y)},
		Size: Point{float64(r.W), float64(r.H)}, Players: local, Exit: r.nearest(focus), Gates: r.Gates,
		Cores: visible(r.Cores, x, y), CoreValue: coreValue, ChargeTicks: chargeTicks, DashDelay: dashDelay,
		Drones: visibleDrones(r.Drones, x, y), Ore: visible(r.Ore, x, y), Hz: hz, HoldTicks: holdTicks, Ticks: r.Ticks}
}

func nearestPoint(points []Point, focus Point) *Point {
	if len(points) == 0 {
		return nil
	}
	best := points[0]
	for _, p := range points[1:] {
		if focus.distance(p) < focus.distance(best) {
			best = p
		}
	}
	return &best
}

func (r *Raid) nearestCarrier(self string, focus Point) *Point {
	var best *Point
	for key, p := range r.Players {
		if key == self || p.Status != "live" || p.Cores == 0 {
			continue
		}
		if best == nil || focus.distance(p.Point) < focus.distance(*best) {
			pt := p.Point
			best = &pt
		}
	}
	return best
}
