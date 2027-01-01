// Organic surface-to-underground entryways for Sector sandboxes and
// non-diggable BFS + interior landing ledge verification down into Stratum 3.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	entrywayStepMaxY     = 9
	entrywayClimbReachY  = 12
	entrywayClimbReachX  = 4
	entrywayCorridorHalf = 4
	entrywayBFSPadX      = 64
	entrywayBFSPadY      = 18
)

var entrywayKinds = []string{
	"mine_adit",
	"highway_sinkhole",
	"canyon_fissure",
	"bunker_stairwell",
}

type entrywayLanding struct {
	kind        string
	cx, y, side int
}

func (w *World) carveSectorEntryways(rng *rand.Rand, sec sectorDef) []entrywayLanding {
	w.Entryways = nil
	anchors := []struct{ x, depth int }{
		{640, 625},
		{2020, 650},
		{2280, 665},
		{3400, 645},
	}
	count := 4
	if sec.Chapter == 1 && rng.IntN(2) == 0 {
		count = 3
	}
	var landings []entrywayLanding
	for i := range count {
		a := anchors[i]
		sx := a.x + rng.IntN(13) - 6
		sy := w.findSurfaceAirY(sx)
		kind := entrywayKinds[(i+sec.Chapter)%len(entrywayKinds)]
		bottomY := a.depth + rng.IntN(40)
		drift := 18 + rng.IntN(20)
		if i%2 == 1 {
			drift = -drift
		}
		bx := max(80, min(w.W-80, sx+drift))
		e := entryway{Kind: kind, SurfaceX: sx, SurfaceY: sy, BottomX: bx, BottomY: bottomY}
		landings = append(landings, w.carveOneEntryway(rng, e)...)
		w.Entryways = append(w.Entryways, e)
	}
	return landings
}

func (w World) findSurfaceAirY(x int) int {
	for y := 80; y < stratum2Y; y++ {
		if w.Rows[y][x] != '.' {
			return max(80, y-2)
		}
	}
	return spawnY
}

func (w *World) carveOneEntryway(rng *rand.Rand, e entryway) []entrywayLanding {
	spanY := max(1, e.BottomY-e.SurfaceY)
	steps := max(10, spanY/3)
	// Clear a wide surface mouth so the entryway reads cleanly from above.
	w.clearBox(e.SurfaceX-7, e.SurfaceX+7, max(2, e.SurfaceY-10), e.SurfaceY+6)
	var landings []entrywayLanding
	lastLedgeY := e.SurfaceY
	side := 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx, cy := entrywayCenter(e, t)
		w.clearBox(cx-entrywayCorridorHalf, cx+entrywayCorridorHalf, cy-3, cy+3)
		if cy-lastLedgeY >= entrywayStepMaxY-1 || i == steps {
			landings = append(landings, entrywayLanding{kind: e.Kind, cx: cx, y: cy + 2, side: side})
			lastLedgeY = cy
			side = -side
		}
		if i%6 == 0 {
			w.decorateEntryway(rng, e.Kind, cx, cy)
		}
	}
	// Open a vaulted arrival chamber in Stratum 3 at BottomX/BottomY.
	w.carveEllipse(e.BottomX, e.BottomY, 18, 9)
	w.Torches = append(w.Torches,
		Point{float64(e.BottomX-9) + .5, float64(e.BottomY-2) + .5},
		Point{float64(e.BottomX+9) + .5, float64(e.BottomY-2) + .5})
	w.anchors[cell{e.BottomX, e.BottomY + 10}] = true
	return landings
}

// applyEntrywayLandings stamps all recorded interior ledges AFTER corridor
// carving, arrival ellipses, and underground tunnels finish so nothing erases them.
func (w *World) applyEntrywayLandings(landings []entrywayLanding) {
	for _, l := range landings {
		w.placeEntrywayLanding(l.kind, l.cx, l.y, l.side)
	}
}

