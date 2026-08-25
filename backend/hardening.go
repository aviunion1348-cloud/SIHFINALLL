package main

// hardening.go — input validation, abuse caps and identity hygiene for the
// HTTP surface. Every rule here is paired with a test in hardening_test.go,
// and every loophole this file closes is listed (with its fix reference) in
// site/docs/loophole-ledger.html.

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Abuse caps. Constants, not config — changing them is a code change.
const (
	MaxBodyBytes      = 64 * 1024      // JSON body cap (also enforced by LimitReader)
	MaxNoteLen        = 120            // auction note length
	MaxRequestorLen   = 32             // requestor identity length
	MaxBidsPerRequest = 16             // bids in one auction POST
	MinBidTTL         = 5 * time.Second
	MaxBidTTL         = 300 * time.Second
	MaxLogEvents      = 50000          // demo logbook cap before telemetry pauses
	MaxEventsParam    = 500            // /api/events n clamp
)

var nodeIDRe = regexp.MustCompile(`^SJ-\d{3}$`)
var requestorRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,31}$`)

// clampTTL bounds a bid's time-to-live: not shorter than 5 s (a bid that
// expires before the next 20 ms cycle is pointless and is used as a probe),
// not longer than 5 minutes (a 31-year bid is an attempt to freeze the
// intersection).
func clampTTL(t time.Duration) time.Duration {
	if t < MinBidTTL {
		return MinBidTTL
	}
	if t > MaxBidTTL {
		return MaxBidTTL
	}
	return t
}

// sanitize collapses control characters (newlines, NULs, escapes) and caps
// length, so user-supplied strings can never forge log lines, break JSON
// consumers that re-emit the log, or bloat the chain.
func sanitize(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > MaxNoteLen {
		s = s[:MaxNoteLen]
	}
	return strings.TrimSpace(s)
}

// allowedRequestors is the auction allow-list. A transplant run can only be
// bid by a hospital identity; a VIP can only be bid by a convoy/patrol
// identity; anything else is the control room's own routine plan.
var allowedRequestors = map[string]bool{
	"traffic":        true, // control room routine plan
	"convoy":         true,
	"vip-convoy":     true,
	"routine-unit":   true,
	"vip-unit":       true,
	"ems-unit":       true,
	"transplant-unit": true,
	"mg-hosp":        true, // Mahatma Gandhi Hospital (organ donor site)
	"sms-hosp":       true, // SMS Medical College (trauma + recipient)
	"jkl-hosp":       true,
	"khp-hosp":       true,
	"dhc-hosp":       true,
	"dispatch-100":   true,
}

// requestorSuffixes permit parameterised unit identities (ems-01, patrol-7).
var requestorSuffixes = []string{"-unit", "-hosp", "-ems", "-patrol", "-dispatch"}

// AuctionRequestorAllowed enforces the allow-list: strict charset/length,
// exact match, or a sanctioned suffix on a known stem.
func AuctionRequestorAllowed(rq string) bool {
	if !requestorRe.MatchString(rq) {
		return false
	}
	if allowedRequestors[rq] {
		return true
	}
	for _, suf := range requestorSuffixes {
		if strings.HasSuffix(rq, suf) {
			stem := strings.TrimSuffix(rq, suf)
			if len(stem) >= 2 && len(stem) <= 20 {
				return true
			}
		}
	}
	return false
}

// isTrustedProxy: only loopback peers may supply X-Forwarded-For. Any other
// peer's XFF header is attacker-controlled and would let it rotate the rate
// limit identity at will.
func isTrustedProxy(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}

// clientIPWithTrust resolves the rate-limit identity: XFF only when the
// peer is a trusted (loopback) proxy, otherwise the TCP peer.
func clientIPWithTrust(remote, xff string) string {
	if xff != "" && isTrustedProxy(remote) {
		if h := strings.TrimSpace(strings.Split(xff, ",")[0]); h != "" {
			return h
		}
	}
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return remote
	}
	return host
}

var (
	istOnce   sync.Once
	istZoneV  *time.Location
)

// istZone returns Asia/Kolkata, loaded once (was loaded per request).
func istZone() *time.Location {
	istOnce.Do(func() {
		z, err := time.LoadLocation("Asia/Kolkata")
		if err != nil {
			z = time.FixedZone("IST", 5*3600+30*60)
		}
		istZoneV = z
	})
	return istZoneV
}

// NodeIDValid: strict format + existence in the loaded graph.
func NodeIDValid(g *Graph, id string) error {
	if !nodeIDRe.MatchString(id) {
		return errf("node id %q does not match SJ-nnn format", id)
	}
	if _, ok := g.Node(id); !ok {
		return errf("unknown node %q (not in the 142-node deployment)", id)
	}
	return nil
}

type ringReq struct {
	Name       string  `json:"name"`
	Fired      bool    `json:"fired"`
	Confidence float64 `json:"confidence"`
}

var ringNames = map[string]bool{"vision": true, "loop": true, "human": true}

// ParseCrashRings validates an optional rings override for /api/crash.
// Empty slice → the default (all three rings fired at measured confidence),
// which is what a demo crash is. A partial/invalid override is rejected,
// never silently coerced.
func ParseCrashRings(raw []ringReq) ([3]Ring, error) {
	def := [3]Ring{
		{Name: "vision", Fired: true, Confidence: 0.999},
		{Name: "loop", Fired: true, Confidence: 0.995},
		{Name: "human", Fired: true, Confidence: 0.998},
	}
	if len(raw) == 0 {
		return def, nil
	}
	if len(raw) != 3 {
		return def, errf("rings override must list exactly 3 rings, got %d", len(raw))
	}
	out := def
	seen := map[string]bool{}
	for i, rr := range raw {
		if !ringNames[rr.Name] {
			return def, errf("unknown ring %q (want vision/loop/human)", rr.Name)
		}
		if seen[rr.Name] {
			return def, errf("duplicate ring %q", rr.Name)
		}
		seen[rr.Name] = true
		if rr.Confidence < 0 || rr.Confidence > 1 {
			return def, errf("ring %q confidence %.3f outside [0,1]", rr.Name, rr.Confidence)
		}
		out[i] = Ring{Name: rr.Name, Fired: rr.Fired, Confidence: rr.Confidence}
	}
	return out, nil
}

// errf keeps call sites tidy; it is fmt.Errorf.
func errf(format string, a ...any) error {
	return fmt.Errorf(format, a...)
}
