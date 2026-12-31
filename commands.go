package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
)

const (
	maxCommandBytes = 512
	maxJoinBytes    = 192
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
		return size <= maxJoinBytes && in.Join && len(in.Posting) <= 24 && in == Input{Join: true, Posting: in.Posting,
			Real: in.Real, Mode: in.Mode, Armor: in.Armor,
			Gear: in.Gear, Mission: in.Mission, Suit: in.Suit, Assist: in.Assist, Grapple: in.Grapple}
	case "shop":
		return size <= maxShopBytes && ((in.Buy > 0 && in == Input{Buy: in.Buy}) || (in.BuyArmor > 0 && in == Input{BuyArmor: in.BuyArmor}))
	case "workshop":
		return size <= maxJoinBytes && in.validWorkshop()
	case "watch":
		return size <= maxWatchBytes && in.validWatch()
	}
	return false
}

func (in Input) movementOnly() bool {
	return in.Element >= 0 && in.Element <= gust && in == Input{Element: in.Element,
		Left: in.Left, Right: in.Right, Up: in.Up, Down: in.Down, Boost: in.Boost, Hook: in.Hook,
		Jump: in.Jump, Dash: in.Dash, Fire: in.Fire, Use: in.Use, Aim: in.Aim, Assist: in.Assist, Climb: in.Climb, Dig: in.Dig,
		Pick: in.Pick, Reload: in.Reload, Select: in.Select}
}

func (in Input) validWatch() bool {
	if in.Leave {
		return in == Input{Leave: true}
	}
	return (in.Watch == 1 || in.Watch == -1) && in == Input{Watch: in.Watch}
}

func dropsPulse(prev, next Input) bool {
	return (prev.Jump && !next.Jump) || (prev.Dash && !next.Dash) ||
		(prev.Pick && !next.Pick) || (prev.Reload && !next.Reload) ||
		(prev.Fire && !next.Fire) || (prev.Dig && !next.Dig) || (prev.Select > 0 && next.Select != prev.Select)
}
