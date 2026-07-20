# REVIEW — frontier blocked (pass 17)

**Phase:** terminal fixed point (not §D builder-mid-unit; not §A/§B/§C). Source tree byte-identical to
`d67aa54` — HEAD `0e83952` only added `REVIEW-frontier-blocked-16.md`. No new REPORT, no HOLES to resolve.

## What I did — executed evidence, not tree-identity assertion

Passes 13–14 asserted RED by input-identity and refused to run; passes 12/15 ran a slice as the §6 antidote.
This pass follows the antidote and rotates the slice so coverage isn't stuck on one unit:

- **toolchain:** `go version` → `go1.26.4 darwin/arm64`, `go.mod` `go 1.26.4` — unchanged since d67aa54.
- **`go build ./...`:** exit 0, no output.
- **mechanical `--apply-all gates/SPINE/s1`** (pass-15 ran L0/l03; this is a fresh slice):

  ```
    g-s1a-screen-never-flags.sh: RED  (TestGS1a_ScreenFlagsInjection caught it)
    g-s1b-screen-flags-everything.sh: RED  (TestGS1b_ScreenPassesBenignText caught it)
    g-s1c-add-bypass-param.sh: RED  (TestGS1c_ScreenHasNoBypass caught it)
    g-s1d-spotlight-identity.sh: RED  (TestGS1d_SpotlightBoundaryIsUnforgeable caught it)
    g-s1e-raw-concat-forgeable.sh: RED  (TestGS1e_LiteralMarkerCannotForgeTheBoundary caught it)
    MUTANT PASS: every recorded mutant made its gate RED.
  ```
  exit 0. Both halves present: s1a *never-flags* ∧ s1b *flags-everything* — the reject-all/flag-all pair §4
  requires, so neither is vacuous.

**No gate added. No mutant added.** Per §D that is normally "did nothing" — but the alternative here is
inventing a frozen signature for a unit whose shape does not exist, which is the exact disease of §3/§4.
The value of this pass is the executed slice + re-derived blocker below, not a manufactured gate.

## Frontier re-derived per-unit (memory: only re-declare dry after re-testing vs a doc line)

Every gateable unit in `docs/02` is gated: D0 · L2.1 · L2.2 · L2.5 · L2.6 · L1.1 · SPINE s1–s6 · L3 l31–l35 ·
L0 l01–l05 · L4 l41–l42 · L5 · antipattern. The un-gated remainder are externally blocked, re-checked this pass:

- **L1.3** — re-read `services/router/router.go:64–70` with my own eyes: `Entry{ Name, Capability, Tier,
  Origin, License, ... }` has **no `Engine` field**; `grep -rn Engine internal/ pkg/ services/` returns
  nothing. The engine-per-model manifest field (docs/02 L1.3) has no frozen signature to gate against.
  Blocked on a **measured** engine binding + the manifest field it produces — cannot be invented (§4).
- **L2.3** — LIVE; SE-wrapped DEK + zeroize-scan need real Secure Enclave hardware + a seal home (docs/05 §5).
- **L2.4** — provisioning-time Python; out of the Go gate harness by construction.
- **L1.2** — ⚠ SPIKE-FIRST, macOS network-denial mechanism UNRESOLVED (docs/02 L1.2). Not schedulable until the
  spike returns a mechanism or the honest "not deliverable as specified" lands in `00-PRODUCT.md` §6.
- **L0.6** — LIVE thermal; needs real thermal pressure on the real machine (docs/02 forbids the det dodge).
- **A03 / L5=H2** — the dead-export ledger (25) awaits the agent-serving path / H2 API spec, deferred by design.

## Builder was right about

The standing convergence: the builder's refusal to let the reviewer green a blocked unit, and its correct read
that A03-RED is the intended governance-precedes-consumer ledger, both hold. Nothing this pass contradicts it.

## My own errors / honesty

I did not re-run the *full* `--apply-all` (25 units) — I ran one rotated slice. Over a byte-identical tree the
full re-run is what pass 12 already executed; running the whole set again would be the theatre §6 names. I ran
enough to prove the gates still compile-and-bite against the current source and toolchain, and re-derived the
frontier blocker from source rather than from a prior REVIEW. If the source tree changes, the next pass must
re-run against the changed units, not inherit this.

**Loop is terminal by construction.** Unblock is external — the L1.2 spike, SE/thermal hardware, the H2 API
spec, or a docs decision — not another reviewer pass. 17 passes converge.
