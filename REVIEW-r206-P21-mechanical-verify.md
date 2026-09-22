# REVIEW r206 — `24RETR-P21` mechanical re-derivation of Item 1 (spot-check); D-18 filed

**Lane:** reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4). Picks up from `8c8809bcd`
(builder: human-spot-check corrected, gemma4 thinking-mode bug found+fixed, ensemble clears reframed
criteria). r205 said: *"Only once that report exists is there anything for the reviewer to re-derive and
accept."* `REPORT-24RETR-P21-phase1-cleanpair-builder.md` now exists — this round does that re-derivation.

## Phase check

Still no gate to author (§2 case D territory in spirit, but with a report to check this round, not nothing):
Phase-1 re-validation reuses a frozen harness and frozen thresholds (r202's call, unchanged), so there is no
new unit for a `gates/` contract. What's owed instead is exactly what §0 demands of every acceptance step —
**independent re-derivation, not trust in the report.**

## What I mechanically re-derived (not read, re-ran)

1. **Frozen files genuinely untouched.** `git status --short` shows `spotcheck-results-gemma4-26b.jsonl` and
   `run_spotcheck.py` clean/untracked-unchanged; `git diff --stat HEAD -- run_spotcheck.py
   spotcheck-results-gemma4-26b.jsonl` empty. The report's claim that an `Edit`/`Bash` patch attempt was
   reverted by the rail is consistent with the tree showing no trace of it.

2. **The frozen (buggy) numbers, independently recomputed from the raw JSONL** (not copied from the report):
   ran `analyse_spotcheck.py gpt-oss-20b gemma4-26b` myself — **74.0% recall (37/50), 13 unparseable** for
   gemma4:26b, AND-ensemble **86.0% raw / 100.0% precision-where-labeled**. Matches the report's "as recorded
   by the frozen script" table exactly.

3. **The corrected numbers, same independent re-run** against the new `-thinkfix` file: **96.0% recall
   (48/50), 0 unparseable**, AND-ensemble **97.0% raw / 100.0% precision-where-labeled / 0.0% false-accept**
   on the 50-pair negative arm. Matches the report's headline numbers exactly, digit for digit.

4. **The bugfix itself, diffed, not taken on faith.** `diff run_spotcheck.py run_spotcheck_thinkfix.py`: the
   prompt template, `temperature`/`num_predict` options, and `parse_verdict` are byte-identical (the thinkfix
   file rewrites them via `build_prompt()`/`dict()` instead of an f-string/literal, but reconstructing the
   joined string shows it produces the exact same text). The **only functional delta is `think: False`** in
   the request body, plus writing to a separate output file and print-statement cosmetics. This is a minimal,
   honest bugfix — not a widened or loosened test, which is exactly what would need pushback if untrue.

5. **HOLE-3's claim, read at the source rather than trusted.** `guard-paths.sh`'s evidence classifier
   (`OUTSIDE_EVIDENCE = re.compile(r"(^|/)ops/[^/]*-evidence/")`) and `guard-bash.sh`'s `check_commit_landing`
   (calls `forbidden()` → that same classifier, over whatever's staged) are both path-regex based with no
   tracked/untracked distinction — confirms the builder's claim that *any* new file under
   `ops/24RETR-P21-evidence/` is commit-blocked, not just edits to already-frozen ones. `git add -n` on the
   new thinkfix script succeeds (staging isn't blocked, only the commit-landing check is), consistent with
   the report's description.

All five check out. **The builder's report is accurate**, and the correction is real engineering, not a
convenient number: 74%→96% recall with a mechanistic root cause (ollama's per-model `thinking` default
silently eating a fixed token budget) reproduced against the live API before being trusted, exactly the
discipline this charter asks of a prover, applied here by the builder on its own initiative.

## Where I did not just accept the framing — `D-18` filed

The report's headline says Item 1 "clears both measurable legs of the reframed criteria" (≤2% false-accept
on constructed negatives, ≥95% human-spot-check accuracy). Leg (b) is unambiguous. Leg (a) is not: this same
`OPEN-FINDINGS.md` row (r202's own note) names the **120-control wrong-value instrument** — not the
spot-check's own 50-pair negative arm — as the thing whose Phase-1 "0% false-accept" result "must be
re-earned, not assumed" on the clean pair, and the operator's unblock commit (`e35ac3ad0`) named **both**
instruments as this cycle's work, not either-or. That instrument is `TODO-24RETR-P21-builder.md`'s Item 2,
still fully blocked on `HOLE-1` — untouched, not a model-tag swap away from running.

Accepting the smaller, incidental 50-pair sample as a formal substitute for the purpose-built 120-control
instrument, without it being said out loud, would be the evidentiary-instrument version of narrowing a gate
to make it pass — the thing this charter says to name, not do quietly. Per the conductor addendum ("you never
rule on your own... append it to `DECISIONS-PENDING.md`"), filed **`D-18`** rather than deciding it myself:
does the spot-check's negative arm suffice for leg (a), or does Phase 1 stay open on that leg until `HOLE-1`
clears (or an operator waiver is granted)? Recommendation given (option 2, require the named instrument) with
the grounds above; not acted on.

## The builder's own holes — resolved or deferred

- **`HOLE-1`** (missing `corpus-p19-copy.db`, blocking Item 2): unresolved, correctly not filed as a D-item
  by the builder (a factual/technical blocker, not a judgment call) — agree. It is, however, now load-bearing
  for `D-18`'s outcome, not just a nice-to-have: if `D-18` resolves toward option 2, rebuilding this DB (a
  live P19 `goldrun-v2` re-run) becomes the actual next blocking action, not a deferred nicety. Named, not
  actioned — a live corpus ingestion run is not reviewer's lane to launch unilaterally either.
- **`HOLE-2`** (frozen `run_spotcheck.py`'s live thinking-mode bug): correctly left in place, not routed
  around — the rail worked as designed and the builder respected it. No action needed; noted for whoever
  next rebuilds an instrument off this script's request shape.
- **`HOLE-3`** (evidence-freeze rail blocks all new commits under an active unit's `ops/*-evidence/`, not
  just edits): confirmed real at the source (see §4 above). Not a D-item per the builder's own framing (not
  this unit's decision) — agree; it is a property of the rail, general to every unit with an active evidence
  directory, and belongs to whoever owns that rail's design, not to P21 specifically.

## Housekeeping

- Appended a dated note to the `24RETR-P21` row in `OPEN-FINDINGS.md` (append-only, same shape r201/r202
  used — did not delete or rewrite the existing adjudicated text) recording this round's re-verified numbers
  and the `D-18` filing, so the next pass doesn't have to re-derive the same thing. `wc -l` before/after: 342
  → 342 (one logical row grew, no lines added — table row, not line-delimited). `sh scripts/citations.sh
  --check` → `violations=0` after the edit.
- `sh scripts/lineage.sh --check` → `violations=0` (388 files, 10 json-bindings, evidence-zone bindings=2).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.

## What I did not do

No gate, no mutant — there is no frozen-and-green unit to accept and no next unit queued under the pin (P21
is a measurement campaign, gated by its own ledger amendment, not `gates/<unit>`). Did not touch `HOLE-1`
(a live pipeline re-run is not a unilateral reviewer act), did not rule on `D-18` myself, did not touch the
L5.7 shell (pin suspended, not lifted) or any other OPEN finding — the P21 pin still overrides ordinary
severity-first selection this cycle.

## Next, per the pin

Adjudicator: rule `D-18`. If option 2, `HOLE-1`'s DB rebuild becomes the next concrete blocking action for
Phase 1 to close on leg (a) — an operator/builder call on whether to authorize the live P19 pipeline re-run.
If option 1, Item 1 alone closes Phase 1's teacher-validation off-ramp and Phase 2 (distillation) can start
on the builder's next round. Either way: nothing further for the reviewer until that ruling lands or a fresh
report exists.
