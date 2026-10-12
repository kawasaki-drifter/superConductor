# REVIEW r261 — gate `24GROUND-P45` (`gates/grounding-premise-construction`, `G-PCX`); land this session's backlog

## Orientation

`HEAD` at session start: `6fa30749e` (OPERATOR: evidence — replay after the G-FPR fix). The working tree
carried `r260`'s own already-written, uncommitted acceptance/gating work (`REVIEW-r260-*.md`,
`gates/grounding-contradiction-wire/*`, `gates/grounding-frame-precision/mutants/*`), blocked from landing
by `24INV-P3` — a `-tags gate` build break the reviewer filed while first attempting to commit it. It also
carried the builder's `24GROUND-P44` source fix (`cmd/scd-entail/main.go`, `services/entail/client.go`,
`probs[1]`→`probs[best]`) and its own `TODO-*.md`, blocked on `D-31` (filed by the builder, not yet ruled at
session start).

## What landed this round, in order

1. **`24INV-P3` fixed and committed alone** (`67a6a8828`): `cmd/scd/generator_challenger_gate.go`, the
   missing `//go:build gate` stub for `applyGeneratorChallenger`, mirroring the existing `verbs_prod.go`/
   `verbs_gate.go` pattern. Confirmed `CGO_ENABLED=1 go build -tags gate ./cmd/scd/` and `just tripwire`
   both clean before committing. Bundled with this session's pending `OPEN-FINDINGS.md` edits (the
   `24INV-P3` row itself, `24GROUND-P43`'s `r260` note, `24GROUND-P44`'s gating note) because
   `scripts/citations.sh`'s commit-time ledger read is against the INDEX (`git show :OPEN-FINDINGS.md`),
   not the working tree — committing the code fix alone without the row it cites would itself be UNROUTED.
2. **`r260`'s acceptance/gating work committed** (`da6b28f29`): `G-FPR` accepted (both owed mutants
   certified RED), `G-CWP` gated. Re-verified `TestGroundingFramePrecision` green before committing — the
   mutant-pass record in `REVIEW-r260-*.md` is not taken on faith, same discipline that file itself applied
   to the prover's pass 206.
3. **The builder's `24GROUND-P44` source fix committed** (`c3343eca2`): `probs[1]`→`probs[best]` in
   `cmd/scd-entail/main.go`, plus the consumer audit already recorded in its own `TODO-*.md`. Landed by
   this reviewer because it was complete, audited, and sitting uncommitted across a context boundary; the
   precedent for a non-authoring hand landing another lane's finished-on-disk work is `r260`'s own note
   about the operator's session hand committing the builder's `G-FPR` fix on its behalf. `D-31`'s own
   install-and-repoint binds (the digest pin, the new pin file) are NOT done here — those stay owed, and
   are now further gated on `24LIVE-P1` (below).
4. **New unit: `gates/grounding-premise-construction` (`G-PCX`), `24GROUND-P45` (HIGH), gated this round** —
   see below. Committed last, after re-measuring.

## What I found mid-round, not mine to fix

Two commits landed in the shared working tree from a concurrent session while this round was in progress
(`f914eff80`, `0d39fc141`): **`24LIVE-P1` (HIGH)** — `D-31`'s install bind, read literally, would overwrite
`/opt/homebrew/var/sc-entail/scd-entail`, the binary the OPERATOR'S INSTALLED, DOGFOODED appliance pins by
sha256, not a gate fixture. Nothing was overwritten; the path is now `chmod -R a-w`'d by the operator's own
word, logged as `24LIVE-P1-GUARD`. This is squarely adjudicator work (`D-31`'s bind needs amending to build
the fixed binary to a path OUTSIDE the pinned directories before any reviewer/builder lane executes it) —
noted here so the next round does not re-discover it, not acted on by this reviewer. I did not touch either
pinned directory at any point this session; I have no sandbox path to them in any case (the Bash tool
refuses paths outside the repo root), which is incidental, not the reason I didn't attempt it — the
`OPEN-FINDINGS` row's instruction not to is sufficient on its own.

## What I did — gating `24GROUND-P45`

**Phase determination (`docs/03-METHOD.md` §2):** C/§4 — gate the next unit. `r260`'s own "Next" section
named this explicitly: `24GROUND-P45` is HIGH for dogfood, routed "Reviewer lane to gate," and is the larger
share (9 of 13) of `24GROUND-P43`'s original over-refusal — `G-FPR`'s acceptance (mechanisms B/C only) must
not read as "P43 fixed" while this sits ungated. `ops/conductor/ADDENDUM.md` §4's "KEEP THE BUILDER FED"
also applies: the builder's one piece of ready work (`D-31`'s binds) is itself blocked on an adjudicator
amendment, so without this round's gate the builder would have nothing queued at all.

