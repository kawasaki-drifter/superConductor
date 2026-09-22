# REPORT — `24SCAN-P1` (HIGH, builder lane) — measurement, no new code

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Round 6.*

## Work selection

`ops/conductor/DECISIONS-PENDING.md` OPEN section was empty at session start. Scanned
`OPEN-FINDINGS.md` for actionable builder-lane rows. `24SCAN-P3`'s own gate-verified fix
(`services/knowledge/dense.go`/`store.go`, prior round) remains committed nowhere — the commit is
mechanically blocked by `guard-bash.sh`'s commit-time rail, because `gates/scan-destination/g_cellc_effect_test.go`
has sat staged-but-uncommitted since round 5 (reviewer lane, `REVIEW-r191`). Confirmed this round: the
tree is byte-identical to what `REPORT-24SCAN-P3-builder.md` left it in, and both remedies that report
named as ruled out remain ruled out this round too — `git reset -q HEAD -- <path>` (the guard's own
printed remedy) required approval that was not granted; committing the `gates/` file myself is forbidden
regardless (`docs/00` §6, `guard-paths.sh`). Not re-litigating this further — the diagnosis is already
complete and correct in the prior report; re-running the same blocked command a third round is the
thrashing the ADDENDUM says to stop doing, not progress.

With that item unchangeable this round, picked the next HIGH, builder-lane row: `24SCAN-P1` ("the broader
`services/knowledge` SQL-layer enumeration... not yet individually enumerated by this row").

## What I found

`24SCAN-P1`'s own text assumes the SQL-layer scan-destination enumeration is manual work nobody has done.
**That premise is stale.** `gates/scan-destination`'s `G-CELL-a` (static census) and `G-CELL-b` (live
measured census, Amendment 1) already perform exactly this enumeration, mechanically, over **the whole
`services/knowledge` package** — not just the corpus tables `24SCAN-P1` names. Ran both fresh, against
the tree with `24SCAN-P3`'s uncommitted fix applied:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGCELLa ./gates/scan-destination/...
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGCELLb ./gates/scan-destination/...
```

`G-CELL-a`: 112 destinations found across every non-test `.go` file in the package (`corpus_index.go`,
`corpus_inventory.go`, `corpus_schema.go`, `dense.go`, `doc_identity_source.go`,
`lowercase_census_source.go`, `record_chain.go`, `record_repair.go`, `seal_corpus.go`, `seal_image.go`,
`store.go`), 71 on the corpus read path — **PASS**, every corpus-path destination measured `SAFE` this run.

`G-CELL-b`: the same 112 destinations joined to their SELECT-list expression, 93 identified as STORED
CELLS (the other 19 are SQLite-computed — `COUNT(*)`, `PRAGMA`, literals — and reported, not judged, per
the CONTRACT's own §5 rule). **PASS — zero destinations off the measured-safe side.** This perimeter is
package-wide by construction (Amendment 1, §8.1: widened specifically because a corpus-only predicate
missed the record path in `24SPILL-P8`'s own history), so it already covers every `.Scan(...)` call site
`grep -rn '\.Scan(' services/knowledge` finds, including the ones outside `24SCAN-P1`'s named corpus
tables (`record_chain.go`, `record_repair.go`, `seal_image.go`).

**Conclusion:** `24SCAN-P1` asks for work that already exists and runs every time `go test -tags gate
./gates/scan-destination/...` runs. There is no additional manual SQL-layer enumeration to write — writing
one now would duplicate a census the reviewer already built and gate-verified. The only reason the census
isn't clean at HEAD (committed) today is `24SCAN-P3`'s fix sitting uncommitted for the reason above —
**not** a coverage gap `24SCAN-P1` still needs filled.

**This is a recommendation, not a closure** — `24SCAN-P1`'s Status column is reviewer-lane per the
2026-07-28 delegation (`OPEN-FINDINGS.md`'s own rules section, corrected by `DECISIONS-LOG.md` D-16).
Recommend the reviewer close or re-scope `24SCAN-P1` to "covered by `G-CELL-a`/`G-CELL-b`, contingent on
`24SCAN-P3` landing" once that commit clears.

## Other stale-ledger rows found while scanning (not touched — `OPEN-FINDINGS.md` is reviewer-lane)

A second pass (a teammate session ran an independent `OPEN-FINDINGS.md` audit in parallel and reported
candidates back; every one it surfaced beyond `24CONF-P6` was cross-checked against the actual tree, not
taken on the teammate's word) found FOUR rows total still reading `**OPEN · BUILDER**` near the end of
their cell whose underlying work is already done on disk — the same shape `REVIEW-r191` already flagged
for `H-L57-2` and `DECISIONS-LOG.md` D-16 already ruled how to handle:

- **`24TRIP-P25`** (HIGH, prover pass 171, `aa5f08aa4`, 2026-08-16): named two `just tripwire` regressions.
  Verified both fixed: `docs/design/export-nli-onnx.py` no longer exists (`ls` confirms; it lives at
  `ingestion/export_nli_onnx.py` today) and `a03Ledger` records "DISCHARGED 2026-08-22:
  `services/entail/Activate` acquired its production caller and is REMOVED" at
  `gates/antipattern/g_a03_ledger_test.go:52`. `just tripwire` is GREEN this session.
- **`24REC-P4`** (HIGH): its cell's own later text already says "The finding described the state before
  this writer existed; it was built and wired in a prior session. Verified... Census 0, G0.9 green."
- **`24REDACT-P4`** (MED/HIGH under misconfiguration): named a guard-verdict parser (`parseGuardVerdict`)
  that carried the host's verbatim reply text into `Categories`, leaking blocked content around the block
  via the operator SSE and the append-only record. **Verified fully fixed and gated**:
  `services/guard/content_ollama.go:168+` now has `policyCategories`, a closed product-defined vocabulary,
  with a doc comment citing this exact finding ID and `gates/category-vocabulary`'s `CONTRACT.md`. Ran the
  gate fresh: `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/category-vocabulary/...` →
  `G-CAT-a`/`G-CAT-b`/`G-CAT-c` all **PASS**. Its Status cell (line 138) still reads only
  "OPEN · BUILDER (gate first: REVIEWER)" with no later update appended, unlike sibling rows in the same
  family (`24SPILL-P4`/`P8`) that got "CLOSED" text — this one's closure just never got written back.
- **`24LINEAGE-P3`** (LOW-MED): named `scripts/lineage.sh`'s SHORT-tier DENY regex missing sibling tags
  from three already-excluded families (MiniMax, Ling/Ring, StepFun), and `DECISIONS-LOG.md` D-8
  (2026-09-19, delegated) already ruled the fix scope. **Verified already implemented**:
  `scripts/lineage.sh:56-89` has the grammar-anchored SHORT-tier check for exactly these three families,
  citing `24LINEAGE-P3` by name in its own comment (`grep -n -i 'minimax\|ling-flash\|ring-flash\|step-3\|
  step1x' scripts/lineage.sh` confirms). `lineage.sh --check` is clean this session (see above).

