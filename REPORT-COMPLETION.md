# REPORT-COMPLETION — superConductor (updated 2026-07-27, post-audit + seal-into-serving)

**HEAD:** `b363610`. This supersedes the 2026-07-26 post-hardware-UAT report. Two things changed the edge
since then: (1) an out-of-loop audit (docs/06) caught a real hole in a close the loop had made, and it was
fixed properly; (2) the at-rest seal, previously proven only as a UNIT, is now WIRED into the served store —
a provisioned mission's data is ciphertext at rest, proven live.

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

## §4 — What genuinely remains

- **24WIRE-P1 part 2** — SE key-custody upgrade (the seal effect ships; SE-grade custody is the next pass).
- **24DONE-P1** — this standing report instruction (a process invariant, not a defect).
- **Optional hardware UAT, not on the critical path:** thermal `powermetrics` hot/cool experiment and
  tier-swap under real load — operator-at-the-box, neither blocks the core promise.

## Bottom line

The at-rest security core — the product's central promise — is built, proven on the M5 at every layer, and
now **wired into the served store: a provisioned mission's data is ciphertext at rest, proven live (G-L23h),
with the fail-open case caught.** The record is tamper-evident against wipe/truncation/drop as well as edits
(the hole the audit found, fixed with teeth). The served retrieval is query-aware (grounds facts that are in
the corpus). Injection defence is on the served path with a correct data-frame. Every closed finding has a
gate that reds against its exact defect — including the two the audit added. What remains is the SE
key-custody upgrade (the effect ships; the custody hardening is scoped) and optional non-blocking hardware
experiments. The most honest thing in this report: the method caught the loop overstating a close, and the
response was to fix it properly and say so — not to defend the original claim.
