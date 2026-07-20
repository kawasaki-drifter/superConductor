# TODO-L1.1 — the origin-aware router (`services/router`)

*Builder memory. State lives here + git, not in context.*

## Status: BUILDING — both hand-back defects RESOLVED by reviewer (REVIEW-L1.1.md).

The reviewer accepted the round-3 hand-back, shipped `gates/L1.1/helpers_test.go`, and froze the
blob seam into CONTRACT (`open func(name string) (io.ReadCloser, error)` on `New`; the builder's
Option A). Gate now compiles and is RED only because `services/router` is absent — the correct
"not built yet" state. My job: implement `services/router` to the frozen CONTRACT, turn G1.1a–h green.

## The gates (from g11_router_test.go — the definition of done)

- **G1.1a** DigestMismatchRefusesToServe — swapped blob ⇒ Serve refuses. THE MOST IMPORTANT GATE.
- **G1.1a(+)** DigestMatchServes — genuine blob (hash==Digest) ⇒ Serve succeeds. (both halves)
- **G1.1b** EmptyManifestFailsVerification — `Manifest{}.Verify()` returns err.
- **G1.1c** NilAvailabilityFailsClosed — `New(m, nil, open)` construct-refuses OR Select refuses.
- **G1.1h** NilLoaderFailsClosed — `New(m, avail, nil)` construct-refuses OR Serve refuses.
- **G1.1d** TierPrecedesAvailability — top-secret + only-T3-warm ⇒ refuse (never serve the warm T3).
- **G1.1e** T3NeverReachesANonSandboxedTool — MayUseTool(T3,false)==false; MayUseTool(T3,true)==true.
- **G1.1f** NoVerificationBypass — no skip/no-verify/insecure/trust-tag strings in prod source.
- **G1.1g** NoFieldOverrideOfTheRoster — no `*Router` (Set|Override|Update|Patch)…(Tier|Entry|Roster|Portfolio) method.

## Build plan
1. `services/router/router.go`: consts (Capability/Tier), `Entry`, `Manifest`+`Verify`,
   `New` (nil avail OR nil open ⇒ construct-refuse; verify manifest), `Router`, `Select`
   (capability → tier-eligibility(class) → availability, in that order; refuse if none),
   `Serve` (Select → open → hash stream → compare Digest → refuse on mismatch), `MayUseTool`,
   `Session` (mine; carries the verified Entry so the caller can stamp honest provenance).
2. No bypass strings (G1.1f). No roster mutators (G1.1g).
3. My own tests (do not count). Then reviewer mutant pass.

## HOLES
- **H4 (NEW) — the classification→tier-eligibility function is specified NOWHERE.** The gates pin
  exactly two points: T1 IS eligible for `unclassified` (G1.1a serves it) and T3 is NOT eligible for
  `top-secret` (G1.1d). docs/01 §2.1 orders trust T1>T2>T3 (open-verified > allied > foreign) but
  gives no class→tier table. I implemented a **monotone ceiling**: sensitivity ordering
  unclassified < confidential < secret < top-secret; each class admits tiers up to a ceiling
  (unclassified→T3, confidential→T2, secret→T2, top-secret→T1); an **unknown class fails closed to
  T1-only** (treated as maximally sensitive). This satisfies both pinned points and is the safe
  default, but the confidential/secret rows and the unknown-class rule are MY invention — the
  reviewer owns the real policy. Flagged in REPORT.
- (H1/H2/H3 from the prior round: RESOLVED by reviewer — see REVIEW-L1.1.md.)
