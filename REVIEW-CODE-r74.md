# REVIEW-CODE-r74 (surface/code) — acceptance mutants for `G-CODEaw`/`G-CODEax`

**Tree:** `surface/code`. **Phase:** reviewer, round 74. **Starting point:** `af997de15` (BUILDER
b71: `data: null` refused identically to an absent key). `Q-CODE-EVAL` run-3's own process had already
finished by this round's start (the three untracked `DIGEST-*.md` files and `.tmp-review-backup/` were
already present and untouched before I started; `ops/CODE-EVAL-evidence/run-3.txt` likewise pre-existed
and was left alone) — touched none of `eval/`, `scripts/eval-run.sh`, `scripts/provision-loadout.sh`,
Ollama, or `ops/CODE-EVAL-evidence/` regardless.

## 1. Orientation

`REVIEW-CODE-r73.md` §6 and `REPORT-CODE-b71.md` §5 both name the same backlog: `G-CODEaw` and
`G-CODEax` have been green since round 33/r67 (and r73 widened `G-CODEax` with a sixth subtest) with
**zero mutants on disk for either gate id** — squarely this role's own §2 Phase A ("a unit's gates are
green and `gates/<unit>/mutants/` is empty ⇒ ACCEPTANCE"). The builder's `data: null` fix (`af997de15`)
also makes `24CODE-P51`'s own specific ask actionable now: `ops/conductor/ADDENDUM.md`'s 22:30 note
says "G-CODEax gains the `null` subtest... and its mutant (treat null as present → RED)" — the subtest
landed in r73, the mutant was deferred to this round because nothing existed yet to mutate. Both items
are the same unit; did them together.

## 2. What I did

Five mutants, `gates/code/mutants/`:

- **`g-codeax-absent-data-key-silently-applied`** — the validation loop's `!present` branch (the
  original `24CODE-P48` property) turns `return nil, fmt.Errorf(...)` into `continue`, skipping that
  op's validation entirely and letting the apply loop's zero-value `EditOp.Data` ("" for a missing
  struct field) stand in for the real check. Broad gate (`^TestGCodeax_MissingDataKeyIsRefusedNever
  SilentlyEmptied$`, no subtest segment) because it spans three subtests at once:
  `modify_without_data_key`, `create_without_data_key`, `all_or_nothing_across_ops_in_one_call` — all
  three exercise the identical "the raw per-op JSON has no `data` key at all" code path.

- **`g-codeax-null-data-silently-applied`** — the type-assertion check a few lines below (`if _,
  isString := decoded.(string); !isString { ... }`) is dropped instead, leaving the `!present` branch
  intact. This isolates the PRESENT-but-null half `24CODE-P51` added, independent of the absent-key
  mutant above — exactly the "treat null as present → RED" mutant the ADDENDUM's own words asked for.
  Narrow gate on `modify_with_null_data_value` alone.

- **`g-codeax-empty-string-wrongly-refused`** and **`g-codeax-unknown-op-silently-applied`** — the
  inverse regressions on the two subtests the CONTRACT's own round-33 entry calls "already-correct,
  UNCHANGED behavior": an explicit `""` (an intentional truncation) starts getting wrongly refused
  (the type check's condition widened to `!isString || s == ""`), and the switch's `default` arm (the
  only thing refusing an unknown `op` value) is emptied, so an unrecognized op silently no-ops as a
  reported success. Narrow gates, one subtest each.

- **`g-codeaw-edit-schema-placeholder-regresses`** — `toolSchema["edit"]`'s nested `ops[].items` shape
  reverts to the bare `{"type":"object"}` placeholder D-19 replaced (drops `properties`/`required`/the
  `op` enum), reproducing the exact pre-D-19 hole D-17's own CONTRACT section had named and disclosed
  before D-19 closed it.

**One mutant shape tried and discarded before writing the above, recorded so the reasoning is not
re-walked next round:** deleting ONLY the `!present` branch (return → no-op, nothing else touched) does
**not** reproduce the absent-key defect — traced by hand before running anything: with the key absent,
`rawData` is the zero-value `json.RawMessage` (nil, len 0), and the very next line,
`json.Unmarshal(rawData, &decoded)`, errors on empty input ("unexpected end of JSON input"). That error
text is `op %q "data" is not valid JSON: %w` — it contains `"data"` and is non-nil, so
`TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied`'s three assertions (err≠nil, error names
`"data"`, bytes unchanged) all still pass. The mutant would be VACUOUS: green under a real missing
guard, for a reason that has nothing to do with the guard. `continue` (skip validation for that op
entirely, falling through to the apply loop) is what actually reproduces the silent-empty-write defect,
confirmed below by direct measurement, not just the trace above.

