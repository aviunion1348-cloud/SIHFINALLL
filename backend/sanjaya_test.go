package main

import (
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------- graph

func TestGraph_Loads142Nodes(t *testing.T) {
	g, err := LoadGraph()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if g.Count() != 142 {
		t.Fatalf("expected 142 nodes, got %d", g.Count())
	}
	if len(g.Edges()) == 0 {
		t.Fatal("no edges loaded")
	}
}

func TestGraph_DijkstraSanity(t *testing.T) {
	g, _ := LoadGraph()
	// Jhotwara (north-west) -> Khatipura Road (south-west) should exist
	src := g.NearestNode(400, 190)
	dst := g.NearestNode(300, 820)
	r, err := g.Dijkstra(src, dst, 10) // off-peak
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	if len(r.NodeIDs) < 5 {
		t.Fatalf("route too short: %v", r.NodeIDs)
	}
	if r.BaseMin <= 0 || r.CorMin <= 0 {
		t.Fatalf("bad times: %+v", r)
	}
	if r.BaseMin < r.CorMin {
		t.Fatalf("corridor should not be slower: base %.1f vs cor %.1f", r.BaseMin, r.CorMin)
	}
	if r.SavedMin <= 0 {
		t.Fatalf("expected corridor to save time, got %.1f", r.SavedMin)
	}
	// peak hour must be slower than off-peak on the same route
	rp, _ := g.Dijkstra(src, dst, 9) // peak
	if rp.BaseMin < r.BaseMin {
		t.Fatalf("peak hour should be slower: peak %.1f vs off %.1f", rp.BaseMin, r.BaseMin)
	}
}

func TestGraph_UnknownNodeRejected(t *testing.T) {
	g, _ := LoadGraph()
	if _, err := g.Dijkstra("NOPE-1", g.Nodes()[0].ID, 10); err == nil {
		t.Fatal("expected error for unknown node")
	}
}

// ---------------------------------------------------------------- auction

func TestAuction_TransplantBeatsVIP(t *testing.T) {
	a := NewAuction("SJ-050")
	now := time.Now()
	a.Submit(Bid{Tier: TierVIP, Requestor: "protocol", At: now})
	tr := a.Submit(Bid{Tier: TierTransplant, Requestor: "organ", At: now.Add(5 * time.Second)})
	d := a.Settle(now.Add(10 * time.Second))
	if d.Winner != tr.ID {
		t.Fatalf("transplant must win, got %q (reason %s)", d.Winner, d.Reason)
	}
	if d.WinnerTier != TierTransplant {
		t.Fatalf("winner tier wrong: %d", d.WinnerTier)
	}
}

func TestAuction_RoutineLoses(t *testing.T) {
	a := NewAuction("SJ-010")
	now := time.Now()
	a.Submit(Bid{Tier: TierRoutine, Requestor: "plan", At: now})
	a.Submit(Bid{Tier: TierEMS, Requestor: "fire", At: now.Add(2 * time.Second)})
	d := a.Settle(now.Add(5 * time.Second))
	if d.WinnerTier != TierEMS {
		t.Fatalf("EMS must beat routine, got tier %d", d.WinnerTier)
	}
}

func TestAuction_ExpiresDropped(t *testing.T) {
	a := NewAuction("SJ-020")
	now := time.Now()
	old := a.Submit(Bid{Tier: TierTransplant, Requestor: "stale", At: now.Add(-1 * time.Hour), ExpiresAt: now.Add(-10 * time.Minute)})
	a.Submit(Bid{Tier: TierVIP, Requestor: "live", At: now, ExpiresAt: now.Add(60 * time.Second)})
	d := a.Settle(now)
	if d.Winner == old.ID {
		t.Fatal("expired bid must not win")
	}
	if !strings.Contains(d.Reason, "expired") {
		t.Fatalf("reason should mention dropped bids: %s", d.Reason)
	}
}

func TestAuction_ClampsBadTier(t *testing.T) {
	a := NewAuction("SJ-030")
	now := time.Now()
	b := a.Submit(Bid{Tier: 99, Requestor: "x", At: now, ExpiresAt: now.Add(time.Minute)})
	if b.Tier != TierRoutine {
		t.Fatalf("bad tier must clamp to routine, got %d", b.Tier)
	}
}

func TestAuction_FIFOWithinTier(t *testing.T) {
	a := NewAuction("SJ-040")
	now := time.Now()
	first := a.Submit(Bid{Tier: TierEMS, Requestor: "a", At: now, ExpiresAt: now.Add(time.Minute)})
	a.Submit(Bid{Tier: TierEMS, Requestor: "b", At: now.Add(1 * time.Second), ExpiresAt: now.Add(time.Minute)})
	d := a.Settle(now.Add(5 * time.Second))
	if d.Winner != first.ID {
		t.Fatalf("first-come must win within a tier, got %s", d.Winner)
	}
}

// ---------------------------------------------------------------- consensus

func TestConsensus_ThreeRingsApprove(t *testing.T) {
	p := DefaultVerifierParams()
	r := [3]Ring{
		{Name: "vision", Fired: true, Confidence: 0.999},
		{Name: "loop", Fired: true, Confidence: 0.995},
		{Name: "human", Fired: true, Confidence: 0.998},
	}
	res := p.Evaluate(r)
	if !res.Approved {
		t.Fatalf("3/3 strong rings must approve: %s", res.Reason)
	}
}

func TestConsensus_TwoRingsRejected(t *testing.T) {
	p := DefaultVerifierParams()
	r := [3]Ring{
		{Name: "vision", Fired: true, Confidence: 0.999},
		{Name: "loop", Fired: false, Confidence: 0.99},
		{Name: "human", Fired: true, Confidence: 0.998},
	}
	res := p.Evaluate(r)
	if res.Approved {
		t.Fatal("2/3 rings must never dispatch")
	}
	if res.Rings != 2 {
		t.Fatalf("ring count wrong: %d", res.Rings)
	}
}

func TestConsensus_FPCapHolds(t *testing.T) {
	p := DefaultVerifierParams()
	fp := p.FPWithCorrelation()
	if fp > p.FPCap {
		t.Fatalf("modelled FP %.4f exceeds cap %.3f — the whole 3-ring design is broken", fp, p.FPCap)
	}
	// sanity: the cap is meaningful (not zero)
	if fp <= 0 {
		t.Fatal("FP must be > 0")
	}
}

func TestConsensus_LowConfidenceRejected(t *testing.T) {
	p := DefaultVerifierParams()
	r := [3]Ring{
		{Name: "vision", Fired: true, Confidence: 0.90},
		{Name: "loop", Fired: true, Confidence: 0.91},
		{Name: "human", Fired: true, Confidence: 0.92},
	}
	res := p.Evaluate(r)
	if res.Approved {
		t.Fatal("3 weak rings below 99.7% threshold must not dispatch")
	}
}

// ---------------------------------------------------------------- corridor

func TestCorridor_GauravTowerBenchmark(t *testing.T) {
	_, plan, err := Benchmark()
	if err != nil {
		t.Fatalf("benchmark: %v", err)
	}
	if plan == nil || plan.Route == nil {
		t.Fatal("nil plan")
	}
	if plan.Consensus.Approved != true {
		t.Fatalf("benchmark rings must approve: %s", plan.Consensus.Reason)
	}
	// The cascade ETA must beat the manual baseline (16 min measured).
	manual := ManualBaselineMin(plan.Route.DistKm)
	if plan.ETASecs/60 > manual {
		t.Fatalf("corridor ETA %.1f min must beat manual %.1f min", plan.ETASecs/60, manual)
	}
	// Every lock must reference a real node on the route
	valid := map[string]bool{}
	for _, id := range plan.Route.NodeIDs {
		valid[id] = true
	}
	for _, l := range plan.Locks {
		if !valid[l.NodeID] {
			t.Fatalf("lock for %s not on route %v", l.NodeID, plan.Route.NodeIDs)
		}
	}
	if len(plan.Dispatch) < 4 {
		t.Fatalf("expected >=4 dispatch pings, got %d", len(plan.Dispatch))
	}
}

func TestCorridor_WeakRingsNoDispatch(t *testing.T) {
	g, _ := LoadGraph()
	p := &Planner{G: g, P: DefaultVerifierParams()}
	rings := [3]Ring{
		{Name: "vision", Fired: true, Confidence: 0.999},
		{Name: "loop", Fired: false, Confidence: 0.5},
		{Name: "human", Fired: true, Confidence: 0.99},
	}
	plan, err := p.PlanForCrash(455, 455, 20, rings)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if plan.Consensus.Approved {
		t.Fatal("2/3 rings must not approve a corridor")
	}
}

// ---------------------------------------------------------------- mesh

func TestMesh_FailoverWithinBudget(t *testing.T) {
	g, _ := LoadGraph()
	m := NewMesh(g.Nodes(), BeatPeriod)
	m.Link(g.Edges())
	// pick a node with at least one neighbour
	target := ""
	for _, n := range g.Nodes() {
		mu := m
		_ = mu
		if len(m.adj[n.ID]) > 0 {
			target = n.ID
			break
		}
	}
	if target == "" {
		t.Fatal("no node with neighbours")
	}
	relay, took, err := m.Kill(target)
	if err != nil {
		t.Fatalf("kill: %v", err)
	}
	if relay == "" {
		t.Fatal("expected a relay to be promoted")
	}
	if took < RelayBudget {
		t.Fatalf("promotion took %v, model budget is %v (floor)", took, RelayBudget)
	}
	// events recorded?
	evs := m.Events()
	if len(evs) < 2 || evs[0].Kind != "node_down" || evs[1].Kind != "relay_promoted" {
		t.Fatalf("bad event sequence: %+v", evs)
	}
	// revive works
	m.Revive(target)
	online, _, down := m.FailoverStats()
	if len(down) != 0 || online != g.Count() {
		t.Fatalf("after revive: online=%d down=%v", online, down)
	}
}

func TestMesh_UnknownKill(t *testing.T) {
	g, _ := LoadGraph()
	m := NewMesh(g.Nodes(), BeatPeriod)
	m.Link(g.Edges())
	if _, _, err := m.Kill("GHOST-9"); err == nil {
		t.Fatal("killing unknown node must error")
	}
}

// ---------------------------------------------------------------- logbook

func TestLogBook_ChainVerifies(t *testing.T) {
	id := NewIdentity([]byte("test-seed-001"))
	lb := NewLogBook(id)
	lb.Append("t.a", "n1", "one", nil)
	lb.Append("t.b", "n1", "two", map[string]any{"k": "v"})
	lb.Append("t.c", "n2", "three", nil)
	if i := lb.VerifyChain(); i != -1 {
		t.Fatalf("chain broken at %d", i)
	}
	if lb.Len() != 3 {
		t.Fatalf("len = %d", lb.Len())
	}
}

func TestLogBook_TamperDetected(t *testing.T) {
	id := NewIdentity([]byte("test-seed-001"))
	lb := NewLogBook(id)
	lb.Append("t.a", "n1", "one", nil)
	e := lb.Append("t.b", "n1", "two", nil)
	// tamper with the stored event body
	tampered := e
	tampered.Msg = "TWO (edited)"
	// recompute canonical hash — it must no longer match the stored hash
	ok, _ := lb.VerifyEvent(tampered)
	if ok {
		t.Fatal("tampered event must fail verification")
	}
	// chain itself (from stored events) still verifies until the store is written
	if i := lb.VerifyChain(); i != -1 {
		// stored copy is intact; only our in-memory tampered copy is broken
		t.Fatalf("stored chain should be intact, broken at %d", i)
	}
}

func TestLogBook_SignatureBindsBody(t *testing.T) {
	id := NewIdentity([]byte("test-seed-001"))
	lb := NewLogBook(id)
	e := lb.Append("t.a", "n1", "hello", nil)
	other := e
	other.Msg = "world"
	ok, _ := lb.VerifyEvent(other)
	if ok {
		t.Fatal("signature must not validate a modified body")
	}
}

// ---------------------------------------------------------------- agents

func TestAgent_AllowListEnforced(t *testing.T) {
	id := NewIdentity([]byte("agent-test"))
	lb := NewLogBook(id)
	g := NewToolGate("CorridorPlanner", []string{"read_signal_phase", "lock_phase", "preempt_yellow"}, lb)
	if _, err := g.Call("lock_phase", "SJ-001"); err != nil {
		t.Fatalf("allowed tool rejected: %v", err)
	}
	if _, err := g.Call("page_ems", "x"); err == nil {
		t.Fatal("page_ems must be DENIED for CorridorPlanner")
	}
	if _, err := g.Call("revoke_key", "x"); err == nil {
		t.Fatal("revoke_key must be DENIED for CorridorPlanner")
	}
	calls, denied := g.Stats()
	if calls != 3 || denied != 2 {
		t.Fatalf("stats wrong: calls=%d denied=%d", calls, denied)
	}
	// denial must be in the signed log
	found := false
	for _, ev := range lb.Tail(10) {
		if ev.Kind == "agent.denied" {
			found = true
		}
	}
	if !found {
		t.Fatal("denied tool call must be logged")
	}
}

func TestAgent_DispatcherCannotLockPhases(t *testing.T) {
	id := NewIdentity([]byte("agent-test-2"))
	lb := NewLogBook(id)
	g := NewToolGate("Dispatcher", []string{"page_ems", "page_hazmat", "page_surgeon", "er_bed_assign"}, lb)
	if _, err := g.Call("lock_phase", "SJ-002"); err == nil {
		t.Fatal("Dispatcher must not lock phases")
	}
	if _, err := g.Call("page_ems", "go"); err != nil {
		t.Fatalf("Dispatcher must page EMS: %v", err)
	}
}
