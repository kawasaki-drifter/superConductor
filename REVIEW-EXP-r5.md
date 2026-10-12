# REVIEW-EXP-r5 — `surface/export` tree, round 5: `gates/L3.6` partial mutant pass; the renderer hole is RESOLVED as "unit not done"

*Tree: `surface/export`. Reads `REPORT-EXP-b3.md` and `REVIEW-EXP-r3.md`/`r4.md` first — this round opens
with `REPORT-EXP-b3.md`'s "what's next" item 1: `sh scripts/mutants.sh --apply-all gates/L3.6`, the last
owed acceptance step for this tree's queue.*

## Orientation

Since r4, the builder committed `services/export/` and `core/auth.Export` (`ebb6bf169`) and confirmed
`gates/L3.6` green against committed `HEAD` (`REPORT-EXP-b3.md`). `gates/L3.6/mutants/` was still empty —
phase A of this role's protocol (§2): acceptance, not gating. Re-verified before acting:

```
git status --short                                                  # only ops/conductor/DIGEST-20261012.md, pre-existing
CGO_ENABLED=1 go build ./...                                         # clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.6/...           # ok
```

## 1. The acceptance-reading decision r3/r4 both carried forward as a hole — resolved this round

`REPORT-EXP-b2.md`'s hole, repeated unresolved through r3 and r4: **"Whether `services/export` is 'done'
with zero concrete `RenderFunc` ever written."** r3's text leaned toward "no" being required ("this unit's
design never asked the builder to write" one) but explicitly flagged the question as unresolved and
deferred it to "next round" rather than deciding it. This round decides it.

**Read `services/export/export.go` in full (safe now — gates are frozen and green, step 3 of this role's
protocol).** `RenderFunc` is a type; `Shell` takes one as an injected constructor argument; nothing in the
file, nor anywhere else in the tree (`grep -rn` for a concrete function matching the `RenderFunc` shape,
outside `gates/` and outside `_test.go`), provides one. The PDF/A writer `docs/02` names does not exist.

**Decision (mine — this is squarely acceptance-reading, not a reserved-set or operator question):** the
unit is **NOT DONE**. Grounds:

- `docs/02-DELIVERABLES.md` L3.6's own text is concrete, not aspirational: "Emits per export: **PDF/A,
  appliance-rendered** (banner + per-line portion marks from L2.7, per-line grounding class + the honest
  N·cited·UNKNOWN header, footnoted citations with chunk ids, a provenance block), a signed JSON sidecar…"
  A `Shell` that sequences an *externally supplied* render function, with no such function written
  anywhere in the codebase, has not built the thing the deliverable names — it has built the scaffolding
  around where that thing would plug in.
- The tree's own addendum (`ops/conductor/ADDENDUM.md` §4, the L3.6-specific paragraph) presupposes a real
  renderer gets built THIS tree: "No new dependency, no external converter, no new font… PDF/A needs an
  embedded font: use the faces already committed under `superConductor/Fonts/`… and record their licence in
  the report." That instruction is meaningless if no renderer is ever written.
- `gates/L3.6/g36e3469_renderfunc_contract_test.go`'s own header, written at r2-authoring time, already
  named this exact moment: "At ACCEPTANCE, once the builder's real renderer exists… this file is AMENDED to
  ALSO call `l36RenderFuncContractViolations` against it." That sentence is a prediction that a renderer
  WOULD exist by acceptance. It does not. The file's own design anticipated exactly the gap I'm naming, not
  a reason to wave it through.
- Distinguish this from what the CONTRACT correctly DOES waive: `POST /v1/export`'s wiring (prepared-diff
  channel, out of this tree) and the renderer's *byte layout* (fonts, page geometry — builder's free choice,
  CONTRACT §3). Neither of those is "whether a renderer exists at all." Only the second was ever actually
  settled; the first was never decided, just not noticed as a decision until now.

This is NOT a new gate, not a loosened one, not a tightened one — the gates are unchanged. It is a reading
of whether the EXISTING, frozen gates' green state constitutes "done" for the unit as a whole, which is
exactly this role's §2 Phase-A judgment call.

## 2. What IS accepted this round — the real mutant pass, against committed `services/export/export.go`

Four of E1–E9's properties have real, committed, green code behind them regardless of the renderer gap:
E1 (confirm boundary — `Shell.authorize`/`Export`), E2 (`NewLocalDestination`), E5 (cross-gate domain
separation — also in `authorize`), E7 (`RecordFunc` plumbing — also in `Export`). Wrote and ran real
mutants against each:

| mutant | what it patches | gate | result |
|---|---|---|---|
| `g-l36-e1-confirm-bypassed` | `authorize`: drops the `!c.Held` check | `TestG36E1_ExportRefusesWithoutHoldOrGrant` | RED (green before) |
| `g-l36-e1-envelope-mismatch-ignored` | `authorize`: drops the `Grant.Payload != e.ID` binding check | `TestG36E1_GrantBoundToADifferentEnvelopeRefused` | RED (green before) |
| `g-l36-e5-gatecheck-skipped` | `authorize`: drops the `Grant.Gate != auth.Export` check | `TestG36E5_CrossGateGrantRefused` | RED (green before) |
| `g-l36-e2-network-scheme-disabled` | `NewLocalDestination`: the URL-scheme branch returns success instead of refusing | `TestG36E2_RefusesNetworkShapedDestinations` | RED (green before) |
| `g-l36-e7-record-failure-swallowed` | `Export`: swallows `record()`'s error instead of propagating it | `TestG36E7_ARecordFailureIsNotReportedAsSuccess` | RED (green before) |