## 3. Verified RED, individually, in the foreground — per `ops/conductor/ADDENDUM.md` §0

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-absent-data-key-silently-applied.sh
  g-codeax-absent-data-key-silently-applied.sh: RED  (gate ^TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$ caught it, -tags 'gate'; GREEN before the mutation)

$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-null-data-silently-applied.sh
  g-codeax-null-data-silently-applied.sh: RED  (gate ^TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$/^modify_with_null_data_value$ caught it, -tags 'gate'; GREEN before the mutation)

$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-empty-string-wrongly-refused.sh
  g-codeax-empty-string-wrongly-refused.sh: RED  (gate ^TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$/^explicit_empty_string_still_truncates$ caught it, -tags 'gate'; GREEN before the mutation)

$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-unknown-op-silently-applied.sh
  g-codeax-unknown-op-silently-applied.sh: RED  (gate ^TestGCodeax_MissingDataKeyIsRefusedNeverSilentlyEmptied$/^unknown_op_still_refused_data_irrelevant$ caught it, -tags 'gate'; GREEN before the mutation)

$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeaw-edit-schema-placeholder-regresses.sh
  g-codeaw-edit-schema-placeholder-regresses.sh: RED  (gate ^TestGCodeaw_EditNestedOpsItemSchemaIsFrozen$ caught it, -tags 'gate'; GREEN before the mutation)
```

Five for five, first trial, each GREEN before its own mutation and RED after — the runner's own
baseline check, not assumed. `git status --porcelain -- gates cmd services api core scripts
superConductor` was clean before writing any mutant, and clean again after every individual
`--apply` (the runner's own restore, confirmed each time).

## 4. Rot/coverage sweep, this round

```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
ok  	superconductor/gates/code	4.990s

$ sh scripts/mutants.sh --verify-applies gates/code
all 78 recorded mutant(s) in gates/code still apply
```

73 pre-existing + these 5 new = 78, matching. No rot anywhere else in the unit this round.

## 5. Integrity checks (full suite, re-run clean)

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=450 resolving=445)
sh scripts/lineage.sh --check                                          # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

## 6. `24CODE-P51` — mutant obligation closed

The ADDENDUM's 22:30 note bundled "subtest + mutant" for `24CODE-P51`; r73 landed the subtest, this
round lands `g-codeax-null-data-silently-applied`, verified RED above. Per that note's own sequencing
("D-C11 (2)+(3), then P51, then the hand halts, re-sweeps and starts run-3") — D-C11 (2)/(3) were
already done (`REVIEW-CODE-r71.md`/`REVIEW-CODE-r72.md`) and run-3 already ran; this round closes P51's
own remaining half. Not mine to close the finding row or re-sweep — naming it for the hand.

## 7. `G-CODEaw`/`G-CODEax` — Phase A complete

Both gate ids now have gates green AND a non-empty, individually-verified `mutants/` directory — this
role's own §2 Phase A condition is satisfied for the first time since round 33/r67. Nothing else is
owed on this unit absent a future amendment.

## HOLES

- None new. Same LIVE-only hole r73 already named (a real model's propensity to emit `data: null` vs.
  omitting the key — unobservable from a deterministic gate) and the same third-op hole named at
  round 33/r67 (`G-CODEax`'s all-or-nothing subtest uses exactly two ops; a third op past the first two
  is still unexercised by any subtest in this file).

## My own errors, named

First instinct for the absent-key mutant was to delete just the `!present` branch, the smallest
possible edit. Traced it by hand against the actual downstream code before writing the `.sh` file and
found it vacuous (§2 above) — caught before running anything, not after a wasted `--apply` cycle, but
recording the near-miss because the smallest edit is not always the real guard, and this unit's own
layered checks (presence, then validity, then type) make that non-obvious without tracing each branch.

## Next

- **Reviewer/builder**: nothing queued on this unit. Next actionable item is whatever the operator's
  hand or a fresh `OPEN-FINDINGS.md` row names — this round found none blocking in this tree's own
  queue (`Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`, all currently closed/accepted per the commits already on
  this branch).
- The hand's own re-sweep/run-3 conclusion, if still pending, is unaffected by this round's work — no
  `eval/`, provisioning, or `ops/CODE-EVAL-evidence/` paths were touched.
