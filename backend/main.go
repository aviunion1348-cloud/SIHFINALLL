// Command sanjaya is the node engine + console server for the Jaipur pilot.
//
// One stdlib-only binary (≈9 MB static) that:
//   - serves the static console (../site) with strict security headers
//   - runs the real priority auction, 3-ring consensus, corridor planner and
//     mesh failover model in-process
//   - exposes a small JSON API the console reads (falls back to replay mode
//     in the browser when this server is not running)
//
// Run:
//   go run . -addr :8080 -site ../site
//
// All decisions are appended to an ed25519-signed, hash-chained logbook
// (see logbook.go). The log is the audit trail for RTI queries.

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---------------------------------------------------------------- engine

type Engine struct {
	G       *Graph
	ID      *Identity
	LB      *LogBook
	Mesh    *Mesh
	Verifier *Verifier
	Planner  *CorridorPlanner
	Dispatch *Dispatcher
	Comms    *Comms
	Auditor  *Auditor
	Auction  *Auction
	boot     time.Time
	telemetry int64
}

func NewEngine(seedPath string) (*Engine, error) {
	g, err := LoadGraph()
	if err != nil {
		return nil, err
	}
	id := LoadIdentity(seedPath)
	lb := NewLogBook(id)
	mesh := NewMesh(g.Nodes(), 2500*time.Millisecond) // 2.5 s beat in sim (5 s on hardware)
	mesh.Link(g.Edges())

	gV := NewToolGate("Verifier", []string{"read_vision", "read_loop", "hotline_confirm"}, lb)
	gP := NewToolGate("CorridorPlanner", []string{"read_signal_phase", "lock_phase", "preempt_yellow"}, lb)
	gD := NewToolGate("Dispatcher", []string{"page_ems", "page_hazmat", "page_surgeon", "er_bed_assign"}, lb)
	gC := NewToolGate("Comms", []string{"speak", "strobe", "dial_100", "dial_112"}, lb)
	gA := NewToolGate("Auditor", []string{"sign", "append", "revoke_key"}, lb)

	planner := NewPlanner(g, id, lb)
	e := &Engine{
		G: g, ID: id, LB: lb, Mesh: mesh,
		Verifier:  NewVerifier(gV),
		Planner:   NewCorridorPlanner(gP, planner),
		Dispatch:  NewDispatcher(gD),
		Comms:     NewComms(gC),
		Auditor:   NewAuditor(gA, lb),
		Auction:   NewAuction("control-room"),
		boot:      time.Now(),
	}
	lb.Append("system.boot", "gateway",
		fmt.Sprintf("sanjaya engine up; %d nodes loaded; identity %s", g.Count(),
			hex.EncodeToString(id.Public[:6])), map[string]any{
		"nodes": g.Count(),
		"version": "v10.0.0",
	})
	return e, nil
}

// ---------------------------------------------------------------- ambient

// startAmbient keeps the mesh beating and logs honest, labelled telemetry.
// Telemetry is SYNTHETIC (it is a demo binary, not the physical mesh) and is
// labelled as such in every event — the master prompt forbids passing
// synthetic data off as measured data.
func (e *Engine) startAmbient(ctx context.Context) {
	go func() {
		beats := 0
		tick := time.NewTicker(2500 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
				case <-tick.C:
					for _, n := range e.G.Nodes() {
						if n.ID == "SJ-001" {
							continue
						}
						e.Mesh.Heartbeat(n.ID)
					}
					beats++
					// Log growth is capped: past MaxLogEvents the chain stops
					// taking synthetic telemetry (real decisions are never
					// dropped — they pre-empt this cap in production).
					if e.LB.Len() >= MaxLogEvents {
						continue
					}
					if beats%4 == 0 {
					atomic.AddInt64(&e.telemetry, 1)
					i := atomic.LoadInt64(&e.telemetry)
					// rotate a few node IDs for variety (deterministic)
					n := e.G.Nodes()[int((i*17)%int64(len(e.G.Nodes())))]
					online, relays, _ := e.Mesh.FailoverStats()
					topo := e.Mesh.Topology()
					var bat float64 = 90
					for _, tn := range topo {
						if tn.ID == n.ID {
							bat = tn.Battery
							break
						}
					}
					e.LB.Append("telemetry.sim", n.ID,
						fmt.Sprintf("synthetic telemetry (demo): %d/%d online, %d relay(s); %s battery %.0f%%",
							online, e.G.Count(), relays, n.ID, bat),
						map[string]any{"online": online, "relays": relays, "node": n.ID, "synthetic": true})
				}
			}
		}
	}()
}

