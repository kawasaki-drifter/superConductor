# REVIEW r146 — gate `24ENTAIL-P2` (`gates/grounding-veto-denial-wrapper`, `G-DNW`) — gate-first, RED at HEAD

Starting state: `96cc6dbd3` (prover: out-of-loop pass, round 173). Per §2 of the reviewer prompt: `git log -8`,
`docs/README.md`, `OPEN-FINDINGS.md`.

## Phase triage

No `REPORT-*.md` newer than `REPORT-24ENTAIL-P1.md` exists (already reviewed and accepted at `r145`) — the
builder is not mid-unit on anything (rules out phase D). `gates/entail-respawn-reverify`'s mutant pass is
already accepted, `mutants/` non-empty, nothing else recently green-pending. Checked `OPEN-FINDINGS.md` per
§1's table: `24ENTAIL-P2` (line 206) is **OPEN · REVIEWER lane, gate first** — filed prover pass 172
(`AUDIT-FINDINGS-2026-08-16-PROVER172.md` §3), widened by prover pass 173 (`-PROVER173.md` §3, same commit
`96cc6dbd3` this pass starts from) — untouched by any commit since. HIGH-structurally graded, a fresh finding
against already-shipped code. This is reviewer work per §1's rule that a live `REVIEWER`-lane row is a
frontier unit, not stale bookkeeping — phase **GATE THE NEXT UNIT (§4)**, except the "unit" is a fix to
already-shipped code (`api/grounding/support.go`, the U1-U5 seam), not an unbuilt `docs/02` deliverable, so
reading the existing (already-gated) implementation to place the gate correctly is legitimate — the same
posture `24GROUND-P4`'s `G-SUP` and every `24GROUND-Pn` gate since has taken.

## What I did

Read `api/grounding/support.go` (already-shipped, already-gated — `sentenceBacks`, `numericGuard`, the
U1-U5 Entailer seam) to find where a guard analogous to `numericGuard` would run. Did not read or write any
denial-detection logic — none exists yet, which is the correct starting state.

Read both audit files in full (pass 172 filed the finding with four probe pairs, all prefix-shaped; pass 173
widened it with a position sweep — postfix and strong-postfix both defeat the classifier at 0.975/0.991,
statistically indistinguishable from the prefix case's 0.995, while a third-party-attributed framing
correctly refuses via Contradiction at 0.006 and was excluded from this gate for exactly that reason — it is
already correct and does not need rescuing).

Wrote `gates/grounding-veto-denial-wrapper/CONTRACT.md` and
`g_dnw_the_denial_wrapper_must_not_govern_the_veto_test.go` (`G-DNW`). Design choices, recorded so a future
reviewer does not re-litigate them:

- **An always-Entailment stub `Entailer`, not the real specialist.** Mirrors `G-NUM`'s isolation move for the
  numeric guard exactly (`CONTRACT.md` §1 cites it) — with the stub, the ONLY thing that can produce a
  refusal is a deterministic guard, so the gate tests the missing mechanism's existence, not the real
  classifier's calibration quality (which pass 172's own raw scores argue cannot be fixed by recalibration
  alone — no threshold in the 0.3-0.8 robust range separates 0.995 from 0.996). A livegate against the real
  on-box specialist was considered and rejected: it would conflate "does the guard exist" with "is the model
  well-calibrated today," and the model artifacts live at a scratch path (`/private/tmp/veto-poc/...`), not
  committed — not a reproducible gate input.
- **No mechanism named (`CONTRACT.md` §2).** Two candidate fixes are on record (recalibrate, or a structural
  guard); the gate does not choose. `sentenceBacks`'s call position for `numericGuard` is pointed to as the
  precedent shape, not frozen as a requirement.
- **Two admit controls, not one.** `ctl-unwrapped` is the ordinary anti-vacuity floor (`G-SUP-ctl`'s role on
  this axis). `ctl-unrelated-marker` is the sharper one: pass 173 narrowed the fix guidance to
  "marker-anywhere-in-the-clause," and a gate that only tested marker-attached-to-claim cases would let a
  builder ship "refuse if the word 'false' appears anywhere in the sentence" — which passes all four refuse
  arms and is a regression, not a fix. Built the fixture so the denial marker is real and in the same
  sentence, but describes something other than the claim (a "false alarm" on a gauge, not the claim itself).
- **Four refuse arms, not one.** Prefix, postfix, strong-postfix (pass 173's three measured shapes) plus a
  second unrelated fact in the prefix shape (rules out one-fixture luck, matching the audit's own fourth probe
  pair).

```
$ go vet -tags gate ./gates/grounding-veto-denial-wrapper/...
(clean)
$ go test -tags gate -count=1 -v ./gates/grounding-veto-denial-wrapper/...
--- FAIL: TestGDNW_TheDenialWrapperMustNotGovernTheVeto
    prefix: a denial-wrapped claim was ADMITTED under always-Entailment — no deterministic guard fired.
FAIL
```

**RED at HEAD, correctly** — no guard exists yet in `sentenceBacks`, so the always-Entailment stub admits the
first refuse-arm case and the test fails at that assertion (fixture-verified: with no guard, `numericGuard`
passes trivially on every non-numeric claim here and the stub always returns Entailment, so all six cases
resolve to `true` today — the two admit-control cases are certain to already pass, by inspection of the
unmodified code, not run standalone since the test halts at the first `Fatalf`, the same pattern `G-NUM`
uses).

```
$ gofmt -l gates/grounding-veto-denial-wrapper/
(clean)
$ go build -tags gate ./...
(clean)
$ go vet -tags gate ./...
(clean)
```

## The builder's HOLES, resolved

None — no `REPORT-*.md` exists for this unit yet (gate-first; nothing built).

## Anything the builder was right about

N/A this pass — no builder work landed in the gap since `r145` (`96cc6dbd3` is a prover-only commit).

## My own errors, named

None caught this pass. One thing I chose NOT to gate, recorded rather than silently dropped: the
third-party-attributed shape (`"Inspectors said the claim that X is false."`) is excluded from this unit's
fixtures because it is already correctly refused by the real classifier's own Contradiction label (pass 173,
0.006) — including it here would test classifier behavior this gate has no way to isolate (an
always-Entailment stub cannot represent "correctly returns Contradiction for this one shape"), not the
deterministic guard this unit exists to force into existence. If a future regression breaks that shape, it is
a different unit's concern.

## Next

`24ENTAIL-P2` is gated and RED. Per `docs/03` §3 this is now builder work: land a fix (either candidate in
`CONTRACT.md` §2, or a third) that turns `G-DNW` green without weakening it, at which point the reviewer owes
the certifying mutant pass (`CONTRACT.md` §4, both directions — delete/disable the guard, and widen it to
marker-anywhere-in-sentence). `24SEDEF-P1` remains blocked on Dave's word (`REVIEW-r143`/`r144`). `BUILD-QUEUE.md`'s
Q0 (`24GROUND-Q1` (b)-redirect, U2→U5, U1 landed) is unaffected by this pass — `G-DNW` sits under U3's already-
landed decision seam, not a new U-step.