func entrywayCenter(e entryway, t float64) (int, int) {
	sway := 0.0
	switch e.Kind {
	case "canyon_fissure":
		sway = math.Sin(t*math.Pi*3) * 14
	case "mine_adit":
		sway = math.Sin(t*math.Pi*1.5) * 8
	case "highway_sinkhole":
		sway = math.Cos(t*math.Pi*2) * 6
	}
	x := int(float64(e.SurfaceX) + float64(e.BottomX-e.SurfaceX)*t + sway)
	y := int(float64(e.SurfaceY) + float64(e.BottomY-e.SurfaceY)*t)
	return max(12, min(sectorWidth-13, x)), max(20, min(sectorHeight-20, y))
}

func (w *World) placeEntrywayLanding(kind string, cx, y, side int) {
	mat := byte('#')
	if kind == "mine_adit" || kind == "bunker_stairwell" || kind == "highway_sinkhole" {
		mat = 'b'
	}
	left := cx - entrywayCorridorHalf
	right := cx - 1
	if side > 0 {
		left = cx + 1
		right = cx + entrywayCorridorHalf
	}
	for x := left; x <= right; x++ {
		if x > 2 && x < w.W-3 && y > 2 && y < w.H-4 {
			w.Rows[y-2][x] = '.'
			w.Rows[y-1][x] = '.'
			w.Rows[y][x] = mat
		}
	}
	w.anchors[cell{left + (right-left)/2, y}] = true
	if kind == "mine_adit" && y > 8 {
		w.Torches = append(w.Torches, Point{float64(cx) + .5, float64(y-3) + .5})
	}
}

func (w *World) decorateEntryway(rng *rand.Rand, kind string, cx, cy int) {
	if kind == "mine_adit" || kind == "bunker_stairwell" {
		lx := cx - entrywayCorridorHalf - 1
		rx := cx + entrywayCorridorHalf + 1
		if lx > 2 && rx < w.W-3 && cy > 4 && cy+3 < w.H-4 {
			w.strut(lx, cy-3, cy+3)
			w.strut(rx, cy-3, cy+3)
		}
	}
	if rng.IntN(2) == 0 {
		tx := cx + rng.IntN(3) - 1
		w.Torches = append(w.Torches, Point{float64(tx) + .5, float64(cy-1) + .5})
	}
}

// isStandableLedgeCell reports whether (x, y) is a solid cell on a horizontal
// ledge (>= 2 adjacent solid cells with 2 tiles of open air directly above).
func (w World) isStandableLedgeCell(x, y int) bool {
	if x < 1 || x >= w.W-1 || y < 2 || y >= w.H-1 || w.Rows[y][x] == '.' {
		return false
	}
	if w.Rows[y-1][x] != '.' || w.Rows[y-2][x] != '.' {
		return false
	}
	leftOK := w.Rows[y][x-1] != '.' && w.Rows[y-1][x-1] == '.' && w.Rows[y-2][x-1] == '.'
	rightOK := w.Rows[y][x+1] != '.' && w.Rows[y-1][x+1] == '.' && w.Rows[y-2][x+1] == '.'
	return leftOK || rightOK
}

// entrywayLedgeYs returns sorted vertical positions of actual interior standable
// landing ledges inside the entryway corridor from SurfaceY to BottomY+4.
func (w World) entrywayLedgeYs(e entryway) []int {
	spanY := max(1, e.BottomY-e.SurfaceY)
	seen := make(map[int]bool)
	var ys []int
	for y := max(2, e.SurfaceY); y <= min(w.H-2, e.BottomY+4); y++ {
		t := min(1.0, float64(y-e.SurfaceY)/float64(spanY))
		cx, _ := entrywayCenter(e, t)
		for x := max(1, cx-entrywayCorridorHalf); x <= min(w.W-2, cx+entrywayCorridorHalf); x++ {
			if w.isStandableLedgeCell(x, y) && !seen[y] {
				seen[y] = true
				ys = append(ys, y)
				break
			}
		}
	}
	return ys
}

