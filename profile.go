//go:build !js

// Passwordless profiles on the local server.
package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net"
	"net/http"
	"strings"
)

const (
	pilotCookie            = "pilot"
	profileKeyBytes        = 32
	pilotCookieMaxAge      = 365 * 24 * 60 * 60 // seconds
	maxProfileRequestBytes = 512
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

func (l *ledger) listProfiles(ip, active string) ([]ProfileSummary, error) {
	rows, err := l.db.Query("SELECT id,body FROM profiles ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProfileSummary
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		var p Profile
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if key != active && (p.IP == "" || p.IP != ip) {
			continue
		}
		out = append(out, ProfileSummary{ID: key, Name: callsign(p.Name, key), Bank: p.Bank, Runs: p.Runs, Active: key == active})
	}
	return out, rows.Err()
}

func (l *ledger) handleProfile(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	active := ""
	if c, err := r.Cookie(pilotCookie); err == nil && validKey(c.Value) {
		active = strings.ToLower(c.Value)
	}
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		list, err := l.listProfiles(ip, active)
		if err != nil {
			http.Error(w, "profiles unavailable", http.StatusInternalServerError)
			return
		}
		if err = json.NewEncoder(w).Encode(list); err != nil {
			log.Print("profiles: ", err)
		}
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	// Requiring JSON blocks simple cross-site form posts from switching profiles.
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		http.Error(w, "content type", http.StatusUnsupportedMediaType)
		return
	}
	var req struct {
		Name string
		ID   string
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxProfileRequestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.ID != "" {
		l.switchProfile(w, r, ip, req.ID)
		return
	}
	l.createProfile(w, r, ip, active, req.Name)
}

func (l *ledger) switchProfile(w http.ResponseWriter, r *http.Request, ip, id string) {
	if !validKey(id) {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	id = strings.ToLower(id)
	p, err := l.load(id)
	if err != nil || p.IP == "" || p.IP != ip {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	setPilotCookie(w, r, id)
	w.WriteHeader(http.StatusNoContent)
}

func (l *ledger) createProfile(w http.ResponseWriter, r *http.Request, ip, active, rawName string) {
	name := cleanName(rawName)
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	id, err := newProfileKey()
	if err != nil {
		http.Error(w, "key generation failed", http.StatusInternalServerError)
		return
	}
	next := Profile{Name: name, IP: ip}
	if err := l.createWithClaim(id, next, active, ip); err != nil {
		http.Error(w, "save failed", http.StatusInternalServerError)
		return
	}
	setPilotCookie(w, r, id)
	w.WriteHeader(http.StatusCreated)
}

// claimUnboundProfile binds an existing IP-less starter profile to the caller's IP
// before switching cookies away so the user can always switch back to it.
func claimUnboundProfile(tx *sql.Tx, active, ip string) error {
	if active == "" || ip == "" {
		return nil
	}
	var raw []byte
	err := tx.QueryRow("SELECT body FROM profiles WHERE id=?", active).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var cur Profile
	if err = json.Unmarshal(raw, &cur); err != nil {
		return err
	}
	if cur.IP != "" {
		return nil
	}
	cur.IP = ip
	return saveProfile(tx, active, cur)
}

func (l *ledger) createWithClaim(key string, p Profile, active, ip string) error {
	return l.transact(func(tx *sql.Tx) error {
		if err := claimUnboundProfile(tx, active, ip); err != nil {
			return err
		}
		raw, err := json.Marshal(p)
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO profiles(id,body) VALUES(?,?)", key, raw)
		return err
	})
}

func newProfileKey() (string, error) {
	raw := make([]byte, profileKeyBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func (l *ledger) create(key string, p Profile) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = l.db.Exec("INSERT INTO profiles(id,body) VALUES(?,?)", key, raw)
	return err
}

func setPilotCookie(w http.ResponseWriter, r *http.Request, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     pilotCookie,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   pilotCookieMaxAge,
	})
}
