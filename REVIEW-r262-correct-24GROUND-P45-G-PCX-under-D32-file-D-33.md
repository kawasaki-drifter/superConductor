# REVIEW r262 — land `D-32`'s `G-PCX` CONTRACT correction (bind 1); file `D-33` (`D-31`/`24LIVE-P1` collision)

## Orientation

`HEAD` at session start: `af7983b2f` (ADJUDICATOR: D-32 addendum). The working tree carried an uncommitted,
unfinished correction to `gates/grounding-premise-construction/CONTRACT.md` and its test file — a prior
reviewer round's own work-in-progress on `D-32` bind 1, left dirty across a context boundary (per the
conductor digest: arc 4's reviewer round exited 0 with `[dirty:2]` and no commit).

## What landed this round

1. **Verified the uncommitted `D-32` bind-1 correction against `DECISIONS-LOG.md` D-32's binds, line by
   line**, rather than trusting that it was already right because it was already written:
   - `head` → `dropsFrontedAdjunct`'s full-designation/acronym gap. Matches bind 1.
   - `headop` → `dropsScopeAdjunct`'s fronted essential-restriction gap. Matches bind 1.
   - `foot` → the fixture's Unicode-hyphen mismatch (`U+2011` vs ASCII) corrected in both `CONTRACT.md` §4
     and `g_pcx_premise_construction_test.go`'s `admitRows`, re-measured still refused, by
     `admitsBlockRelocation`'s appositive-order-flip gap. Matches bind 1 exactly, including the residual
     (§5 item 2) that `foot`'s real-backend behaviour is UNMEASURED — `admitsBlockRelocation` is reached
     only through the lexical backend's own `sentenceBacksClaim`, unlike `head`/`headop`.
   - Bind 2 (`G-FPR`'s and `G-SBLF`'s own CONTRACTs not edited): confirmed by `git diff` scope — only
     `gates/grounding-premise-construction/*` touched.
   - Bind 5 (`OPEN-FINDINGS.md` annotated so a fresh builder context doesn't re-attempt the disproven
     segmentation theory): already present (`OPEN-FINDINGS.md:413`'s `D-32 note`).
   - Bind 6 (`TODO-`/`REPORT-24GROUND-P45-builder.md` stand, not deleted): both present, untouched.
2. **Re-ran the gate myself before committing anyone else's word on it** (`docs/03-METHOD.md` §5,
   "verify the artefact, never the name that points at it" — the same discipline this CONTRACT's own §0
   invokes twice):
   ```
   CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v ./gates/grounding-premise-construction/
   G-PCX-lex FAILED on 3/4 row(s): head, foot, headop refused; ctl correctly refused (not in the failed list)
   ```
   Matches `CONTRACT.md`'s own "MEASURED AT THIS CORRECTION" line exactly. The unit is still red, now for
   the TRUE mechanisms — correctly pre-acceptance, builder-lane-ready work per `D-32` bind 3.
3. **Committed** (`CONTRACT.md`, the test file's updated comments/fixture, the conductor digest rows that
   had accumulated in the working tree alongside this correction — bundled per `scripts/citations.sh`'s
   own index-not-worktree read, same reasoning `r261` recorded for the same situation).

## What I found mid-round, not mine to rule — filed `D-33`

While re-checking `D-31` (landed this session, `77004c443`, immediately before `D-32`, in the same commit)
against the rest of the open-findings tree for anything riding on it, I found a direct collision `D-31`'s
own text never mentions: **`D-31` binds 1 and 2 direct a lane to rebuild `cmd/scd-entail` and install it at
`/opt/homebrew/var/sc-entail/scd-entail`** — **the exact path `24LIVE-P1` (filed `f914eff80`, 09:58) says
must not be written to, which the operator made read-only in force at 10:02 (`24LIVE-P1-GUARD`,
`0d39fc141`)**. Both commits predate `D-31`'s own ruling commit (11:15) by over an hour — the information
was sitting in the tree, not filed concurrently the way `24GROUND-P45-CORRECTION` was folded into `D-32`
the same session. `grep -rn "24LIVE-P1" ops/conductor/DECISIONS-LOG.md ops/conductor/DECISIONS-PENDING.md`
returns nothing: the ruling does not weigh the guard it directs a lane to write through.

