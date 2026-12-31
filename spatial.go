// 1D X-bucket spatial index for drones and reusable scratch buffers for per-tick queries.
package main

const (
	droneBucketShift = 5
	droneBucketSize  = 1 << droneBucketShift
)

type droneIndex struct {
	buckets [][]int
	dirty   bool
	count   int
}

func (r *Raid) markDronesDirty() {
	r.droneGrid.dirty = true
}

func (r *Raid) ensureDroneGrid() {
	g := &r.droneGrid
	if !g.dirty && g.count == len(r.Drones) && len(g.buckets) > 0 {
		return
	}
	n := r.W>>droneBucketShift + 1
	if cap(g.buckets) < n {
		g.buckets = make([][]int, n)
	} else {
		g.buckets = g.buckets[:n]
		for i := range g.buckets {
			g.buckets[i] = g.buckets[i][:0]
		}
	}
	for i := range r.Drones {
		b := int(r.Drones[i].X) >> droneBucketShift
		if b < 0 {
			b = 0
		} else if b >= n {
			b = n - 1
		}
		g.buckets[b] = append(g.buckets[b], i)
	}
	g.dirty = false
	g.count = len(r.Drones)
}

func (r *Raid) droneBucketRange(minX, maxX float64) (int, int) {
	r.ensureDroneGrid()
	hi := len(r.droneGrid.buckets) - 1
	b0 := max(0, min(hi, int(minX)>>droneBucketShift))
	b1 := max(0, min(hi, int(maxX)>>droneBucketShift))
	return b0, b1
}

// forEachDroneX visits every drone whose X bucket overlaps [minX, maxX].
// Returning false from fn stops iteration early.
func (r *Raid) forEachDroneX(minX, maxX float64, fn func(i int, d *Drone) bool) {
	b0, b1 := r.droneBucketRange(minX, maxX)
	for b := b0; b <= b1; b++ {
		for _, idx := range r.droneGrid.buckets[b] {
			if !fn(idx, &r.Drones[idx]) {
				return
			}
		}
	}
}
