package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
)

const (
	maxCommandBytes = 512
	maxJoinBytes    = 320
	maxShopBytes    = 80
	maxWatchBytes   = 80
	// Aim is a world position in tiles. Anything beyond this is malformed.
	maxAimTiles = 1 << 16
)

var invalidCommand = errors.New("invalid or incompatible game command")

// Both network paths accept the same bounded intents. An input packet can
// never deploy, spend currency or otherwise change the lobby.
func decodeCommand(raw []byte) (Input, error) {
	var cmd struct {
		V    int
		Type string
		Input
	}
	if len(raw) > maxCommandBytes || !json.Valid(raw) {
		return Input{}, invalidCommand
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cmd); err != nil {
		return Input{}, err
	}
	if cmd.V != protocolVersion || !validAim(cmd.Aim) || !cmd.Input.validCommand(cmd.Type, len(raw)) {
		return Input{}, invalidCommand
	}
	if cmd.Type == "loadout" {
		cmd.Input.Work = "loadout"
		cmd.Input.Target = "kit" + string(rune('0'+cmd.Input.KitSlot))
	}
	return cmd.Input, nil
}

// validAim rejects NaN, infinities and absurd coordinates before they reach geometry.
func validAim(p Point) bool {
	return math.Abs(p.X) <= maxAimTiles && math.Abs(p.Y) <= maxAimTiles
}

func (in Input) validCommand(kind string, size int) bool {
	switch kind {
	case "move":
		return in.movementOnly()
	case "join":
		return in.validJoin(size)
	case "shop":
		return in.validShop(size)
	case "workshop":
		return size <= maxJoinBytes && in.validWorkshop()
	case "loadout":
		in.Work = "loadout"
		return size <= maxJoinBytes && in.validLoadout()
	case "watch":
		return size <= maxWatchBytes && in.validWatch()
	case "loot":
		return size <= maxLootBytes && in.validLoot()
	}
	return false
}

func (in Input) validShop(size int) bool {
	return size <= maxShopBytes && ((in.Buy > 0 && in == Input{Buy: in.Buy}) || (in.BuyArmor > 0 && in == Input{BuyArmor: in.BuyArmor}))
}

func (in Input) validLoot() bool {
	switch in.LootAction {
	case "take", "swap", "drop", "stow", "equip_pack", "cancel_stow":
	default:
		return false
	}
	if in.LootContainer < 0 || in.LootContainer > maxLootContainerID {
		return false
	}
	if in.LootSlot < 0 || in.LootSlot > maxLootSlotIndex || in.PackSlot < 0 || in.PackSlot > maxLootSlotIndex {
		return false
	}
	return in == Input{
		LootAction:    in.LootAction,
		LootContainer: in.LootContainer,
		LootSlot:      in.LootSlot,
		PackSlot:      in.PackSlot,
	}
}

func (in Input) validJoin(size int) bool {
	for _, v := range in.DeployBelt {
		if int(v) > consumableCount {
			return false
		}
	}
	for _, v := range in.DeployAmmo {
		if v > 4 {
			return false
		}
	}
	return size <= maxJoinBytes && in.Join && len(in.Posting) <= 24 && len(in.SectorID) <= 32 &&
		in.Gadget >= 0 && in.Gadget <= gadgetSlots &&
		in.RiftRank >= 0 && in.RiftRank <= maxRiftRank &&
		in.SecondMission >= 0 && in.SecondMission <= len(contracts) &&
		in == Input{Join: true, Posting: in.Posting, SectorID: in.SectorID, Real: in.Real, Mode: in.Mode, Armor: in.Armor,
			Gear: in.Gear, Mission: in.Mission, SecondMission: in.SecondMission, Suit: in.Suit, Assist: in.Assist, Grapple: in.Grapple,
			Gadget: in.Gadget, Headlamp: in.Headlamp, DeployBelt: in.DeployBelt, DeployAmmo: in.DeployAmmo, RiftRank: in.RiftRank}
}

func (in Input) movementOnly() bool {
	return in.Element >= 0 && in.Element <= gust && in.Signal >= 0 && in.Signal <= maxSignalKind &&
		in.BeltSlot >= 0 && in.BeltSlot <= 3 && in == Input{
		Element: in.Element, UseGadget: in.UseGadget, Signal: in.Signal, BeltSlot: in.BeltSlot, HeadlampScan: in.HeadlampScan,
		Left: in.Left, Right: in.Right, Up: in.Up, Down: in.Down, Boost: in.Boost, Hook: in.Hook,
		Jump: in.Jump, Dash: in.Dash, Fire: in.Fire, Use: in.Use, Aim: in.Aim, Assist: in.Assist, Climb: in.Climb, Dig: in.Dig,
		Pick: in.Pick, Reload: in.Reload, Select: in.Select, Truce: in.Truce}
}

func (in Input) validWatch() bool {
	if in.Leave {
		return in == Input{Leave: true}
	}
	return (in.Watch == 1 || in.Watch == -1) && in == Input{Watch: in.Watch}
}

func dropsPulse(prev, next Input) bool {
	return dropsMovePulse(prev, next) || dropsCombatPulse(prev, next)
}

func dropsMovePulse(prev, next Input) bool {
	return (prev.Jump && !next.Jump) || (prev.Dash && !next.Dash) || (prev.Truce && !next.Truce) ||
		(prev.UseGadget && !next.UseGadget) || (prev.HeadlampScan && !next.HeadlampScan) ||
		(prev.BeltSlot > 0 && next.BeltSlot != prev.BeltSlot) || (prev.Signal > 0 && next.Signal != prev.Signal)
}

func dropsCombatPulse(prev, next Input) bool {
	return (prev.Pick && !next.Pick) || (prev.Reload && !next.Reload) ||
		(prev.Fire && !next.Fire) || (prev.Dig && !next.Dig) || (prev.Select > 0 && next.Select != prev.Select)
}
