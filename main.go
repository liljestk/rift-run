//go:build !js

// Local HTTP host and single-owner game loop. Clients submit intent only.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type session struct {
	compact  bool
	id, path string
	profile  Profile
	updates  chan []byte
	inputs   chan Input
}
type hub struct {
	vault        *Raid
	enter, leave chan *session
	clients      map[string]*session
	raid         *Raid
	serial       int
	dirty        bool
}

func (h *hub) run() {
	clock := time.NewTicker(time.Second / hz)
	defer clock.Stop()
	for {
		select {
		case s := <-h.enter:
			h.add(s)
		case s := <-h.leave:
			h.remove(s)
		case <-clock.C:
			h.tick()
		}
	}
}

func (h *hub) add(s *session) {
	for _, old := range h.clients {
		if old.path == s.path {
			close(s.updates)
			return
		}
	}
	p, err := readProfile(s.path)
	if err != nil || len(h.clients) >= capacity {
		log.Print("join unavailable ", err)
		close(s.updates)
		return
	}
	h.dirty = true
	h.serial++
	s.id = strconv.Itoa(h.serial)
	s.profile = p
	h.clients[s.id] = s
	h.raid.Players[s.id] = &Pilot{Status: "ready"}
}

func (h *hub) publish() {
	for id, s := range h.clients {
		p := h.roomFor(s).Players[id]
		if p.Status == "secured" {
			recordExtract(p)
			var err error
			s.profile, err = deposit(s.path, s.profile, p)
			p.Status = "banked"
			if err != nil {
				log.Print("saving extraction: ", err)
				p.Status = "save failed"
			}
		}
	}
	for id, s := range h.clients {
		data, err := json.Marshal(h.roomFor(s).snapshot(id, s.profile))
		if err != nil {
			log.Print(err)
			continue
		}
		select {
		case s.updates <- data:
		default:
		}
	}
}

func (h *hub) connect(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("pilot")
	if err != nil || len(cookie.Value) != 64 {
		http.Error(w, "reload", 401)
		return
	}
	key, err := hex.DecodeString(cookie.Value)
	if err != nil {
		http.Error(w, "invalid pilot", 400)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionContextTakeover})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(512)
	s := &session{path: profilePath(hex.EncodeToString(key)),
		updates: make(chan []byte, 1), inputs: make(chan Input, 3)}
	h.enter <- s
	defer func() { h.leave <- s }()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go receive(ctx, cancel, conn, s)
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-s.updates:
			if !ok {
				return
			}
			timeout, stop := context.WithTimeout(ctx, 2*time.Second)
			err := conn.Write(timeout, websocket.MessageText, msg)
			stop()
			if err != nil {
				return
			}
		}
	}
}

func receive(ctx context.Context, cancel context.CancelFunc, c *websocket.Conn, s *session) {
	defer cancel()
	for {
		var input Input
		if wsjson.Read(ctx, c, &input) != nil {
			return
		}
		select {
		case s.inputs <- input:
		case <-ctx.Done():
			return
		}
	}
}

func main() {
	addr := os.Getenv("RIFT_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	h := hub{enter: make(chan *session), leave: make(chan *session), clients: make(map[string]*session), raid: newRaid(uint64(time.Now().Unix()))}
	go h.run()
	files := http.FileServer(http.Dir("web/dist"))
	http.HandleFunc("/raid", h.connect)
	http.HandleFunc("/profiles", handleProfile)
	http.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(tools); err != nil {
			log.Print(err)
		}
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("pilot"); err != nil && r.URL.Path == "/" {
			key := make([]byte, 32)
			rand.Read(key)
			setPilotCookie(w, hex.EncodeToString(key))
		}
		files.ServeHTTP(w, r)
	})
	server := http.Server{Addr: addr, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, WriteTimeout: 10 * time.Second}
	cert, key := os.Getenv("RIFT_TLS_CERT"), os.Getenv("RIFT_TLS_KEY")
	if cert != "" && key != "" {
		log.Print("https://", addr)
		log.Fatal(server.ListenAndServeTLS(cert, key))
	}
	log.Print("http://", addr)
	log.Fatal(server.ListenAndServe())
}
