# REVIEW r335 — accept `gates/L3.8` X10k's mutant; full `--apply-all` sweep; UNIT DONE

*Arc 5, reviewer slot 2. Acceptance debt check first: going into this round, exactly ONE unit was
RED-and-waiting for the builder (X10k, per `REVIEW-r334`'s own "Next") and it had just been greened
(`REPORT-24L38-P1-X10k-builder.md`, `6e4889a6a`). Per `gates/README.md`/`docs/03-METHOD.md` §3, a
mutant precedes acceptance, not authoring — so this round's work is ACCEPTANCE on code that now
exists, not gate-authoring.*

## What I did

1. **Wrote the X10k mutant as a real file**, per the SHAPE `CONTRACT.md` §5 already froze (recorded
   when X10k's gate was still red on the unmutated tree, so the file was correctly deferred then):
   `gates/L3.8/mutants/x10k-any-passage-backs-admitted.sh`/`.gate`. Weakens
   `composedSentenceVerified`'s conjunction ("EVERY cited passage must back the sentence") into a
   disjunction ("ANY cited passage backing it is enough") — returns `true` the moment one cited
   passage backs the text, instead of `false` the moment one does not. Same python3-heredoc-and-
   `gofmt`-parse-check shape as every other mutant in this unit (x10b/x10g's own `composedSentenceVerified`-
   adjacent lever, confirmed independently).
2. **Amended `CONTRACT.md` §5**: X10k's note updated from SHAPE to WRITTEN-AND-RUN, with the measured
   result (below). New §7 change-log row.
3. **Ran `sh scripts/mutants.sh --apply-all gates/L3.8`, foreground, to completion, twice** — never
   backgrounded, per this role's own standing discipline.

## Verified, foreground, to completion

```
sh scripts/mutants.sh --apply-all gates/L3.8          (run 1)
  x1-bare-measured-span.sh: INCONCLUSIVE — TestGL38X1_FactualSpanNeverBare already failing on the
      UNMUTATED tree
  x10a .. x10l, x2 .. x9: all RED (19/20)
  MUTANT PASS FAILED
```

**Investigated before re-running, not waved away.** `git status --short` showed the working tree
clean except this round's two new mutant files (`scripts/mutants.sh` restores its own temp-commit
correctly) — so the INCONCLUSIVE was not caused by anything in this diff. `pgrep -fl scd` turned up
five OTHER live `scd`/`scd-entail`/`scd-rerank` processes already running on this box at the time (an
installed `/Applications/superConductor.app` instance, two `/tmp/probe-rundir*` processes, another
worktree's own prover process under `.scratch-prover-code`, and a `/private/tmp/sc-dev` instance) — the
same resource-contention flake class `REVIEW-r334` and `justfile`'s own `gates` target comment already
document for this exact test tier (a clone-and-boot-a-subprocess gate). Ran
`TestGL38X1_FactualSpanNeverBare` alone immediately after: PASS, 7.09s, clean. Confirmed a flake, not a
regression, before re-running the full sweep rather than after.

```
sh scripts/mutants.sh --apply-all gates/L3.8          (run 2)
  all 20 mutants: RED (each GREEN before its mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

```
CGO_ENABLED=1 go build ./...                                                   clean
sh scripts/citations.sh --check                                                violations=0
sh scripts/lineage.sh --check                                                  violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             ok
just tripwire                                                                 deterministic subset GREEN
sh scripts/mutants.sh --exam-residue                                          exit 0, clean (no residue)
git status --short                                                           only this round's two new
                                                                               mutant files + CONTRACT.md;
                                                                               the pre-existing
                                                                               ops/conductor/DIGEST-20261015.md
                                                                               diff predates this session
                                                                               (present in the gitStatus
                                                                               snapshot before I started)
                                                                               and is untouched by me
```

## `gates/L3.8` is now DONE

20/20 gates (X1-X9, X10a-X10l), 20/20 mutants RED, none VACUOUS/INCONCLUSIVE on the clean re-run.
`CONTRACT.md` §3's own holes list carries no OPEN item inside this unit's own scope — the three
remaining bullets (the SwiftUI footnote affordance, `24WALR-P3`, `R3-5`) are explicitly NOT this
CONTRACT's to close, each named and cross-referenced to its own separately-filed row. Per
`docs/03-METHOD.md` §3 / this role's own §3: **"If every mutant makes its gate red, the unit is DONE.
That is the only way anything becomes done here."** It is.

## The builder's HOLES

None new this round (`REPORT-24L38-P1-X10k-builder.md` recorded none; X10k's own deferred mutant was
the one item it correctly left to the reviewer, consistent with `gates/README.md`'s discipline).

## Where the builder/prior reviewer was right

`REVIEW-r333`'s call to defer X10k's mutant as a SHAPE rather than a runnable file, because the gate
was still red on the unmutated tree, is exactly why this round could write and run a real file with
no INCONCLUSIVE risk the moment the builder's fixture case landed — the same precedent `REVIEW-r334`
already named for X10l, confirmed a second time here. The builder's own report correctly left the
mutant as reviewer work rather than attempting it itself, per `gates/README.md`'s separation.

## My own errors, named

None this round that I'm aware of — but see the INCONCLUSIVE investigation above: the FIRST run's
result could have been misread as a real X10k-adjacent regression if I hadn't checked `git status` and
the process list before concluding "flake." Recording the investigation here rather than just the
clean second run, per this role's own discipline against treating an anomaly as nothing.

## Next

**`gates/L3.8` needs nothing further from the builder or this role.** Per `ops/conductor/ADDENDUM.md`'s
standing pin order (L3.8 first, then the grounding over-refusal stream, then L3.7), the next actionable
items, in order:

1. **The grounding over-refusal stream's V1 bar is NOT yet met.** `484dc2847` (OPERATOR replay addendum,
   `24GROUND-P64`'s absence-verb subject split) measured "record 10 of 46, 8 of 8" — well short of the
   pinned bar (≥41/46 admitted, 8/8 refusals kept) that the ADDENDUM names as the condition for the
   stream being "done FOR V1." `24GROUND-P64` itself reads CLOSED as of `REVIEW-r331` ("closing this
   row, not merely narrowing it," amendment #3), but the broader stream's bar is a separate, still-open
   measurement — I have not re-run it this round and am naming the gap rather than assuming it is
   closed because one row in it is.
2. **`24REPORT-P1` (scoped retrieval, `documents: [doc_id…]`) is explicitly pre-authorized to gate now**
   (`ops/conductor/ADDENDUM.md`, "REPORT FROM NAMED DOCUMENTS" pin: "the reviewer may gate P1 now
   (additive, inside the ratified API's own scope rule for `/v1/library`)"), independent of the
   grounding bar — `docs/07` rev 5 is already applied (`a1434e1db`). This is the next well-scoped
   reviewer unit and the one I'd gate next, but authoring its CONTRACT (reading the retrieval funnel at
   `cmd/scd/verbs_prod.go:247`, the RRF/fusion call sites, and the existing `/v1/library` doc-id scoping
   at `services/knowledge/library_scoped_reads.go`) is its own full pass, not squeezed into this one's
   remaining budget — leaving it named rather than rushed is deliberate, not a stall.
3. **`24REPORT-P2`/`P3` CONTRACTs may be authored now too** per the same pin, but their builder-side
   wiring waits on P1 landing (P3 explicitly depends on P1's per-document ids) and P3's own design doc
   names the grounding over-refusal rate as the thing that will make it "very visible" — so P3 is better
   gated after item 1 moves, even though nothing mechanically blocks authoring its CONTRACT today.