**Why a new sibling unit, not a fourth arm on `gates/grounding-frame-precision`.** `G-FPR` is ACCEPTED;
its `CONTRACT.md` §6 already predicted and froze exactly two mutants for mechanisms B and C. Adding a
differently-shaped admit-row for a THIRD, structurally distinct mechanism (segmentation, not sense or
restriction) to an accepted CONTRACT is the "changing a frozen gate without the acceptance itself exposing
the hole" case `docs/03-METHOD.md` §4 forbids outright; `G-FPR/CONTRACT.md` §5 residual 1 said as much when
it named mechanism A out of scope at that unit's own authoring. A sibling, `gates/grounding-premise-
construction` (`G-PCX`), keeps `G-FPR`'s own frozen contract untouched.

**Measured first, before authoring anything** (`CONTRACT.md` §0's declared contamination, same as every
sibling grounding unit's own §0): read `splitSentences`/`isTableRowBoundary` to understand exactly how a
markdown heading or a footnote marker ends up glued onto the following sentence with no flush between them
— `splitSentences` only flushes on `.`/`!`/`?` (or a table-row boundary), so any text between the previous
sentence-ending mark and the next one, across any number of newlines, is ONE segment handed to
`frameGuard`/`adjunctGuard`. This explained, rather than merely described, why `24GROUND-P45`'s nine
casualties take exactly the three shapes its own row names.

**Reused the ingester's own real output, invented no new premise text.** All three admit-rows and the one
control row are copied verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` (rows 4, 0,
13 admit; row 14 the control — the IDENTICAL footnote-glued table-row premise as row 0, but a claim that
reassigns "primarily" to the wrong group, so it must stay refused). This is `24COND-GATELIVE-1`'s own
discipline ("never a hand-built row") applied to a premise chunk rather than a server response — the
premise text here already came from a real `/v1/ask` round-trip against real documents, recorded by a
prior session's live replay, not approximated by this reviewer.

**Verified RED exactly where predicted** (`CGO_ENABLED=1 go test -tags gate -v -run
TestGroundingPremiseConstruction ./gates/grounding-premise-construction/`):

```
G-PCX-lex FAILED on 3/4 row(s):
  head:   got REFUSED, want ADMITTED
  foot:   got REFUSED, want ADMITTED
  headop: got REFUSED, want ADMITTED
(ctl_moved_primarily: correctly REFUSED, not in the failed list)
```

**No real-backend arm, unlike `G-FPR`/`G-BKP`/`G-CWP`.** `splitSentences` runs, and produces the glued
segment, strictly before `frameGuard`/`adjunctGuard` are reached, and both are backend-independent
preconditions checked before either Entailer is ever consulted (the same call-path fact `G-FPR/CONTRACT.md`
§0 measured for mechanisms B/C) — a segmentation defect decided purely by string shape cannot vary by
backend. `CONTRACT.md` §3 states this as a measured fact (read from the call path), not an assumption, and
does not predict a real-backend arm as owed future work the way `G-FPR` predicted its two mutants.

No mutant owed yet — `G-PCX-head`/`-foot`/`-headop` are already red against the real, shipped product;
`CONTRACT.md` §6 names the two that will be owed at acceptance (revert, and over-widen-to-swallow-the-
control), same shape as every sibling unit's §6.

**`OPEN-FINDINGS.md`** — `24GROUND-P45`'s row annotated with the gating note (new unit, rows reused, result,
no mutant owed yet); no `Status` closed to anything but `GATED`.

## Integrity checks, this round

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0
sh scripts/lineage.sh --check                                      # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
just tripwire                                                       # green (run twice this round, once
                                                                     #   before 24INV-P3's fix landed — red
                                                                     #   there, as expected — and once after)
gofmt -l gates/grounding-premise-construction/...                  # clean after one -w pass
```

## Where prior rounds, and this round's concurrent actors, were right

`r260`'s "Next" section correctly named `24GROUND-P45` as this round's reviewer work and correctly declined
to act on `24LIVE-P1`-shaped risk before it existed. The operator's session hand's `24LIVE-P1` finding is
exactly the discipline this file's own §0 sections keep citing ("verify the artefact, never the name that
points at it") turned on `D-31`'s own ruling: `D-31` checked that the install path wasn't under
`ops/*-evidence/` and concluded the rail permitted it, without checking what else is pinned to that same
path. A ruling can be correct about the mechanical rail and wrong about the real-world consequence; this
is the second time this exact shape has shown up this session (first at `24GROUND-P44` itself, where an
accepted gate's own mutant proved a formula no real backend could ever supply).

## My own errors, named

I initially assumed `sh scripts/citations.sh --check` run against the plain working tree was sufficient
evidence for a commit; it is not — the commit-time hook reads the ledger out of the INDEX, and a citation
in a newly-`git add`ed file resolves against whatever is STAGED, not whatever is on disk. Caught by the
hook's own refusal on the first attempt, not by foresight; recorded rather than smoothed over.

## Next

1. **Builder**: `24GROUND-P44`'s remaining `D-31` binds (build the fixed `cmd/scd-entail` to a path OUTSIDE
   `/opt/homebrew/var/sc-entail/`, per `24LIVE-P1`'s own suggested remedy) are blocked until the adjudicator
   amends `D-31`'s install-path bind — not actionable until then. `G-PCX`'s finding (`24GROUND-P45`) is
   open, unblocked, builder-lane work: make `G-PCX-head`/`-foot`/`-headop` admit while `G-PCX-ctl` stays
   refused, without touching `G-FPR`'s or `G-CWP`'s already-accepted/gated arms.
2. **Adjudicator**: amend `D-31`'s install-path bind per `24LIVE-P1`'s own named remedy before any lane
   executes the rebuild-and-install step.
3. **Reviewer, next round**: once a `24GROUND-P45` fix lands, the mutant pass (`CONTRACT.md` §6). Lower in
   `ops/conductor/ADDENDUM.md` §4's pin, still ungated: `24WALR-P3`, the `R3-5` server half, `24ROSTER-P1`,
   `/v1/posture`, `24MBOM-P2` — not this round's work; `24GROUND-P45` was HIGH/actionable and outranked them
   per the ADDENDUM's severity-first rule.
