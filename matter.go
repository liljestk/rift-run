package main

import "slices"

const (
	water     = 1
	frost     = 2
	flame     = 3
	gust      = 4
	lava      = 5
	steam     = 6
	hail      = 7
	maxVolume = 48000
	maxActive = 1800
)

type phase struct{ kind, expires int }
type matterField struct {
	volume         map[cell]phase
	buckets        map[cell]map[cell]struct{}
	fuel           map[cell]bool
	occupants      map[string]*Pilot
	dirty          map[cell]bool
	queue          []cell
	tick           int
	blizzardQuench bool
	emitters       []emitter
	strikes        []impact
	layers         []stratum
}
type strip struct{ X, Y, Width, Kind, Life int }

func newMatter() *matterField {
	return &matterField{fuel: map[cell]bool{}, volume: map[cell]phase{}, buckets: map[cell]map[cell]struct{}{}, dirty: map[cell]bool{}}
}
func tile(p Point) cell             { return cell{int(p.X), int(p.Y)} }
func bucketKey(a cell) cell         { return cell{a.x >> 5, a.y >> 5} }
func (a cell) center() Point        { return Point{float64(a.x) + .5, float64(a.y) + .5} }
func (a cell) offset(x, y int) cell { return cell{a.x + x, a.y + y} }
func (w World) substance(a cell) int {
	if w.matterField == nil {
		return 0
	}
	return w.volume[a].kind
}
func (w World) wet(at Point) bool {
	k := w.substance(tile(at))
	return k == water || k == lava
}

func (f *matterField) indexAdd(a cell) {
	if f.buckets == nil {
		f.buckets = map[cell]map[cell]struct{}{}
	}
	k := bucketKey(a)
	if f.buckets[k] == nil {
		f.buckets[k] = map[cell]struct{}{}
	}
	f.buckets[k][a] = struct{}{}
}

func (f *matterField) indexDel(a cell) {
	if b := f.buckets[bucketKey(a)]; b != nil {
		delete(b, a)
		if len(b) == 0 {
			delete(f.buckets, bucketKey(a))
		}
	}
}

func (f *matterField) enqueue(a cell) {
	if f.volume[a].kind != 0 && !f.dirty[a] && len(f.queue) < maxVolume {
		f.dirty[a] = true
		f.queue = append(f.queue, a)
	}
}

var cardinal = [...]cell{{0, 1}, {1, 0}, {-1, 0}, {0, -1}}

func (f *matterField) disturb(a cell) {
	f.enqueue(a)
	for _, v := range cardinal {
		f.enqueue(a.offset(v.x, v.y))
	}
}

// seedFluid populates still worldgen fluids into volume and spatial buckets without waking the queue.
func (w *World) seedFluid(a cell, k int) bool {
	if w.matterField == nil || k == 0 || a.x < 1 || a.y < 1 || a.x >= w.W-1 || a.y >= w.H-1 || w.Rows[a.y][a.x] != '.' {
		return false
	}
	if w.volume[a].kind == 0 && len(w.volume) >= maxVolume {
		return false
	}
	w.volume[a] = phase{k, 0}
	w.indexAdd(a)
	return true
}

func (w *World) change(a cell, k, life int) bool {
	if w.matterField == nil || a.x < 1 || a.y < 1 || a.x >= w.W-1 || a.y >= w.H-1 {
		return false
	}
	old := w.volume[a].kind
	if old == 0 && (k == 0 || len(w.volume) >= maxVolume) {
		return false
	}
	if old == frost {
		w.Rows[a.y][a.x] = '.'
	}
	if k == 0 {
		delete(w.volume, a)
		w.indexDel(a)
	} else {
		if w.Rows[a.y][a.x] != '.' {
			return false
		}
		expiry := 0
		if life > 0 {
			expiry = w.tick + life
		}
		w.volume[a] = phase{k, expiry}
		w.indexAdd(a)
		if k == frost {
			w.Rows[a.y][a.x] = '#'
		}
	}
	w.disturb(a)
	return true
}

func (w *World) breach(at Point, radius int) {
	if w.matterField == nil {
		return
	}
	for y := max(1, int(at.Y)-radius-2); y <= min(w.H-2, int(at.Y)+radius+2); y++ {
		for x := max(1, int(at.X)-radius-2); x <= min(w.W-2, int(at.X)+radius+2); x++ {
			a := cell{x, y}
			if w.volume[a].kind == frost && w.Rows[y][x] == '.' {
				w.change(a, water, 0)
			}
			w.enqueue(a)
		}
	}
}

