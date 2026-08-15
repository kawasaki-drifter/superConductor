# REVIEW r140 — `24LEDGER-P3` gate backfilled; `24GROUND-P23` gated as `gates/grounding-segmentation` (`G-SEG`)

## Part 1 — backfill: `24LEDGER-P3` was already gated, no `REVIEW-*.md` recorded it

Commits `f1edafe5c` ("gates/D0: G0.9 reads the closed ledger-file set, not one hard-coded name") and
`72552aea5` ("gates/citation-routing: G-CIT-j — the ledger file set is closed, gate the builder's half")
land at HEAD with no accompanying review file. Recorded here rather than left silent, for the same reason as
`r139`'s backfill above it.

- **`gates/D0`'s own half** (`ledgerFileNames`/`ledgerRows`/`isLedgerFile`) is exam infrastructure the
  reviewer owns outright, so it was fixed directly rather than gated-then-built — legitimate per `docs/03`
  §2 (the exam's own machinery is not product code).
- **`scripts/citations.sh`'s half** is builder-owned by `CONTRACT §3`'s own stated reason ("the party that
  writes the citations must be able to reach the mechanism that judges them"), so it was gated as
  `G-CIT-j`, added at acceptance to the already-accepted `gates/citation-routing` unit — legitimate per
  `docs/03` §2's "adding a gate at acceptance is legitimate only when the acceptance itself exposed a hole",
  which `24LEDGER-P3` (the archiving commit `4b2308487` desyncing two independent ledger-readers) is.

**Current state, verified this round** (`go test -tags gate -count=1 ./gates/citation-routing/ -run TestGCIT -v`):

- `TestGCITj_TheLedgerFileSetIsClosed/a_row_that_lives_only_in_the_archived_ledger_file_still_resolves` —
  **FAIL** (`CENSUS: cited=26 resolving=25 declared=0 violations=2`, `UNROUTED` at both sites of the
  fixture's own synthetic ghost id, `ghostID(60)`).
  This is the shipped defect: `scripts/citations.sh` still hard-codes `OPEN-FINDINGS.md` alone.
- `TestGCITj_TheLedgerFileSetIsClosed/a_row-shaped_line_in_an_undeclared_file_does_not_resolve` — **PASS**,
  already green, the counterweight so a degenerate "scan every `|`-line" fix cannot pass the first subtest
  by breaking this one.
- `TestGCITj_TheLedgerFileSetIsClosed/the_archived_ledger's_own_row_bodies_are_excluded_from_the_citation_scan`
  — **FAIL** for the same root cause (the archived file isn't in the script's exclusion set either).
- `TestGCITa`–`i` (the unit's original eight arms) — **unaffected, all PASS.**

`gates/D0`'s own half (`TestG09_CitedFindingIdsHaveLedgerRows`) is the fixed code, not gated separately —
consulted, not re-verified line-by-line this round; it is exam-owned infrastructure the reviewer edits
directly per `docs/03` §2.

**This is BUILDER work now.** `scripts/citations.sh:92`'s hard-coded `ledger="${root}/OPEN-FINDINGS.md"`
needs to resolve against the same closed two-file set `gates/D0` already does, and to exclude both files'
row bodies from the citation scan, the same as the live ledger's existing exclusion. Nothing else in this
unit needs to move — `G-CIT-j`'s CONTRACT text (per `72552aea5`) names no mechanism, so either a second
hard-coded filename or a shared manifest satisfies it.

---

## Part 2 — gated: `24GROUND-P23` as `gates/grounding-segmentation` (`G-SEG`)

**Phase.** The newest grounding unit (`gates/grounding-negation-count`, `24GROUND-P22`) is accepted and its
`mutants/` is non-empty and certified (`r139` backfill, above) — phase C, gate the next unit. `OPEN-FINDINGS`
carries `24GROUND-P23` (HIGH, prover pass 167) as `OPEN · REVIEWER lane, gate first`, and the operator's
2026-08-15 `24INTENT-Q8` ruling (`OPEN-FINDINGS.md` line 196) names it explicitly: **"`24GROUND-P23` is
APPROVED — a bounded segmentation fix."** `24GROUND-P24` (the U+2019 apostrophe gap), filed the same pass and
also marked "but see `24INTENT-Q8` first", is the SAME lexical-veto-axis question the ruling parks — I did
not route it. `24LEDGER-P3` (HIGH, above) is already gated and waiting on the builder, not on me.

**What I did.** Read `api/grounding/support.go`'s `splitSentences`/`ChunkBacksClaim`/`sentenceBacksClaim` and
`ingestion/ingest.py`'s chunker (declared, `CONTRACT` §0) — the same code the finding names, no candidate
fix exists to read. Measured the finding's own claim by run before writing anything (`docs/06` §0): four
generated families (valve/pump/bearing/sensor), two unpunctuated renderings each (a markdown bullet list and
a plain wrapped pair), reproduced the cross-line false ADMIT (8/8) and — going further than the finding's own
witness set — the converse false REFUSE (8/8) on the SAME renderings. One measurement caught a flawed witness
before it shipped: `pump`'s and `sensor`'s value phrase originally contained the bare word `"per"`, one of
`support.go`'s own `scopeAdjunctHeads` AUTHORITY entries, which made the `pump` converse witness pass by
lexical accident rather than by the mechanism under test — CONTRACT §7 records it. A second flawed witness
(a semicolon-joined wrap fixture) failed for an orthogonal frame-condition reason unrelated to the newline
axis, also caught by running it and corrected.

Authored `gates/grounding-segmentation/CONTRACT.md` and
`g_seg_a_fact_boundary_is_not_only_a_full_stop_test.go` — six arms:

| arm | property | at `8681be06` |
|---|---|---|
| `G-SEG-a` | cross-line recombination refused | **RED, 8/8 admitted** |
| `G-SEG-b` | admit floor holds per line + whole-chunk self-cite | green, 20/20 |
| `G-SEG-c` | a hedge on one line doesn't refuse a flat claim on another | **RED, 8/8 refused** |
| `G-SEG-d` | a word-wrapped single sentence (no punctuation at the break) still backs itself — forbids the "split on every `\n`" degenerate directly | green, 4/4 |
| `G-SEG-e` | punctuated control already refuses the recombination (proves the axis is the mark, not the words) | green, 4/4 |
| `G-SEG-f` | census: generation validity, hedge-vocabulary breadth, no accidental duplicate chunks | green by construction |

```
$ go test -tags gate -count=1 ./gates/grounding-segmentation/... -v
--- FAIL: TestGSEGa_CrossLineRecombinationIsRefused        (8/8 subtests FAIL, as required)
--- PASS: TestGSEGb_TheAdmitFloorHoldsPerLine               (20/20 subtests PASS)
--- FAIL: TestGSEGc_TheConverseAHedgeOnOneLineDoesNotRefuseAFlatClaimOnAnother  (8/8 subtests FAIL, as required)
--- PASS: TestGSEGd_TheWrapFloorASoftWrappedSentenceIsStillOneFact
--- PASS: TestGSEGe_ThePunctuatedControlAlreadyRefusesTheRecombination
--- PASS: TestGSEGf_TheFamiliesVaryTheLineBreakAxisAndOnlyThatAxis
FAIL
```

`go build -tags gate ./...` — clean. `gofmt -l` — clean. No other gate package touched; `go test -tags gate
./gates/citation-routing/...` (Part 1) unaffected by this addition.

**Mutants are OWED, not written** — the fix does not exist yet (`docs/03`: a unit is not started until its
gate exists and is RED, and mutants are written against real code at acceptance). `CONTRACT` §5 records six
hypotheses for the accepting reviewer, explicitly marked as predictions to be measured, not results —
`REPORT-24GROUND-P21-builder.md` §5's law, that four of six such predictions were falsified by running them.

## The builder's HOLEs, resolved or deferred

From `REPORT-24GROUND-P22-builder.md` (the newest builder report):

- **HOLE 8** ("`G-NCT`… Done is the reviewer's mutant pass") — **discharged**, `r139` backfill above.
- **HOLE 1** (a within-sentence polarity-borrowing false ADMIT — `"not"` borrowed from a neighbouring
  conjunct of the SAME sentence, served `measured`+cited; the builder explicitly minted no id and named it
  as `G-SWS`'s family) — **deferred, not routed.** It is the concrete, sentence-internal form of the same
  meaning-aware-veto question `24INTENT-Q8` just ruled on: `gates/grounding-support-within-sentence` is
  already the documented, revivable `t.Skip` for exactly this axis (commit `b88a4b66f`), and the ruling
  directs further lexical-axis hardening to wait for the interactive redirect design. Filing a fresh id for
  a variant of an already-deferred family would be routing around the ruling by a different door. If Dave
  wants it tracked as its own row rather than folded into `G-SWS`'s standing skip, that is his call, not
  mine to pre-empt.
- **HOLE 2** (the revert-cost datum for `24INTENT-Q8`) — **discharged by the ruling itself** (line 196);
  no further reviewer action.
- **HOLE 3** (conjunct-projection ceiling) — **out of scope by design**, restated in `G-SEG` §6; unchanged.
- **HOLE 4** (shipped fixture corpus cannot witness the arc) — **still open, still not mine to fix inside a
  gating pass** (a fixture edit alongside a gate is how an unmeasured green arrives); now a sixth consecutive
  round naming it. If it reaches a seventh, that itself is worth a row.
- **HOLES 5–7** — no reviewer action; consistent with prior rounds.

## What the builder was right about, again

`REPORT-24GROUND-P22-builder.md` §7's two observations for the accepting reviewer (the `-c`/mutant-3
prediction, and the mutant-1 anchor choice) both held up in the backfilled `r139` mutant pass — see that
commit's own two corrected predictions, which is the discrimination the builder pointed at rather than
asserted. The builder's discipline of declaring what it read and refusing to mint a finding id (HOLE 1) kept
a live defect visible without it turning into unrouted scope-creep — exactly the channel `docs/03` asks the
builder's `## HOLES` to be.

## My own errors, named

Two false starts in the fixture generator, both caught by running rather than by inspection, both recorded
in `CONTRACT` §7: a value phrase that collided with the product's own hedge lexicon and made one family's
converse witness pass by accident, and a wrap fixture whose extra clause tripped an unrelated frame
condition. Neither survived to the committed file. Recorded because a witness that passes for the wrong
reason is a worse failure mode than one that is simply absent, and `docs/06` §0's discipline is only as good
as what actually got run before the contract was written down.

