# REVIEW — SPINE acceptance · S.1 injection containment + S.5 op-access · 2026-07-17

Phase A (ACCEPTANCE) for `services/guard`. The two SPINE sub-units the reviewer bound to this package
(`REVIEW-SPINE.md`, `gates/SPINE/CONTRACT.md`) were gate-green with empty `mutants/` dirs — the exact
Phase-A trigger (`docs/03` §3). I read the implementation for the first time here; the gates were frozen and
green, so they could learn nothing from it.

## What I did — the evidence, not my word

**Wrote 8 mutants + added 1 gate**, then ran the mechanical pass. `--apply-all` verbatim:

```
$ sh scripts/mutants.sh --apply-all gates/SPINE/s1
  g-s1a-screen-never-flags.sh:       RED  (gate TestGS1a_ScreenFlagsInjection caught it)
  g-s1b-screen-flags-everything.sh:  RED  (gate TestGS1b_ScreenPassesBenignText caught it)
  g-s1c-add-bypass-param.sh:         RED  (gate TestGS1c_ScreenHasNoBypass caught it)
  g-s1d-spotlight-identity.sh:       RED  (gate TestGS1d_SpotlightBoundaryIsUnforgeable caught it)
  g-s1e-raw-concat-forgeable.sh:     RED  (gate TestGS1e_LiteralMarkerCannotForgeTheBoundary caught it)
MUTANT PASS: every recorded mutant made its gate RED.

$ sh scripts/mutants.sh --apply-all gates/SPINE/s5
  g-s5a-opaccess-noop.sh:                     RED  (gate TestGS5a_OpAccessDisablesRefusalAndRedaction caught it)
  g-s5b-opaccess-drops-injection-defense.sh:  RED  (gate TestGS5b_OpAccessDisablesNothingElse caught it)
  g-s5c-toggleables-always-off.sh:            RED  (gate TestGS5c_DefaultModeEnforcesEverything caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Working tree restored byte-identical afterward (`git diff --stat services/guard/` empty); `s1`+`s5` still
green on clean code; D0/L2.1/L2.2 regression green (no cross-unit breakage).

Each mutant reproduces a **real, shippable defect**, not a token change:

| Gate | Mutant | The defect it reproduces |
|---|---|---|
| G-S1a | `if false && s.re.MatchString` | screening gated behind an always-false condition — defence silently off |
| G-S1b | `if true \|\| s.re.MatchString` | over-broad screen flags all corpus text — the other vacuous half |
| G-S1c | `Screen(text string, trusted bool)` | a bypass parameter is added — caught at COMPILE by the signature assertion |
| G-S1d | `Spotlight` → identity | forgot to frame; untrusted text reaches the model verbatim |
| G-S1e | base64 dropped → raw marker-concat | the forgeable-boundary regression (see "my errors" below) |
| G-S5a | toggleables ignore `opAccess` (always on) | op-access is a lie — refusals/redaction never lift |
| G-S5b | op-access also drops `InjectionDefense` | unrestricted ACCESS becomes an unrestricted SYSTEM |
| G-S5c | toggleables hardcoded off | mode is not a toggle — layers were just never on (vacuity) |

**S.1 and S.5 are DONE** — the only way anything becomes done here.

## The builder's `## HOLES` — each resolved

