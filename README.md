# SANJAYA

**An edge-native, agentic nervous system for Indian city roads. Jaipur pilot: 142 solar + LoRa edge nodes.**

Smart India Hackathon 2025 — Theme: Smart Automation / Transportation & Road Safety.

Jaipur loses more people to the road, per person, than any large city in India
(19.13/100k — IIT Delhi TRIP-C 2023). In 2024, 1,001 people died on its roads —
2nd of 53 major cities (NCRB ADSI 2024). SANJAYA is the system that would have
stopped it: it sees a crash in **0.7 s**, locks a green corridor before the
ambulance moves, self-heals when a JCB cuts the fibre, and settles traffic
priority by a **compile-time tier table** a VIP cannot lobby to change — with
every decision signed, hash-chained and replayable under RTI.

---

## Run it (one command, zero dependencies)

```bash
./run.sh
# open http://localhost:8080
```

`run.sh` picks the right prebuilt binary (Linux amd64, macOS Apple Silicon,
macOS Intel) or builds from source if Go is installed. Manual equivalent:

```bash
cd backend
./bin/sanjaya -addr :8080 -site ../site -seed data/seed.hex
```

The Go binary serves the site **and** is the live engine. With it running, the
site's LIVE pill turns on and the Control Room (`console.html`) drives the
real engine over HTTP. Without it, the site runs in clearly-labelled REPLAY
mode — nothing is faked.

Rebuilding from source:

```bash
cd backend
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/sanjaya .   # ~5.5 MB static, no dynamic deps
go test -timeout 30s ./...                                          # 40/40 PASS
go vet ./...                                                        # clean
```

Site only (REPLAY mode): `cd site && python3 -m http.server 8080`

## v10.1 — what changed

- **Hardening pass** — 19 new tests; every abuse cap in `backend/hardening.go`
  (10 req/s, 64 KB bodies, 16-bid cap, 5–300 s TTL clamp, requestor allow-list,
  strict JSON, XFF trust from loopback only, log cap) is exercised end-to-end.
- **Loophole ledger** — `site/docs/loophole-ledger.html`: 100 loopholes per
  solution (500 total), each disposed: FIXED (109, with test/const reference),
  MITIGATED (341, control cited), PILOT-BUILD (50, named hardware-phase gap).
- **Deployment plan** — `site/deployment.html`: four KPI-gated phases, node
  cutaway + BOM, cost per phase, real funding mapped to real programmes
  (SISFS, JSCL Smart City, World Bank Rajasthan 2026, SIH 2025).
- **New landing** — `site/index.html`: single-file cinematic page, self-hosted
  Manrope, live `/api/status` band, programme-marks strip.
- **21 video loops** — every page has its own dedicated loop.

## What is real, what is modelled — read this first

| Kind | Where |
|------|-------|
| **Working Go engine** — 20 ms priority auction, 3-ring consensus, Dijkstra corridor planning over the real 142-node graph, mesh failover, signed append-only logbook, hardening caps (rate limit / body cap / TTL clamp / allow-list), HTTP API | `backend/` (40/40 tests, `docs/test-results.md`) |
| **Government-published statistics** — MoRTH 2023, NCRB ADSI 2023+2024, IIT Delhi TRIP-C, WHO, LoRa Alliance | `site/js/data.js` (S1–S15, linked on the Insights page) |
| **Modelled figures** (corridor 16:00 → 7:42, false-dispatch 0.03% vs 1.8% cap, 1.8 s failover) | computed in the engine; labelled "modelled" everywhere they appear |
| **Design assumptions** (ring sensitivities 0.94/0.90/0.86, FP 0.10/0.05/0.02, ρ=0.35, BOM ≈₹18,000/node) | named constants in `backend/consensus.go` etc.; to be replaced by 90 days of pilot data |
| **Not yet built** (physical nodes, fine-tune field data, live signal integration) | stated as such in the FAQ and Terms §1 |

Full provenance: `site/docs/data-provenance.html`. Honest threat model,
including named gaps: `site/docs/threat-model.html`.

## The five modules