// ---------------------------------------------------------------- http

type Server struct {
	e    *Engine
	site string
	lim  map[string]*bucket
	mu   sync.Mutex
}

type bucket struct {
	tokens float64
	last   time.Time
}

func (s *Server) allow(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.lim[ip]
	now := time.Now()
	if !ok {
		s.lim[ip] = &bucket{tokens: 10, last: now}
		return true
	}
	b.tokens += now.Sub(b.last).Seconds() * 10 // 10 req/s
	if b.tokens > 10 {
		b.tokens = 10
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// clientIP resolves the rate-limit identity. X-Forwarded-For is honoured
// only from trusted (loopback) proxies — otherwise any client can rotate
// the header to bypass the 10 req/s bucket.
func clientIP(r *http.Request) string {
	return clientIPWithTrust(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
}

// readJSONBody enforces the body cap explicitly: >64 KB is a 413, not a
// silent truncation (truncation would let a truncated JSON "parse" as
// garbage and produce confusing 400s).
func readJSONBody(r *http.Request) ([]byte, int) {
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes+1))
	if err != nil {
		return nil, 400
	}
	if len(body) > MaxBodyBytes {
		return nil, 413
	}
	return body, 0
}

func decodeStrict(body []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func (s *Server) securityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; media-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'self'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	s.securityHeaders(w)
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]any{"error": "method not allowed"})
		return
	}
	if !s.allow(clientIP(r)) {
		writeJSON(w, 429, map[string]any{"error": "rate limit exceeded (10 req/s)"})
		return
	}
	switch r.URL.Path {
	case "/api/health":
		writeJSON(w, 200, map[string]any{"ok": true, "ts": time.Now().UTC()})
	case "/api/status":
		online, relays, down := s.e.Mesh.FailoverStats()
		writeJSON(w, 200, map[string]any{
			"version":       "v10.0.0",
			"uptime_s":      int(time.Since(s.e.boot).Seconds()),
			"nodes_total":   s.e.G.Count(),
			"nodes_online":  online,
			"relays":        relays,
			"nodes_down":    down,
			"log_events":    s.e.LB.Len(),
			"log_intact":    s.e.LB.VerifyChain() == -1,
			"identity":      hex.EncodeToString(s.e.ID.Public[:6]),
			"tier_table":    map[string]int{"routine": 0, "vip": 1, "ems": 2, "transplant": 3},
		})
	case "/api/events":
		q := r.URL.Query()
		np := q.Get("n")
		if np == "" {
			np = q.Get("limit") // console uses "limit"; both accepted
		}
		n := 100
		if np != "" {
			v, err := strconv.Atoi(np)
			if err != nil || v < 1 {
				writeJSON(w, 400, map[string]any{"error": "n/limit must be a positive integer"})
				return
			}
			n = v
		}
		if n > MaxEventsParam {
			n = MaxEventsParam
		}
		writeJSON(w, 200, s.e.LB.Tail(n))
	case "/api/verify":
		rawSeq := r.URL.Query().Get("seq")
		seq := 0
		if rawSeq != "" {
			v, err := strconv.Atoi(rawSeq)
			if err != nil || v < 0 {
				writeJSON(w, 400, map[string]any{"error": "seq must be a non-negative integer"})
				return
			}
			seq = v
		}
		evs := s.e.LB.Tail(500)
		var target *struct {
			Seq uint64 `json:"seq"`
		}
		for i := range evs {
			if evs[i].Seq == uint64(seq) {
				target = &struct{ Seq uint64 `json:"seq"` }{Seq: evs[i].Seq}
				break
			}
		}
		if target == nil {
			writeJSON(w, 404, map[string]any{"error": "event not in tail window"})
			return
		}
		for i := range evs {
			if evs[i].Seq == uint64(seq) {
				ok, err := s.e.LB.VerifyEvent(evs[i])
				writeJSON(w, 200, map[string]any{
					"seq":     seq,
					"valid":   ok,
					"error":   errString(err),
					"chain":   s.e.LB.VerifyChain() == -1,
				})
				return
			}
		}
		writeJSON(w, 404, map[string]any{"error": "event not found"})
	case "/api/graph":
		writeJSON(w, 200, s.e.G.data)
	case "/api/agents":
		writeJSON(w, 200, AgentRoster())
	case "/api/mesh":
		online, relays, down := s.e.Mesh.FailoverStats()
		writeJSON(w, 200, map[string]any{
			"nodes":    s.e.Mesh.Topology(),
			"online":   online,
			"relays":   relays,
			"down":     down,
			"events":   s.e.Mesh.Events(),
			"budget_s": RelayBudget.Seconds(),
		})
	case "/api/auction":
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		body, code := readJSONBody(r)
		if code != 0 {
			writeJSON(w, code, map[string]any{"error": "request body too large (max 64 KB)"})
			return
		}
		var in struct {
			Tier      int    `json:"tier"`
			Requestor string `json:"requestor"`
			Note      string `json:"note"`
			ExpiresS  int    `json:"expires_s"`
			Bids      []struct {
				Tier      int    `json:"tier"`
				Requestor string `json:"requestor"`
				Note      string `json:"note"`
			} `json:"bids"`
		}
		if err := decodeStrict(body, &in); err != nil {
			writeJSON(w, 400, map[string]any{"error": "bad JSON: " + err.Error()})
			return
		}
		type oneBid struct {
			Tier      int
			Requestor string
			Note      string
		}
		set := []oneBid{}
		if len(in.Bids) > 0 {
			if len(in.Bids) > MaxBidsPerRequest {
				writeJSON(w, 400, map[string]any{"error": "max " + strconv.Itoa(MaxBidsPerRequest) + " bids per request"})
				return
			}
			for _, b := range in.Bids {
				set = append(set, oneBid{b.Tier, b.Requestor, b.Note})
			}
		} else {
			set = append(set, oneBid{in.Tier, in.Requestor, in.Note})
		}
		ttl := clampTTL(time.Duration(in.ExpiresS) * time.Second)
		for _, b := range set {
			rq := sanitize(b.Requestor)
			if !AuctionRequestorAllowed(rq) {
				writeJSON(w, 403, map[string]any{"error": "requestor " + strconv.Quote(rq) + " not on the dispatch allow-list"})
				return
			}
			s.e.Auction.Submit(Bid{
				Tier:      b.Tier, // clamped inside Submit
				Requestor: rq,
				Note:      sanitize(b.Note),
				ExpiresAt: time.Now().Add(ttl),
			})
		}
		d := s.e.Auction.Settle(time.Now())
		s.e.LB.Append("auction.decision", d.Intersection,
			fmt.Sprintf("winner %s (tier %d): %s", d.Winner, d.WinnerTier, d.Reason),
			map[string]any{"winner": d.Winner, "tier": d.WinnerTier, "bids": len(d.Bids)})
		writeJSON(w, 200, d)
	case "/api/corridor":
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		body, code := readJSONBody(r)
		if code != 0 {
			writeJSON(w, code, map[string]any{"error": "request body too large (max 64 KB)"})
			return
		}
		var in struct {
			Origin      string `json:"origin"`
			Destination string `json:"destination"`
			Hour        int    `json:"hour"`
		}
		if err := decodeStrict(body, &in); err != nil {
			writeJSON(w, 400, map[string]any{"error": "bad JSON: " + err.Error()})
			return
		}
		if in.Origin == "" || in.Destination == "" {
			writeJSON(w, 400, map[string]any{"error": "origin and destination (node ids) are required"})
			return
		}
		if in.Origin == in.Destination {
			writeJSON(w, 400, map[string]any{"error": "origin and destination must differ"})
			return
		}
		if err := NodeIDValid(s.e.G, in.Origin); err != nil {
			writeJSON(w, 400, map[string]any{"error": errString(err)})
			return
		}
		if err := NodeIDValid(s.e.G, in.Destination); err != nil {
			writeJSON(w, 400, map[string]any{"error": errString(err)})
			return
		}
		if in.Hour < 0 || in.Hour > 23 {
			in.Hour = time.Now().In(istZone()).Hour()
		}
		rt, err := s.e.G.Dijkstra(in.Origin, in.Destination, in.Hour)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": errString(err)})
			return
		}
		s.e.LB.Append("corridor.query", in.Origin,
			fmt.Sprintf("route %s -> %s: %.1f km, %.1f min with corridor vs %.1f min baseline",
				in.Origin, in.Destination, rt.DistKm, rt.CorMin, rt.BaseMin),
			map[string]any{"km": rt.DistKm, "cor_min": rt.CorMin, "base_min": rt.BaseMin})
		writeJSON(w, 200, rt)
	case "/api/crash":
		// Full M01 cascade through the agents. POST {x, y, hour}
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		body, code := readJSONBody(r)
		if code != 0 {
			writeJSON(w, code, map[string]any{"error": "request body too large (max 64 KB)"})
			return
		}
		var in struct {
			X    float64   `json:"x"`
			Y    float64   `json:"y"`
			Hour int       `json:"hour"`
			Rings []ringReq `json:"rings"` // optional override; validates the refusal path
		}
		if err := decodeStrict(body, &in); err != nil {
			writeJSON(w, 400, map[string]any{"error": "bad JSON: " + err.Error()})
			return
		}
		if in.X < 0 || in.X > 1000 || in.Y < 0 || in.Y > 1000 {
			writeJSON(w, 400, map[string]any{"error": "x,y must be within the 0..1000 schematic space"})
			return
		}
		if in.Hour < 0 || in.Hour > 23 {
			in.Hour = time.Now().In(istZone()).Hour()
		}
		rings, err := ParseCrashRings(in.Rings)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": errString(err)})
			return
		}
		cons, err := s.e.Verifier.Check(rings, DefaultVerifierParams())
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": errString(err)})
			return
		}
		if !cons.Approved {
			writeJSON(w, 200, map[string]any{"consensus": cons, "dispatched": false})
			return
		}
		plan, err := s.e.Planner.LockRoute(in.X, in.Y, in.Hour, rings)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": errString(err)})
			return
		}
		paged, err := s.e.Dispatch.Page(plan.Dispatch)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": "dispatch: " + errString(err)})
			return
		}
		_ = s.e.Comms.Speak("hi", "Traffic hold: emergency corridor active. Please do not enter the marked lanes.")
		_ = s.e.Auditor.Sign("cascade-complete")
		writeJSON(w, 200, map[string]any{
			"consensus": cons,
			"dispatched": true,
			"paged":      paged,
			"plan":       plan,
		})
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown api route"})
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) {
	s.securityHeaders(w)
	p := r.URL.Path
	if p == "/" {
		p = "/index.html"
	}
	// path traversal guard: reject any '..' after cleaning
	clean := path.Clean(p)
	if strings.Contains(clean, "..") {
		http.NotFound(w, r)
		return
	}
	file := s.site + clean
	if fi, err := os.Stat(file); err == nil && fi.IsDir() {
		file += "/index.html"
	}
	http.ServeFile(w, r, file)
}

// ---------------------------------------------------------------- main

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	site := flag.String("site", "../site", "static site root")
	seed := flag.String("seed", "data/seed.hex", "node identity seed file")
	flag.Parse()

	e, err := NewEngine(*seed)
	if err != nil {
		log.Fatalf("engine: %v", err)
	}

	srv := &Server{e: e, site: *site, lim: map[string]*bucket{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", srv.handleAPI)
	mux.HandleFunc("/", srv.serveStatic)

	httpServer := &http.Server{
		Addr:         *addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.startAmbient(ctx)

	log.Printf("sanjaya console + engine on %s (site: %s)", *addr, *site)
	log.Printf("node identity: %s", hex.EncodeToString(e.ID.Public[:6]))
	err = httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("http: %v", err)
	}
}