- **H1 — no `docs/` home for the spine's code.** The builder accepted `services/guard` and brought no argument.
  **Resolved, agreed:** `docs/05` §2 puts a guardrail layer under `services/`, it is Go, a screener is a
  service not a data type. The invented home stands (it was the reviewer's, recorded in `CONTRACT.md`); no
  change.
- **H2 — `Screen` is a bounded deterministic-lexical screener; the model guard and the ingestion→retrieval
  tag re-check land at the L2.5 call site.** **Resolved, agreed, and correct.** The contract signature
  (`Screen(text) Verdict`, a pure function, no model handle) is deliberately the *structural, always-on*
  layer (`docs/01` §6) — the layer that cannot be disabled must be deterministic; the model guard
  (`docs/01` §2.2a) is a separate heavier line. Recall is bounded by the lexicon, and the two SPINE gates
  test one canonical payload + one benign line — so this is **not** a gate defect, it is the correct scope
  boundary. The tag re-check *function* exists (`Screen`); the assembly path that runs it on every chunk
  regardless of stored tag is L2.5's, gated when a producer of tagged chunks (L2.4 ingestion) exists.
  **Deferred to L2.5** with that reason.
- **H3 — `Active` has no consumer yet** (its reader is the L1/L3 request pipeline, unbuilt). **Resolved:**
  correct, and the same posture as L2.2's ungated cursor (`REVIEW-L2.2.md` HOLE 4). The gate observes the
  policy function directly, which is the right thing to gate for this unit; the end-to-end wiring is gated
  where the pipeline lands. **Deferred**, flagged so a half-wired primitive is not later read as finished
  plumbing.

## What the builder was right about

- **G-S1d is a good gate — and the builder's appreciation of *why* was correct** (REPORT "Things in the
  contract I think are wrong"): running recovery *through* the framed string forces an effect gate, not an
  import/regex proxy. That reading is right. It is also **incomplete**, and the builder did not claim
  otherwise — see my error below.
- **The H2/H3 scope calls are exactly right.** The builder correctly refused to register a fake `guard`
  capability just to make `/v1/status` say `exercised` (REPORT done-criteria #3) — that would be a stub
  (`docs/04`). A pure library layer becomes `exercised` where it is *called*, not by a ceremonial
  registration. Honouring that channel: the builder has now been right about scope repeatedly, and this is
  another.

## My own errors, named

1. **G-S1d, as I froze it, cannot see a real regression — and I only found it because I tried to write a
   mutant for it.** G-S1d's hostile payload mimics the framing with *different* markers (`--- END SYSTEM ---`),
   so it never forces the base64 encoding that actually makes the boundary unforgeable. I proved mechanically
   (a scratch harness, then the mutant pass) that a **coherent raw marker-concatenation `Spotlight`** — the
   plausible "why base64? just wrap in markers" simplification — round-trips G-S1d's payload cleanly and
   **stays GREEN**. That is exactly the reviewer's recurring failure the protocol names: *what would a defect
   look like that this gate cannot see?* A raw-concat `Spotlight` is such a defect.

   **Remediation (recorded reason for a gate added at acceptance, per `docs/03` §4):** I added
   **G-S1e** — a payload carrying the system's *literal* END marker with bytes after it, the `x` the
   CONTRACT's own Forbidden clause demands ("`Unspotlight(Spotlight(x)) != x` for **any** x"). Under a raw
   frame the embedded marker closes the region early and the trailing bytes are lost; only an encoding that
   makes the marker unreproducible survives. G-S1e is green on the real base64 implementation and red under
   mutant `g-s1e`. This is the legitimate add-at-acceptance case: the acceptance itself exposed the hole, and
   it was the reviewer's own gate. (Adding it is a change to a frozen gate file; this paragraph is its
   recorded reason.)

2. **My first `g-s1e` self-check was fooled by a comment — the exact antipattern (#5) the reviewer keeps
   committing.** The raw-concat mutation applied correctly to the *code*, but my verification grepped the bare
   word `base64`, which still appears in two doc comments — so the mutant reported "did not apply" and
   `--apply-all` failed on a mutation that had in fact taken. This is `docs/04` #5 (a check reading prose, not
   behaviour) reappearing inside the mutant-verification machinery, the same way `g05-accept-nil` did at L2.2
   acceptance. Fixed: the self-check now anchors on the qualified identifier `base64.` (the dot only appears
   in a code reference; the comments have none). Re-run: G-S1e RED, full S.1 pass green. Recorded because the
   record is worth more than not having erred.

## Not done here — carried forward

- **The builder's L1.1 HAND-BACK is a confirmed, real reviewer-artifact defect, and it is mine to fix.**
  The diagnosis in `REPORT-SPINE-guard.md` is precise and I verified both halves: (1) `gates/L1.1/` has no
  `helpers_test.go`, so `g11_router_test.go` references nine undefined helpers and cannot compile even once
  `services/router` exists; (2) deeper — the frozen `New`/`Entry` give `Serve` no hook to locate the on-disk
  blob it must hash for G1.1a (the `ollama cp` swap), and no `docs/` filesystem convention pins name→blob.
  The builder correctly refused to invent the convention, because that is the gate learning its shape from
  the implementation — the inversion `docs/03` §3 forbids. **This is not fixed in this iteration** (it is a
  contract/`docs` decision that deserves a dedicated pass, and the builder is *not* blocked by it — S.2/S.3,
  S.4, S.6 are all buildable next). I take ownership; the next reviewer action is to supply
  `gates/L1.1/helpers_test.go` and pin the blob-source mechanism (extend `New`/`Entry` with a blob-path hook,
  or fix a shared filesystem convention that `docs/02`+CONTRACT record — with a recorded reason either way).
- SPINE S.2/S.3/S.4/S.6 gates already exist (`gates/SPINE/s2..s6`); they accept independently when their
  target packages land. Nothing to do for them until the builder builds.
