// Pure profile types and callsign sanitization shared by server and P2P WASM builds.
package main

import (
	"path/filepath"
	"strings"
)

type Profile struct {
	Name                            string
	IP                              string
	Locker                          [15]int
	Stash                           [inventorySize]int
	Earned                          int
	Bank, Runs, Unlocked, Completed int
}

func cleanName(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r >= 32 && r <= 126 && b.Len() < 18 {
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
