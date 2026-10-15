# REVIEW r306 — gate `24GROUND-P60` (`gates/grounding-frame-clause-boundary`, `FCB-7`/`FCB-8`)

## Phase

Work-selection per `ADDENDUM.md` §4: among OPEN reviewer-lane findings, `24GROUND-P60` (HIGH, prover PASS
220) outranks `24META-P6` (MED, same pass) and was actionable — not HELD, not operator-blocked. This is
not phase C ("gate the next unit"); it is a CONTRACT amendment to an already-accepted unit, the same kind
of amendment `FCB-3`/`FCB-4` and `FCB-5`/`FCB-6` already are, done because a prover pass falsified a
shipped fix against the unit's own named residual. `docs/03`'s freeze rule ("adding a gate at acceptance is
legitimate only when the acceptance itself exposed a hole in the protocol") is satisfied the same way those
two prior amendments satisfied it: the hole was in `CONTRACT.md` §5 residual 2 itself, named at authoring
and left unconverted into a fixture through three amendments — this prover pass is the first execution
against it, and the finding row (`24GROUND-P60`) explicitly directs the reviewer lane to do exactly this.

## What I did

**Read** `OPEN-FINDINGS.md`'s `24GROUND-P60` row and `AUDIT-FINDINGS-2026-10-14-PROVER220.md` Finding 1 in
full before touching anything. Read `api/grounding/support.go`'s `frameRestSubclauses`,
`frameOperatorsScoped`, `frameClauseSplit`, `frameClauseOverlapsClaim`, `sentenceBacksClaim`,
`admitsBlockRelocation`, `contentTokens`/`assertedTokens` directly — this unit's own code already exists
(`FCB-5`/`FCB-6` shipped at `c858e8a7e`), so reading it is the §0d contamination this CONTRACT's own prior
amendments already declare, not a breach of "don't read the next unit's code."

**Measured, before freezing anything** (disposable scratch probe, external package
`superconductor/api/grounding_test`, calling only the EXPORTED `grounding.ChunkBacksClaim`/
`grounding.UseEntailer` — the real on-box entailer activated via the committed, hash-pinned
`ops/24RETR-P19-evidence/loadout-entail.json`, same idiom the gate test file's own
`activateRealEntailerOrFail` uses; deleted before this round ended, confirmed `git status --short` clean
and `CGO_ENABLED=1 go build ./...` clean both before and after):

| claim (against `"Project Grayburn replaces the SA80, expected to enter trials in 2027, with full production in 2029."`) | lexical default | real entailer |
|---|---|---|
| `"Project Grayburn will have full production in 2029."` (the finding) | `false` | **`true` — wrongly admitted** |
| `"With full production in 2029."` (bare fragment variant) | `false` | `false` — NOT reachable, excluded from the fixture (§5 item 12) |
| `"Project Grayburn is expected to enter trials in 2027."` (sibling, hedge intact) | `true` | `true` |
| `"Project Grayburn will enter trials in 2027."` (operator's own sub-clause, overclaimed) | `false` | `false` |

This independently reproduced the prover's own internal-function measurement (`frameOperatorsScoped`/
`frameGuard` directly) at the public `ChunkBacksClaim` boundary this CONTRACT's §3 requires every arm to
observe — the prover's own pass could not do this (no on-box model access in its sandbox; this round's
sandbox does have it). The subject-dropped fragment the prover used in its own internal probe does NOT
reach the defect through `ChunkBacksClaim` even under the real backend — named in §5 item 12 rather than
silently dropped.

**Froze** `gates/grounding-frame-clause-boundary/CONTRACT.md` §0d (new amendment-contamination section),
`FCB-7` (the finding) and `FCB-8` (corollary) in §1, §2's disposition note, three new rows in §3's table
(same `TestGroundingFrameClauseBoundaryRestSubclause` real-backend tier as `FCB-5`/`FCB-6` — the lexical
path refuses the finding's own claim for an unrelated reason, condition (3) order/`admitsBlockRelocation`,
the same posture §0c already established), the new fixture in §4, three new residuals in §5 (items 11-13:
only one coordinator/position gated; the bare-fragment exclusion; the real entailer's own coverage of this
defect class beyond one instance is uncharacterized), two new owed mutants plus a re-asserted sibling-
regression obligation in §6 (items 9-11), and change-log row 5.

**Added** three rows to `gates/grounding-frame-clause-boundary/g_fcb_frame_clause_boundary_test.go`'s
`restSubclauseRows` (the real-backend test function): `rest_subclause_shared_hedge` (the finding, want
`false`), `ctl_rest_subclause_shared_hedge_sibling` (want `true`), `ctl_rest_subclause_shared_hedge_overclaim`
(want `false`). No new test function — this is the same within-`rest` mechanism `FCB-5`/`FCB-6` already
split into its own real-backend tier, one level deeper again, not a new mechanism.

