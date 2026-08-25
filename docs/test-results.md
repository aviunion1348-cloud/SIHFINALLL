# SANJAYA · Backend test results

Run: `cd backend && go test -timeout 60s ./...`
Toolchain: go1.22.12 linux/amd64 · Date: 2026-08-25 (v10.1 hardening pass)

```
ok  	sanjaya	1.149s
```

## 40 / 40 PASS

### Domain (21 — unchanged)

| # | Test | Verifies |
|---|------|----------|
| 1 | TestGraph_Loads142Nodes | 142-node graph embeds, 173 edges, hospitals + landmarks present |
| 2 | TestGraph_DijkstraSanity | Inf-init Dijkstra, unreachable handling, path reconstruction |
| 3 | TestGraph_UnknownNodeRejected | Unknown src/dst rejected cleanly |
| 4 | TestAuction_TransplantBeatsVIP | T3 > T1 — compile-time table |
| 5 | TestAuction_RoutineLoses | T0 loses to any higher tier |
| 6 | TestAuction_ExpiresDropped | Expired bids dropped before settlement |
| 7 | TestAuction_ClampsBadTier | Out-of-range tier clamps to T0, no panic |
| 8 | TestAuction_FIFOWithinTier | Same tier → first-in-time wins |
| 9 | TestConsensus_ThreeRingsApprove | 3/3 rings, joint ≥ 0.997 → approved |
| 10 | TestConsensus_TwoRingsRejected | 2/3 rings → withheld, refusal logged |
| 11 | TestConsensus_FPCapHolds | FP 0.0003 ≤ 0.018 cap under correlation model |
| 12 | TestConsensus_LowConfidenceRejected | 3 rings below threshold → withheld |
| 13 | TestCorridor_GauravTowerBenchmark | C1 route: 19 nodes, 3.9 km, 27.2 → 7.7 min, 17 intercepts |
| 14 | TestCorridor_WeakRingsNoDispatch | No consensus → no locks issued |
| 15 | TestMesh_FailoverWithinBudget | Heartbeat loss → relay promoted in ≤ 1.8 s |
| 16 | TestMesh_UnknownKill | Killing an unknown node is a no-op |
| 17 | TestLogBook_ChainVerifies | Hash chain re-walks clean |
| 18 | TestLogBook_TamperDetected | Single-byte edit → verify reports break |
| 19 | TestLogBook_SignatureBindsBody | Signature over wrong payload fails |
| 20 | TestAgent_AllowListEnforced | Non-allow-listed requestor rejected |
| 21 | TestAgent_DispatcherCannotLockPhases | Dispatcher cannot bypass the tier table |

### Hardening (19 — new in v10.1)

Each test pairs with a loophole entry (H-xx) in `site/docs/loophole-ledger.html`.

| # | Test | Closes |
|---|------|--------|
| 22 | TestServer_RateLimitBurst (H-01) | Burst of 25 rapid requests → 429s actually issued |
| 23 | TestServer_BodyCap413 (H-02) | 70 KB body → explicit 413, no silent truncation |
| 24 | TestServer_AuctionTTLClamped (H-03) | 31-year bid TTL → clamped to 300 s; 10 ms → 5 s floor |
| 25 | TestServer_AuctionBidCap (H-04) | 17 bids in one request → 400 (max 16) |
| 26 | TestServer_AuctionAllowList (H-05) | "evil-sp-office" → 403; "mg-hosp" → 200 + winner |
| 27 | TestServer_AuctionRequestorMalformed (H-06) | 64-char and bad-charset requestors → 403 |
| 28 | TestAuction_NoteClamped (H-07) | 500-char note → capped at 120 in the stored bid |
| 29 | TestServer_CorridorNodeValidation (H-08) | Bad format / unknown node / origin==destination → 400 |
| 30 | TestServer_StrictJSON (H-09) | Unknown JSON fields rejected (DisallowUnknownFields) |
| 31 | TestServer_CrashTwoRingsWithheld (H-10) | 2-ring override → real engine returns `dispatched:false` with the refusal reason |
| 32 | TestServer_CrashRingValidation (H-11) | Unknown ring name, confidence 1.5, 2-entry override → 400 |
| 33 | TestClientIP_XFFTrust (H-12) | X-Forwarded-From honoured only from loopback peers — rate-limit identity can't be rotated |
| 34 | TestLogSanitize (H-13) | Newlines/NULs/CR in request strings collapse before touching the log chain |
| 35 | TestServer_VerifySeqValidation (H-14) | seq=abc / seq=-5 → explicit 400 |
| 36 | TestServer_EventsParam (H-15) | n=-3 → 400; n=99999 → clamped to 500; both `n` and `limit` accepted |
| 37 | TestServer_MethodsAnd404 (H-16) | DELETE → 405; unknown route → 404 |
| 38 | TestServer_PathTraversalBlocked (H-17) | `../` and encoded traversal refuse to leave the site root |
| 39 | TestServer_ConcurrentLogIntegrity (H-18) | 8 goroutines × 5 corridors → every response 200/429, chain still verifies |
| 40 | TestIsTrustedProxy (H-19) | 127/8 trusted; LAN/internet/unparseable remotes are not |

## `go vet`

```
clean (no output)
```

## Binary

```
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/sanjaya .
-rwxr-xr-x 5,521,560 bytes  (≈5.5 MB, static, no dynamic deps)
```

## Live smoke (2026-08-25, v10.1 binary)

```
./bin/sanjaya -addr 127.0.0.1:8899 -site ../site -seed data/seed.hex

GET  /api/status   → {identity:b03198934e34, nodes_online:142/142, log_intact:true,
                      tier_table:{routine:0,vip:1,ems:2,transplant:3}, version:v10.0.0}
POST /api/corridor → SJ-001→SJ-070 @ 20:00 = 19 nodes, 3.9 km, 27.2 → 7.7 min (19.5 saved)
POST /api/auction  → 3-way (0,1,3): transplant wins,
                     "tier 3 (transplant) outranks 2 lower bid(s); decision is compile-time fixed"
POST /api/crash    → {455,455,h20} rings override 2/3 → 200 dispatched:false
                     (refusal: "only 2/3 rings fired — dispatch withheld")
GET  /api/verify   → {chain:true, valid:true}
```

## What changed in the hardening pass

- `hardening.go` — new: TTL clamp, sanitize, XFF trust, allow-list, node-id validation,
  ring-override parser, IST zone cached once.
- `main.go` — strict JSON decode on all POSTs, explicit 413, 403 allow-list,
  node validation, 2-ring refusal reachable over the API, log cap for synthetic
  telemetry, per-request IST zone load removed.
- `auction.go` — requestor/note length caps in `Submit`.
