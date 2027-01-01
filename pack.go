// Expedition pack, Secure Case whitelist, containers, and comparable item instance records.
package main

import "slices"

type packItem struct {
	DefID     string
	Category  string
	ToolID    int
	ArmorID   int
	Qty       int
	Strength  int
	Mods      [4]string
	Lining    string
	Loaded    int  `json:",omitempty"`
	Reserve   int  `json:",omitempty"`
	HasAmmo   bool `json:",omitempty"`
	ref       copyRef
	release   *bool
	bonusDone bool
}

type moddedCopy struct {
	UID    string
	Kind   string
	ItemID int
	Mods   [4]string
	Lining string
}

type packState struct {
	Capacity   int
	Items      []packItem
	SecureCap  int
	Secure     []packItem
	Belt       [3]packItem
	Headlamp   bool
	CutterTier int
	StowTicks  int
	StowIdx    int
	MedTicks   int
	stowHP     int
}

type packView struct {
	Capacity      int
	Items         []packItem
	SecureCap     int
	Secure        []packItem
	Belt          [3]packItem
	Headlamp      bool
	LowLightOptic bool               `json:",omitempty"`
	WeaponMods    [4]string          `json:",omitempty"`
	ArmorLinings  [armorSlots]string `json:",omitempty"`
	CutterTier    int
	StowTicks     int
	MedTicks      int
}

type lootContainer struct {
	ID   int
	Kind string
	Point
	Locked  bool
	KeyID   string
	Items   []packItem
	Corpse  bool
	release *bool
}

type containerView struct {
	ID   int
	Kind string
	Point
	Locked bool
	KeyID  string
	Items  []packItem
	Corpse bool
}

type flareView struct {
	ID int
	Point
	Ticks int
}

type smokeView struct {
	ID int
	Point
	Radius float64
	Ticks  int
}

func packCapacityFor(tier uint8) int {
	switch {
	case tier >= 4:
		return 20
	case tier == 3:
		return 17
	case tier == 2:
		return 14
	default:
		return 10
	}
}

func secureCapacityFor(tier uint8) int {
	if tier >= 2 {
		return 2
	}
	return 1
}

func stashCapFor(armoryLv int) int {
	switch {
	case armoryLv >= 5:
		return 180
	case armoryLv == 4:
		return 130
	case armoryLv == 3:
		return 95
	case armoryLv == 2:
		return 65
	default:
		return baseStashCap
	}
}

func initPilotPack(c career, headlamp bool, belt [3]packItem, startAmmo []packItem) packState {
	ps := packState{
		Capacity:   packCapacityFor(c.PackTier),
		SecureCap:  secureCapacityFor(c.SecureTier),
		Belt:       belt,
		Headlamp:   headlamp,
		CutterTier: max(1, int(c.CutterTier)),
		StowIdx:    -1,
	}
	for _, ammo := range startAmmo {
		if ammo.Qty > 0 {
			ps.addItem(ammo)
		}
	}
	return ps
}

// addItem merges stackable loot into matching slots before consuming free capacity.
// Returns the quantity accepted and whether at least one unit fit.
func (ps *packState) addItem(item packItem) (int, bool) {
	if item.Qty <= 0 || ps.Capacity <= 0 {
		return 0, false
	}
	def, hasDef := lootByID(item.DefID)
	if item.Category == "" && hasDef {
		item.Category = def.Category
	}
	stackMax := 1
	if hasDef && def.StackMax > 1 && item.ToolID == 0 && item.ArmorID == 0 {
		stackMax = def.StackMax
	}
	added := 0
	if stackMax > 1 {
		added = ps.mergePackStack(item, stackMax)
	}
	rem := item.Qty - added
	for rem > 0 && len(ps.Items) < ps.Capacity {
		take := min(rem, stackMax)
		slot := item
		slot.Qty = take
		ps.Items = append(ps.Items, slot)
		added += take
		rem -= take
	}
	return added, added > 0
}

func (ps *packState) mergePackStack(item packItem, stackMax int) int {
	added := 0
	rem := item.Qty
	for i := range ps.Items {
		if rem <= 0 {
			break
		}
		cur := &ps.Items[i]
		if cur.DefID != item.DefID || cur.Category != item.Category || cur.ToolID != 0 || cur.ArmorID != 0 {
			continue
		}
		if cur.Mods != item.Mods || cur.Lining != item.Lining || cur.Qty >= stackMax || item.Loaded > 0 || cur.Loaded > 0 {
			continue
		}
		take := min(rem, stackMax-cur.Qty)
		cur.Qty += take
		cur.bonusDone = cur.bonusDone || item.bonusDone
		added += take
		rem -= take
	}
	return added
}

func (ps *packState) removeSlot(idx int) (packItem, bool) {
	if idx < 0 || idx >= len(ps.Items) {
		return packItem{}, false
	}
	item := ps.Items[idx]
	ps.Items = slices.Delete(ps.Items, idx, idx+1)
	if idx == ps.StowIdx {
		ps.StowTicks = 0
		ps.StowIdx = -1
		ps.stowHP = 0
	} else if idx < ps.StowIdx && ps.StowIdx >= 0 {
		ps.StowIdx--
	}
	return item, true
}

func (ps *packState) isSecureAllowedItem(item packItem) bool {
	if item.ToolID != 0 || item.ArmorID != 0 || item.Qty <= 0 {
		return false
	}
	def, ok := lootByID(item.DefID)
	if !ok || !def.SecureAllowed {
		return false
	}
	if def.Category != "schematic" && def.Category != "intel" && def.Category != "keycard" {
		return false
	}
	return item.Category == "" || item.Category == def.Category
}

func (ps *packState) canStowSecure(idx int) (bool, string) {
	if idx < 0 || idx >= len(ps.Items) {
		return false, "Invalid pack slot"
	}
	if len(ps.Secure) >= ps.SecureCap {
		return false, "Secure Case full"
	}
	if !ps.isSecureAllowedItem(ps.Items[idx]) {
		return false, "Only schematics, intel and keycards fit in Secure Case"
	}
	return true, ""
}

func (ps *packState) dropOnDeath() ([]packItem, []packItem) {
	dropped := slices.Clone(ps.Items)
	for i := range dropped {
		dropped[i].bonusDone = true
	}
	for _, b := range ps.Belt {
		if b.DefID != "" && b.Qty > 0 {
			b.bonusDone = true
			dropped = append(dropped, b)
		}
	}
	if ps.Headlamp {
		dropped = append(dropped, packItem{DefID: "headlamp", Category: "tool", Qty: 1, bonusDone: true})
	}
	kept := slices.Clone(ps.Secure)
	ps.Items = nil
	ps.Belt = [3]packItem{}
	ps.Headlamp = false
	ps.StowTicks = 0
	ps.StowIdx = -1
	ps.MedTicks = 0
	ps.stowHP = 0
	return dropped, kept
}