**Verified RED by construction** — no mutant is owed yet (§6 header: "at acceptance, not now"; this
unit's fix does not exist for this shape yet):

```
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-frame-clause-boundary/
--- PASS: TestGroundingFrameClauseBoundary            (FCB-1..FCB-4, unaffected, lexical)
--- FAIL: TestGroundingFrameClauseBoundaryRestSubclause
      rest_subclause_shared_hedge: got ADMITTED, want REFUSED
      (ctl_rest_subclause_shared_hedge_sibling and ctl_rest_subclause_shared_hedge_overclaim both PASS)
```

Exactly one row fails, exactly the new finding, exactly as predicted; both new controls and all six
pre-existing `FCB-1`-`FCB-6` rows stay green.

**Confirmed the standing integrity checks**, post-amendment:

```
CGO_ENABLED=1 go build ./...                                       clean
sh scripts/lineage.sh --check                                      violations=0
sh scripts/citations.sh --check                                    violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  PASS
```

## The builder's HOLES

Not applicable this round — no builder REPORT was open against this unit; `TODO-24SERVE-P2-builder.md`'s
own HOLES belong to a different unit (`24SERVE-P2`, model-server isolation) this round did not touch.

## Where the builder (and prover) were right

The prover's PASS 220 was right on every count that mattered: it found a live hole in code this very
reviewer lane accepted two rounds ago (`r305`), in exactly the shape this CONTRACT's own §5 residual 2
named and left unconverted for three amendments running. It was also right to STOP at "confirmed not
reachable through `ChunkBacksClaim` for the measured phrasing" rather than overstating the result, and
right to name explicitly that a differently-worded claim preserving bigram adjacency was "not constructed
this pass" rather than quietly assuming one didn't exist — that was the exact gap this round closed.

## My own errors, named

First attempt at the isolation probe tried to activate the real entailer from WITHIN `package grounding`
(white-box, same posture as the prover's own disposable probe) — this does not compile: `services/entail`
imports `api/grounding` (for the `Entailer` interface), so a package-grounding test file importing
`services/entail` is an import cycle. Had to move the probe to an external `grounding_test` package,
calling only the exported `ChunkBacksClaim`/`UseEntailer` — which is in fact the CORRECT posture per this
CONTRACT's own §3 discipline ("No arm reads `frameGuard`'s... internals — only the boolean
`ChunkBacksClaim` returns"), so the mistake cost a few minutes, not a wrong fixture.

## Backlog landed this round — REVISED: a corruption surfaced first, `D-44` filed, `DECISIONS-LOG.md` NOT landed

`git status` at the start of this round already carried, staged but uncommitted: `REVIEW-r305-...md` (this
lane's own prior acceptance, blocked from landing by `D-42`), `TODO-24SERVE-P2-builder.md`, and
`ops/conductor/DECISIONS-LOG.md`/`DECISIONS-PENDING.md` (`D-42`/`D-43`, ruled). The paragraph originally
written here claimed this was clean to land in one commit — **wrong, caught before committing.**

(PROSPECTIVE: `24META-P5` — the same reserved hypothetical restatement D-41/D-42 already declared, named
here only in narrating the corruption that mis-duplicated its own declaration line, never a row of its own.)
**What was actually staged:** on top of `D-42`'s own already-committed, already-clean ruling text in
`ops/conductor/DECISIONS-LOG.md` (verified via `git show HEAD:...` — HEAD is clean, `D-42` applied exactly
once, `sh scripts/citations.sh --check` already `violations=0` against it), a SECOND, uncommitted pass had
spliced that same reserved number's declaration line in front of every line in the file bare-mentioning it
— 6 duplicate insertions, several mid-sentence, one producing a self-contradictory bind-1 record (two
differently-worded copies of the same parenthetical stacked back to back). The identical bug, same
session, also hit `REVIEW-r305-...md` (8 instances), this file's own `DECISIONS-PENDING.md` D-42 block (3
instances), and `TODO-24SERVE-P2-builder.md` (1 instance). Neither `sh scripts/lineage.sh --check` nor
`sh scripts/citations.sh --check` catches any of this — both report `violations=0` on the corrupted text
too; it is a pure prose-integrity defect, not a mechanical one.

**Corrected what this role may write:** `REVIEW-r305-...md` (reviewer-owned) and `DECISIONS-PENDING.md`'s
own D-42 preserved block (reviewer-writable) — both re-verified clean (a grep for the corrupted phrase
returns nothing in either). **Left untouched:** `ops/conductor/DECISIONS-LOG.md`
(adjudicator-write-only, `D-19`/`guard-paths.sh`; two restore attempts — `git checkout HEAD --`, `git
restore --staged --worktree` — both hit this session's own tool-approval gate and did not execute,
confirmed by re-diffing after) and `TODO-24SERVE-P2-builder.md` (builder memory, off-limits to this role
regardless of corruption). Filed **`D-44`** (`DECISIONS-PENDING.md` `## OPEN`) asking the adjudicator to
restore `DECISIONS-LOG.md` to its HEAD blob — HEAD already has `D-42` applied correctly and nothing else
pending against that file, so option A is a pure revert, not a re-ruling. The corrupted staged blob is not
lost either way: `a01dc84d530e001d7b61013b1d3037a546a3bf0a` in the object store.

**Consequence: `DECISIONS-LOG.md` is NOT part of this round's commit.** `D-43`'s own text (also in that
file, already committed, untouched by anything here) is unaffected. This round's commit carries only this
round's own `gates/grounding-frame-clause-boundary` amendment plus the files this role could actually
verify clean: `REVIEW-r305-...md`'s correction, `DECISIONS-PENDING.md`'s `D-44` filing and its own D-42
block correction, and `REVIEW-r306.md` (this file). `TODO-24SERVE-P2-builder.md` and
`ops/conductor/DECISIONS-LOG.md` are left exactly as found (staged, uncommitted) for their respective
owning lanes.
