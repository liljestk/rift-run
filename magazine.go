// Each physical copy holds its own rounds, including after a player drops it.
package main

type Magazine struct{ Loaded, Reserve, Wait int }
type arsenal struct {
	Slot, Backup int
	Ammo         []Magazine
	Fired        int
	switched     int
}

func (p *Pilot) pack(id int, remaining *Magazine) {
	t := tools[id]
	m := Magazine{Loaded: t.Clip, Reserve: t.Clip * 3}
	if remaining != nil {
		m = *remaining
	}
	p.Bag = append(p.Bag, id)
	p.Ammo = append(p.Ammo, m)
	p.Slot = len(p.Bag)
	p.Gear = id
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
	}
	p.switched = n
}

func (p *Pilot) charge(t Tool) bool {
	if t.Clip == 0 {
		return true
	}
	mag := &p.Ammo[p.Slot-1]
	if mag.Wait > 0 {
		mag.Wait--
		if mag.Wait == 0 {
			count := min(t.Clip-mag.Loaded, mag.Reserve)
			mag.Loaded += count
			mag.Reserve -= count
		}
		return false
	}
	if (mag.Loaded == 0 || p.input.Reload) && mag.Reserve > 0 && mag.Loaded < t.Clip {
		mag.Wait = t.Reload
		return false
	}
	return mag.Loaded > 0
}

func (r *Raid) fire(p *Pilot) {
	p.selectSlot()
	if p.input.Assist && p.Slot > 0 && tools[p.Gear].Clip > 0 {
		m := p.Ammo[p.Slot-1]
		if m.Loaded+m.Reserve == 0 {
			p.Slot, p.Gear = 0, p.Backup
		}
	}
	if p.cooling > 0 {
		p.cooling--
	}
	t := tools[p.Gear]
	if !p.charge(t) || p.cooling > 0 || !p.input.Fire {
		return
	}
	p.Fired++
	if t.Clip == 0 {
		r.pulse(p)
		return
	}
	p.Ammo[p.Slot-1].Loaded--
	p.cooling = t.Interval
	r.launch(p, t)
}
