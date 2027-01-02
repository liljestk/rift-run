// Real pilots always have a sidearm. It has a catalog ID for rendering and
// kill reports but never occupies a stash slot or enters equipment custody.
package main

import "math"

const (
	handgunID       = inventorySize
	handgunInterval = 7
	handgunDamage   = 16
	handgunLife     = 10 // ~44 tiles: dependable sidearm without off-screen sniping.
	digReach        = 7.0
	digInterval     = 8
)

func starterHandgun() Tool {
	pistol := families[0]
	return Tool{Name: "Handgun", Kind: pistol.Kind, Grade: "Starter", Detail: "Single shot · unlimited rounds",
		Color: "#ffda85", Damage: handgunDamage, Reach: pistol.Speed * handgunLife, Interval: handgunInterval, Base: legacy}
}

// The native Fast armory has no persistent inventory. P2P continues to
// use its own isolated loaners.
func fastLoaners() Profile {
	var stock Profile
	for i := loanerWeapons; i < inventorySize; i++ {
		stock.Stash[i] = 1
	}
	for i := range stock.Locker {
		stock.Locker[i] = 1
	}
	return stock
}

func (p *Pilot) equipStarter(in Input, profile Profile) {
	if in.Real {
		p.Backup = handgunID
	} else if in.Gear >= 0 && in.Gear < loanerWeapons {
		p.Backup = in.Gear
	}
	p.Gear = p.Backup
	if physicalWeapon(in.Gear) && p.canUse(weaponKey(in.Gear)) && profile.Stash[in.Gear] > 0 {
		if in.Real && tools[in.Gear].Clip > 0 && hasDeployAmmoFor(in, profile.Career, in.Gear) {
			p.Gear = in.Gear
			mag := Magazine{Loaded: hookWeaponModClip(p, tools[in.Gear].Clip), Reserve: 0}
			p.pack(in.Gear, &mag)
		} else {
			p.pack(in.Gear, nil)
		}
	}
	p.syncActiveWeaponMods()
}

// Reservations use zero for an empty primary, including old journals.
func (p *Pilot) primary() int {
	if len(p.Bag) == 0 {
		return 0
	}
	return p.Bag[0]
}

// Excavation is a short, terrain-only action, independent of the selected gun.
func (r *Raid) excavate(p *Pilot) {
	p.cooling = hookSkillDigInterval(p)
	angle := math.Atan2(p.input.Aim.Y-p.Y, p.input.Aim.X-p.X)
	dx, dy := math.Cos(angle), math.Sin(angle)
	for d := 0.5; d <= digReach; d += .5 {
		hit := Point{p.X + d*dx, p.Y + d*dy}
		if r.solid(hit.X, hit.Y) {
			if !hookDigCell(r, p, hit) {
				r.digBy(hit, p)
			}
			p.Beam = &hit
			return
		}
	}
	p.syncActiveWeaponMods()
}

// A round stops on the first target or solid cell. It cannot explode, drill
// or inherit damage from a weapon selected after the shot was fired.
func (r *Raid) advanceHandgun(s *Shot) bool {
	s.Age++
	steps := math.Ceil(2 * math.Hypot(s.VX, s.VY))
	for range int(steps) {
		s.X += s.VX / steps
		s.Y += s.VY / steps
		if r.hitFortFeatures(s.Point, 1.4, s.owner) || r.solid(s.X, s.Y) || r.strike(s.owner, s.Point, handgunID) {
			return true
		}
	}
	return s.Age >= handgunLife
}
