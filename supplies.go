package main

func (p *Pilot) receiveCores(n int, real bool) {
	if real && (p.Cores == 0 || p.Jammed) {
		p.delay = firstCoreDelay
		p.Jammed = false
	}
	p.Cores += n
	if !real {
		p.Cargo += n * coreValue
	}
}

func (p *Pilot) collectSupplies(c Cache) {
	if c.gallery && p.permit != nil {
		p.record.DeepCache = true
	}
	p.Parts.add(c.Parts)
	if c.Cores > 0 {
		p.receiveCores(c.Cores, true)
	}
}

func (r *Raid) dropSupplies(p *Pilot) {
	if r.Real && len(r.Caches) < maxDrops && (p.Cores > 0 || p.Parts != (parts{})) {
		r.Caches = append(r.Caches, Cache{Gear: -1, Point: p.Point, Drop: true, Cores: p.Cores, Parts: p.Parts})
	}
	p.Parts = parts{}
	for i, id := range p.PackedArmor {
		ref := p.dropCopy("packed", i, id, len(r.Caches) < maxDrops)
		if len(r.Caches) < maxDrops {
			r.Caches = append(r.Caches, Cache{ref: ref, Gear: -1, Armor: id, Strength: p.strengths[i], Point: p.Point, Drop: true})
		}
	}
	p.PackedArmor = nil
	p.Grapple = false
}

// Unresearched armor uses pack capacity, never an equipped plate slot.
func (p *Pilot) packPlate(c Cache) bool {
	if p.packSize() >= bagLimit {
		return false
	}
	n := len(p.PackedArmor)
	if p.copies != nil {
		p.copies.packed[n] = c.ref
	}
	p.strengths[n] = c.Strength
	p.PackedArmor = append(p.PackedArmor, c.Armor)
	return true
}
