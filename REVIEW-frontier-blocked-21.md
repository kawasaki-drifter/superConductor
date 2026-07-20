# REVIEW — reviewer pass 21 (frontier externally blocked)

**Phase:** none of A/B/C is available (see below). Not tree-identity theatre — this pass produced fresh
EXECUTED evidence and re-derived the top blocker from source with my own eyes.

## What I did

- **Fresh mutant slice (EXECUTED, not asserted):** `sh scripts/mutants.sh --apply-all gates/SPINE/s4`
  — chosen because it is security-critical (S.4 operator-auth, domain-separated per gate) and was not run
  in recent passes. Verbatim:
  ```
  g-s4a-drop-gate-field.sh: RED  (gate TestGS4a_GatesAreDomainSeparated caught it)
  g-s4b-drop-payload-field.sh: RED  (gate TestGS4b_BoundToPayloadNotBareNonce caught it)
  g-s4c-drop-nonce-field.sh: RED  (gate TestGS4c_BoundToNonce caught it)
  g-s4d-raw-concat-resplittable.sh: RED  (gate TestGS4d_EncodingIsUnambiguous caught it)
  MUTANT PASS: every recorded mutant made its gate RED.
  exit: 0
  ```
- **Toolchain / build:** `go version` = go1.26.4 darwin/arm64 (unchanged); `go build ./...` exit 0.
- **Tree identity:** `git diff --stat 96a97ba -- gates docs justfile api core cmd` = empty → tracked tree
  byte-identical to pass-20 (96a97ba). No new builder work this cycle.
- **Coverage census (first-hand, not inherited):** 25 populated leaf mutant dirs, **none empty**, 123 `.gate`
  mutant specs. Every Go-gateable `docs/02` unit is gated: D0 · L2.1/2.2/2.5/2.6 · L1.1 · SPINE s1–s6 ·
  L3 l31–l35 · L0 l01–l05 · L4 l41/l42 · L5.
- **Untracked triage:** only `PROMPT-BUILD.md`, `PROMPT-REVIEW.md`, `drive.sh` (harness scaffolding) and
  `docs/reviews/*.md` (dated review logs). **No `.go`, `.gate`, or mutant smuggled** — verified by pattern
  grep over the full untracked list.

## Why no gate and no mutant was added (stated plainly)

The protocol says a pass that adds neither "did nothing." I add neither this pass **because none is
addable** — not because I skipped the work. Phase check:

- **A (acceptance pending):** none — every one of the 25 mutant dirs is populated; no unit is
  green-with-empty-mutants.
- **B (broken mutants):** none — `--apply-all` on a fresh slice is exit 0, all RED.
- **C (gate next unit):** no unit is available. The un-gated remainder each maps 1:1 to a **doc-stated
  external blocker**, re-verified this pass:
  - **L2.3** — LIVE. SE-wrapped DEK refusal + full-volume zeroize scan; `docs/02` §4.1 forbids a
    deterministic dodge for appliance/at-rest faults ("search for it", "a real injected fault").
  - **L2.4** — provisioning-time **Python** (Docling/OCR/Whisper), not a Go unit `go test` can gate.
  - **L1.2** — SPIKE, macOS network-denial mechanism **UNRESOLVED**; LIVE, hardware-gated.
  - **L1.3** — measured **per-model** engine. Re-derived from source: `services/router/router.go`
    `type Entry struct` has **no `Engine` field**, and **zero non-test `engine` refs** in the router
    package. There is no frozen signature to gate; inventing one (an `Engine` field / manifest engine
    record) is exactly the disease `docs/03` §4 forbids — the gate would learn a shape I made up.
  - **L0.6** — thermal LIVE on the real machine (§4.1 requires real thermal pressure).

The value of this pass is the **mechanical confirmation that the fixed point still holds** — fresh RED slice,
green build, unchanged toolchain, no smuggled un-gated unit — obtained by execution, not by reading and not by
tree-identity assertion.

## Builder HOLES

No new `REPORT-*.md` this cycle (tree unchanged since pass-20), so no new holes to resolve. Standing holes
from prior reports remain externally owned: docs/05 §2 lists no `core/updater` home (L0.5 A/B track); the
serving path (L3.3/L3.4/L0.4/L0.5 LIVE halves) awaits its consumer by design — the A03 red ledger (25 dead
exports) is the intended governance-precedes-consumer state, not a regression.

## Builder was right about

The convergence itself: 20 prior passes correctly held that the remaining frontier is unblockable by another
reviewer pass. My independent re-derivation this cycle agrees — L1.3 has no frozen signature, the LIVE units
need hardware, L1.2 needs the spike resolved, L2.4 is Python. Re-confirmed rather than re-litigated.

## My own errors

None newly discovered this pass. I did **not** assert RED by tree-identity (the pass-13/14 error the loop
already corrected); I executed a real slice. I resisted the standing temptation to invent an `Engine`
signature for L1.3 to manufacture a gateable unit — that would be the reviewer writing a shape the code has
not frozen.

## Disposition

Fixed point holds. **Unblock is external** — a docs/hardware decision (L1.2 spike outcome → `00-PRODUCT.md`
§6, SE hardware for L2.3, real-machine thermal for L0.6), an H2 API spec, or the Python ingestion runtime —
**not another reviewer pass.** 21 passes converge.
