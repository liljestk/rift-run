// Keep a low, destructible path from the starting road into the guarded
// base. Preserve geological cover above it and bridge only open gaps.
package main

func (w *World) linkApproaches() {
	for offset := 0; offset < w.W; offset += district {
		left := offset + exitX + 18
		right := offset + spawnX + 240
		w.clearBox(left, right, roadY-5, roadY-1)
		for x := left; x <= right; x++ {
			if w.Rows[roadY][x] == '.' {
				w.Rows[roadY][x] = 'b'
			}
		}
		// Seam between the east end of the base and the landmark road.
		seam := offset + 391
		w.clearBox(seam, seam, roadY-5, roadY-1)
		w.Rows[roadY][seam] = 'b'
	}
}
