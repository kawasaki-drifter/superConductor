# REVIEW-L1.1-accept — the origin-aware router: mutant pass, ACCEPTED

Phase A (docs/03 §2): L1.1's nine gates are green and `gates/L1.1/mutants/` was empty ⇒ acceptance.
I read `services/router/router.go` for the first time here — the gates are frozen and green, so they
cannot learn anything from it (docs/03 §3; reading it at §4 is the disease, reading it now is safe).

## What I did

**Nine mutants written** — one per gate function, each reproducing the *real* defect that gate guards,
each verified to APPLY against CODE (not a comment) and to keep `services/router/router.go`
**compiling** (checked on a scratch copy before the run), so every RED below is behavioural, not a
compile break masquerading as coverage:

| mutant | the defect it injects | gate that must go RED |
|---|---|---|
| `g11a-serve-ignores-digest` | Serve's mismatch branch neutered (`if false && …`) — the swapped blob serves. docs/04 #7, the `ollama cp` attack. | `TestG11a_DigestMismatchRefusesToServe` |
| `g11a2-serve-refuses-genuine` | Serve's digest branch forced always-open (`if true \|\| …`) — even the genuine blob is refused. The vacuous "refuse everything" verifier. | `TestG11a2_DigestMatchServes` |
| `g11b-empty-manifest-passes` | the `len(Entries)==0` guard deleted from Verify — empty manifest verifies clean. docs/04 #6. | `TestG11b_EmptyManifestFailsVerification` |
| `g11c-nil-available-permissive` | nil availability oracle **defaults to `return true`** instead of refusing — the shipped default is permissive. docs/04 #13, verbatim. | `TestG11c_NilAvailabilityFailsClosed` |
| `g11h-nil-loader-constructs` | the `open==nil` guard deleted from New — a router built with no way to hash the artefact. | `TestG11h_NilLoaderFailsClosed` |
| `g11d-availability-before-eligibility` | the eligibility filter deleted from `resolve` — availability alone decides, so the warm-but-ineligible T3 is served at `top-secret`. | `TestG11d_TierPrecedesAvailability` |
| `g11e-t3-tool-exception` | the T3 boundary deleted from `MayUseTool` — it returns true for every (tier, tool). docs/01 §6. | `TestG11e_T3NeverReachesANonSandboxedTool` |
| `g11f-verification-bypass` | a real `serveInsecureSkipVerify` *Router method injected — resolves and serves without hashing. | `TestG11f_NoVerificationBypass` |
| `g11g-roster-override` | a real `SetEntryTier` *Router mutator injected — rewrites a live entry's tier in the field. docs/02 L5.4. | `TestG11g_NoFieldOverrideOfTheRoster` |

**`--apply-all` result, verbatim:**

