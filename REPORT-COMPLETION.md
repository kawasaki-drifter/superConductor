# REPORT-COMPLETION — superConductor (updated 2026-07-28, Track A CONVERGED — Q1 + Q2 accepted)

**HEAD:** `0a465fd`. This supersedes the 2026-07-27 post-audit report. Since then the two remaining QUEUED
Track-A units landed and were mutant-accepted, which is the convergence condition `BUILD-QUEUE.md` names
("After Q1 + Q2: Track A is converged"): **Q1** (L0.5 blue/green slot-swap wired into superd — the last dead
self-heal seam) and **Q2** (online store/loadout reopen — the last provision-surface truthfulness gap). The
builder frontier is now DRY: no gated-but-unbuilt unit remains, no `OPEN · BUILDER lane` finding is open, and
every QUEUED item is accepted. What is NOT closed is one **reviewer-lane** defect (24REDACT-P2) and the
long-standing LIVE/hardware edges — both stated below, neither hidden.

The 2026-07-27 movements this still rests on: (1) an out-of-loop audit (docs/06) caught a real hole in a close
the loop had made, fixed properly; (2) the at-rest seal, previously proven only as a UNIT, is now WIRED into
the served store — a provisioned mission's data is ciphertext at rest, proven live.

## §0 — What this session changed

Two movements. First, honesty under audit: the 2026-07-27 out-of-loop pass found that the record
tamper-evidence close (24REC-P1 arm a) was overstated — it caught middle-row deletion but silently passed a
full WIPE and TAIL-TRUNCATION, because the gate and its mutant were both written around the one tamper the
author imagined. That is exactly the failure the method exists to catch, and it caught the loop. It was fixed
properly (24REC-P2). Second, the largest proof-vs-product gap closed: the seal moved from "proven as a unit"
to "protects the served store."

## §1 — The at-rest core: PROVEN ON HARDWARE **and now WIRED into serving**

| Property | Gate | Proof (M5, macOS 26.5.1, identity DUQ6HW6GK5 / Team AJSNGY33QQ) |
|---|---|---|
| SE non-extractability primitive | ephemeral self-test | re-proven on this box (`se-ephemeral-M5-2026-07-26.txt`) |
| Seal security property | G-L23a–d (LIVE) | software-key REFUSED, SE round-trip, tamper fails closed, crypto-shred — green on M5 |
| Zeroize whole-volume canary | G-L23e (det) | write→zeroize→scan DB+WAL+all = zero plaintext; mutant RED on plaintext-WAL leak |
| Seal on the real Append path | G-L23f (LIVE) | canary through real `Append`, sealed on Close, zero plaintext at rest |
| Crash-leak orphan sweep | G-L23g (det) | orphaned RAM scratch force-detached at mission open; mutant RED on no-op sweep |
| Persistent cross-process custody | `se-persistent-hardware-test.sh` | create→use-fresh-process→delete→checkgone PASSED under the Mac Development profile |
| **SERVED store ciphertext at rest** | **G-L23h (LIVE, NEW)** | **provision-as-ignition seals the served store; ingest→Close→at-rest scanned = zero corpus plaintext in 94KB ciphertext; fail-open (unsealed fallback) proven caught** |

