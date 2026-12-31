// Pure profile types and callsign sanitization shared by server and P2P WASM builds.
package main

import (
	"path/filepath"
	"strings"
)

type Profile struct {
	Career                          career
	XP                              int
	Name                            string
	IP                              string
	Locker                          [armorSlots * armorGrades]int
	Stash                           [storageSize]int
	Earned                          int
	Bank, Runs, Unlocked, Completed int
	// Missions holds contract completions by ID. Campaign is the committed stage.
	Missions [maxMissionRecords]missionRecord
	Campaign int
}

// Callsigns are printable ASCII, trimmed and capped at maxCallsign bytes.
const (
	maxCallsign    = 18
	firstPrintable = 32
	lastPrintable  = 126
)

func cleanName(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r >= firstPrintable && r <= lastPrintable && b.Len() < maxCallsign {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func callsign(name, path string) string {
	if name != "" {
		return name
	}
	id := strings.TrimSuffix(filepath.Base(path), ".json")
	if len(id) >= 4 {
		return "Pilot " + id[:4]
	}
	return "Pilot"
}