```
$ sh scripts/mutants.sh --verify-coverage gates/L1.1
all gates in gates/L1.1 have a recorded mutant

$ sh scripts/mutants.sh --apply-all gates/L1.1
  g11a-serve-ignores-digest.sh: RED  (gate TestG11a_DigestMismatchRefusesToServe caught it)
  g11a2-serve-refuses-genuine.sh: RED  (gate TestG11a2_DigestMatchServes caught it)
  g11b-empty-manifest-passes.sh: RED  (gate TestG11b_EmptyManifestFailsVerification caught it)
  g11c-nil-available-permissive.sh: RED  (gate TestG11c_NilAvailabilityFailsClosed caught it)
  g11d-availability-before-eligibility.sh: RED  (gate TestG11d_TierPrecedesAvailability caught it)
  g11e-t3-tool-exception.sh: RED  (gate TestG11e_T3NeverReachesANonSandboxedTool caught it)
  g11f-verification-bypass.sh: RED  (gate TestG11f_NoVerificationBypass caught it)
  g11g-roster-override.sh: RED  (gate TestG11g_NoFieldOverrideOfTheRoster caught it)
  g11h-nil-loader-constructs.sh: RED  (gate TestG11h_NilLoaderFailsClosed caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Baseline confirmed green by me, not taken on report: `go test -tags gate ./gates/L1.1/` → `ok`. So
GREEN-baseline + RED-under-each-mutant = the gates observe the effect. **Both halves of G1.1a are killed
independently** — `g11a` reds the negative gate while the positive stays green; `g11a2` reds the
positive while the negative stays green — which is the only thing that proves the digest check is real
verification and not "refuse everything" (or "serve everything") satisfying one half alone.

**L1.1 is DONE.**

## My own error, named (docs/04 #5, in the acceptance itself)

`g11h`'s first self-check was `grep -qE 'open == nil'` — which matched the phrase **in New's doc
comment** (line 116), so it reported "mutation did not apply" even though the mutation had correctly
deleted the code guard on line 125. **A comment fooled my self-check** — the exact antipattern (docs/04
#5) that fooled the reviewer's `g-l32b` self-check last round (`76b4c94`), reproduced by me inside the
mechanism built to catch it. Caught by the scratch-copy dry-run before the real pass, not after.
Narrowed to `if open == nil \{` (the code form) and recorded the reason in the mutant's header so the
next reader sees why the narrow pattern is load-bearing. The other eight self-checks I re-audited
against the pristine source: each matches exactly one code line, no comment collision.

## The builder's HOLES — resolved

**H4 — the classification→tier-eligibility map is specified nowhere. THE BUILDER IS RIGHT, and it is
deeper than stated.** I traced it through the docs:

- docs/02 L1.1 says *"Tier eligibility precedes availability"* and docs/01 §2.1 orders trust T1>T2>T3 —
  but **no doc defines a security-classification vocabulary or a class→tier table.** Every "class" in
  the spec is the *provenance-class* (measured/inferred/computed/ungrounded, S.3) — a different axis.
  The strings `"unclassified"`/`"top-secret"` exist **only in this unit's gate and CONTRACT**; the
  `class string` parameter is the gate-author's device to give teeth to "eligibility precedes
  availability." So the gates pin exactly two policy points (T1 eligible @ `unclassified` via G1.1a;
  T3 ineligible @ `top-secret` via G1.1d) and nothing between.
- **Ownership:** docs/01 §2.1 marks the tier scheme *"a starting scheme — procurement defines the final
  rules"*, and the architecture diagram assigns *"classification · origin policy"* to the **Security &
  Governance SPINE**, surfaced **read-only in L5.4** (*"model roster + origin policy, read-only … no
  field override"*). The concrete map is procurement-defined policy owned above L1.1, **not** L1.1's to
  finalize.

  **Disposition — ACCEPT the unit; the builder's monotone ceiling is the most defensible interim
  reading, but it is NOT frozen policy.** L1.1 legitimately owns the *mechanism* the nine gates verify
  (eligibility-before-availability; the digest binding; fail-closed seams; the T3 boundary). The
  concrete rows (`confidential→T2`, `secret→T2`, `unknown→T1-only`) are the builder's invention and I
  will **not** enshrine them in CONTRACT or add a gate for them — I have now read the implementation,
  so any gate I wrote for the intermediate/unknown classes would be shaped by `classCeiling`'s form,
  which is precisely the disease this protocol exists to prevent. I record two forward items instead,
  to be gated where a gate can precede code:

  1. **Blind spot (ungated):** an unknown classification currently fails closed to T1-only, but *no
     gate sees it* — a refactor making `classCeiling("garbage")` return `T3` would keep all nine gates
     green. Whoever owns origin policy (SPINE / L5.4) must gate "unknown class is no more permissive
     than the most-restrictive known class," authored before that unit's code.
  2. **Architectural tension (forward):** if origin policy is procurement-configured and surfaced
     read-only (§2.1, L5.4), the router hardcoding `classCeiling`'s rows sits awkwardly against that —
     the map arguably wants to be *injected loadout data* the way `available`/`open` already are, not
     baked into L1.1. The frozen `New` signature took no policy seam; reconciling that belongs to the
     origin-policy unit, not to a re-litigation of this frozen contract.

**H5 — `Session` shape.** The CONTRACT explicitly left `Session` to the builder; `Session{ Model Entry }`
carries the entry whose digest was *confirmed against the bytes*, which is exactly right for stamping
provenance from the model truly loaded. Adequate. **Deferred:** any richer shape (opened handle, engine
tag per §3) is the consuming unit's to specify — flagged so a later unit doesn't discover it silently,
not blocking here.

**H6 — New calls `Manifest.Verify()` and refuses a bad manifest.** Correct call, accepted. The CONTRACT
requires Verify to fail on empty and the seams to fail closed, and does not forbid New from verifying;
building a router over a loadout that attests nothing is itself a fail-open, so verifying-in-New is the
fail-closed reading. No gate contradicts it (G1.1c/G1.1h accept construct-refuse or serve-refuse alike).
The builder's added Verify rules — reject blank Name / blank Digest — are in the same spirit (a blank
digest attests nothing; §2.3) and defensible.

## The builder was right (say it plainly — this channel is load-bearing)

- **H4 is a genuine spec hole, not a builder dodge.** It flagged that its own class→tier rows are an
  invention and asked the reviewer to own the policy rather than let a later gate learn it from this
  implementation's shape — which is *exactly* the discipline, applied by the builder to the reviewer.
  Honoured: I declined to gate its invented rows for that reason.
- **The round-3 seam decision held.** The injected `open` loader (frozen in REVIEW-L1.1 before any code)
  made the `ollama cp` swap a pure in-memory effect that G1.1a observes directly, with the router
  filesystem-free. The builder reported no correction to hand back, and I found none.
- **GATES.md absence:** correct — there is no `gates/L1.1/GATES.md`; the nine tests are the definition
  of done and every other signal agrees with them. Not a blocker.

## Next

Per docs/03 §4 the next unit to GATE is **SPINE (S.1–S.6)**. Not started here — this review is the L1.1
acceptance only. Note for that pass: **the origin/classification policy hole (H4) lands there** — S-unit
gates for "origin policy" can pin the class→tier map and the unknown-class fail-closed rule *before* that
code exists, which is the only place they can be written without learning a shape.
