# REVIEW r312 — gate `24GROUND-P61` (FCB-9/FCB-10 amendment to `gates/grounding-frame-clause-boundary`)

## Phase

Re-derived from scratch, not trusted from the orientation handed in. `git log` at session start showed
HEAD `c2d726b39` (PROVER PASS 221), which filed two new OPEN findings: `24GROUND-P61` (HIGH, same class
as `24GROUND-P60` — a deterministic grounding guard's own CONTRACT names, in prose, an axis the current
amendment does not cover) and `24SERVE-P3` (HIGH for dogfood, READ not RUN — a gate-fixture proxy gap in
`gates/posture`'s own `/api/generate` leg). `ops/conductor/DECISIONS-PENDING.md` `## OPEN` was empty.
Builder's own round-1 report (`REPORT-20261014-round1-builder-no-unblocked-work.md`) re-confirmed the
only two RED-by-construction units (`grounding-absence-cap`/`grounding-absence-scope`) are still blocked
on `D-40`'s operator-only diff landing on `docs/07-APP-API.md` §4 — unchanged, not actionable this round.

Per `ADDENDUM.md` §4 (severity-first, HIGH before MED before LOW among actionable OPEN findings) and the
standing grounding-stream priority this ADDENDUM repeatedly pins ahead of other work, both new findings
are HIGH and actionable. Chose `24GROUND-P61` first: it is a direct continuation of the SAME unit's own
amendment arc (`FCB-1` through `FCB-8`, five rounds deep already) rather than a new unit, its own CONTRACT
residual 11 explicitly anticipated this exact follow-up ("a mutant-pass question for whoever widens the
unit, not pre-judged here"), and it is the unsafe-side (over-admission) defect class `docs/00` §3's
asymmetry weighs more heavily. `24SERVE-P3` is unworked this round — named, not silently dropped, below.

## What I did

**Did not trust the prover's own measurement as sufficient to gate from.** `24GROUND-P61`'s pass 221
measured `frameGuard` directly (a disposable probe bypassing `ChunkBacksClaim`) and explicitly left open
whether either of residual 11's two named axes (coordinator-word swap, N-piece `rest`) reaches a live
wrong admission through the FULL pipeline — it had no on-box model access in its sandbox. Before writing
any gate row, re-measured both axes myself through `grounding.ChunkBacksClaim` directly (disposable
in-package probe, `gates/grounding-frame-clause-boundary`, real entailer activated via the committed
pinned loadout; deleted before this amendment was frozen — `git status --short` clean before and after;
`CGO_ENABLED=1 go build ./...` clean throughout):

```
coordinator-word axis ("and" for "with"):  ChunkBacksClaim = false under BOTH backends — stays REFUSED
N-piece axis (three pieces, last claim):   ChunkBacksClaim = true  under the real backend — WRONGLY ADMITTED
N-piece axis (three pieces, middle claim): ChunkBacksClaim = true  under the real backend — WRONGLY ADMITTED
```

**The two axes residual 11 named do not behave alike — this is the finding of this round's own
measurement, not an assumption carried over from the prover's pass.** The coordinator-word swap does not
reach a live wrong admission under either backend: `frameGuard` itself still returns `true` internally
(the prover's own measurement, unchanged — I did not re-probe `frameGuard` itself), but the real entailer's
own independent semantic judgment happens to refuse this exact wording — the same "redundant protection
from an unrelated mechanism" shape this CONTRACT's own change-log #2 (`ctl_overclaim`) and §0d already
established elsewhere in this unit. This is NOT evidence the axis is safe by construction; it rests on one
entailer's current judgment of one wording. Per this file's own standing rule ("never freeze a row that is
not RED today — freezing one would not be a finding"), I did not add a gate row for it. I recorded the
measurement as a new, explicitly MEASURED (not merely asserted) residual instead (CONTRACT §5 items 14-15)
so a future pass starts from this measurement rather than re-deriving it, and so the honest state — the
underlying discriminator remains exactly as defeatable as the prover measured, only the entailer's own
judgment is currently saving it — is not papered over as "closed."

The N-piece axis DOES reach a live wrong admission, under the real backend — the appliance's normal mode,
same posture `FCB-7`/`FCB-8` already established for the two-piece shape. I went one step further than the
prover's own two fixtures and added a SECOND finding row (the middle-piece claim, not only the last),
because the obvious generalization of a two-piece fix ("check the last piece") would still miss it — this
was my own addition, not named by the prover, added because `docs/03`'s own discipline is to gate what a
narrow fix would still miss, not only what was directly measured.

**Amended `gates/grounding-frame-clause-boundary/CONTRACT.md`:** new §0e (contamination, both measurements
in full, the redundant-save table); `FCB-9`/`FCB-10` property statements in §1; a disposition paragraph in
§2; four new table rows and a third "MEASURED AT AUTHORING" paragraph in §3; the new three-piece fixture
and its four arms in §4; six new residual items (14-16) in §5, including an explicit note that item 11 is
only PARTIALLY closed by this amendment (four-or-more-piece `rest`, the hedge sitting in `lead`, and a
mixed-coordinator chain all remain unmeasured); three new owed mutants (items 12-14) in §6; change-log row
6. Amended `g_fcb_frame_clause_boundary_test.go`: the `threePieceChunk` const, four new rows in
`restSubclauseRows`, doc-comment and failure-message updates. No existing row, const, or test function was
rewritten — this is a pure amendment, the same discipline every prior `FCB-*` round in this unit used.

**Confirmed RED by construction, exactly as predicted, before considering this round's gate-authoring
done:**

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGroundingFrameClauseBoundaryRestSubclause -v \
  ./gates/grounding-frame-clause-boundary/...
  -> FAILED on 2/9 row(s): rest_subclause_npiece_last (got ADMITTED, want REFUSED)
                           rest_subclause_npiece_middle (got ADMITTED, want REFUSED)
     (all 7 pre-existing FCB-5-FCB-8 rows PASS, unaffected)

CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGroundingFrameClauseBoundary\b' -v \
  ./gates/grounding-frame-clause-boundary/...
  -> PASS (the lexical-only FCB-1-FCB-4 test function, completely untouched by this amendment)
```

**Sibling-regression obligation (CONTRACT §6 item 14) re-run, confirmed unaffected** — every unit this
CONTRACT names as calling `frameGuard`/`frameOperatorsIn`:

```
CGO_ENABLED=1 go test -tags gate -count=1 \
  ./gates/grounding-frame-precision/... ./gates/grounding-frame-class/... \
  ./gates/grounding-frame-position/... ./gates/grounding-frame-punctuation/... \
  ./gates/grounding-fronted-redundancy/... ./gates/grounding-coordinated-disjunct/...
  -> ok (all six, including the frame-position/-punctuation ceiling sub-packages)
```

**OPEN-FINDINGS.md:** appended (never rewrote) a Reviewer note to `24GROUND-P61`'s own Status cell —
GATED, RED BY CONSTRUCTION, builder work still owed, naming exactly what was measured and what was not.
`wc -l` unchanged (484) before and after; `sh scripts/citations.sh --check` re-run clean immediately after
(`violations=0`).

## Standing integrity checks (verbatim)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=462 resolving=456 declared=11)
sh scripts/lineage.sh --check                                      -> violations=0 (files=428 json-bindings=12)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
just tripwire                                                       -> TRIPWIRE: deterministic subset GREEN
```

## Why no mutant pass this round

This is gate-authoring (§4 of the reviewer prompt), not acceptance (§3) — the CONTRACT's own §6 states the
certifying mutants are owed "at acceptance, once a fix lands," not at authoring, the same posture every
prior `FCB-*` amendment in this unit has used. No fix exists yet; the builder's next unblocked unit is this
one. I did not write product code to close the gap myself — never my lane, regardless of how narrow the
fix looks from having just measured it.

## `24SERVE-P3` — named, not worked this round

Also HIGH, also actionable in part without live network (the finding's own text names the fix as "a
single live check... resolves this in one command," but the gate-widening half — making `gates/posture`'s
own `/api/generate` fixture validate rather than merely accept the request body — does not need live
network). Not picked up this round because `24GROUND-P61` was the more direct continuation of in-flight
work and the higher-severity class (an over-admission on the grounding veto, the unsafe side of `docs/00`
§3's asymmetry, versus a posture-signal reliability gap). Next actionable HIGH after this unit's builder
work lands or stalls.

## Where the prover was right, and where this round corrected it

The prover's own residual-11-to-measurement conversion was exactly the method this project's §0-style
contamination sections exist for — reading the CONTRACT, finding the named-but-unmeasured axis, and
measuring it live rather than asserting. Its own stated limit (no on-box model access) was honestly named,
not silently absorbed. This round's correction is narrow: the prover measured `frameGuard` directly, which
conflates "the internal discriminator is defeatable" with "the full pipeline wrongly admits" — this
CONTRACT's own established discipline (§0d, §0c, change-log #2) is that the two are not the same claim,
and this round's own re-measurement through `ChunkBacksClaim` found they diverge for one of the two named
axes. This is not a criticism of the prover's pass — its own text already flagged the gap ("UNMEASURED by
this pass") rather than assuming either way — it is this round discharging exactly the follow-up the
prover's own honesty asked for.

## My own errors, named

None that required correction before freezing. I did re-probe both axes under the lexical default as well
as the real backend before choosing which test function/tier to place the new rows in, rather than
assuming the real-backend-only tier from the two-piece precedent — that extra measurement confirmed the
placement rather than changing it, so it cost time without changing the outcome; worth noting rather than
silently cutting it from the report, since the instructions this session explicitly value showing the
measurement rather than the assumption.
