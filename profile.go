//go:build !js

// Local profile ledger. Atomically replace one complete profile per transition.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type ProfileSummary struct {
	ID     string
	Name   string
	Bank   int
	Runs   int
	Active bool
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func profileDir() string {
	return filepath.Join(os.Getenv("RIFT_DATA"), "profiles")
}

func profilePath(key string) string {
	return filepath.Join(profileDir(), key+".json")
}

func listProfiles(ip, active string) []ProfileSummary {
	entries, err := os.ReadDir(profileDir())
	if err != nil {
		return nil
	}
	var out []ProfileSummary
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if len(id) != 64 {
			continue
		}
		p, err := readProfile(filepath.Join(profileDir(), name))
		if err != nil {
			continue
		}
		if id != active && (p.IP == "" || p.IP != ip) {
			continue
		}
		out = append(out, ProfileSummary{ID: id, Name: callsign(p.Name, name), Bank: p.Bank, Runs: p.Runs, Active: id == active})
	}
	return out
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	active := ""
	if c, err := r.Cookie("pilot"); err == nil && len(c.Value) == 64 {
		active = c.Value
	}
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(listProfiles(ip, active))
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name string
		ID   string
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.ID != "" {
		switchProfile(w, ip, req.ID)
		return
	}
	createProfile(w, ip, req.Name)
}

func switchProfile(w http.ResponseWriter, ip, id string) {
	if len(id) != 64 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if _, err := hex.DecodeString(id); err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	p, err := readProfile(profilePath(id))
	if err != nil || p.IP != ip {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	setPilotCookie(w, id)
	w.WriteHeader(http.StatusNoContent)
}

func createProfile(w http.ResponseWriter, ip, rawName string) {
	name := cleanName(rawName)
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	id := hex.EncodeToString(raw)
	next := Profile{Name: name, IP: ip}
	if _, err := persist(profilePath(id), Profile{}, next); err != nil {
		http.Error(w, "save failed", http.StatusInternalServerError)
		return
	}
	setPilotCookie(w, id)
	w.WriteHeader(http.StatusCreated)
}

func setPilotCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "pilot",
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   31536000,
	})
}

func readProfile(path string) (Profile, error) {
	var p Profile
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(raw, &p)
	if p.Unlocked != 0 {
		for i := 2; i < inventorySize; i++ {
			if p.Unlocked&(1<<i) != 0 {
				p.Stash[i]++
			}
		}
		p.Unlocked = 0
	}
	p.Earned = max(p.Earned, p.Bank)
	return p, err
}

func deposit(path string, p Profile, pilot *Pilot) (Profile, error) {
	next := p
	next.Runs++
	for _, id := range pilot.Armor {
		if id > 0 {
			next.Locker[id-1]++
		}
	}
	next.Bank += pilot.Cargo + pilot.Bonus
	next.Earned += pilot.Cargo + pilot.Bonus
	for _, id := range pilot.Bag {
		next.Stash[id]++
	}
	if pilot.Bonus > 0 {
		next.Completed |= 1 << pilot.Mission
	}
	return persist(path, p, next)
}
func persist(path string, p, next Profile) (Profile, error) {
	raw, err := json.Marshal(next)
	if err != nil {
		return p, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return p, err
	}
	if err = os.WriteFile(path+".tmp", raw, 0600); err != nil {
		return p, err
	}
	if err = os.Rename(path+".tmp", path); err != nil {
		return p, err
	}
	return next, nil
}
