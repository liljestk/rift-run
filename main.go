//go:build !js

// Local HTTP host and single-owner game loop. Clients submit intent only.
package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

const (
	defaultAddr  = "127.0.0.1:8080"
	updateQueue  = 12 // outbound messages per session
	inputQueue   = 16 // inbound commands per session
	writeTimeout = 2 * time.Second
)

type session struct {
	feed                feed
	stalled             bool
	compact, real       bool
	id, key, expedition string
	loading, busy, gone bool
	retry               int
	// attempts counts consecutive storage failures for backoff. abandon refunds
	// a run whose haul failed custody verification.
	attempts int
	abandon  bool
	pending  *outcome
	deferred *Input
	profile  Profile
	updates  chan []byte
	inputs   chan Input
}
type hub struct {
	clock        func() int64
	board        *bulletin
	store        repository
	completed    chan func()
	pool         roomPool
	enter, leave chan *session
	clients      map[string]*session
	serial       int
	dirty        bool
}

func (h *hub) run() {
	h.completed = make(chan func(), capacity)
	clock := time.NewTicker(time.Second / hz)
	defer clock.Stop()
	for {
		select {
		case done := <-h.completed:
			done()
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
		if old.key == s.key {
			close(s.updates)
			return
		}
	}
	if len(h.clients) >= capacity {
		close(s.updates)
		return
	}
	h.serial++
	s.id = strconv.Itoa(h.serial)
	s.loading = true
	h.clients[s.id] = s
	h.pool.lobby.Players[s.id] = &Pilot{Status: "ready"}
	h.submit(s, func() func() {
		p, recovered, err := h.store.resume(s.key)
		return func() {
			if err != nil {
				log.Print("load profile: ", err)
				close(s.updates)
				s.gone = true
				return
			}
			s.profile = p
			h.pool.lobby.Players[s.id].Report = recovered
			s.loading = false
		}
	})
}

func (h *hub) publish() {
	for id, s := range h.clients {
		p := h.roomFor(s).Players[id]
		h.settleRun(s, p)
	}
	for _, s := range h.clients {
		if s.loading || s.gone || s.stalled {
			continue
		}
		messages := h.dispatch(s, h.roomFor(s))
		s.deliver(messages)
	}
}

// Drop intermediate simulation frames under backpressure. Control packets
// always queue in order or terminate the stalled connection for a clean resync.
func (s *session) deliver(messages []wireMessage) {
	if len(messages) == 0 {
		return
	}
	// Keep 1 pipelined raid frame in flight so WS deflate overlap never drops a
	// tick, while leaving headroom for reliable control batches on small queues.
	raidLimit := min(2, max(1, cap(s.updates)-2))
	if messages[0].Type == "raid" && len(s.updates) >= raidLimit {
		return
	}
	batch, err := encodeBatch(messages)
	if s.updates == nil {
		return
	}
	if err != nil || len(batch) > cap(s.updates)-len(s.updates) {
		log.Print("closing stalled or invalid feed: ", err)
		s.stalled = true
		close(s.updates)
		return
	}
	for _, raw := range batch {
		s.updates <- raw
	}
}

func (h *hub) connect(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(pilotCookie)
	if err != nil || len(cookie.Value) != profileKeyHexLen {
		http.Error(w, "reload", http.StatusUnauthorized)
		return
	}
	key, err := hex.DecodeString(cookie.Value)
	if err != nil {
		http.Error(w, "invalid pilot", http.StatusBadRequest)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionContextTakeover})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxCommandBytes)
	s := &session{key: hex.EncodeToString(key),
		updates: make(chan []byte, updateQueue), inputs: make(chan Input, inputQueue)}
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
			timeout, stop := context.WithTimeout(ctx, writeTimeout)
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
		kind, raw, err := c.Read(ctx)
		if err != nil || kind != websocket.MessageText {
			return
		}
		input, err := decodeCommand(raw)
		if err != nil {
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
		addr = defaultAddr
	}
	if err := configureFrontier(os.Getenv("RIFT_FRONTIER_SECONDS")); err != nil {
		log.Fatal(err)
	}
	if err := configureProjectSeconds(os.Getenv("RIFT_PROJECT_SECONDS")); err != nil {
		log.Fatal(err)
	}
	store, err := openLedger(filepath.Join(os.Getenv("RIFT_DATA"), "profiles"))
	if err != nil {
		log.Fatal(err)
	}
	h := hub{store: store, enter: make(chan *session), leave: make(chan *session), clients: make(map[string]*session),
		pool: newRooms(uint64(time.Now().Unix()))}
	go h.run()
	files := http.FileServer(http.Dir("web/dist"))
	mux := http.NewServeMux()
	mux.HandleFunc("/raid", h.connect)
	mux.HandleFunc("/profiles", store.handleProfile)
	mux.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(gameCatalog()); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Replace missing or corrupt keys so /raid never rejects the page forever.
		if c, err := r.Cookie(pilotCookie); r.URL.Path == "/" && (err != nil || !validKey(c.Value)) {
			if key, err := newProfileKey(); err == nil {
				setPilotCookie(w, r, key)
			} else {
				log.Print("pilot key: ", err)
			}
		}
		files.ServeHTTP(w, r)
	})
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, WriteTimeout: 10 * time.Second}
	cert, key := os.Getenv("RIFT_TLS_CERT"), os.Getenv("RIFT_TLS_KEY")
	if (cert == "") != (key == "") {
		log.Fatal("set both RIFT_TLS_CERT and RIFT_TLS_KEY, or neither")
	}
	if cert != "" {
		log.Print("https://", addr)
		log.Fatal(server.ListenAndServeTLS(cert, key))
	}
	log.Print("http://", addr)
	log.Fatal(server.ListenAndServe())
}
