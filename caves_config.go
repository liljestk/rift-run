// Schema and validation for content/caves.json. Both Go generation and the
// browser depth/lighting renderer read from this single validated definition.
package main

import (
	"errors"
	"fmt"
)

const (
	// Landmarks reach roadY+24; keep caves safely below them.
	minCavernOffset = 30
	minCaveBandRows = 40
)

type caveConfig struct {
	Version      int
	CavernOffset int
	FloorMargin  int
	Worms        wormConfig
	Cabin        cabinConfig
	Lighting     lightingConfig
	Biomes       map[string]biomeCaveConfig
}

type wormConfig struct {
	Count, MinSteps, MaxSteps int
	StepX, StepY, TurnRate    float64
	MinRadius, MaxRadius      int
	Pockets                   int
	PocketMinX, PocketMaxX    int
	PocketMinY, PocketMaxY    int
	OrePerWorm, OreStride     int
}

type cabinConfig struct {
	Width, Height, Amber      int
	MinSolidShare             float64
	DoorHeight, PassageLength int
	TorchInsetX, TorchInsetY  int
}

type lightingConfig struct {
	FadeRows, TintRows, DarkRows int
	MaxDarkness                  float64
	WallShadowAlpha              float64
	RockTintAlpha                float64
	SoilDepth                    int
	SoilTopAlpha, SoilFadeAlpha  float64
	PilotLight, TorchLight       float64
	CoreLight, TorchGlowAlpha    float64
	TorchStem                    string
	FlickerSpeed, FlickerAmount  float64
}

type biomeCaveConfig struct {
	Soil, Mineral, Torch, Dark string
	PocketTorches              int
	RadiusBonus                int
}

// depthView is sent in the catalog so client rendering shares server geometry.
type depthView struct {
	CavernLine int
	Lighting   lightingConfig
	Biomes     map[string]biomeDepthTone
}

type biomeDepthTone struct {
	Soil, Mineral, Torch, Dark string
}

func (c caveConfig) cavernLine() int {
	return roadY + c.CavernOffset
}

func (c caveConfig) clientView() depthView {
	tones := make(map[string]biomeDepthTone, len(c.Biomes))
	for id, b := range c.Biomes {
		tones[id] = biomeDepthTone{b.Soil, b.Mineral, b.Torch, b.Dark}
	}
	return depthView{CavernLine: c.cavernLine(), Lighting: c.Lighting, Biomes: tones}
}

func inInt(v, lo, hi int) bool {
	return v >= lo && v <= hi
}

func inFloat(v, lo, hi float64) bool {
	return v >= lo && v <= hi
}

func allOK(checks ...bool) bool {
	for _, ok := range checks {
		if !ok {
			return false
		}
	}
	return true
}

func validateCaves(c caveConfig, biomes []string) error {
	if c.Version != 1 {
		return errors.New("unsupported caves version")
	}
	if !inInt(c.FloorMargin, 4, 40) || c.CavernOffset < minCavernOffset {
		return errors.New("invalid cave vertical bounds")
	}
	if c.cavernLine()+c.FloorMargin+minCaveBandRows > height {
		return errors.New("cave band leaves too little height")
	}
	if !c.Worms.valid() || !c.Cabin.valid() || !c.Lighting.valid() {
		return errors.New("invalid cave generation or lighting parameters")
	}
	return validateCaveBiomes(c.Biomes, biomes)
}

func (w wormConfig) valid() bool {
	return allOK(
		inInt(w.Count, 1, 8),
		inInt(w.MinSteps, 20, 400),
		inInt(w.MaxSteps, w.MinSteps, 400),
		w.StepX > 0 && w.StepX <= 4,
		w.StepY > 0 && w.StepY <= 4,
		w.TurnRate > 0 && w.TurnRate <= 2,
		inInt(w.MinRadius, 1, 8),
		inInt(w.MaxRadius, w.MinRadius, 8),
		inInt(w.Pockets, 1, 10),
		inInt(w.PocketMinX, 3, 24),
		inInt(w.PocketMaxX, w.PocketMinX, 24),
		inInt(w.PocketMinY, 2, 16),
		inInt(w.PocketMaxY, w.PocketMinY, 16),
		inInt(w.OrePerWorm, 0, 12),
		inInt(w.OreStride, 5, 100),
	)
}

func (c cabinConfig) valid() bool {
	return allOK(
		inInt(c.Width, 9, 25),
		inInt(c.Height, 6, 14),
		inInt(c.Amber, 1, 20),
		inFloat(c.MinSolidShare, 0.3, 0.95),
		inInt(c.DoorHeight, 2, c.Height-2),
		inInt(c.PassageLength, 2, 16),
		c.TorchInsetX >= 1 && c.TorchInsetX*2 < c.Width,
		inInt(c.TorchInsetY, 1, c.Height-2),
	)
}

func (l lightingConfig) valid() bool {
	return allOK(
		inInt(l.FadeRows, 1, 60),
		inInt(l.TintRows, 10, 200),
		inInt(l.DarkRows, 10, 200),
		inFloat(l.MaxDarkness, 0, 0.98),
		inFloat(l.WallShadowAlpha, 0, 0.95),
		inFloat(l.RockTintAlpha, 0, 0.8),
		inInt(l.SoilDepth, 0, 10),
		inFloat(l.SoilTopAlpha, 0, 1),
		inFloat(l.SoilFadeAlpha, 0, 1),
		inFloat(l.PilotLight, 4, 30),
		inFloat(l.TorchLight, 4, 25),
		inFloat(l.CoreLight, 2, 20),
		inFloat(l.TorchGlowAlpha, 0, 1),
		validHex(l.TorchStem),
		inFloat(l.FlickerSpeed, 0, 0.1),
		inFloat(l.FlickerAmount, 0, 0.5),
	)
}

func isHexByte(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

func validHex(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		if !isHexByte(s[i]) {
			return false
		}
	}
	return true
}

func validateCaveBiomes(defs map[string]biomeCaveConfig, required []string) error {
	for _, id := range required {
		b, ok := defs[id]
		if !ok {
			return fmt.Errorf("missing cave palette for biome %q", id)
		}
		if !allOK(validHex(b.Soil), validHex(b.Mineral), validHex(b.Torch), validHex(b.Dark)) {
			return fmt.Errorf("invalid hex color for biome %q", id)
		}
		if !inInt(b.PocketTorches, 0, 6) || !inInt(b.RadiusBonus, 0, 3) {
			return fmt.Errorf("invalid cave tuning for biome %q", id)
		}
	}
	return nil
}
