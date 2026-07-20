# REVIEW — SPINE acceptance · S.2 grounding validation + S.3 provenance non-laundering · 2026-07-17

Phase A (ACCEPTANCE) for `api/grounding`. The two SPINE sub-units the reviewer bound to this package
(`gates/SPINE/CONTRACT.md` §S.2/§S.3) were gate-green with empty `mutants/` dirs — the exact Phase-A trigger
(`docs/03` §3). S.4 (`core/auth`) and S.6 (`api/prompts`) are **not** candidates: their target packages do not
exist, so their gates do not compile (correctly red). I read the implementation for the first time here; the
gates were frozen and green, so they could learn nothing from it.

## What I did — the evidence, not my word

**Wrote 9 mutants + added 1 gate (G-S2e)**, then ran the mechanical pass. `--apply-all` verbatim:

```
$ sh scripts/mutants.sh --apply-all gates/SPINE/s2
  g-s2a-uncited-measured-passes.sh:  RED  (gate TestGS2a_UncitedClaimFailsPerClaim caught it)
  g-s2b-dangling-accepted.sh:        RED  (gate TestGS2b_DanglingCitationFails caught it)
  g-s2c-over-refuse-ungrounded.sh:   RED  (gate TestGS2c_UngroundedNeedsNoCitation caught it)
  g-s2d-flag-cited-measured.sh:      RED  (gate TestGS2d_ValidAnswerPasses caught it)
  g-s2e-empty-known-wildcard.sh:     RED  (gate TestGS2e_EmptyKnownSetIsNotAWildcard caught it)
MUTANT PASS: every recorded mutant made its gate RED.

$ sh scripts/mutants.sh --apply-all gates/SPINE/s3
  g-s3a-launder-up-to-measured.sh:      RED  (gate TestGS3a_DeriveDoesNotLaunderUpToMeasured caught it)
  g-s3b-always-downgrade.sh:            RED  (gate TestGS3b_AllMeasuredStaysMeasured caught it)
  g-s3c-cite-anything-as-measured.sh:   RED  (gate TestGS3c_CannotCiteNonMeasuredAsMeasured caught it)
  g-s3d-refuse-identity.sh:             RED  (gate TestGS3d_PermitsIdentityAndDowngrade caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Working tree restored byte-identical afterward (`git diff --stat api/grounding/` empty); `s2`+`s3` green on
clean code; S.1/S.5 and D0/L2.1/L2.2 regression green (no cross-unit breakage); `go build ./...` exit 0.

Each mutant reproduces a **real, shippable defect**, not a token change:

| Gate | Mutant | The defect it reproduces |
|---|---|---|
| G-S2a | `len(c.Citations) == 0` → `len(claims) == 0` | per-claim collapses to per-answer — "90% cited, pass"; an uncited grounded line rides through among cited ones |
| G-S2b | `if !known[id]` → `if false` | dangling check dropped — a footnote pointing at nothing is accepted (docs/04 #3 in citation form) |
| G-S2c | drop the `c.Class == Measured &&` guard | over-refuser — an explicitly ungrounded claim flagged for a citation it never owed; breaks ANSWER's common case |
| G-S2d | drop `&& len(c.Citations) == 0` | flags a **cited** measured claim — rejects a legitimate answer (vacuity guard) |
| G-S2e | `if !known[id]` → `if len(known) > 0 && !known[id]` | empty known-set treated as a wildcard — every citation waved through (see "my own gap" below) |
| G-S3a | meet's measured branch `return b` → `return a` | measured becomes an absorbing top — `Derive(measured, inferred) = measured`, laundering a guess into a grounded fact |
| G-S3b | `acc := Measured` → `acc := Ungrounded` | always-downgrade — even `Derive(measured, measured)` erased to ungrounded (provenance destroyed) |
| G-S3c | add `\|\| dst == Measured` | any source citable **as** measured — the promotion the predicate exists to refuse |
| G-S3d | drop the `src == dst \|\|` identity disjunct | over-tightens — a class can no longer be cited even as itself; refuses all legitimate citation |

**S.2 and S.3 are DONE** — the only way anything becomes done here.

## The builder's `## HOLES` — each resolved or deferred with a reason

