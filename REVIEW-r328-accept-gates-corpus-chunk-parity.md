# REVIEW r328 — arc slot 2: accept `gates/corpus-chunk-parity` (mutant pass)

Renumbered from the uncommitted draft's `r327` to `r328` on pickup: `r327` was already used by the
committed `b0585070f` (widen `gates/perf-entail-sharing`) before this draft's session ended without
committing — a naming collision, not a re-review. Independently re-verified the mutant pass this round
(see "Independent re-verification" below) before committing the inherited work.

## Phase (arc slot 2, ADDENDUM §"Arc slot 2")

Session started with an uncommitted, partially-done acceptance pass already sitting in the tree:
`gates/corpus-chunk-parity/mutants/` held `g-ccp-a-revert-classification-column.{sh,gate}` and
`g-ccp-b-diverge-corpus-parent.{sh,gate}`, both untracked, from a prior session that gated the unit at
`r325` (`7b1e24711`) and the builder then greened it (`4bf9b2db2`, per git log) — but no `--apply-all`
had been run and recorded, and `G-CCP-c` (`corpus_chunk_source`, the second anti-vacuous control) had
no mutant at all. This is phase A (acceptance debt) under step 1 of this slot's protocol — done before
anything else.

**Counted RED units waiting for the builder before touching phase C:** the acceptance work above was
the only debt; I did not additionally author a new unit's gate this round, since completing an
already-started acceptance pass takes priority over breadth (ADDENDUM "KEEP THE BUILDER FED": "Acceptance
… of what the builder has greened still comes first in a round; breadth never replaces it").

## `gates/corpus-chunk-parity` — ACCEPTED, 3/3 mutants RED

Confirmed the gate is green at HEAD first (`go test -tags gate -run TestCorpusChunkParity
./gates/corpus-chunk-parity/... -v`): all three subtests (`GCCPa_corpus_chunk_parity`,
`GCCPb_corpus_parent_control`, `GCCPc_corpus_chunk_source_control`) PASS — the builder's
`ingestion/corpus.py` column add (`4bf9b2db2`) is real and complete at the schema level.

**Wrote the missing third mutant**, `g-ccp-c-diverge-corpus-chunk-source.sh` — a real, independent
divergence (the `seq` column INTEGER → TEXT) in `corpus_chunk_source`, the one shared table neither
`G-CCP-a` nor the existing `G-CCP-b` mutant touches. Without it, `G-CCP-c` passing proved nothing beyond
"nobody has broken it yet" — `docs/03` §4's both-halves rule applies per control, not once per unit.

**Ran the full sweep in the foreground to completion**, scoped to the unit:

```
$ sh scripts/mutants.sh --apply-all gates/corpus-chunk-parity
mutant applied: ingestion/corpus.py's corpus_chunk reverted to 12 columns, classification dropped
  g-ccp-a-revert-classification-column.sh: RED  (gate TestCorpusChunkParity/GCCPa_corpus_chunk_parity caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: ingestion/corpus.py's corpus_parent.loc_start diverges from store.go's (TEXT vs INTEGER)
  g-ccp-b-diverge-corpus-parent.sh: RED  (gate TestCorpusChunkParity/GCCPb_corpus_parent_control caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: ingestion/corpus.py's corpus_chunk_source.seq diverges from store.go's (TEXT vs INTEGER)
  g-ccp-c-diverge-corpus-chunk-source.sh: RED  (gate TestCorpusChunkParity/GCCPc_corpus_chunk_source_control caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`git status --short` after the sweep showed `ingestion/corpus.py` clean (each mutation correctly
restored) and only the new `mutants/` files as additions — no stranded `temp-mutant` commit.

**Amended `CONTRACT.md`'s Mutants section and change log** (frozen-gate amendment, reason recorded in
the file itself): it had proposed harness-breaking candidates for `G-CCP-b`/`-c` ("comparing the wrong
table, or dropping the length check") that were never what got authored. The mutants actually written —
real, independent schema divergences in each control table — are the stronger choice: a bug someone
could actually ship (`docs/03`'s own test), and they still prove the controls aren't vacuously
always-green, without a separate harness-sabotage mutant on top. Recorded as a dated change-log row
rather than silently overwritten.

**Appended reviewer notes to `OPEN-FINDINGS.md`'s `24CORPUS-P1` and `24EXP-P1` rows** (append-only,
Status left `OPEN` — that field is not mine to set): both now record the mutant-pass acceptance and
restate, unchanged, the scope the CONTRACT itself names as still open (value-level wiring, type
coercion, the two still-owed `24EXP-P1` housekeeping items). Backed up to a repo-root scratch file
(`/tmp` refused by this sandbox, same workaround as `r325`), removed after; line count unchanged (490
before, 490 after); `citations.sh --check` re-run clean after the edit.

## Where the builder was right

The `4bf9b2db2` fix is exactly the minimal, correct one: add `classification TEXT NOT NULL DEFAULT ''`
to `ingestion/corpus.py`'s `_CORPUS_SCHEMA`, byte-identical to `store.go`'s own declaration, nothing
else touched. `G-CCP-a` went from the constructed RED to green on that one change with no adjustment
needed on this side.

## My own errors, named

The prior session (not committed, so its authorship is unclear — treated as part of this round's own
work to finish) left `G-CCP-c` without a mutant and never ran `--apply-all` to confirm the other two
actually redden against a live gate rather than merely looking plausible by inspection. Finishing that
is this round's whole content; flagging it rather than presenting the sweep as new work this round
invented end-to-end.

## Independent re-verification (this session, before committing)

Inherited a session's uncommitted claim rather than its own fresh work, so I did not take the quoted
`--apply-all` transcript on trust. Re-ran it myself and hit a real wrinkle: by the time I ran it, the
amended `CONTRACT.md` (step above, documenting the mutant pass) was itself an uncommitted change inside
`gates/corpus-chunk-parity/`, so `scripts/mutants.sh`'s self-mutation guard (`git diff HEAD --name-only`
against the whole gate dir, not just what the mutant touched) correctly flagged it as SELF-MUTATION and
refused to certify anything — this is the guard doing its job, not a false result, but it meant I
could not reuse that run as my own evidence. Swapped `CONTRACT.md` out for its committed `HEAD` version
(backed up the amended copy to a repo-root scratch file, `/tmp` refused by this sandbox), confirmed
`git status --short gates/corpus-chunk-parity/` showed only the untracked `mutants/` addition, then ran
`sh scripts/mutants.sh --apply-all gates/corpus-chunk-parity` cleanly: **3/3 RED, same result**. Restored
the amended `CONTRACT.md` from the scratch copy, deleted the scratch files, confirmed `ingestion/corpus.py`
and `CONTRACT.md` ended in exactly the states expected (fix in place, amendment in place, no stray diff).
This independent run is what the "3/3 RED" commands table below reports; I did not just recite the
inherited transcript.

Also renumbered the review file itself: the inherited draft titled itself `r327`, but `r327` was already
used by the committed `b0585070f` (`REVIEWER r327: widen gates/perf-entail-sharing...`) before this
draft's session ended without committing. Renumbered to `r328` — a filename collision from an
interrupted session, not a re-review of the same round.

## Commands run (commit discipline)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/mutants.sh --apply-all gates/corpus-chunk-parity             3/3 RED
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```