func (w *World) stepVolume() {
	if w.matterField == nil {
		return
	}
	w.tick++
	if w.Real && w.tick%2 != 0 {
		return
	}
	n := min(len(w.queue), maxActive)
	for _, a := range w.queue[:n] {
		delete(w.dirty, a)
		w.updatePhase(a)
	}
	w.queue = w.queue[n:]
}

func (w *World) updatePhase(a cell) {
	v := w.volume[a]
	if v.kind == 0 {
		return
	}
	if v.kind == frost && (w.Rows[a.y][a.x] != '#' || v.expires <= w.tick) {
		w.change(a, water, 0)
		return
	}
	if v.expires > 0 {
		if v.kind == flame && w.blizzardQuench && w.surfaceExposed(a.center()) {
			v.expires--
			w.volume[a] = v
		}
		if v.expires <= w.tick {
			w.change(a, 0, 0)
		} else {
			w.enqueue(a)
		}
		return
	}
	if v.kind == lava && w.tick%6 != 0 {
		w.enqueue(a)
		return
	}
	if !w.quench(a, v.kind) {
		w.flow(a, v.kind)
	}
}

func (w World) hasNearbyDrop(a cell, dx int) bool {
	for step := 1; step <= 3; step++ {
		side := a.offset(dx*step, 0)
		if !w.freeLiquid(side) {
			return false
		}
		if w.freeLiquid(side.offset(0, 1)) {
			return true
		}
	}
	return false
}

func (w *World) flow(a cell, k int) {
	if w.transferLiquid(a, a.offset(0, 1), k) {
		return
	}
	dir := 1 - 2*((a.x+a.y+w.tick/2)%2)
	backed := w.substance(a.offset(0, -1)) == k
	for _, dx := range []int{dir, -dir} {
		if (backed || w.hasNearbyDrop(a, dx)) && w.transferLiquid(a, a.offset(dx, 0), k) {
			return
		}
	}
}

func (w World) freeLiquid(a cell) bool {
	return a.x > 0 && a.x < w.W-1 && a.y > 0 && a.y < w.H-1 && w.Rows[a.y][a.x] == '.' && w.volume[a].kind == 0
}
func (w *World) transferLiquid(a, b cell, k int) bool {
	if !w.freeLiquid(b) {
		return false
	}
	w.change(a, 0, 0)
	w.change(b, k, 0)
	return true
}

func (w *World) quench(a cell, k int) bool {
	if k != water {
		return false
	}
	for _, d := range cardinal {
		b := a.offset(d.x, d.y)
		switch w.substance(b) {
		case flame:
			w.change(b, 0, 0)
		case lava:
			w.change(b, 0, 0)
			if !w.protected(b) {
				w.Rows[b.y][b.x] = '#'
			}
		default:
			continue
		}
		w.change(a, steam, content.Elements.SteamTicks)
		return true
	}
	return false
}

func (w World) appendBucketStrips(out []strip, bucket map[cell]struct{}, x, y, x1, y1 int) []strip {
	for a := range bucket {
		if a.x < x || a.y < y || a.x > x1 || a.y > y1 {
			continue
		}
		v := w.volume[a]
		if v.kind == 0 || (a.x > x && w.volume[a.offset(-1, 0)] == v) {
			continue
		}
		n := 1
		for a.x+n <= x1 && w.volume[a.offset(n, 0)] == v {
			n++
		}
		out = append(out, strip{a.x, a.y, n, v.kind, max(0, v.expires-w.tick)})
	}
	return out
}

func (w World) nearbyMatter(x, y int) []strip {
	if w.matterField == nil || len(w.volume) == 0 {
		return nil
	}
	x1, y1 := x+viewWidth-1, y+viewHeight-1
	var out []strip
	for by := max(0, y) >> 5; by <= max(0, y1)>>5; by++ {
		for bx := max(0, x) >> 5; bx <= max(0, x1)>>5; bx++ {
			if b := w.buckets[cell{bx, by}]; len(b) > 0 {
				out = w.appendBucketStrips(out, b, x, y, x1, y1)
			}
		}
	}
	slices.SortFunc(out, func(a, b strip) int { return (a.Y-b.Y)*w.W + a.X - b.X })
	return out
}