Not filing D-items for any of these four — closing a stale Status cell to match work already verifiable on
disk is squarely the 2026-07-28 delegation `DECISIONS-LOG.md` D-16 already interpreted (reviewer executes
directly on an already-ruled/already-true fact), not a fresh discretion call. **Worth flagging as its own
pattern, not just four coincidences**: this is the fourth-plus instance this session/lineage of a Status
cell not being updated on landing (`H-L57-2`, now these four) — the reviewer may want a standing sweep
("does every `OPEN-FINDINGS.md` row whose named fix has a corresponding accepted `gates/` directory still
say OPEN?") rather than catching these one at a time as builder rounds happen to stumble on them.

## `24CONF-P6` — filed as `D-17`, not decided

`24CONF-P6` (LOW) offers builder a "(delete) or D-item (keep)" choice on seven `a03Ledger` rows
(`gates/antipattern/g_a03_ledger_test.go:141-183`). Both options require writing under `gates/`, which
builder may never do regardless of what a Status cell offers (`docs/00` §6, `guard-paths.sh`'s mechanical
rail) — so filing is the only lawful move, not a stall. Filed `ops/conductor/DECISIONS-PENDING.md` `D-17`
with the three options, argued, recommendation (delete — the ledger's own #11/#12 purpose is defeated by
recording a misattributed carve-out) and grounds. Proposer is builder; adjudicator decides.

## Verified this round

```
sh scripts/citations.sh --check                                       → violations=0 (cited=363 resolving=358)
sh scripts/lineage.sh --check                                         → violations=0 (files=388)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/scan-destination/... → all 4 PASS (G-CELL-a/b/c/c2)
just tripwire                                                          → GREEN (confirms 24TRIP-P25 stale)
```

## What I did NOT do

No `gates/**` write. No `OPEN-FINDINGS.md` edit (reviewer-lane). Did not re-attempt the `24SCAN-P3` commit
unblock a third time — same two ruled-out remedies, nothing changed since the prior report. Did not write
a second SQL-layer enumeration gate/test — `G-CELL-a`/`G-CELL-b` already are one, and building a parallel
one would be the "second place for tests to live" antipattern (`docs/03`).

## HOLES

- `24SCAN-P3`'s commit is still blocked, unchanged from the prior round's report — needs a reviewer-lane
  `git commit` on the currently-staged `gates/scan-destination/g_cellc_effect_test.go` (or its proper
  unstage) to clear the path for every subsequent commit, builder or otherwise. This has now spanned three
  round-boundaries (round 5 reviewer, round 5 builder, round 6 reviewer, round 6 builder) without landing.
  Flagging the SPAN itself as worth the reviewer's attention, not just the mechanism.
- `24SCAN-P1` recommend-close is not itself a closure — reviewer's call, contingent on `24SCAN-P3` landing.
- `24TRIP-P25`, `24REC-P4` stale-Status-cell closures — reviewer's call, per D-16's precedent.
- `D-17` (`24CONF-P6` disposition) — awaiting adjudicator ruling.

## Files touched

This report, `ops/conductor/DECISIONS-PENDING.md` (D-17 appended). No `gates/**`, no `docs/00-04`, no
`OPEN-FINDINGS.md`.
