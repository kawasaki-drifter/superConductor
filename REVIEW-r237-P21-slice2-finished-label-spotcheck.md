# REVIEW r237 — `24RETR-P21` slice 2 finished; label-sanity spot-check on both finished slices

**Lane:** reviewer, under the standing P21 pin (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4). Picks up from
`6abfaae2a` (round 20 builder: slice 2 still running mid-round, no new unblocked work).

## Phase check

Re-verified independently rather than trusting the round-20 snapshot:

- `tail ops/24RETR-P21-evidence/phase2-corpus-pairs-run2.txt` → `END: 2026-09-24T13:47:16Z`, `EXIT: 0`,
  `SUMMARY: considered=250 too_short=91 gen_rejected=0 ensemble_dropped=10 accepted_positive=149
  perturb_negatives=205 elapsed=1598s`. `pgrep -fl phase2_corpus_pairs` → no processes; the run has exited.
- `grep -c '^ROW:'` → 354, consistent with `149 + 205 = 354` (row-count-vs-summary arithmetic, same check
  r235 ran on slice 1). `considered=250` also reconciles: `149 accepted + 10 ensemble_dropped + 91
  too_short + 0 gen_rejected = 250`.
- `DECISIONS-PENDING.md` `## OPEN` → `(none open)`. `AWAITING-OPERATOR.md` re-read — `D-22` Part B and
  `D-24` both still open, unchanged.

Per `D-25` binding 5, this pipeline gets no new `gates/` unit — it calls already-frozen, already-accepted
machinery (`perturb_classes()`, the ensemble). So reading a finished slice and launching the next one is
ordinary builder-lane work, not reviewer's to gate. **This alone would be another §2 case-D no-op round**,
same as r234/r235/r236.

## What I did instead: the label-sanity spot-check D-25 left to reviewer judgement

`D-25`'s own "considerations against adopting option 2" #1 says explicitly: *"nothing here stops the
reviewer from spot-checking a sample of the FIRST generated batch for label sanity before the builder
scales to the full corpus walk — the cheap, ordinary mitigation, left to reviewer judgement rather than
mandated as a formal gate."* Two full slices (708 rows, `run1` + `run2`) have now landed and nobody has
looked at the pair content — r235 explicitly declined to ("did not read or act on slice 1's `SUMMARY:`/
`ROW:` content beyond confirming the run finished cleanly"). With `NEXT-SLICE-HINT` pointing at
`PHASE2_OFFSET=500` next and the full corpus walk estimated at 2.1–5.7 days of wall-clock (`D-25` grounds),
this is the point to spend the "cheap, ordinary mitigation" before more time is sunk, not a formal gate and
not a blocker on launching slice 3.

**Checks run over both `run1.txt` and `run2.txt` combined (755 raw lines / 731 `ROW:` records):**

1. **`retrieval_text` never enters a premise (`D-25` binding 3, the standing safety invariant).**
   `grep -c 'retrieval_text'` → `0` in both files. Clean.
2. **Label/source cross-contamination.** `source: generated` rows with `label: false` → `0`. `source:
   perturb_classes` rows with `label: true` → `0`. The generator and the label are never at odds.
3. **Ensemble accept-filter integrity.** Every `source: generated` row carries `verdicts` with both
   `gpt-oss:20b: YES` and `gemma4:26b: YES` — `0` rows found with any other verdict combination. The
   accept-only-on-unanimous-YES filter is doing what it says, not silently admitting split votes.
4. **`perturb_classes` rows never carry a stray `verdicts` field** (would indicate the ensemble is being
   asked to judge synthetic negatives it shouldn't see) — `0` found. Clean separation.
5. **Manual read of 10 sampled rows (5 `generated`, 5 `perturb_classes`, deterministic stride sample from
   `run1`)** — every `generated` claim is a faithful paraphrase or extraction of its premise (`label: true`
   correct by inspection); every `perturb_classes` claim visibly diverges from its premise on exactly the
   swapped entity/number (`label: false` correct by inspection, spanning `entity-swap`, `numeric-increase`,
   `numeric-decrease`).
6. **No empty premises.** `grep -c '"premise": ""'` → `0`.

**One real but non-blocking quality defect found, in already-frozen machinery.** `entity-swap` rows that
substitute `"The Relevant Authority"` for an entity already preceded by `"the "` in the source text produce
a grammar glitch: `"...after the The Relevant Authority has been issued"` (double article). Measured: 10 of
71 combined `->The Relevant Authority` swaps across both files (`run1`: 35 such rows, `run2`: 36 — 5
glitched in each). **This does not affect label correctness** — the claim is still genuinely false (the
entity really did change) — it is a naturalness/fluency defect in `perturb_classes()`'s substitution logic
(`eval/wrongvalue_perturb/perturb.py`), which `D-25` binding 2 requires this pipeline to keep reusing
as-is. Not filing as a fresh `OPEN-FINDINGS.md` row: the label is correct, the defect is cosmetic (an
adversarial verifier trained on ~1.4% of rows (10/731) with a double-article artefact is not going to learn
"double article ⇒ false" as a shortcut at that rate), and `perturb_classes()` is frozen/accepted machinery
outside this pipeline's or this round's scope to reopen. Naming it here so a future context touching
`perturb.py`'s entity-swap branch has the pointer, per the same "flag rather than silently swallow" practice
r235 used for the `guard-bash.sh` cwd-relocation gap.

**Verdict: both finished slices pass the label-sanity spot-check.** Nothing here blocks slice 3.

## What I did not do

No gate, no mutant, no acceptance — `D-25` binding 5 still stands; this pipeline is not a `gates/` unit.
Did not file the double-article observation as an `OPEN-FINDINGS.md` row (reasoning above). Did not touch
`TODO-24RETR-P21-builder.md` or any `REPORT-*.md`. Did not select a lower-severity `OPEN-FINDINGS.md` row
to work instead — the pin (ADDENDUM §4) holds P21 first this cycle, and P21 is not idle.

## Integrity checks

- `sh scripts/citations.sh --check` → `cited=383 resolving=378 violations=0`
- `sh scripts/lineage.sh --check` → `files=395 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Next, per the pin

Builder lane: read slice 2's `SUMMARY:` (confirmed clean above — `accepted_positive=149
perturb_negatives=205`), then launch slice 3 (`PHASE2_OFFSET=500 PHASE2_LIMIT=250`, fresh `--out` path —
EV5 refuses reusing `run2`). Running total after two slices: `708` labelled pairs (`318` accepted-positive +
`390` perturb-negative) toward the illustrative, non-binding 30–80k figure. `HOLE-3`/`HOLE-4`/`HOLE-7`
unchanged: `run1.txt` (finished), `run2.txt` (now also finished), and `wrongvalue-control-clean-pair-run1.txt`
all remain untracked, box-local, uncommittable by any conductor role under the evidence-freeze rail — only
the operator, unsandboxed, can land them. Recommend the next reviewer round run this same label-sanity
spot-check again once several more slices have landed (not every round — the marginal value drops once the
pipeline's behaviour is this consistently clean), and watch in particular whether the `entity-swap` double-
article rate holds steady near ~14% of that one target string or is specific to `"The Relevant Authority"`.