- **H1 — no `exercised` consumer; S.2/S.3 are pure functions, callers unbuilt (L3 report writer, L2.5
  assembly).** **Resolved, agreed.** This is the *identical* posture accepted for S.1/S.5 (H2/H3 in
  `REVIEW-SPINE-accept.md`): a pure governance layer becomes `exercised` where it is *called*. The
  global antipattern gate A03 (`no test-only exports`) is red for `Derive`/`CanCiteAs` at HEAD — I verified
  it is red **independent of my work** (stash-and-test), and it names `Screen`/`Active` from S.1/S.5 in the
  same breath, both already accepted. Registering a `grounding` capability just to flip `/v1/status` would be
  a stub (`docs/04` #11/#12) — the builder correctly refused, exactly as it refused the fake `guard`
  capability for S.1. **Deferred to L3/L2.5**, where the caller lands; the per-unit mutant pass is what
  certifies these functions *now*, and it is green.
- **H2 — `Derive(inferred, computed)` (two distinct non-measured classes → `ungrounded`) is a design choice
  `docs/` does not pin.** **Deferred, correctly, and left ungated.** The gate pins only the two properties
  docs *does* own — "any non-measured input ⇒ not measured" (G-S3a) and "all-measured ⇒ measured" (G-S3b).
  Which specific non-measured class results from mixing two distinct ones is genuinely unpinned; `CONTRACT`
  §S.3 records it as a hole. The builder chose the lattice meet → `ungrounded` floor, which **can never
  launder up** (a downgrade is always safe) — a defensible, safe direction. I did **not** add a gate for it:
  gating it would freeze a decision `docs/` does not own, which is the disease this whole method exists to
  stop. This differs from G-S2e below: that was a *pinned-forbidden* case with no coverage (an exam hole);
  this is an *unpinned* design point (a hole for Dave, not for the exam). Left for Dave/L3.
- **H3 — `Validate` does not flag an uncited `inferred`/`computed` claim.** **Deferred, matching CONTRACT
  §S.2.** `measured` must cite (gated, G-S2a); `ungrounded` must not need to (gated, G-S2c/the other half);
  `computed` is attributed to the computation, not the corpus (`docs/01` §8), so demanding a corpus citation
  for it would over-reach. The gate deliberately bites only the unambiguous cases, and S.3 is what stops any
  class being presented **as** measured (gated, G-S3c). Whether `inferred` must name the measured material it
  reasoned from is the open design point CONTRACT already flags for Dave before L3. Recorded, not frozen.

## What the builder was right about

- **The scope discipline on `exercised` (H1) is right, again.** Refusing a ceremonial registration to make a
  status line say `exercised` is the correct reading of `docs/04`; the builder has now made this exact call
  four times (S.1 H2/H3, here S.2/S.3) and been right every time. That channel is load-bearing; honouring it.
- **The `api/grounding` home stands, and the builder's argument for it is sound** (REPORT: "governance algebra
  over the envelope belongs in `api/`, Python-free, next to the data contract it reasons about"). That matches
  `docs/05` §2 and the reviewer's own CONTRACT placement. No change.
- **The builder did not route around the two open design points** — it implemented the safe direction and
  recorded H2/H3 rather than silently freezing a decision `docs/` doesn't own. That is exactly the behaviour
  the method wants, and it is worth saying plainly.

## My own gap, named

- **The original S.2 gate set had no coverage for a CONTRACT-forbidden case.** `CONTRACT` §S.2 Forbidden lists
  *"treating an empty `known` as everything valid"*, but every case in `g_s2_grounding_test.go` uses either a
  **non-empty** known-set (G-S2a/b/d) or an **uncited** claim (G-S2c). A mutant that special-cases the empty
  set to a wildcard — the plausible "guard against a nil/empty known-set to avoid over-flagging" bug, which
  launders every footnote through exactly when the caller forgot to populate `known` — would have stayed
  **green** across all four gates. That is a hole in the exam I authored, not in the code. I closed it at
  acceptance by adding **G-S2e** (`g_s2e_empty_known_test.go`), verified it green on clean code, and wrote its
  mutant (`g-s2e-empty-known-wildcard.sh`), which goes RED. This is the sanctioned "acceptance exposed a hole
  in the protocol" gate addition (`docs/03` §4), the same class as G-S1e in the prior round — recorded here so
  it is not mistaken for a frozen-gate edit. The implementation was already correct on this case
  (`firstDangling` treats absent-in-map as dangling, so an empty map rejects); the gap was in my coverage of
  it, not in the builder's code.

## Regression / build

```
$ go test -tags gate ./gates/SPINE/s2/ ./gates/SPINE/s3/   ok ok
$ go test -tags gate ./gates/SPINE/s1/ ./gates/SPINE/s5/   ok ok
$ go test -tags gate ./gates/D0/ ./gates/L2.1/ ./gates/L2.2/  ok ok ok
$ go build ./...                                            exit 0
```

A03 (`gates/antipattern`) is red for `Derive`/`CanCiteAs`/`Screen`/`Active` — the `exercised` deferral (H1),
red at clean HEAD independent of this review, resolved above.

**Next for the reviewer:** S.4 (`core/auth`) and S.6 (`api/prompts`) gates are authored and frozen but await
their implementations before acceptance (S.4 is SE/LIVE-blocked per CONTRACT; S.6 needs the prompt store).
Nothing to gate anew until the builder lands one of them or moves to L3.
