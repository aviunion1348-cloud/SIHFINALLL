package main

// auction.go — the 20 ms priority auction.
//
// Every intersection settles a tiny auction between competing demands.
// Tiers are COMPILE-TIME CONSTANTS: a Tier-3 (organ transplant) can never be
// demoted to a Tier-1 (VIP), because no code path can write to the table.
// This is the structural answer to "who can call the SP fastest wins."
//
// The auction is deterministic and pure, so it is fully testable:
//   TestAuction_TransplantBeatsVIP, TestAuction_ExpiresDropped, etc.

import (
	"fmt"
	"sort"
	"time"
)

// Tiers — higher wins. These are consts, not config.
const (
	TierRoutine    = 0 // normal traffic signal plan
	TierVIP        = 1 // protocol movement (cannot outrank life-safety)
	TierEMS        = 2 // fire / ambulance / crash response
	TierTransplant = 3 // organ corridor (highest; cold-ischemia clock)
)

var TierName = map[int]string{
	TierRoutine:    "routine",
	TierVIP:        "vip",
	TierEMS:        "ems",
	TierTransplant: "transplant",
}

type Bid struct {
	ID        string    `json:"id"`
	Tier      int       `json:"tier"`
	Requestor string    `json:"requestor"`
	Note      string    `json:"note,omitempty"`
	At        time.Time `json:"at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Decision struct {
	Intersection string    `json:"intersection"`
	Winner       string    `json:"winner"`      // bid ID or "-"
	WinnerTier   int       `json:"winner_tier"`
	Reason       string    `json:"reason"`
	At           time.Time `json:"at"`
	Bids         []Bid     `json:"bids"`
}

// Auction holds pending bids for one intersection and settles them.
type Auction struct {
	Intersection string
	bids         []Bid
	settlesAt    time.Time
}

func NewAuction(intersection string) *Auction {
	return &Auction{Intersection: intersection, settlesAt: time.Now().Add(20 * time.Millisecond)}
}

// Submit adds a bid and returns it. Tier is clamped to the valid range;
// requestor/note are length-capped so the logbook and decision payloads
// can never be inflated by an oversized string.
func (a *Auction) Submit(b Bid) Bid {
	if b.Tier < TierRoutine || b.Tier > TierTransplant {
		b.Tier = TierRoutine
	}
	if len(b.Requestor) > MaxRequestorLen {
		b.Requestor = b.Requestor[:MaxRequestorLen]
	}
	if len(b.Note) > MaxNoteLen {
		b.Note = b.Note[:MaxNoteLen]
	}
	if b.ID == "" {
		b.ID = fmt.Sprintf("bid-%d", time.Now().UnixNano())
	}
	if b.At.IsZero() {
		b.At = time.Now()
	}
	if b.ExpiresAt.IsZero() {
		b.ExpiresAt = b.At.Add(30 * time.Second)
	}
	a.bids = append(a.bids, b)
	return b
}

// Settle picks the winner. Pure over the current bid set:
//   1. drop expired bids
//   2. highest tier wins
//   3. within a tier, first-come (At, then ID) — no lobbying, no order tricks
func (a *Auction) Settle(now time.Time) Decision {
	live := a.bids[:0:0]
	var dropped int
	for _, b := range a.bids {
		if now.Before(b.ExpiresAt) || now.Equal(b.ExpiresAt) {
			live = append(live, b)
		} else {
			dropped++
		}
	}
	a.bids = live

	d := Decision{
		Intersection: a.Intersection,
		At:           now,
		Bids:         append([]Bid(nil), live...),
		Winner:       "-",
		WinnerTier:   TierRoutine,
	}
	if len(live) == 0 {
		d.Reason = "no live bids; routine plan holds"
		return d
	}
	sort.SliceStable(live, func(i, j int) bool {
		if live[i].Tier != live[j].Tier {
			return live[i].Tier > live[j].Tier
		}
		if !live[i].At.Equal(live[j].At) {
			return live[i].At.Before(live[j].At)
		}
		return live[i].ID < live[j].ID
	})
	w := live[0]
	d.Winner = w.ID
	d.WinnerTier = w.Tier
	losers := 0
	for _, b := range live[1:] {
		if b.Tier < w.Tier {
			losers++
		}
	}
	d.Reason = fmt.Sprintf("tier %d (%s) outranks %d lower bid(s); decision is compile-time fixed, not runtime-negotiable",
		w.Tier, TierName[w.Tier], losers)
	if dropped > 0 {
		d.Reason += fmt.Sprintf(" [%d expired bid(s) dropped]", dropped)
	}
	// Winning bid is consumed; losers stay pending for the next cycle.
	a.bids = a.bids[:0]
	for _, b := range live {
		if b.ID != w.ID {
			a.bids = append(a.bids, b)
		}
	}
	return d
}

// Pending returns a copy of the current bid set (for the API).
func (a *Auction) Pending() []Bid { return append([]Bid(nil), a.bids...) }
func (a *Auction) Clear()         { a.bids = nil }