func (w World) hasClimbableLandingChain(e entryway) bool {
	ys := w.entrywayLedgeYs(e)
	if len(ys) == 0 || ys[0]-e.SurfaceY > entrywayClimbReachY || ys[len(ys)-1] < stratum3Y {
		return false
	}
	for i := 1; i < len(ys); i++ {
		if ys[i]-ys[i-1] > entrywayClimbReachY {
			return false
		}
	}
	return true
}

// hasNaturalEntrywayPath confirms both a continuous chain of standable interior
// landing ledges (<= 12 vertical tiles apart) and an unbroken open-air 2-tile
// BFS traversal path from (SurfaceX, SurfaceY) down to Y >= stratum3Y.
func (w World) hasNaturalEntrywayPath(e entryway) bool {
	if !w.hasClimbableLandingChain(e) {
		return false
	}
	minX := max(1, min(e.SurfaceX, e.BottomX)-entrywayBFSPadX)
	maxX := min(w.W-2, max(e.SurfaceX, e.BottomX)+entrywayBFSPadX)
	minY := max(2, e.SurfaceY-entrywayBFSPadY)
	maxY := min(w.H-2, e.BottomY+entrywayBFSPadY)
	spanW := maxX - minX + 1
	spanH := maxY - minY + 1
	visited := make([]bool, spanW*spanH)
	queue := w.seedEntrywayBFS(e, minX, maxX, minY, maxY, spanW, visited)
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.y >= stratum3Y {
			return true
		}
		queue = w.expandEntrywayBFS(cur, minX, maxX, minY, maxY, spanW, visited, queue)
	}
	return false
}

func (w World) seedEntrywayBFS(e entryway, minX, maxX, minY, maxY, spanW int, visited []bool) []cell {
	var queue []cell
	for dy := -6; dy <= 6; dy++ {
		for dx := -5; dx <= 5; dx++ {
			x, y := e.SurfaceX+dx, e.SurfaceY+dy
			if x < minX || x > maxX || y < minY || y > maxY || !w.hasPilotClearance(x, y) {
				continue
			}
			idx := (y-minY)*spanW + (x - minX)
			if !visited[idx] {
				visited[idx] = true
				queue = append(queue, cell{x, y})
			}
		}
	}
	return queue
}

func (w World) expandEntrywayBFS(cur cell, minX, maxX, minY, maxY, spanW int, visited []bool, queue []cell) []cell {
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}}
	for _, d := range dirs {
		nx, ny := cur.x+d[0], cur.y+d[1]
		if nx < minX || nx > maxX || ny < minY || ny > maxY {
			continue
		}
		idx := (ny-minY)*spanW + (nx - minX)
		if visited[idx] || !w.hasPilotClearance(nx, ny) {
			continue
		}
		if d[1] < 0 && !w.canClimbFromLedge(nx, ny) {
			continue
		}
		visited[idx] = true
		queue = append(queue, cell{nx, ny})
	}
	return queue
}

func (w World) hasPilotClearance(x, y int) bool {
	if x < 0 || x >= w.W || y < 1 || y >= w.H {
		return false
	}
	return w.Rows[y][x] == '.' && w.Rows[y-1][x] == '.'
}

func (w World) canClimbFromLedge(x, y int) bool {
	for dx := -entrywayClimbReachX; dx <= entrywayClimbReachX; dx++ {
		nx := x + dx
		if nx < 1 || nx >= w.W-1 {
			continue
		}
		for dy := 0; dy <= entrywayClimbReachY; dy++ {
			if y+dy < w.H-1 && w.isStandableLedgeCell(nx, y+dy) {
				return true
			}
			if y-dy >= 2 && w.isStandableLedgeCell(nx, y-dy) {
				return true
			}
		}
	}
	return false
}
