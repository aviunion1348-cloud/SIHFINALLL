package main

// logbook.go — append-only, hash-chained, ed25519-signed event log.
//
// Every decision the system makes (auction outcome, corridor lock, dispatch,
// relay election, key revocation) is appended here. Each event carries:
//   - prev_hash : SHA-256 of the previous event's hash  (tamper-evident chain)
//   - hash      : SHA-256 over the canonical event body
//   - sig       : ed25519 signature over that hash by the node identity
//
// RTI queries ("why was this signal green for that convoy?") reduce to:
// fetch event N, verify sig, walk the chain. See docs/architecture.md.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type Event struct {
	Seq      uint64    `json:"seq"`
	TS       time.Time `json:"ts"`
	Kind     string    `json:"kind"`
	Node     string    `json:"node"`
	Msg      string    `json:"msg"`
	Payload  any       `json:"payload,omitempty"`
	PrevHash string    `json:"prev_hash"`
	Hash     string    `json:"hash"`
	Sig      string    `json:"sig"`
}

type LogBook struct {
	mu     sync.Mutex
	events []Event
	id     *Identity
	genesis [32]byte // all-zero genesis
}

func NewLogBook(id *Identity) *LogBook {
	return &LogBook{id: id, events: []Event{}}
}

// Canonical returns the deterministic byte form of an event's body.
func (e Event) Canonical() []byte {
	b, _ := json.Marshal(struct {
		Seq  uint64
		TS   string
		Kind string
		Node string
		Msg  string
		Pay  any
	}{e.Seq, e.TS.UTC().Format(time.RFC3339Nano), e.Kind, e.Node, e.Msg, e.Payload})
	return b
}

// Append signs and chains a new event. Safe for concurrent use.
func (lb *LogBook) Append(kind, node, msg string, payload any) Event {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	seq := uint64(len(lb.events))
	prev := lb.genesis
	if seq > 0 {
		if hb, err := hex.DecodeString(lb.events[seq-1].Hash); err == nil && len(hb) == 32 {
			copy(prev[:], hb)
		}
	}
	e := Event{
		Seq:      seq,
		TS:       time.Now(),
		Kind:     kind,
		Node:     node,
		Msg:      msg,
		Payload:  payload,
		PrevHash: hex.EncodeToString(prev[:]),
	}
	h := sha256.Sum256(e.Canonical())
	e.Hash = hex.EncodeToString(h[:])
	e.Sig = hex.EncodeToString(lb.id.Sign(h[:]))
	lb.events = append(lb.events, e)
	return e
}

// Tail returns the last n events (oldest first).
func (lb *LogBook) Tail(n int) []Event {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	start := len(lb.events) - n
	if start < 0 {
		start = 0
	}
	out := make([]Event, 0, len(lb.events)-start)
	out = append(out, lb.events[start:]...)
	return out
}

func (lb *LogBook) Len() int {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	return len(lb.events)
}

// VerifyChain re-hashes every event and re-walks the prev_hash links.
// Returns the index of the first broken event, or -1 if intact.
// It deliberately does NOT trust stored hashes: it recomputes from bodies.
func (lb *LogBook) VerifyChain() int {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	var prev [32]byte // genesis zeros
	for i, e := range lb.events {
		if e.PrevHash != hex.EncodeToString(prev[:]) {
			return i
		}
		h := sha256.Sum256(e.Canonical())
		if e.Hash != hex.EncodeToString(h[:]) {
			return i
		}
		sig, err := hex.DecodeString(e.Sig)
		if err != nil || !Verify(lb.id.Public, h[:], sig) {
			return i
		}
		_, _ = hex.DecodeString(e.Hash)
		copy(prev[:], h[:])
	}
	return -1
}

// VerifyEvent verifies one stored event against the node's public key.
func (lb *LogBook) VerifyEvent(e Event) (ok bool, err error) {
	h := sha256.Sum256(e.Canonical())
	if e.Hash != hex.EncodeToString(h[:]) {
		return false, fmt.Errorf("event %d: body hash mismatch", e.Seq)
	}
	sig, err := hex.DecodeString(e.Sig)
	if err != nil {
		return false, fmt.Errorf("event %d: bad signature encoding: %w", e.Seq, err)
	}
	if !Verify(lb.id.Public, h[:], sig) {
		return false, fmt.Errorf("event %d: signature invalid", e.Seq)
	}
	return true, nil
}
