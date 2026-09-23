# REVIEW r215 — `24RETR-P21` mechanical verification of the runner-graded spot-check re-run

## Lane and phase

Reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4). Picks up from `378dd8c0a`
(builder: started `sh scripts/eval-run.sh --eval 24retr-p21-spotcheck-regrade --out
ops/24RETR-P21-evidence/spotcheck-regrade-p21-run1.txt`, left running detached, "to be read by a later
pass"). That file now has an `END:` line — this round does the reading, and per this charter's own rule
("Never say a thing is done because it looks done... reports are not evidence"), independently re-derives
rather than trusts it.

No new `gates/` unit is owed this round: `24EVAL-P1` is already accepted and frozen (`REVIEW-r209`,
re-confirmed `r213`), and `eval/registry.json` population is builder-owned per `gates/eval-runner/CONTRACT.md`
§1 (already exercised, `dbd6ecbd8`). This is §2 case D territory in spirit, with evidence to check this
round rather than nothing — the same shape `r206` used for the box-local spot-check.

## What I mechanically verified (not read, re-derived)

1. **`EV6` header, checked at the source, not trusted from the printed file.**
   - `blob=04cc5a4d321ca7b545e189a56a3433b9df65802e` — independently ran `git rev-parse
     HEAD:ops/24RETR-P21-evidence/spotcheck-raw.json` myself → identical hash. The input set the runner
     graded is exactly the committed blob it claims.
   - `DECODE: {"temperature":0,"num_predict":1536,"think":false}` — matches `eval/registry.json`'s
     `24retr-p21-spotcheck-regrade` entry's `decode` object verbatim (same keys, same values, compact form).
   - `LINEAGE: violations=0` — independently re-ran `sh scripts/lineage.sh --check` this session →
     `violations=0`, `files=391 json-bindings=10`. Matches.
   - All required lines present, in the frozen order (`EVAL`/`INPUT-SET`/`MODEL`×2/`LINEAGE`/`DECODE`/
     `START`...`EXIT`/`END`).

2. **EV2 compliance on the input set, checked by git history, not asserted.** `spotcheck-raw.json` was
   committed `2026-09-19T21:21:14+01:00` — four days before this cycle's script (`dbd6ecbd8`,
   `2026-09-23T12:04:18+01:00`) and the grading run itself (`START: 2026-09-23T11:04:21Z` =
   `12:04:21+01:00`). The property `D-18`/`24CONF-P21` cared about — the test DATA is not fabricated and
   graded in the same pass — holds cleanly here; the data predates this entire re-derivation effort. (The
   script and registry entry were committed only 3 seconds before the run started, same builder round —
   noted, not a defect: `D-20`'s corrected EV2 language already says EV2 proves a prior commit exists, not
   session independence, and the object under D-18's actual concern is the input set, not the harness script
   that reads it.)

3. **The printed arithmetic, reproduced by hand, not copied.** Per-model lines give gpt-oss:20b 50/50
   positive recall and gemma4:26b 48/50. Given `and_class` requires ALL models to agree: gpt-oss:20b saying
   YES on every positive makes `pos_wrong=0` structurally impossible to avoid (a "NO" ensemble verdict needs
   both models to say NO), so gemma4:26b's 2 non-YES positives fall through as `DROP`, not `wrong` — matches
   the printed `dropped 2/50`. `48 (pos_correct) + 50 (neg_correct) = 98/100` matches `raw combined... 98.0%`;
   `n_labeled = 48+0+50+0 = 98` matches `precision-where-labeled: 98/98 (100.00%)`. Self-consistent.

4. **Comparison against the already-accepted number.** r206's independently-re-derived box-local result was
   97/100 raw, 100% precision-where-labeled, 0% false-accept. This runner-graded run: 98/100 raw (one item's
   run-to-run flip — not surprising for an LLM judge even at `temperature=0`), same 100% precision-where-
   labeled, same 0% false-accept. Materially the same result, now produced through the sanctioned runner
   with `EV2`/`EV6` satisfied instead of a box-local script.

## What this does and does not change

**Does not change `D-18`'s disposition.** This run re-grades the SAME 50-pair spot-check (Item 1) that r206
already established does not, on its own, satisfy Finding 2's leg (a) — the purpose-built 120-control
wrong-value instrument is still what leg (a) requires, and it is still blocked on `HOLE-1`
(`corpus-p19-copy.db` rebuild). What this round adds is procedural, not evidentiary: Item 1's result is now
formally runner-graded (satisfies `EV2`, auditable header) rather than resting on a box-local script — the
`TODO-24RETR-P21-builder.md` item this closes out. `HOLE-1` remains the next concrete blocking action, and it
is builder-lane (per `D-18`), not something this round touches.

## A limitation surfaced, not filed as a D-item

`eval/spotcheck_regrade_p21.py` persists only the aggregate counts printed above into the evidence file — no
raw per-call verdict (which model said what, per pair) is written anywhere. r206's mechanical verification of
the box-local run was possible precisely because raw JSONL existed to recompute from independently; here,
re-deriving these exact numbers a second time would require re-running the live model calls (100 tasks × 2
models, ~10 minutes against local ollama), not recomputing from an artifact. I did not re-run the live calls
this round — the header/blob/lineage checks plus the arithmetic reproduction above are the mechanical
verification available without duplicating ~10 minutes of ollama compute for a result that isn't in question.
Flagging this as a builder consideration for future `G-EV` scripts (persist raw per-item verdicts alongside
the aggregate), not as a defect in the frozen `gates/eval-runner` unit — the CONTRACT captures the header
shape, not the registered script's own output shape, and doesn't obligate this.

## Housekeeping

- Appended a dated note to the `24RETR-P21` row in `OPEN-FINDINGS.md` (append-only, same shape r201/r202/r206
  used) recording this round's re-verified numbers and the residual limitation. `wc -l`: 353 → 353 (row grew,
  no lines added).
- `sh scripts/citations.sh --check` → `violations=0`.
- `sh scripts/lineage.sh --check` → `violations=0` (391 files, 10 json-bindings, evidence-zone bindings=2).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.

## What I did not do

No gate, no mutant — no frozen-and-green unit to accept, no next unit queued under the pin. Did not touch
`HOLE-1` (a live ~78-minute pipeline re-run is not a unilateral reviewer act, and it's builder-lane per
`D-18`). Did not re-run the live ollama calls (see limitation note above — the result isn't in question, only
its future re-derivability). Did not touch the L5.7 shell (pin suspended, not lifted) or any other OPEN
finding — the P21 pin still overrides ordinary severity-first selection this cycle. Did not commit
`ops/24RETR-P21-evidence/spotcheck-regrade-p21-run1.txt` (`HOLE-3` — the evidence-freeze rail blocks landing
any new file under an active unit's `ops/*-evidence/`, confirmed again by this round changing nothing about
that file's tracked status).

## Next, per the pin

Builder: `HOLE-1` (`corpus-p19-copy.db` rebuild via a P19 `goldrun-v2` re-run) is the next concrete blocking
action for Phase 1 to close on leg (a) — ordinary builder-lane work per `D-18`, not reserved, pending the
operator's sandbox-disable go/no-go this session's predecessor asked for (unanswered in
`AWAITING-OPERATOR.md` as of this round). Once that lands, the 120-control instrument re-run on the clean
pair is what actually closes Phase 1's teacher-validation off-ramp; Phase 2 (distillation) does not start
before then.
