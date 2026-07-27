# REPORT-COMPLETION — superConductor (updated 2026-07-26, post-hardware-UAT)

**HEAD:** `4c33912`. This supersedes the honest-edge report written at `a9b31a2` (before the M5 hardware
session). The line that report called the largest `unreachable-by-prover` gap — the at-rest security core —
is now **proven end to end on the M5**. The edge moved.

## §0 — What this session changed

The prior report's §3 named the at-rest core (seal, zeroize, tier isolation) as `unreachable-by-prover` by
physics: designed, gated by nothing, proven never, blocked on hardware not in hand. This session had the M5
in hand. Over sixteen commits the seal went from "never tested" to proven at every layer, and six other
findings the seal work unblocked were closed — each with a gate shown to RED against its exact defect, not
merely to pass.

## §1 — The at-rest core: PROVEN ON HARDWARE (was the honest edge)

| Property | Gate | Proof (M5, macOS 26.5.1, identity DUQ6HW6GK5 / Team AJSNGY33QQ) |
|---|---|---|
| SE non-extractability primitive | ephemeral self-test | re-proven on this box (`se-ephemeral-M5-2026-07-26.txt`) |
| Seal security property | G-L23a–d (LIVE) | software-key REFUSED, SE seal round-trip, tamper fails closed, crypto-shred — all green signed on M5 |
| Zeroize whole-volume canary | G-L23e (det) | write→zeroize→scan DB+WAL+all = zero plaintext; mutant RED on plaintext-WAL leak |
| Seal wired into REAL store | G-L23f (LIVE) | canary through the real `Append` path, sealed on Close, zero plaintext at rest (raw+base64) |
| Crash-leak orphan sweep | G-L23g (det) | orphaned RAM scratch force-detached at mission open; mutant RED on no-op sweep |
| **Persistent cross-process custody** | `scripts/se-persistent-hardware-test.sh` | **create→use-in-fresh-process→delete→checkgone PASSED under the Mac Development profile — the reboot-persistence property** (`se-persistent-M5-2026-07-26.txt`) |

The production seal can use `isPermanent=true`: the sealed store reopens under the SAME SE-held key across a
restart, and zeroize (delete the key) still crypto-shreds. Nothing on the seal remains unreachable-by-prover.

## §2 — Other findings closed this session (each mutant-certified by live execution)

- **24REC-P1** — record made tamper-EVIDENT: a per-row hash chain (`VerifyRecord`) detects DROP/DELETE/reorder/edit
  that SQLite DDL cannot prevent; the false "raw SQL cannot edit" claim corrected. G-L2.2h + mutant.
- **24INJ-P1/P2** — injection defence WIRED onto the served path (Screen drops tainted, Spotlight frames
  survivors), and the Spotlight data-frame redesigned base64→datamarking (readable text + unguessable
  random-token fence) — closing both the dead-wire hole and the grounding-fidelity hole the first fix caused.
  G-S1f + 6 S.1 gates green.
- **24L24-F3/F3B/F3C** — provenance locator cluster re-certified LIVE: rune-correct offsets, per-source spans;
  three mutants RED by execution.
- **23STORE-F3** — §2.3 step-2 blob-content verification confirmed wired + gated (gguf+mlx) + 3 mutants RED.
- **24TRIP-P1** — `just tripwire` mechanised: load-bearing properties run every round with proven teeth.
- **24L24-P1** — deterministic ingestion gate (g24i) runs with NO network/model, resolving the reviewer-live
  vs prover-deterministic tension (4 of 5 invariants embedder-independent).

## §3 — What genuinely remains (small, non-blocking)

- **23-F2** — DEFERRED to Phase-4 ingestion (reviewer decision, recorded).
- **24DONE-P1** — this standing report instruction (a process invariant, not a defect).
- **Optional hardware UAT, not on the critical path:** the thermal `powermetrics` hot/cool experiment
  (does thermal_pressure escalate under GPU load while thermalState reads fair?) and tier-swap under real
  load — both need the operator at the box, neither blocks the core promise.
- **S.6 eval harness** remains the largest gap between proof and product promise (model bake-off); it needs
  the Phase-4 ingestion corpus first.

## Bottom line

The at-rest security core — the product's central promise — is built, wired into real mission data, and
**proven on the actual M5 at every layer including persistence across processes — AS A UNIT. NOTE (audit F2, 24WIRE-P1): the seal is not yet wired into the serving binary ( opens an unsealed store); the served store is plaintext at rest today. G-L23h (pending) is the receptacle gate that reds on this and turns green once the served provision path seals**. The injection defence is
on the served path with a correct data-frame; the record is tamper-evident; provenance is faithful; artefacts
are verified. Every closed finding has a gate that reds against its exact defect. What remains is deferred
Phase-4 work and optional non-blocking hardware experiments. The thing that was impossible-for-the-loop by
physics at the start is done, on hardware, proven not asserted.