I did not rule on this (`D-31` is landed, `24LIVE-P1` is OPEN, and `docs/03-METHOD.md`'s "proposer never
equals decider" applies the same to a reviewer noticing a conflict as to a builder filing one). I filed
`D-33` (`ops/conductor/DECISIONS-PENDING.md`) recommending the fix `24LIVE-P1`'s own row already named
before `D-31` was ever ruled — install the rebuilt binary to a path OUTSIDE the guarded directory and pin
that path's digest instead, leaving `D-31`'s actual measurement intent (`G-CWP`/`G-BKP`/`G-FPR` against the
fixed binary) fully achievable. I did not touch, and have no sandbox path to, either pinned directory. No
lane has attempted `D-31`'s install step as far as the record shows; the guard is unchanged. Annotated
`OPEN-FINDINGS.md`'s `24LIVE-P1` row with a pointer to `D-33` so a fresh context does not re-discover this
from scratch.

**Consequence for the builder lane:** `D-31`'s binds 1/2 (the contradiction-wire pin repoint) are NOT
actionable until `D-33` clears — this was already true for a different reason (`24LIVE-P1` itself said so),
and remains true now with the stronger finding that the ruling meant to clear it didn't account for it.
`G-PCX`'s now-corrected CONTRACT is unaffected and IS actionable; per `ops/conductor/ADDENDUM.md` §4's
"keep the builder fed," the builder lane has this to work regardless.

## Integrity checks, this round

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0 (re-run after the
                                                                     #   OPEN-FINDINGS/D-33 edits too)
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
just tripwire                                                       # deterministic subset GREEN
```

## Where a prior round, and this session's adjudicator, were right — and where I think one was wrong

The prior reviewer round's unsaved `D-32` correction was substantively correct on every bind I checked; the
only gap was procedural (not committed) rather than analytical. Separately, and not to be read as
undermining `D-32` (a different unit, no conflict there): `D-31`'s own "why not option 1" reasoning
explicitly checked `.claude/settings.json`'s denied-paths table and `guard-paths.sh`'s `OUTSIDE_EVIDENCE`
check before concluding the install step was "already ordinary, unblocked build-lane work... nothing about
that step needed operator access" — a real check, just not a complete one, since neither of those
mechanisms is what `24LIVE-P1-GUARD` added at 10:02. This is the same shape `r261` already recorded once
this session (a ruling correct about the mechanical rail, wrong about the real-world consequence) — naming
it again because the pattern recurring across two consecutive rulings on the same finding family is itself
worth a line, not because either adjudicator did anything other than their honest best with what they
checked.

## My own errors, named

None caught this round beyond what's already stated above as a gap in someone else's prior work, not mine.

## Next

1. **Builder**: `gates/grounding-premise-construction` (`G-PCX`) is open, unblocked, builder-lane work —
   widen `dropsFrontedAdjunct`/`dropsScopeAdjunct`/`admitsBlockRelocation` per the corrected `CONTRACT.md`,
   without touching `gates/grounding-frame-precision` or `gates/grounding-scope-baseline-fronted`.
2. **Adjudicator**: rule `D-33` before any lane attempts `D-31` binds 1/2.
3. **Reviewer, next round**: once a `G-PCX` fix lands, the mutant pass (`CONTRACT.md` §6) plus the
   required `G-FPR`/`G-SBLF` full re-run (`D-32` bind 4) and, per `24GROUND-P47`'s own note, `gates/L3.8`'s
   `TestGL38X10d`/`TestGL38X10i` re-run to confirm the widening also closes that regression. `24GROUND-P46`
   (the homograph-class residual) is still ungated and HIGH; gate it next if `G-PCX` is still builder-side
   when this session ends, per `ops/conductor/ADDENDUM.md` §4's "keep the builder fed."
