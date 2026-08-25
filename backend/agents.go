package main

// agents.go — the five bounded agentic workers.
//
// These are NOT a chatbot. Each agent is a narrow Go type with a
// COMPILED-IN allow-list of tools. An agent can only invoke a tool that is in
// its own list; anything else is a hard error and a signed audit event.
//
//   Verifier        may read the three rings. Cannot lock, cannot dispatch.
//   CorridorPlanner may lock signal phases. Cannot re-tier, cannot call 108.
//   Dispatcher      may page EMS/HAZMAT/surgeon/bed-manager. Cannot issue PA,
//                   cannot modify signal phases.
//   Comms           may speak PA, strobe approaches, dial 100/112. Cannot
//                   route, cannot sign.
//   Auditor         may sign, append, revoke. Cannot act on traffic.
//
// The allow-list is enforced in code (ToolGate), so even a compromised agent
// process can only do what its list says. On hardware each agent is a
// separate OS process under seccomp with the same list (docs/threat-model.md).

import (
	"fmt"
	"strings"
	"sync"
)

type ToolResult struct {
	OK   bool   `json:"ok"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// ToolGate enforces the compiled-in allow-list.
type ToolGate struct {
	Agent  string
	Tools  map[string]bool
	LB     *LogBook
	mu     sync.Mutex
	calls  int
	denied int
}

func NewToolGate(agent string, tools []string, lb *LogBook) *ToolGate {
	g := &ToolGate{Agent: agent, Tools: map[string]bool{}, LB: lb}
	for _, t := range tools {
		g.Tools[t] = true
	}
	return g
}

// Call checks the allow-list and records the attempt (signed) either way.
func (g *ToolGate) Call(tool string, args any) (ToolResult, error) {
	g.mu.Lock()
	g.calls++
	if !g.Tools[tool] {
		g.denied++
		g.mu.Unlock()
		if g.LB != nil {
			g.LB.Append("agent.denied", g.Agent,
				fmt.Sprintf("DENIED: agent %s attempted tool %q (not in allow-list)", g.Agent, tool),
				map[string]any{"tool": tool})
		}
		return ToolResult{OK: false, Msg: fmt.Sprintf("tool %q not permitted for agent %s", tool, g.Agent)},
			fmt.Errorf("tool %q not permitted for agent %s", tool, g.Agent)
	}
	g.mu.Unlock()
	if g.LB != nil {
		g.LB.Append("agent.tool", g.Agent, fmt.Sprintf("invoked %s", tool), map[string]any{"tool": tool})
	}
	return ToolResult{OK: true, Msg: tool + " ok"}, nil
}

func (g *ToolGate) Stats() (calls, denied int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.calls, g.denied
}

// --- the five agents ---

type Verifier struct {
	Gate *ToolGate
}

func NewVerifier(gate *ToolGate) *Verifier { return &Verifier{Gate: gate} }

// Check reads all three rings (allowed) and returns the consensus result.
func (v *Verifier) Check(rings [3]Ring, p VerifierParams) (ConsensusResult, error) {
	for _, tool := range []string{"read_vision", "read_loop", "hotline_confirm"} {
		if _, err := v.Gate.Call(tool, nil); err != nil {
			return ConsensusResult{}, err
		}
	}
	return p.Evaluate(rings), nil
}

type CorridorPlanner struct {
	Gate *ToolGate
	P    *Planner
}

func NewCorridorPlanner(gate *ToolGate, p *Planner) *CorridorPlanner {
	return &CorridorPlanner{Gate: gate, P: p}
}

// LockRoute plans and locks a corridor. It cannot choose the tier.
func (c *CorridorPlanner) LockRoute(x, y float64, hourIST int, rings [3]Ring) (*CorridorPlan, error) {
	if _, err := c.Gate.Call("read_signal_phase", nil); err != nil {
		return nil, err
	}
	plan, err := c.P.PlanForCrash(x, y, hourIST, rings)
	if err != nil {
		return nil, err
	}
	for _, l := range plan.Locks {
		if _, err := c.Gate.Call("lock_phase", l.NodeID); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

type Dispatcher struct {
	Gate *ToolGate
}

func NewDispatcher(gate *ToolGate) *Dispatcher { return &Dispatcher{Gate: gate} }

// Page walks the dispatch list, calling only permitted tools.
func (d *Dispatcher) Page(list []Dispatch) ([]string, error) {
	out := make([]string, 0, len(list))
	for _, dp := range list {
		tool := "page_ems"
		switch {
		case strings.HasPrefix(dp.Who, "Trauma bay"), strings.HasPrefix(dp.Who, "ER bed-manager"):
			tool = "er_bed_assign"
		case strings.HasPrefix(dp.Who, "Surgeon"), strings.HasPrefix(dp.Who, "Blood bank"):
			tool = "page_surgeon"
		}
		if _, err := d.Gate.Call(tool, dp.Note); err != nil {
			return out, err
		}
		out = append(out, dp.Who)
	}
	return out, nil
}

type Comms struct {
	Gate *ToolGate
}

func NewComms(gate *ToolGate) *Comms { return &Comms{Gate: gate} }

func (c *Comms) Speak(lang, msg string) error {
	_, err := c.Gate.Call("speak", lang+":"+msg)
	return err
}
func (c *Comms) Strobe(approach string) error {
	_, err := c.Gate.Call("strobe", approach)
	return err
}
func (c *Comms) Dial(number, msg string) error {
	tool := "dial_100"
	if number == "112" {
		tool = "dial_112"
	}
	_, err := c.Gate.Call(tool, msg)
	return err
}

type Auditor struct {
	Gate *ToolGate
	LB   *LogBook
}

func NewAuditor(gate *ToolGate, lb *LogBook) *Auditor { return &Auditor{Gate: gate, LB: lb} }

func (a *Auditor) Sign(event string) error {
	_, err := a.Gate.Call("sign", event)
	return err
}
func (a *Auditor) Append(msg string) error {
	_, err := a.Gate.Call("append", msg)
	if err != nil {
		return err
	}
	a.LB.Append("auditor.note", "auditor", msg, nil)
	return nil
}
func (a *Auditor) RevokeKey(id string) error {
	_, err := a.Gate.Call("revoke_key", id)
	return err
}

// AgentRoster exposes the five agents with their (readable) allow-lists for
// the API — transparency is the point: anyone can see what each agent may do.
func AgentRoster() []map[string]any {
	return []map[string]any{
		{"agent": "Verifier", "tools": []string{"read_vision", "read_loop", "hotline_confirm"}, "cannot": "lock signals, dispatch units"},
		{"agent": "CorridorPlanner", "tools": []string{"read_signal_phase", "lock_phase", "preempt_yellow"}, "cannot": "change tiers, call hospitals"},
		{"agent": "Dispatcher", "tools": []string{"page_ems", "page_hazmat", "page_surgeon", "er_bed_assign"}, "cannot": "issue PA, modify phases"},
		{"agent": "Comms", "tools": []string{"speak", "strobe", "dial_100", "dial_112"}, "cannot": "route, sign"},
		{"agent": "Auditor", "tools": []string{"sign", "append", "revoke_key"}, "cannot": "any traffic or dispatch action"},
	}
}
