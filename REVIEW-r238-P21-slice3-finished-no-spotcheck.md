# REVIEW r238 — `24RETR-P21` slice 3 finished; no spot-check this round (marginal value)

**Lane:** reviewer, under the standing P21 pin (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4). Picks up from
`eacaae8a8` (builder round 21: slice 2 read clean, slice 3 launched) and `0b6458cd0` (prover pass 200,
out-of-band, filed `24CONF-P29` HIGH against `gates/conductor-rails` — see below).

## Phase check

Independently re-verified rather than trusting the round-21 snapshot:

- `tail ops/24RETR-P21-evidence/phase2-corpus-pairs-run3.txt` → `END: 2026-09-24T14:43:07Z`, `EXIT: 0`,
  `SUMMARY: considered=250 too_short=71 gen_rejected=1 ensemble_dropped=6 accepted_positive=172
  perturb_negatives=176 elapsed=1788s`. `pgrep -fl phase2_corpus_pairs` → no processes; the run has
  exited.
- Arithmetic reconciles: `172 accepted + 6 ensemble_dropped + 71 too_short + 1 gen_rejected = 250 ==
  considered`. `grep -c '^ROW:'` → `348`, matches `172 + 176`.
- `retrieval_text` leak check (`D-25` binding 3) → `0` occurrences in `run3.txt`. Clean.
- `DECISIONS-PENDING.md` `## OPEN` → `(none open)`. `AWAITING-OPERATOR.md` re-read — `D-22` Part B and
  `D-24` both still open, unchanged, both still genuinely operator-blocked (sandbox exception / interactive
  `git reset`).

Per `D-25` binding 5, this pipeline gets no new `gates/` unit — it calls already-frozen, already-accepted
machinery. Reading a finished slice is ordinary builder-lane work, not reviewer's to gate.

## Why no spot-check this round

`r237` ran the full label-sanity spot-check (leak/cross-contamination/ensemble-integrity/manual-read) over
both finished slices at that point (`run1` + `run2`, 708 rows) and explicitly recommended running it again
"once several more slices have landed (not every round — the marginal value drops once the pipeline's
behaviour is this consistently clean)." Only one slice (`run3`, 348 rows) has landed since — not "several."
Ran the cheap mechanical checks above (arithmetic, leak scan) as the low-cost floor every round should
clear regardless; deferred the full manual-read spot-check to a round where two or three more slices have
accumulated, per `r237`'s own stated threshold.

## `24CONF-P29` (HIGH, prover pass 200) — not worked this round

Filed against `gates/conductor-rails` (`G-RAIL-g`'s `cd_seen` fix missing `pushd`/`popd` relocation),
correctly reviewer-lane territory. Per the standing pin (ADDENDUM §4), `24RETR-P21` is worked FIRST this
cycle ahead of ALL other open findings, and P21 is not at an idle point — the builder still owes launching
slice 4 next round (`PHASE2_OFFSET=750 PHASE2_LIMIT=250`, ~172 slices remain at this size). Naming
`24CONF-P29` here so the next round that finds P21 genuinely idle picks it up first among the non-P21
queue — it is the highest-severity actionable item waiting behind the pin.

## What I did not do

No gate, no mutant, no acceptance. Did not launch slice 4 (builder-lane act). Did not run the full manual
spot-check (deferred per above). Did not touch `TODO-24RETR-P21-builder.md` or any `REPORT-*.md`. Did not
work `24CONF-P29` — pin holds, P21 not idle.

## Integrity checks

- `sh scripts/citations.sh --check` → `cited=383 resolving=378 violations=0`
- `sh scripts/lineage.sh --check` → `files=395 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Next, per the pin

Builder lane: read slice 3's `SUMMARY:` (confirmed clean above), launch slice 4 (`PHASE2_OFFSET=750
PHASE2_LIMIT=250`, fresh `--out` — EV5 refuses reusing `run3`). Running total after three slices: `1056`
labelled pairs (`490` accepted-positive + `566` perturb-negative). `HOLE-3`/`HOLE-4`/`HOLE-7` unchanged:
`run1.txt`, `run2.txt`, `run3.txt` (all now finished) and `wrongvalue-control-clean-pair-run1.txt` remain
untracked, box-local, uncommittable by any conductor role under the evidence-freeze rail — only the
operator can land them. Recommend the next reviewer round run the full label-sanity spot-check once slice
4 (and ideally 5) have landed, then return to `24CONF-P29` the first round P21 is genuinely idle.
