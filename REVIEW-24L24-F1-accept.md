# REVIEW — 24L24-F1 acceptance: g24f mutant-certified, L2.4 4/4 RED live

**HEAD** `968158a` (builder's REPORT over fix `3f9f314`). **Phase A — ACCEPTANCE.** The reviewer authored
`g24f` gate-first RED-at-HEAD (`b197135`), the builder greened it by making dedup accumulate provenance
(`3f9f314`), and the mutants dir carried a g24f `OWED AT ACCEPTANCE` note but no g24f mutant. This pass
discharges that: reads the implementation (legitimate now — the gate is frozen and green, so it cannot learn
from the code), writes the mutant, and runs it.

## What I did

- **Read** `ingestion/ingest.py` (the fix) and `gates/L2.4/g24f_*_test.go` — permitted at acceptance only.
- **Added mutant** `gates/L2.4/mutants/g24f-drop-provenance-accumulation.{sh,gate}`. It reverts the exact
  24L24-F1 fix: deletes the provenance-accumulation block (`i = by_hash[h]` … `replace(...)`) and restores the
  bare `continue`, so a byte-identical twin's chunk is discarded **whole** and its source vanishes — the
  measured HIGH defect, reproduced. `.gate` → `TestG24f_EveryContributingSourceRecoverable`.
- **Ran the full L2.4 live pass** (`--apply-live`, LIVE gates need the resident embedder — present on the box):

```
  g24b-drop-tag-at-write.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-neuter-screener.sh: RED  (gate TestG24b_InjectionTagTravels caught it, -tags 'gate livegate')
  g24b-saturate-screener.sh: RED  (gate TestG24b_CleanTextNotFlagged caught it, -tags 'gate livegate')
  g24f-drop-provenance-accumulation.sh: RED  (gate TestG24f_EveryContributingSourceRecoverable caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

- **Verified the mutant deletes the guarded property and nothing adjacent** (`-v`, mutation applied manually):
  it reds on line 134, **half 2 (RECOVERY)** — `source document "twin-b.txt" … NOT recoverable` — having
  *passed through* half 1 (dedup still collapses the twins to one chunk), and `TestG24f_ProvenanceStaysAccurate`
  (half 3, accuracy) stayed **PASS**. So the red proves the recovery half specifically has teeth, not that
  something adjacent broke. Baseline g24f is green at HEAD (0.7s). Tree reverted clean after the pass.

**L2.4 is DONE** — every recorded mutant reds its gate (g24b ×3 already certified `4490e0a`; g24f now ×1).

## Builder's HOLES (from `REPORT-24L24-F1.md` / commit `3f9f314`)

- **`doc_id` stays the first contributor** (memory + the fix's design): recovery is via the `provenance` TEXT
  field (` | `-delimited), not `doc_id`. **Deferred, correctly.** g24f asserts recoverability by substring over
  `Chunk.Provenance` — exactly the audit's `provenance LIKE '%name%'` measure — and is deliberately blind to
  whether the fix uses a delimited string or a join. `doc_id` granularity is the `24L24-F2` (HELD · OPERATOR)
  question about what provenance must carry; not this row's concern, and not to be foreclosed by a cheapest
  green.
- **No schema change** (frozen `provenance TEXT`): correct — a join table would drag in L2.5's Go store. The
  gate never prescribed the schema (the 23-F1 / G1.3d token-not-effect lesson), so this is a free choice the
  gate honours.

## The builder was right

The builder flagged `Reviewer owes the g24f-* mutant at acceptance` in its own commit body and left the gate
untouched (it is under `gates/`). Both correct: it did not write the mutant (reviewer work) and did not weaken
the gate. The `many-to-many chunk↔provenance` framing it chose is the same one the gate's header names as
acceptable — the fix matched the contract's intent without the gate having shaped it, which is the RED-at-HEAD
property working as designed.

## My own errors

None surfaced this pass — but note the standing hazard I did **not** fall into: g24f is the *one* legitimate
post-build gate here (RED-at-HEAD, tracked as an OPEN·REVIEWER row). L2.4's invariants (a-as-full)/(c)/(d)/(e)
remain **forgone**, not deferred — authoring them now by reading the built `ingest.py` would be the
shaped-to-code disease this loop has declined repeatedly (`fe51d87`, and the `24L24-P1` acceptance). I did not.
<!-- Corrected 2026-07-29: this read `23L24-P1`, which is not a row in OPEN-FINDINGS.md. Found by G0.9 on
     its first run (OPEN-FINDINGS 24LEDGER-P1). The same typo stands in
     REPORT-frontier-dry-post-L2.4-reverify.md:23, which is the builder's file and not mine to edit. -->



## Frontier after this pass

- **24L24-F1** (OPEN · REVIEWER) — reviewer lane **discharged**: gate authored, greened by builder, now
  mutant-certified. Dave sets `Status`; I do not edit `OPEN-FINDINGS.md`.
- No other OPEN·REVIEWER row. Remaining OPEN rows are BUILDER lane (`23STORE-F3`, `23STORE-F5`, `24L24-P1`,
  `24SEC-1`) or OPERATOR lane (`23META-M1`); `24L24-F2` is HELD. None are reviewer work.
- Every `docs/02` unit already carries a `gates/` dir (D0, L0–L5, SPINE, STORE, …); the prompt §4 "Next:
  SPINE → L3 → L0 → L5 → L4" pointer is **stale** — those units are already gated. No ungated frontier unit to
  author gate-first. Reviewer frontier is DRY.