The seal is wired via `cmd/scd/provision.go` (24WIRE-P1 part 1): `-mission-key-file` provisions a SEALED store
under a per-mission DEK (PBKDF2-HMAC-SHA256, 210k — the software interim v2 shipped); no key = honest cold
state; fail-closed, no unsealed fallback (required init, not a defaulted no-op — v2 antipattern #1).
**RESIDUAL (24WIRE-P1 part 2):** the DEK is PBKDF2-derived, not yet wrapped by a persistent Secure-Enclave key
(`services/seal` custody). The seal EFFECT (data ciphertext at rest) ships now; the KEY-CUSTODY hardening
(SE-grade vs software-mlock'd) is a scoped separate pass touching the provisioning-profile/keychain flow.

## §2 — The audit, and the fix (the honest core of this session)

**Out-of-loop audit 2026-07-27** (`AUDIT-FINDINGS-2026-07-27.md`) found:
- **F1 (HIGH) → 24REC-P2 — a real hole in a loop close.** `VerifyRecord` returned nil for a full WIPE
  (`count==0` short-circuit) and TAIL-TRUNCATION (`count==lastSeq`, both derived from survivors). Only
  middle-deletion broke the chain visibly, and only middle-deletion was gated. **Fixed:** an out-of-table
  high-water ANCHOR (count + tail_hash + MAC, updated atomically in Append; VerifyRecord cross-checks it).
  G-L2.2h rewritten from 1 case to 5 (middle / tail / wipe / drop-table / anchor-dropped-limit); mutant
  `g-l22h-anchor-revert` RED live — reverting the anchor reds tail/wipe/drop while middle stays green.
  HONEST LIMIT stated: structural-only until the sealed mission key MACs the anchor (now installed by the
  provision path — so a provisioned mission has AUTHENTICATED tamper-evidence).
- **F2 (MED) → 24SEAL-P1 — contract overstated what shipped.** The L2.3 CONTRACT claimed the seal protected
  real data; the served binary opened unsealed. **Fixed:** built G-L23h (then pending-red), corrected the
  CONTRACT + this report. G-L23h is now GREEN because 24WIRE-P1 wired the seal — the overstatement became true.
- **F3 (LOW)** — stale base64 comment on Spotlight removed.
- **Verified SOUND:** 24INJ-P1/P2 (datamarking genuinely holds).

## §3 — Other findings closed since the last report

- **24RET-P1 (HIGH)** — the served `/v1/ask` grounded QUERY-BLIND: `retrieveKnown` ignored the query and
  fused the boot snapshot at equal rank, so a fact IN the corpus returned "not in the corpus." Found by
  tightening 23-F2. Fixed by wiring the query-aware retrieval seam (`store.Retrieve(Text:query)`, v2's
  dense+BM25→RRF design). Coolant question: ungrounded → measured, cited to source. 23-F2 closed with it.
- **24S6-EVAL** — all four S.6 obligations built + gated (prompt-versioning, retrieval golden set, red-team
  grounding-boundary, false-refusal admission metric). Bake-off documented as an operator procedure.
- **24RT-P1** — query-trust boundary ratified (Dave, arm b): the untrusted surface is external data, not the
  operator's query. docs/00 §3 + §6 updated under operator authorization.

## §4 — Track A convergence: the last two QUEUED units (Q1 + Q2)

Both are built, gated, and mutant-accepted; both discharge a `docs/04` "will-be-true-later" timestamp-lie at
the operational level.

- **Q1 — L0.5 slot-swap wired into superd (`gates/superd-deploy`, ACCEPTED, 6/6 mutants RED).** `updater.
  NewSlotManager` was built + unit-gated but A03-dead: superd's repair broker carried no blue/green playbook,
  so update-by-redeploy-with-auto-revert existed as a component, not a remediation. Now the broker selects a
  slot-swap playbook (schema enum, allow-listed — never free-form) by classification; an unhealthy deploy is
  caught by the health check and AUTO-REVERTS to the previous slot; a healthy deploy switches atomically.
  Discharges the `NewSlotManager` A03 row. **F1 recorded latent:** G-DEPLOY-a's "no firing ⇒ bypassed broker"
  is a PROXY (the firing is daemon-written; the redding form is an allow-list drop) — flagged, not hidden.
  The LIVE half (a real bad deploy on the box) is a hardware-day item.
- **Q2 — online store/loadout reopen (`gates/provision-reopen`, ACCEPTED, 7/7 mutants RED via `--apply-live`
  on the M5).** Before this, `POST /v1/provision/ingest` staged a corpus that went live at NEXT BOOT and
  `/v1/provision/refresh` swapped a manifest read at next process start — "ingest succeeded" meant "will be
  true later." Now a successful ingest/refresh atomically swaps the SERVED store/loadout: in-flight requests
  complete against the old snapshot (`atomic.Pointer` swap AFTER validate), new requests see the new one, a
  failed reopen leaves the old serving state byte-intact (fail-closed, no half-swap), and a SEALED mission
  reopens SEALED. Critically, the reopen PRESERVES the append-only record + anchor across the corpus-file
  swap (`carryRecord`) rather than letting `Open()→migrate()` recreate them empty — the exact defect prover
  pass 16 caught (24PROV-P2, a wipe reading as COLD). Seven gates a–g, each with a recorded RED mutant; g
  (unsealed record-carry, host-independent) was authored at acceptance honouring the builder's HOLE #1 after
  the reviewer measured the unsealed twin had no deterministic observer.
- **24TRIP-P3 wired into `just tripwire`** — the online-reopen route to the §3 append-only record now has a
  per-round observer (G-REOPEN-g host-independent + G-REOPEN-e sealed, SKIP classified `UNREACHABLE-PER-ROUND`
  not green), so a record-carry regression reds the tripwire between prover passes. (The reviewer's wiring was
  left uncommitted at `f642b62`; preserved at `0a465fd` before a mutant pass could revert it.)

## §5 — What genuinely remains

- **24REDACT-P2 (MED, latent HIGH) — OPEN · REVIEWER lane, the one live product defect.** The content-refusal
  block leaks via the provisional `token` SSE pre-stream: `streamAnswer`/`streamReport` stream raw generation
  as `token` events BEFORE `screenAndMaybeBlock`, so a block withholds the `result` envelope while the answer
  content has already crossed the wire — `gates/guard-output` GREEN throughout (a green-lie). MEASURED on box
  (prover pass 13). Bounded today (single trusted operator, loopback, op-access-liftable) but latent HIGH once
  a block reaches a non-operator sink. This is reviewer work (gate the fix: block must cover EVERY answer
  channel; the wire gate must assert no `token` event carries the blocked content); the builder frontier does
  not own it. **Not closed — the honest single hole in an otherwise-converged Track A.**
- **Status not yet flipped by the operator:** 24PROV-P2, 24PROV-P3, 24TRIP-P2, 24TRIP-P3 are all worked to
  completion (reviewer lane) but still read `OPEN` in `OPEN-FINDINGS.md` — Dave sets `Status`, not the loop.
  Their bodies are authoritative; the fixes shipped.
- **24WIRE-P1 part 2** — SE key-custody upgrade (the seal effect ships; SE-grade custody is the next pass).
- **A03 at its floor (13, expected-RED, no regression from Q1/Q2):** grounding/prompts/agent API surface,
  plugin (L4 deferred), a `MakeOrphanScratchForTest` seam, `guard.Unspotlight` (24INJ-P2), and the *ephemeral*
  seal-family constructors (`NewSealedStore`/`SealDEK`/`UnsealDEK`/`NewSEKey`/`NewSoftwareKey`) — production
  seals via `OpenSealed` + `SealDEKPersistent`, so the ephemeral variants have no production caller. Each is
  governance-precedes-consumer or deferred-unit; none was introduced by Q1/Q2. Do not green it.
- **24DONE-P1** — this standing report instruction (a process invariant, not a defect).
- **Optional hardware UAT, not on the critical path:** thermal `powermetrics` hot/cool experiment, tier-swap
  under real load, and Q1's real-bad-deploy slot-swap — operator-at-the-box, none blocks the core promise.

## Bottom line

**Track A is converged.** The at-rest security core — the product's central promise — is built, proven on the
M5 at every layer, and wired into the served store (a provisioned mission's data is ciphertext at rest, proven
live via G-L23h, fail-open caught). The record is tamper-evident against wipe/truncation/drop as well as edits.
The served retrieval is query-aware. Injection defence is on the served path with a correct data-frame. And
with Q1 + Q2 the last two operational timestamp-lies are closed: the blue/green self-heal seam is a real
broker remediation with auto-revert, and provisioning now takes effect on the RUNNING box without a restart —
in-flight-safe, fail-closed, seal-preserving, and record-preserving (the append-only audit trail survives an
online re-ingest, the exact wipe-reads-as-cold defect prover pass 16 caught). Every closed finding has a gate
that reds against its exact defect; A03 sits at its expected floor with no Q1/Q2 regression.

**The one thing not closed, stated plainly:** 24REDACT-P2 — the content-refusal block leaks via the
provisional token pre-stream (a green-lie in `gates/guard-output`, MEASURED on box). It is REVIEWER-lane work,
bounded today but latent HIGH; the builder frontier does not own it, and it is the reason this is "Track A
converged" and not "the project is done." The most honest thing in this report remains its posture: the
method caught the loop overstating closes before (24REC-P1) and caught a still-live one now (24REDACT-P2), and
both are recorded as open truth rather than defended or buried.
