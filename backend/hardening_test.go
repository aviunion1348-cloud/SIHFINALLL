package main

// hardening_test.go — every abuse cap and validation rule in hardening.go /
// main.go, exercised end-to-end over HTTP. Paired with the loophole ledger
// in site/docs/loophole-ledger.html (fix references H-xx).

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	e, err := NewEngine("data/seed.hex")
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	srv := &Server{e: e, site: t.TempDir(), lim: map[string]*bucket{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", srv.handleAPI)
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func postJSON(t *testing.T, url string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(body)
	r, err := http.Post(url, "application/json", &buf)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer r.Body.Close()
	raw, _ := io.ReadAll(r.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return r.StatusCode, out
}

// H-01: rate limit actually 429s under burst.
func TestServer_RateLimitBurst(t *testing.T) {
	ts := testServer(t)
	var got429 int
	for i := 0; i < 25; i++ {
		r, err := http.Get(ts.URL + "/api/health")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if r.StatusCode == 429 {
			got429++
		}
		r.Body.Close()
	}
	if got429 == 0 {
		t.Fatalf("25 rapid requests produced no 429 — rate limit is not engaging")
	}
}

// H-02: >64 KB body → 413, not a silent truncation.
func TestServer_BodyCap413(t *testing.T) {
	ts := testServer(t)
	big := map[string]any{"origin": "SJ-001", "destination": "SJ-070", "hour": 20, "junk": strings.Repeat("x", 70*1024)}
	r, err := http.Post(ts.URL+"/api/corridor", "application/json", jsonBody(big))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer r.Body.Close()
	if r.StatusCode != 413 {
		t.Fatalf("want 413 for 70 KB body, got %d", r.StatusCode)
	}
}

// H-03: bid TTL clamped to [5 s, 300 s].
func TestServer_AuctionTTLClamped(t *testing.T) {
	if got := clampTTL(10 * 365 * 24 * time.Hour); got != MaxBidTTL {
		t.Fatalf("31-year bid not clamped to %v, got %v", MaxBidTTL, got)
	}
	if got := clampTTL(10 * time.Millisecond); got != MinBidTTL {
		t.Fatalf("10 ms bid not clamped up to %v, got %v", MinBidTTL, got)
	}
	if got := clampTTL(30 * time.Second); got != 30*time.Second {
		t.Fatalf("30 s TTL should pass through, got %v", got)
	}
}

// H-04: more than 16 bids in one request is rejected.
func TestServer_AuctionBidCap(t *testing.T) {
	ts := testServer(t)
	bids := make([]map[string]any, 0, MaxBidsPerRequest+1)
	for i := 0; i < MaxBidsPerRequest+1; i++ {
		bids = append(bids, map[string]any{"tier": 0, "requestor": "traffic"})
	}
	code, out := postJSON(t, ts.URL+"/api/auction", map[string]any{"bids": bids})
	if code != 400 {
		t.Fatalf("want 400 for 17 bids, got %d: %v", code, out)
	}
}

// H-05: auction requestor allow-list — a made-up identity is refused.
func TestServer_AuctionAllowList(t *testing.T) {
	ts := testServer(t)
	code, out := postJSON(t, ts.URL+"/api/auction", map[string]any{"tier": 3, "requestor": "evil-sp-office"})
	if code != 403 {
		t.Fatalf("want 403 for non-allow-listed requestor, got %d: %v", code, out)
	}
	// and a sanctioned hospital identity goes through
	code, out = postJSON(t, ts.URL+"/api/auction", map[string]any{"tier": 3, "requestor": "mg-hosp", "note": "organ run"})
	if code != 200 {
		t.Fatalf("want 200 for mg-hosp, got %d: %v", code, out)
	}
	if out["winner"] == nil {
		t.Fatalf("expected a winner in %v", out)
	}
}

// H-06: requestor strings are charset+length limited before touching the log.
func TestServer_AuctionRequestorMalformed(t *testing.T) {
	ts := testServer(t)
	code, _ := postJSON(t, ts.URL+"/api/auction", map[string]any{"tier": 0, "requestor": strings.Repeat("a", 64)})
	if code != 403 {
		t.Fatalf("64-char requestor should be rejected, got %d", code)
	}
	code, _ = postJSON(t, ts.URL+"/api/auction", map[string]any{"tier": 0, "requestor": "UPPER-CASE!"})
	if code != 403 {
		t.Fatalf("bad-charset requestor should be rejected, got %d", code)
	}
}

// H-07: oversized notes are capped, not stored verbatim.
func TestAuction_NoteClamped(t *testing.T) {
	a := NewAuction("test")
	b := a.Submit(Bid{Tier: 0, Requestor: "traffic", Note: strings.Repeat("n", 500)})
	if len(b.Note) != MaxNoteLen {
		t.Fatalf("note not capped at %d, got %d", MaxNoteLen, len(b.Note))
	}
}

// H-08: corridor node ids are format- and existence-checked.
func TestServer_CorridorNodeValidation(t *testing.T) {
	ts := testServer(t)
	code, _ := postJSON(t, ts.URL+"/api/corridor", map[string]any{"origin": "XX-999", "destination": "SJ-070", "hour": 20})
	if code != 400 {
		t.Fatalf("bad-format node id should 400, got %d", code)
	}
	code, _ = postJSON(t, ts.URL+"/api/corridor", map[string]any{"origin": "SJ-999", "destination": "SJ-070", "hour": 20})
	if code != 400 {
		t.Fatalf("unknown node id should 400, got %d", code)
	}
	code, _ = postJSON(t, ts.URL+"/api/corridor", map[string]any{"origin": "SJ-001", "destination": "SJ-001", "hour": 20})
	if code != 400 {
		t.Fatalf("origin==destination should 400, got %d", code)
	}
	code, _ = postJSON(t, ts.URL+"/api/corridor", map[string]any{"origin": "SJ-001", "destination": "SJ-070", "hour": 20})
	if code != 200 {
		t.Fatalf("valid corridor should 200, got %d", code)
	}
}

// H-09: unknown JSON fields are rejected (strict decode) — no silent
// smuggling of extra payload into handlers.
func TestServer_StrictJSON(t *testing.T) {
	ts := testServer(t)
	code, _ := postJSON(t, ts.URL+"/api/corridor", map[string]any{"origin": "SJ-001", "destination": "SJ-070", "hour": 20, "smuggled": "field"})
	if code != 400 {
		t.Fatalf("unknown field should 400 under strict decode, got %d", code)
	}
}

// H-10: crash rings override — two rings must produce a logged refusal,
// proving the refusal path against the real engine (not just the sim).
func TestServer_CrashTwoRingsWithheld(t *testing.T) {
	ts := testServer(t)
	code, out := postJSON(t, ts.URL+"/api/crash", map[string]any{
		"x": 455, "y": 455, "hour": 20,
		"rings": []map[string]any{
			{"name": "vision", "fired": true, "confidence": 0.999},
			{"name": "loop", "fired": true, "confidence": 0.995},
			{"name": "human", "fired": false},
		},
	})
	if code != 200 {
		t.Fatalf("want 200 (refusal is a valid outcome), got %d: %v", code, out)
	}
	if out["dispatched"] != false {
		t.Fatalf("2-ring crash must not dispatch: %v", out)
	}
	cons, _ := out["consensus"].(map[string]any)
	if cons == nil || cons["approved"] != false {
		t.Fatalf("consensus must be unapproved: %v", cons)
	}
}

// H-11: bogus ring names / out-of-range confidence are rejected.
func TestServer_CrashRingValidation(t *testing.T) {
	ts := testServer(t)
	code, _ := postJSON(t, ts.URL+"/api/crash", map[string]any{
		"x": 455, "y": 455,
		"rings": []map[string]any{
			{"name": "drone", "fired": true, "confidence": 0.999},
			{"name": "loop", "fired": true, "confidence": 0.995},
			{"name": "human", "fired": true, "confidence": 0.998},
		},
	})
	if code != 400 {
		t.Fatalf("unknown ring name should 400, got %d", code)
	}
	code, _ = postJSON(t, ts.URL+"/api/crash", map[string]any{
		"x": 455, "y": 455,
		"rings": []map[string]any{
			{"name": "vision", "fired": true, "confidence": 1.5},
			{"name": "loop", "fired": true, "confidence": 0.995},
			{"name": "human", "fired": true, "confidence": 0.998},
		},
	})
	if code != 400 {
		t.Fatalf("confidence 1.5 should 400, got %d", code)
	}
	code, _ = postJSON(t, ts.URL+"/api/crash", map[string]any{
		"x": 455, "y": 455,
		"rings": []map[string]any{
			{"name": "vision", "fired": true, "confidence": 0.999},
			{"name": "loop", "fired": true, "confidence": 0.995},
		},
	})
	if code != 400 {
		t.Fatalf("2-entry rings override should 400, got %d", code)
	}
}

// H-12: X-Forwarded-For is honoured only from loopback peers.
func TestClientIP_XFFTrust(t *testing.T) {
	if got := clientIPWithTrust("203.0.113.9:51022", "10.0.0.1, 10.0.0.2"); got != "203.0.113.9" {
		t.Fatalf("non-trusted peer must not honor XFF, got %q", got)
	}
	if got := clientIPWithTrust("127.0.0.1:51022", "10.0.0.1, 10.0.0.2"); got != "10.0.0.1" {
		t.Fatalf("loopback proxy must honor first XFF hop, got %q", got)
	}
	if got := clientIPWithTrust("[::1]:51022", "10.0.0.7"); got != "10.0.0.7" {
		t.Fatalf("loopback IPv6 proxy must honor XFF, got %q", got)
	}
}

// H-13: log strings are sanitized — control characters cannot forge lines.
func TestLogSanitize(t *testing.T) {
	in := "good\n\nFAKE LINE\x00more\r\n  spaces"
	got := sanitize(in)
	if strings.ContainsAny(got, "\n\r\x00") {
		t.Fatalf("sanitize left control chars: %q", got)
	}
	if got != "good FAKE LINE more spaces" {
		t.Fatalf("sanitize mangled text: %q", got)
	}
	long := strings.Repeat("a", 500)
	if len(sanitize(long)) != MaxNoteLen {
		t.Fatalf("sanitize did not cap length")
	}
}

// H-14: verify endpoint rejects malformed seq explicitly.
func TestServer_VerifySeqValidation(t *testing.T) {
	ts := testServer(t)
	for _, bad := range []string{"abc", "-5"} {
		r, err := http.Get(ts.URL + "/api/verify?seq=" + bad)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if r.StatusCode != 400 {
			t.Fatalf("seq=%q should 400, got %d", bad, r.StatusCode)
		}
		r.Body.Close()
	}
}

// H-15: events param is strict and clamped.
func TestServer_EventsParam(t *testing.T) {
	ts := testServer(t)
	r, _ := http.Get(ts.URL + "/api/events?n=-3")
	if r.StatusCode != 400 {
		t.Fatalf("n=-3 should 400, got %d", r.StatusCode)
	}
	r.Body.Close()
	r, _ = http.Get(ts.URL + "/api/events?limit=99999")
	if r.StatusCode != 200 {
		t.Fatalf("large limit should clamp to 200, got %d", r.StatusCode)
	}
	raw, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if !strings.Contains(string(raw), "synthetic telemetry") && !strings.Contains(string(raw), "system.boot") {
		t.Fatalf("expected events content, got: %.200s", raw)
	}
}

// H-16: wrong methods are 405, unknown routes 404.
func TestServer_MethodsAnd404(t *testing.T) {
	ts := testServer(t)
	r, _ := http.NewRequest("DELETE", ts.URL+"/api/status", nil)
	res, _ := http.DefaultClient.Do(r)
	if res.StatusCode != 405 {
		t.Fatalf("DELETE should 405, got %d", res.StatusCode)
	}
	res.Body.Close()
	r2, _ := http.Get(ts.URL + "/api/nope")
	if r2.StatusCode != 404 {
		t.Fatalf("unknown route should 404, got %d", r2.StatusCode)
	}
	r2.Body.Close()
}

// H-17: static path traversal is refused even in encoded form.
func TestServer_PathTraversalBlocked(t *testing.T) {
	e, _ := NewEngine("data/seed.hex")
	srv := &Server{e: e, site: t.TempDir(), lim: map[string]*bucket{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", srv.handleAPI)
	mux.HandleFunc("/", srv.serveStatic)
	ts := httptest.NewServer(mux)
	defer ts.Close()
	for _, p := range []string{"/../backend/go.mod", "/%2e%2e/backend/go.mod"} {
		r, _ := http.Get(ts.URL + p)
		body, _ := io.ReadAll(r.Body)
		if r.StatusCode != 404 && strings.Contains(string(body), "module sanjaya") {
			t.Fatalf("path traversal leaked go.mod via %s", p)
		}
		r.Body.Close()
	}
}

// H-18: concurrent requests don't corrupt the logbook chain.
// (Goroutines report on a channel; t.* is never called off the test goroutine.)
func TestServer_ConcurrentLogIntegrity(t *testing.T) {
	ts := testServer(t)
	type result struct{ code int }
	done := make(chan result, 40)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				body := jsonBody(map[string]any{"origin": "SJ-001", "destination": "SJ-070", "hour": 20})
				r, err := http.Post(ts.URL+"/api/corridor", "application/json", body)
				if err != nil {
					done <- result{code: -1}
					return
				}
				io.Copy(io.Discard, r.Body)
				r.Body.Close()
				done <- result{code: r.StatusCode}
			}
		}()
	}
	wg.Wait()
	close(done)
	var ok200, ok429, other int
	for res := range done {
		switch res.code {
		case 200:
			ok200++
		case 429:
			ok429++
		default:
			other++
		}
	}
	if other > 0 {
		t.Fatalf("unexpected status codes under concurrent load: 200=%d 429=%d other=%d", ok200, ok429, other)
	}
	if ok200 < 10 {
		t.Fatalf("expected at least 10 accepted corridors, got %d (429=%d)", ok200, ok429)
	}
	time.Sleep(1100 * time.Millisecond) // let the 10 req/s bucket refill
	r, _ := http.Get(ts.URL + "/api/verify?seq=0")
	raw, _ := io.ReadAll(r.Body)
	r.Body.Close()
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	if out["valid"] != true || out["chain"] != true {
		t.Fatalf("log chain broken after concurrent load: %s", raw)
	}
}

// H-19: loopback detection edge cases.
func TestIsTrustedProxy(t *testing.T) {
	if !isTrustedProxy("127.0.0.1:8080") {
		t.Fatalf("127.0.0.1 must be trusted")
	}
	if !isTrustedProxy("127.1.1.1:8080") {
		t.Fatalf("127/8 is loopback per net.IP.IsLoopback — a local peer, must be trusted")
	}
	if isTrustedProxy("192.168.1.5:51022") {
		t.Fatalf("a LAN peer must NOT be able to supply XFF")
	}
	if isTrustedProxy("::1:8080") {
		// net.SplitHostPort on bracketed IPv6 with no port fails → untrusted
		t.Fatalf("malformed remote must not be trusted")
	}
	_ = net.ParseIP
}

func jsonBody(v any) *bytes.Buffer {
	b := &bytes.Buffer{}
	_ = json.NewEncoder(b).Encode(v)
	return b
}
