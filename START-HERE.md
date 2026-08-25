# START HERE — 3-minute walkthrough

**For judges, reviewers, and the team.** Everything below is either working
code, published data, or labelled as a model. No fakes.

## 1. Run the engine (90 seconds)

```bash
cd SANJAYA-v10
./run.sh
```

Works out of the box on Linux (amd64) and macOS (Apple Silicon + Intel);
`run.sh` auto-detects the platform binary or builds from source if Go is
installed. Manual equivalent:
`cd backend && ./bin/sanjaya -addr :8080 -site ../site -seed data/seed.hex`

Open **http://localhost:8080**. The red pill in the top-right says
**LIVE · 142/142 NODES**. That's the real Go binary, not a mock.

## 2. The one-button story (2 minutes)

1. **Home** → "▶ Watch the explainer (with audio)" — the 90-second narrated
   explainer. Every number in it is cited (S1–S15).
2. **Modules** → pick M01 → "Play demo" — the narrated two-act replay:
   the real 2024 crash, then how SANJAYA stops it. Deep voice, subtitles
   locked to the audio.
3. **Modules → M04** → "Bid against the system" — submit a VIP bid and a
   transplant bid and watch the 20 ms auction (with a real SHA-256 hash
   chain) let the transplant win. The tier table is compiled into the
   firmware; no UI can change it.
4. **Control Room** — with the engine running, plan a corridor
   (SJ-001 → SJ-070 @ 20:00 → 19 nodes, 3.9 km, 27.2 → 7.7 min), triage a
   crash (3/3 rings, joint 0.695 path, MGH, 5 paged), verify the signed log
   (`/api/verify` → chain intact).

## 3. The proof, if you want it

- `cd backend && go test -timeout 30s ./...` → **21/21 PASS**
- `docs/test-results.md` → full capture + live smoke transcript
- `site/insights.html` → every chart renders live from `js/data.js`, sources
  linked at the bottom
- `site/docs/architecture.html` → what is coded, file by file
- `site/docs/threat-model.html` → what an attacker can and can't do, and the
  gaps we admit (we'd rather list them than promise "100% hack-proof")
- `site/terms.html` → what SANJAYA is, is not, and never stores

## 4. The five modules, one line each

- **M01** Crash → green corridor in under a second; surgeon paged before the ambulance rolls.
- **M02** JCB cuts the fibre? Neighbour node becomes relay in 1.8 s; 72 h offline.
- **M03** Knows a cow from a car; 60 ms/frame on-device; zero video retention.
- **M04** 20 ms priority auction; transplant > VIP by compile-time, not by phone call.
- **M05** Three rings, one dispatch; false-dispatch 0.03% against a 1.8% cap; the log proves it.

## 5. What to say if asked "is this deployed?"

"No — it's a SIH 2025 pilot design. The engine, the 142-node graph, the
signed log, the API and every simulation are real and running. The physical
nodes and the fine-tune's field data are the 90-day pilot. Every modelled
figure is labelled as a model on the page where it appears, and the math is
in the cited Go file."
## 5. v10.1 extras (2 minutes)

- **Loophole ledger** (`docs/loophole-ledger.html` in the site) — 500 entries,
  filterable by module/severity/status; every entry cites the control or test
  that closes it.
- **Deployment** (`deployment.html`) — the cinematic mesh-spread over the real
  142-node graph, 4-phase plan, BOM, cost, and the funding map (SISFS ₹70 L →
  JSCL ₹15–25 Cr → WB corridor tranche → SIH 2025).
- **Try the refusal** — with the engine up:
  `curl -X POST :8080/api/crash -d '{"x":455,"y":455","rings":[{"name":"vision","fired":true,"confidence":0.999},{"name":"loop","fired":true,"confidence":0.995},{"name":"human","fired":false}]}'`
  → `dispatched: false` with the refusal reason. Two rings can never dispatch.
