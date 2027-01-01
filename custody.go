// Temporary copy identities exist only inside Real server expeditions.
// A moved copy keeps its token and names the previous drop as its source.
package main

import "strconv"

type copyRef struct {
	Token, Source string
}

type itemMove struct {
	copyRef
	Kind   string
	Item   int
	Action string
}

type copyBook struct {
	run     string
	weapons [bagLimit]copyRef
	packed  [bagLimit]copyRef
	armor   [armorSlots]copyRef
	gadget  copyRef
	retired []itemMove
}

func startBook(run string, gear int, armor outfit) *copyBook {
	return startBookFull(run, gear, armor, 0)
}

func startBookFull(run string, gear int, armor outfit, gadget int) *copyBook {
	b := &copyBook{run: run}
	if gear >= loanerWeapons {
		b.weapons[0] = copyRef{run + "/weapon", "checkout"}
	}
	for slot, id := range armor {
		if id != 0 {
			b.armor[slot] = copyRef{run + "/armor/" + strconv.Itoa(slot), "checkout"}
		}
	}
	if gadget > 0 && gadget <= gadgetSlots {
		b.gadget = copyRef{run + "/gadget", "checkout"}
	}
	return b
}

// The first expedition supplies a unique namespace without putting randomness
// into seeded terrain generation or the offline simulation.
func (r *Raid) track(p *Pilot, run string) {
	p.copies = startBookFull(run, p.primary(), p.Armor, p.Gadget)
	if r.copyPrefix != "" {
		return
	}
	r.copyPrefix = run + "/loot/"
	for i := range r.Caches {
		c := &r.Caches[i]
		if c.Gear >= loanerWeapons || c.Armor > 0 {
			c.ref = r.newCopy()
		}
	}
}

func (r *Raid) newCopy() copyRef {
	if r.copyPrefix == "" {
		return copyRef{}
	}
	r.copyCounter++
	return copyRef{r.copyPrefix + strconv.Itoa(r.copyCounter), "world"}
}

func (p *Pilot) takeWeapon(c Cache) {
	p.pack(c.Gear, c.Remaining)
	if p.copies != nil {
		p.copies.weapons[len(p.Bag)-1] = c.ref
	}
}

func (p *Pilot) retirePlate(slot int, reason string) {
	p.pilotM3.armorLinings[slot] = ""
	p.pilotM3.armorUIDs[slot] = ""
	if p.copies == nil || p.Armor[slot] == 0 {
		return
	}
	b := p.copies
	b.retired = append(b.retired, itemMove{b.armor[slot], "armor", p.Armor[slot], reason})
	b.armor[slot] = copyRef{}
}

func (p *Pilot) dropCopy(kind string, slot, id int, space bool) copyRef {
	b := p.copies
	if b == nil {
		return copyRef{}
	}
	ref := b.weapons[slot]
	if kind == "armor" {
		ref = b.armor[slot]
	}
	if kind == "packed" {
		ref = b.packed[slot]
		kind = "armor"
	}
	action := "dropped"
	if !space {
		action = "discarded"
	}
	b.retired = append(b.retired, itemMove{ref, kind, id, action})
	return copyRef{ref.Token, "drop/" + b.run}
}

func (p *Pilot) retireGadget(action string) copyRef {
	if p.copies == nil || p.Gadget <= 0 || p.copies.gadget.Token == "" {
		return copyRef{}
	}
	b := p.copies
	ref := b.gadget
	b.retired = append(b.retired, itemMove{ref, "gadget", p.Gadget, action})
	b.gadget = copyRef{}
	return copyRef{ref.Token, "drop/" + b.run}
}

func (p *Pilot) transfers() []itemMove {
	b := p.copies
	if b == nil {
		return nil
	}
	out := append([]itemMove(nil), b.retired...)
	for i, id := range p.Bag {
		out = append(out, itemMove{b.weapons[i], "weapon", id, "banked"})
	}
	for i, id := range p.PackedArmor {
		out = append(out, itemMove{b.packed[i], "armor", id, "banked"})
	}
	for i, id := range p.Armor {
		if id != 0 {
			out = append(out, itemMove{b.armor[i], "armor", id, "banked"})
		}
	}
	if p.Gadget > 0 && p.GadgetCharges > 0 && b.gadget.Token != "" {
		out = append(out, itemMove{b.gadget, "gadget", p.Gadget, "banked"})
	}
	for _, item := range p.pilotM2.pack.Items {
		if item.ToolID > 0 && item.ref.Token != "" {
			out = append(out, itemMove{item.ref, "weapon", item.ToolID, "banked"})
		} else if item.ArmorID > 0 && item.ref.Token != "" {
			out = append(out, itemMove{item.ref, "armor", item.ArmorID, "banked"})
		}
	}
	return out
}
