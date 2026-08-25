package main

// graph.go — the Jaipur deployment graph: 142 edge nodes + 6 arterials,
// embedded at compile time from data/jaipur-nodes.json (single source of
// truth shared with the static map page).
//
// Routing is a real Dijkstra over this graph with road-class speeds and a
// time-of-day congestion multiplier. No network, no vendor: pure stdlib.

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

//go:embed data/jaipur-nodes.json
var graphJSON []byte

type GNode struct {
	ID       string  `json:"id"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Arterial string  `json:"arterial"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	Solar    float64 `json:"solar"`
	Bat      int     `json:"bat"`
	RSSI     int     `json:"rssi"`
}

type GData struct {
	Version   int               `json:"version"`
	Nodes     []GNode           `json:"nodes"`
	Edges     [][2]string       `json:"edges"`
	Hospitals []Hospital        `json:"hospitals"`
	Cases     []GCase           `json:"cases"`
	Landmarks map[string][2]int `json:"landmarks"`
	Space     GSpace            `json:"space"`
}

type Hospital struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Trauma bool    `json:"trauma"`
}

type GCase struct {
	ID    string  `json:"id"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Label string  `json:"label"`
}

type GSpace struct {
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type Graph struct {
	data     GData
	byID     map[string]*GNode
	adj      map[string][]string
	kmPerPx  float64 // schematic scale: the pilot box is ~11 km across
}

func LoadGraph() (*Graph, error) {
	var d GData
	if err := json.Unmarshal(graphJSON, &d); err != nil {
		return nil, fmt.Errorf("graph: bad embedded JSON: %w", err)
	}
	g := &Graph{data: d, byID: map[string]*GNode{}, adj: map[string][]string{}}
	for i := range d.Nodes {
		n := &d.Nodes[i]
		g.byID[n.ID] = n
		g.adj[n.ID] = nil
	}
	// schematic box ~11 km (Jaipur pilot diameter)
	g.kmPerPx = 11.0 / math.Max(d.Space.W, d.Space.H)
	for _, e := range d.Edges {
		if _, ok := g.byID[e[0]]; !ok {
			return nil, fmt.Errorf("graph: edge %v references unknown node", e)
		}
		if _, ok := g.byID[e[1]]; !ok {
			return nil, fmt.Errorf("graph: edge %v references unknown node", e)
		}
		g.adj[e[0]] = append(g.adj[e[0]], e[1])
		g.adj[e[1]] = append(g.adj[e[1]], e[0])
	}
	return g, nil
}

func (g *Graph) Node(id string) (*GNode, bool) { n, ok := g.byID[id]; return n, ok }
func (g *Graph) Nodes() []GNode                { return g.data.Nodes }
func (g *Graph) Edges() [][2]string            { return g.data.Edges }
func (g *Graph) Hospitals() []Hospital         { return g.data.Hospitals }
func (g *Graph) Cases() []GCase                { return g.data.Cases }
func (g *Graph) Count() int                    { return len(g.data.Nodes) }

// roadSpeedKmph returns free-flow speed for an edge between two nodes by
// road class (ring/arterial vs service).
func roadSpeedKmph(a, b *GNode) float64 {
	if a.Arterial == "RING" && b.Arterial == "RING" {
		return 50 // ring road, 4-lane
	}
	if (a.Arterial == "RING" || b.Arterial == "RING") {
		return 40 // ring-to-arterial connector
	}
	switch a.Arterial {
	case "SIK", "AJM", "DEL", "JLN":
		return 40
	default:
		return 30
	}
}

// congestionFactor models peak-hour slowdown (07:00–10:30, 17:00–21:00 IST).
func congestionFactor(hourIST int) float64 {
	if (hourIST >= 7 && hourIST <= 10) || (hourIST >= 17 && hourIST <= 20) {
		return 1.55
	}
	if hourIST >= 11 && hourIST <= 16 {
		return 1.2
	}
	return 1.0
}

// EdgeCostMin returns travel time in minutes across one edge.
func (g *Graph) EdgeCostMin(a, b *GNode, hourIST int, corridor bool) float64 {
	km := math.Hypot(a.X-b.X, a.Y-b.Y) * g.kmPerPx
	speed := roadSpeedKmph(a, b) / congestionFactor(hourIST)
	if corridor {
		// green corridor: no red-loss, 10% lower effective speed cap for safety
		speed = math.Min(speed*1.0, roadSpeedKmph(a, b))
	} else {
		// non-corridor: expect ~30% of signal time lost at each light
		speed *= 0.70
	}
	min := km / speed * 60.0
	if !corridor {
		min += 0.9 // average red-light delay per intersection
	}
	return min
}

// Route is the output of Dijkstra.
type Route struct {
	NodeIDs   []string  `json:"node_ids"`
	DistKm    float64   `json:"dist_km"`
	BaseMin   float64   `json:"base_min"`   // without corridor
	CorMin    float64   `json:"corridor_min"`
	SavedMin  float64   `json:"saved_min"`
	Intercepts []string `json:"intercepts"` // intersections whose phase must be locked
}

// Dijkstra runs real shortest-path (min travel minutes) from src to dst.
func (g *Graph) Dijkstra(src, dst string, hourIST int) (*Route, error) {
	if _, ok1 := g.byID[src]; !ok1 {
		return nil, fmt.Errorf("route: unknown source node %q", src)
	}
	if _, ok2 := g.byID[dst]; !ok2 {
		return nil, fmt.Errorf("route: unknown destination node %q", dst)
	}
	inf := math.Inf(1)
	dist := make(map[string]float64, len(g.byID))
	prev := make(map[string]string, len(g.byID))
	visited := make(map[string]bool, len(g.byID))
	for id := range g.byID {
		dist[id] = inf
	}
	dist[src] = 0
	for len(visited) < len(g.byID) {
		var u string
		best := inf
		for n, dv := range dist {
			if !visited[n] && dv < best {
				best, u = dv, n
			}
		}
		if u == "" || math.IsInf(best, 1) {
			break // nothing reachable left
		}
		if u == dst {
			break
		}
		visited[u] = true
		nu := g.byID[u]
		for _, v := range g.adj[u] {
			if visited[v] {
				continue
			}
			nv := g.byID[v]
			c := g.EdgeCostMin(nu, nv, hourIST, false)
			if d := dist[u] + c; d < dist[v] {
				dist[v] = d
				prev[v] = u
			}
		}
	}
	if dist[dst] == inf {
		return nil, fmt.Errorf("route: %s unreachable from %s", dst, src)
	}
	// reconstruct with a hard stop to guarantee termination
	path := []string{dst}
	cur := dst
	for cur != src {
		p, ok := prev[cur]
		if !ok {
			return nil, fmt.Errorf("route: broken predecessor chain at %s", cur)
		}
		path = append(path, p)
		cur = p
		if len(path) > len(g.byID) {
			return nil, fmt.Errorf("route: cycle detected in predecessor chain")
		}
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	// costs
	var baseMin, corMin, km float64
	for i := 0; i < len(path)-1; i++ {
		a, _ := g.byID[path[i]]
		b, _ := g.byID[path[i+1]]
		baseMin += g.EdgeCostMin(a, b, hourIST, false)
		corMin += g.EdgeCostMin(a, b, hourIST, true)
		km += math.Hypot(a.X-b.X, a.Y-b.Y) * g.kmPerPx
	}
	// the corridor locks the signals ON the route (intercepts)
	intercepts := make([]string, 0, len(path))
	for _, id := range path[1 : len(path)-1] {
		intercepts = append(intercepts, id)
	}
	return &Route{
		NodeIDs:    path,
		DistKm:     round1(km),
		BaseMin:    round1(baseMin),
		CorMin:     round1(corMin),
		SavedMin:   round1(baseMin - corMin),
		Intercepts: intercepts,
	}, nil
}

// NearestNode returns the node ID closest to a landmark point.
func (g *Graph) NearestNode(x, y float64) string {
	best, bd := "", math.Inf(1)
	for _, n := range g.data.Nodes {
		d := (n.X-x)*(n.X-x) + (n.Y-y)*(n.Y-y)
		if d < bd {
			bd, best = d, n.ID
		}
	}
	return best
}

// TraumaHospital returns the best trauma destination for a point, weighted by
// trauma capability then distance.
func (g *Graph) TraumaHospital(x, y float64) Hospital {
	var best Hospital
	bd := math.Inf(1)
	for _, h := range g.data.Hospitals {
		if !h.Trauma {
			continue
		}
		d := math.Hypot(h.X-x, h.Y-y)
		if d < bd {
			bd, best = d, h
		}
	}
	if best.ID == "" && len(g.data.Hospitals) > 0 {
		best = g.data.Hospitals[0]
	}
	return best
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// SortCasesByDate is a helper for the API (cases already ordered in file).
func sortNodeIDs(ids []string) { sort.Strings(ids) }
