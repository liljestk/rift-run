// Each physical copy holds its own rounds, including after a player drops it.
package main

type Magazine struct{ Loaded, Reserve, Wait int }
type arsenal struct {
	Slot, Backup int
	Ammo         []Magazine
	Fired        int
	switched     int
}

func baseFieldMagazine(p *Pilot, id, clip int) Magazine {
	t := tools[id]
	if clip == 0 {
		return Magazine{}
	}
	if p.canUse(weaponKey(id)) {
		return Magazine{Loaded: clip, Reserve: clip * 3}
	}
	if t.Pattern <= 1 {
		return Magazine{Loaded: clip, Reserve: clip}
	}
	return Magazine{Loaded: clip, Reserve: 0}
}

func fieldMagazine(p *Pilot, id int) Magazine {
	return baseFieldMagazine(p, id, hookWeaponModClip(p, tools[id].Clip))
}

func (p *Pilot) pack(id int, remaining *Magazine) {
	p.Gear = id
	if len(p.Bag) < bagLimit {
		p.pilotM3.weaponMods = p.pilotM3.bagMods[len(p.Bag)]
	} else {
		p.pilotM3.weaponMods = [4]string{}
	}
	m := fieldMagazine(p, id)
	if remaining != nil {
		m = *remaining
	}
	p.Bag = append(p.Bag, id)
	p.Ammo = append(p.Ammo, m)
	p.Slot = len(p.Bag)
	p.syncActiveWeaponMods()
}

func (p *Pilot) selectSlot() {
	// Input zero is idle. One is the backup, two through nine are stash slots.
	n := p.input.Select
	if n != p.switched && n > 0 && n <= len(p.Bag)+1 {
		p.Slot = n - 1
		p.Gear = p.Backup
		if p.Slot > 0 {
			p.Gear = p.Bag[p.Slot-1]
		}
		p.syncActiveWeaponMods()
	}
	p.switched = n
}

func (p *Pilot) charge(t Tool) bool {
	if t.Clip == 0 {
		return true
	}
	clip := hookWeaponModClip(p, t.Clip)
	mag := &p.Ammo[p.Slot-1]
	if mag.Wait > 0 {
		mag.Wait--
		if mag.Wait == 0 {
			need := clip - mag.Loaded
			if p.permit != nil && need > mag.Reserve {
				mag.Reserve += hookConsumePackAmmo(p, toolCaliber(p.Gear), need-mag.Reserve)
			}
			count := min(need, mag.Reserve)
			mag.Loaded += count
			mag.Reserve -= count
		}
		return false
	}
	canReload := mag.Reserve > 0 || (p.permit != nil && hasPackAmmo(p, toolCaliber(p.Gear)))
	if (mag.Loaded == 0 || p.input.Reload) && canReload && mag.Loaded < clip {
		mag.Wait = p.reloadTicks(t.Reload)
		return false
	}
	return mag.Loaded > 0
}

func (p *Pilot) selectLoadedSlot() {
	p.selectSlot()
	if p.input.Assist && p.Slot > 0 && tools[p.Gear].Clip > 0 {
		m := p.Ammo[p.Slot-1]
		if m.Loaded+m.Reserve == 0 && !(p.permit != nil && hasPackAmmo(p, toolCaliber(p.Gear))) {
			p.Slot, p.Gear = 0, p.Backup
			p.syncActiveWeaponMods()
		}
	}
}

func (r *Raid) fire(p *Pilot) {
	p.selectLoadedSlot()
	if p.cooling > 0 {
		p.cooling--
	}
	if r.elementFire(p) {
		return
	}
	if r.Real && p.input.Dig {
		if p.cooling == 0 {
			r.excavate(p)
		}
		return
	}
	t := tools[p.Gear]
	if !p.charge(t) || p.cooling > 0 || !p.input.Fire {
		return
	}
	p.Fired++
	p.flashTicks = muzzleFlashTicks
	if r.Real {
		r.alertGunshotNoise(p)
	}
	if p.Gear == handgunID {
		p.cooling = t.Interval
		r.launch(p, t)
		return
	}
	if t.Clip == 0 {
		r.pulse(p)
		return
	}
	p.Ammo[p.Slot-1].Loaded--
	p.cooling = t.Interval
	r.launch(p, t)
}
