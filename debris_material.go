// Authoritative material classification for craters, structural debris, enemy wrecks and barrels.
package main

import "math"

func init() {
	hookEnemyWreck = emitEnemyWreck
	hookBlastMaterial = emitMaterialBlast
}

type materialTally struct {
	rock, snow, sand, brick, ice int
}

func (t materialTally) total() int {
	return t.rock + t.snow + t.sand + t.brick + t.ice
}

func (t *materialTally) record(r *Raid, x, y int, m byte) {
	if r.substance(cell{x, y}) == frost {
		t.ice++
		return
	}
	switch m {
	case '#':
		t.rock++
	case 's':
		t.snow++
	case 'a':
		t.sand++
	case 'b':
		t.brick++
	}
}

func dominantBlastMaterial(t materialTally) string {
	best, mat := t.rock, "rock"
	if t.brick > best {
		best, mat = t.brick, "brick"
	}
	if t.snow > best {
		best, mat = t.snow, "snow"
	}
	if t.sand > best {
		best, mat = t.sand, "sand"
	}
	if t.ice > best {
		best, mat = t.ice, "ice"
	}
	return mat
}

func heavyChunk(kind string) bool {
	return kind == "rock" || kind == "slab" || kind == "brick" || kind == "scrap"
}

func barrelBlastMaterial(kind int) string {
	switch kind {
	case water:
		return "barrel_water"
	case frost:
		return "barrel_frost"
	case flame:
		return "barrel_fire"
	case gust:
		return "barrel_gust"
	default:
		return "metal"
	}
}

func isBarrelMaterial(mat string) bool {
	return mat == "barrel_water" || mat == "barrel_frost" || mat == "barrel_fire" || mat == "barrel_gust"
}

func (r *Raid) emitBlast(at Point, radius int, mat string) {
	if len(r.blasts) >= flashLimit {
		return
	}
	r.serial++
	r.blasts = append(r.blasts, Blast{Point: at, Radius: max(1, radius), ID: r.serial, Material: mat})
}

func (r *Raid) stampBlastMaterial(at Point, mat string) {
	if mat == "" {
		return
	}
	for i := len(r.blasts) - 1; i >= 0; i-- {
		b := &r.blasts[i]
		if b.Age == 0 && b.Material == "" && b.Point == at {
			b.Material = mat
			return
		}
	}
}

func (r *Raid) ejectMaterial(at Point, radius int, kind string, owner *Pilot) {
	if kind == "" {
		kind = "rock"
	} else if kind == "metal" {
		kind = "scrap"
	}
	count := min(9, max(4, radius))
	for i := range count {
		seed := float64((r.serial+i*17)%11) * .045
		angle := -.22 - float64(i)*(math.Pi-.44)/float64(max(1, count-1)) - seed
		spd := 1.05 + float64((r.serial+i*7)%5)*.22 + float64(radius)*.04
		v := Point{math.Cos(angle) * spd, math.Sin(angle)*spd - .28}
		size := .85 + float64((i+r.serial)%4)*.32
		r.fragmentBy(at, v, kind, size, owner)
	}
}

func (r *Raid) ejectBarrelScrap(at Point, owner *Pilot) {
	for i := range 3 {
		angle := -.45 - float64(i)*(math.Pi-.9)/2
		spd := 1.15 + float64((r.serial+i*5)%4)*.22
		v := Point{math.Cos(angle) * spd, math.Sin(angle)*spd - .35}
		r.fragmentBy(at, v, "scrap", .9+float64(i%2)*.28, owner)
	}
}

func emitMaterialBlast(r *Raid, at Point, radius int, mat string, owner *Pilot) {
	r.emitBlast(at, radius, mat)
	if isBarrelMaterial(mat) {
		r.ejectBarrelScrap(at, owner)
		return
	}
	if radius >= 4 && mat != "" {
		r.ejectMaterial(at, radius, mat, owner)
	}
}

func emitEnemyWreck(r *Raid, pos Point, kind string) {
	spec := specFor(kind)
	radius := min(6, max(2, int(math.Round(spec.Scale*2.5))))
	r.emitBlast(pos, radius, "metal")
	count := min(6, max(2, int(math.Round(spec.Scale*2.8))))
	for i := range count {
		angle := -.35 - float64(i)*(math.Pi-.7)/float64(max(1, count-1))
		spd := .75 + float64((r.serial+i*5)%4)*.24 + spec.Scale*.18
		v := Point{math.Cos(angle) * spd, math.Sin(angle)*spd - .25}
		chunkKind := "scrap"
		if i%3 == 1 {
			chunkKind = "panel"
		}
		size := max(.65, min(1.8, .65*spec.Scale+float64((i+r.serial)%3)*.18))
		r.fragment(pos, v, chunkKind, size)
	}
}
