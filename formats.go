package main

import (
	"fmt"
	"strconv"
)

// Format indices in content.Formats and Input.Mode.
const (
	modeFrontier        = 0
	modeVault           = 1
	realFrontierSeconds = 1500
	realFrontierAdmit   = 1200
)

var frontierOverridden bool

func formatFor(compact bool) raidFormat {
	return formatForRule(compact, false)
}

func formatForRule(compact, real bool) raidFormat {
	if compact {
		return content.Formats[modeVault]
	}
	f := content.Formats[modeFrontier]
	if real && !frontierOverridden {
		f.Seconds = realFrontierSeconds
		f.AdmitSeconds = realFrontierAdmit
	}
	return f
}

// Only the native host calls this, before constructing the lobby or serving
// requests. The offline simulation uses the compiled format definitions.
func configureFrontier(value string) error {
	if value == "" {
		return nil
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds < minRaidSeconds || seconds > maxRaidSeconds {
		return fmt.Errorf("RIFT_FRONTIER_SECONDS must be an integer from %d to %d", minRaidSeconds, maxRaidSeconds)
	}
	f := &content.Formats[modeFrontier]
	// Preserve a join window on shortened raids, including test servers.
	if seconds < f.Seconds {
		f.AdmitSeconds = max(holdTicks/hz+1, (seconds*f.AdmitSeconds+f.Seconds-1)/f.Seconds)
	}
	f.Seconds = seconds
	frontierOverridden = true
	return nil
}

// Fill the district entrances first. Overflow starts get separate ledges
// outside the 190-tile pilot visibility radius of every other start.
func (w *World) extraStarts() {
	original := w.Starts
	for _, dx := range []int{430, 215} {
		for _, start := range original {
			if len(w.Starts) >= maxFrontierPilots {
				return
			}
			x := int(start.X) + dx
			w.clearBox(x-12, x+12, spawnY-16, spawnY+3)
			w.platform(x-12, x+12, spawnY+4, 13)
			w.Starts = append(w.Starts, Point{float64(x), spawnY})
			supply := Point{float64(x - 7), roadY - 1}
			gear := w.rotation[len(w.Starts)%commonRotation]
			w.Caches = append(w.Caches, Cache{Point: supply, Gear: gear, Amber: 1})
		}
	}
}