```
sh scripts/mutants.sh --apply-all gates/L3.6
# MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Product file confirmed byte-identical after the pass: `git diff --stat services/export/` empty.

**One of my own mistakes, named.** The first draft of `g-l36-e2-network-scheme-disabled.sh` only disabled
the scheme-check CONDITION (set it to an impossible equality), leaving the branch intact but unreachable.
`--apply-all` reported it VACUOUS — measured, not assumed: every URL-shaped fixture in
`TestG36E2_RefusesNetworkShapedDestinations` also fails the function's later `!filepath.IsAbs(path)` check
on POSIX, because a `"scheme://…"` string never starts with `/` and so is never absolute either — that
check backstopped the exact thing I'd removed, so observable behaviour didn't change and the gate correctly
stayed green. This is precisely the risk this role's own protocol names ("you are subject to the same
rule… expect to be wrong, say so") — caught by reading the runner's own verdict rather than trusting my
authoring. Fixed by making the mutated branch RETURN EARLY WITH SUCCESS (bypassing every later check)
instead of merely disabling its condition; re-ran, RED. Committed the broken draft's fix as its own commit
(`54dc031c3`) rather than silently rewriting history, per this role's "say so" discipline.

**E3/E4/E6/E9 — correctly still NOT mutated against product code.** `CONTRACT.md` §5's two named mutants
(`g-l36-e4-max-to-min`, `g-l36-e3-unknown-dropped`) stay demonstrated only against
`g36e3469_renderfunc_contract_test.go`'s own reference `RenderFunc` (proven sound at r2-authoring time,
per §1's finding there is no product renderer to point them at instead). Writing a ".sh" mutant against a
function that doesn't exist is not possible, and pretending the reference-renderer demonstration already
covers it would be exactly the "the reviewer's own gate was wrong and went green anyway" failure mode this
role exists to avoid in itself.

## 3. `gates/L2.7` — re-confirmed untouched, still ACCEPTED (no new work; verified, not assumed)

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...    # ok
```

Not re-opened; `REVIEW-EXP-r3.md`'s acceptance stands.

## 4. Recorded the decision where the eventual merge will read it

- `gates/L3.6/CONTRACT.md` §8 — this round's entry: what's accepted, what isn't, and why, so a future
  context reading the CONTRACT alone (without this file) gets the same answer.
- `ops/conductor/EXPORT-TREE.md`, "Known gaps for the merge" — a new entry, same shape as r4's `24EXP-P1`
  entry, so the operator's "coming home" merge does not read `gates/L3.6` green as "export produces a real
  artifact."

## Verification run this round

```
CGO_ENABLED=1 go build ./...                                           # clean
sh scripts/citations.sh --check                                        # CENSUS: cited=421 resolving=416 declared=0 violations=0
sh scripts/lineage.sh --check                                          # files=416 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      # ok
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...          # PASS, all subtests, against committed HEAD
sh scripts/mutants.sh --apply-all gates/L3.6                           # MUTANT PASS (5/5), see §2
git diff --stat services/export/                                       # empty — product untouched
just tripwire                                                          # deterministic subset GREEN, foreground, to completion
sh scripts/mutants.sh --exam-residue                                   # clean, no output
```

## What's next (not this round)

1. **Builder**: write a concrete, in-bundle, deterministic `RenderFunc` for `services/export` — no
   subprocess, no new `go.mod` dependency, embedding a face from `superConductor/Fonts/` (addendum §4),
   satisfying CONTRACT.md §4's E3 (every line's class + every `UNKNOWN` survives into both PDF and
   sidecar), E4 (banner rendered verbatim), E6 (`SidecarHash` genuinely `sha256(Sidecar)`), E9
   (deterministic, no hidden varying input). Record the font's licence in the report (addendum's own
   instruction).
2. **Reviewer, once that exists**: amend `gates/L3.6/g36e3469_renderfunc_contract_test.go` to ALSO run
   `l36RenderFuncContractViolations` against the real renderer (the amendment the file's own header
   already predicted), then write `g-l36-e4-max-to-min` and `g-l36-e3-unknown-dropped` for real and run the
   full `--apply-all` pass again. Only then is `gates/L3.6` — and this tree's whole queue — DONE.
3. Both of this tree's prior holes this round did not touch: `24EXP-P1` (ingestion schema gap, main-tree/
   `24CORPUS-P1` work) and `gates/L3.8` (out of scope, main tree).

## Holes

- **Carried forward, unresolved by design (not this tree's to fix):** `24EXP-P1` (ingestion schema gap,
  main-tree `24CORPUS-P1`); `gates/L3.8` failing (main tree's `24L38-P2`/`P3`/`D-29`); no prepared diff yet
  for `POST /v1/export`'s `docs/07` row (nothing in `gates/L3.6` requires it before the renderer exists
  either).
- **Resolved this round:** "whether `services/export` is done with zero concrete `RenderFunc`" — NO, see
  §1. Not a new hole; the long-carried one, closed with a decision and a reason.
- **`H-L36-home`, `H-L36-live-mount`, `H-L36-pdfa-conformance`, `H-L36-operator-id-derivation`** — unchanged,
  still open, none block the builder's next renderer work.
- **New this round:** none beyond the renderer gap already covered above.