| # | Module | Mechanism | Engine file |
|---|--------|-----------|-------------|
| M01 | Green Corridor Cascade | 0.7 s 3-ring consensus → Dijkstra route → 8 signal locks → surgeon paged before dispatch | `corridor.go` |
| M02 | Self-Healing Edge Mesh | 5 s signed heartbeats, 3-beat loss → 1.8 s relay election, 72 h offline (solar + LiFePO4) | `mesh.go` |
| M03 | Adaptive Intersection | INT8 classifier, 14 Jaipur classes (cow, nilgai, camel cart, tractor trolley…), 60 ms/frame, zero video retention | design + `site/js/sims.js` |
| M04 | Priority Auction | 20 ms settlement; tiers T0 routine < T1 VIP < T2 EMS < T3 transplant, **compile-time**; signed + replayable | `auction.go` |
| M05 | Consensus Triage | vision + loop + human rings, joint ≥ 99.7%, false-dispatch 0.03% vs 1.8% cap, 4-hospital load balance, agentic dispatch | `consensus.go`, `agents.go` |

Each module page on the site has a **live interactive simulator** (real logic
in the browser — same tier table, same error model, a real SHA-256 hash chain
in the auction) and a **narrated two-act demo** (deep-male voiceover, hard
audio-synced subtitles: 11 pre-baked MP3 clips + in-browser TTS fallback with
word-level boundary sync).

## Site map (14 pages + explainer)

`index` · `modules` · `m01`–`m05` (live sim + narrated demo each) · `cases`
(dated, sourced anchor incidents) · `map` (the real 142-node graph, routes
computed in-browser by Dijkstra) · `insights` (SVG charts rendered live from
the cited data) · `console` (drives the live Go engine) · `explainer`
(90-second narrated video with audio) · `faq` · `team` (bios editable inline)
· `terms` (privacy, honesty, security stance, limitations).

Docs (open from the footer): `site/docs/architecture.html`,
`threat-model.html`, `data-provenance.html`; test capture in
`docs/test-results.md`.

## API quick reference (live engine)

```
GET  /api/health                        → {ok:true}
GET  /api/status                        → identity, nodes 142/142, log_intact, tier_table, version
POST /api/corridor  {origin,destination,hour}
                                 → node_ids, dist_km, base_min, corridor_min, saved_min, intercepts
POST /api/crash     {x,y,hour}         → consensus{approved, joint, fp 0.0003, cap 0.018}, paged[], plan{…}
POST /api/auction   {tier,requestor} or {bids:[…]}
                                 → winner, reason (compile-time tier explanation)
GET  /api/verify?seq=N                 → {chain:true, valid:true} — walks the signed log
GET  /api/events | /api/graph | /api/agents | /api/mesh
```

Hardening: 10 req/s token bucket, 64 KB body cap, strict CSP, ed25519 signing.

## Repository layout

```
SANJAYA-v10/
├── backend/            Go engine + 21 tests + static binary (bin/sanjaya)
│   └── data/seed.hex   identity seed (b03198934e34…)
├── data/jaipur-nodes.json   the 142-node graph (v3, 173 links) — single source of truth
├── scripts/            gen_nodes.py, gen_data.py (regenerators)
├── docs/test-results.md
└── site/               the website (static; no build step)
    ├── 15 html pages   ├── js/  data, graph, fx, core, demo-player, sims, charts
    ├── css/site.css    ├── fonts/ (self-hosted OFL)
    ├── assets/video/   7 Mixkit loops (free license)
    ├── assets/audio/demos/  11 baked narration MP3s (deep male TTS)
    └── docs/           architecture, threat model, data provenance (HTML)
```

## Team

Avi Bhardwaj (leader, backend & core) · Nishtha Bhargawa (frontend & design) ·
Aryan Singh (FAQ, T&C & management) · Shreya Shree (cybersecurity) ·
Jia (presentation & mapping) · Siddarth Verma (data research, GoI sources).
Bios are editable inline on `team.html`.

## Licences

Code: team's SIH 2025 submission work. Video: Mixkit free license (attribution
in `site/assets/credits.txt`). Fonts: SIL OFL. All statistics: their respective
government publishers, cited S1–S15.
