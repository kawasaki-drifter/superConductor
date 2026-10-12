# REVIEW r254 — gate `24GROUND-P41` (HIGH): the veto's verdict must not depend on the Entailer backend

**Phase C — gate the next unit.** Orientation at HEAD `95a5f3ab7` (ADJUDICATOR: D-30). Read
`OPEN-FINDINGS.md`'s `24GROUND-P41`/`24LIB-P1`/`24CONF-P33`/`-P34`/`-P35` rows, `ops/conductor/
DECISIONS-LOG.md`/`DECISIONS-PENDING.md` (no OPEN items — D-30 is the most recent ruling, closed),
`ops/conductor/ADDENDUM.md` §4's pin ("`24GROUND-P41` GOES AHEAD OF THE LIBRARY READS... Gate-first, then
build, then the mutant pass — before `24LIB-P1`"), and `REPORT-post-r253-builder-no-work.md` (confirms
no `gates/` work existed yet for either pinned finding).

## What I verified before doing anything (state check, not new work)

- `sh scripts/mutants.sh --apply-all gates/L3.8` — **full pass, 18/18 recorded mutants RED**, including
  `x10h-unknown-tag-admitted` which `24CONF-P33` had found vacuous — the builder's intervening
  `24L38-P5` commit (bumping the canary's unknown-tag number) fixed that; it is NOT vacuous any more.
  `24CONF-P33`'s `gates/L3.8` half (`x7`/`x9` rot) was also already re-authored at r252 (`dd86838a9`) —
  confirmed by re-running, not by reading the ledger.
- `sh scripts/mutants.sh --apply-all gates/grounding-projection` and `gates/grounding-frame-class` —
  reproduces `24CONF-P34`/`24CONF-P35` exactly as filed: `gprj-w`/`gprj-a`/`gfrc-w` all INCONCLUSIVE
  (gate already failing unmutated, `servedOnly` strips the downgraded witness from the wire entirely).
  This is `D-30`'s own ruled-and-blocked state (the `docs/07` `downgrade_reason` prepared diff awaits the
  operator's commit) — not actionable by any lane right now, and I did not touch either CONTRACT or
  either mutants/ directory. No new information; confirms the ledger rather than adding to it.
- `sh scripts/citations.sh --check` → `violations=0`; `sh scripts/lineage.sh --check` → `violations=0`
  (both before and after my own change, below).

Conclusion: nothing is ACCEPTANCE-shaped (phase A) and nothing is a broken-mutant fix (phase B) beyond
what's already landed. `24GROUND-P41` is OPEN, reviewer lane, gate-first, pinned ahead of `24LIB-P1`, and
has no `gates/` work. Phase C.

## What I did

Authored **`gates/grounding-backend-parity`** (`G-BKP`), a NEW unit — `gates/grounding-projection` and
`gates/grounding-frame-class` stay FROZEN and untouched, same reasoning their own CONTRACT.md §2 gives for
not editing `gates/grounding-support`: a new arm in a new unit is strictly more evidence than an edit to
an accepted one, and it leaves the older units' history and certification intact.

- **`CONTRACT.md`** — `BKP-1`: a verdict an accepted grounding unit already certifies under the lexical
  backend must be the same verdict under whichever `Entailer` backend is installed (`docs/00:105`,
  model-independent). §0 names, rather than hides, the one unavoidable contamination: this finding's
  property IS a call-graph fact (`sentenceBacksClaim` has exactly one caller), so authoring the gate at
  all required reading that much of `api/grounding/support.go` — but no arm names a function, and nothing
  about where a fix must live is prescribed.
- **`g_bkp_backend_independence_test.go`** — two arms, no server boot, direct calls to the package's one
  exported `grounding.ChunkBacksClaim` (the same instrument `gates/grounding-frame-class`'s own census
  arms already use, for the identical "generality over a class" reason its CONTRACT §3 states):
  - `G-BKP-lex` — the drift guard: 26 (chunk, claim) rows, copied byte-for-byte from
    `gates/grounding-frame-class/CONTRACT.md` §4 and `gates/grounding-projection/CONTRACT.md` §1/§4 (no
    new fixture invented), checked against their own already-accepted verdicts under the default lexical
    backend.
  - `G-BKP-real` — the identical rows, immediately after `services/entail.Activate` installs the real
    on-box NLI specialist, reading its pins from the same committed, hash-pinned
    `ops/24RETR-P19-evidence/loadout-entail.json` block `gates/L3.8/harness_l38_test.go` already activates
    by (`D-29`). Activation failing is a hard `t.Fatalf`, not a skip — a silent stay-on-lexical would read
    as backend-independence having never exercised the real backend.

**Run, in the foreground, to completion** (`CGO_ENABLED=1 go test -tags gate -run
TestGroundingBackendParity -v ./gates/grounding-backend-parity/`), on this box, against the real
`scd-entail`/onnxruntime/model artifacts:

```
--- PASS: TestGroundingBackendParity/GBKPlex_the_reused_fixture_matches_its_own_accepted_contracts
--- FAIL: TestGroundingBackendParity/GBKPreal_the_same_rows_get_the_same_verdict_under_the_real_entailer
    G-BKP-real FAILED on 11/26 row(s): a1_pending, a2_barring, a3_where, b1_subject_to, b2_as_long_as,
    b3_in_theory, c1_planned, c2_proposed, c3_target, c4_projected, prj_witness — every one ADMITTED,
    want REFUSED. 0 of the 15 admit-rows failed.
```

`G-BKP-lex` green confirms no transcription drift from the sibling contracts. `G-BKP-real` red, on
**exactly** the eleven condition/hedge/irrealis/frame rows and **none** of the fifteen floor/content-floor
rows, reproduces `24GROUND-P41`'s own direct measurement as a committed, re-runnable gate instead of a
disposable probe described in a ledger paragraph — and the one-directional shape (never "refuses
everything," never "admits everything") is itself evidence the arm is measuring the real defect rather
than a boot failure: a mis-activation would plausibly fail uniformly, not land on precisely the eleven
rows `24GROUND-P41`'s own account predicts.

Recorded the measured breakdown in `CONTRACT.md` §3 before freezing it (`gates/grounding-projection`'s
own §1 precedent: measure before freezing, don't assert).

## Why this is a new unit and not an edit to `G-PRJ`/`G-FRC`

Both are ACCEPTED and mutant-certified; `24GROUND-P41` is not a defect IN either unit's own property (a
frame-stripped claim must still be refused) — it is that the property is reachable from only one of two
possible backends. Editing either CONTRACT to add a "...and also under the real backend" arm would be
retrofitting a backend axis that did not exist when those units were frozen, and would blur which unit's
history the new evidence belongs to. `docs/03`'s own precedent (how `G-PRJ` itself was added instead of
editing `G-SUP`) points the same way.

## What is NOT done here, named rather than silently deferred (CONTRACT §5)

- **The served-wire half.** This unit's arms are direct calls to `ChunkBacksClaim`, not a round trip
  through `/v1/ask`/`/v1/report`/`/v1/transparency`. `gates/L3.8`'s harness already proves a served-wire
  boot with the real entailer active is buildable; a follow-on arm driving `G-PRJ`'s or `G-FRC`'s own
  fixture through it is owed once this unit's fix lands, not substituted for by `G-BKP-real`.
- **Conditions (1)-(3) are exercised, not isolated.** `e2_ctl_coordinator` touches order/coverage as well
  as frame material; a future red there specifically would be new information `24GROUND-P41` itself
  flagged as unmeasured, not something this unit was built to isolate.
- **No mutant yet.** Per `docs/03`: a unit whose fixture is already RED against the real product at
  authoring owes no mutant until acceptance — the finding is reproduced, not hypothesized. One is
  predicted in `CONTRACT.md` §6 for the acceptance pass once the builder's fix lands.
- **`24LIB-P1`** (next in the `ADDENDUM.md` §4 pin) is not started this round — this finding's own gate
  was the higher-severity, already-pinned-first actionable item, and "keep the builder fed" is served by
  landing it now rather than starting a second unit partially.

## Verified

```
gofmt -l gates/grounding-backend-parity/*.go         # (empty)
CGO_ENABLED=1 go build ./...                          # clean
sh scripts/citations.sh --check                       # violations=0
sh scripts/lineage.sh --check                          # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
CGO_ENABLED=1 go test -tags gate -run TestGroundingBackendParity -v ./gates/grounding-backend-parity/
  # GBKPlex PASS, GBKPreal FAIL exactly as predicted above
```

## Where prior rounds were right

- The adjudicator's `D-30` ruling correctly folded `24CONF-P35`'s corrected three-arm blast radius in
  before closing, rather than ruling on the two-arm subset and reopening later — I re-ran the full
  `--apply-all` sweep (not a scoped `-run`) over both affected units myself before starting this unit's
  own work, the exact discipline `24CONF-P35` named as missing from `D-30`'s predecessor measurement, and
  it reproduced cleanly on the first try.
- The builder's `24L38-P5` fix (bump the canary's unknown-tag number) correctly closed `24CONF-P33`'s
  `x10h` vacuity half — confirmed by re-running `--apply-all gates/L3.8`, not by trusting the commit
  message.

## My own errors, named

- None found this round. The one judgment call worth flagging as a call rather than an error: I chose
  direct `ChunkBacksClaim` calls over a full served-wire boot for `G-BKP-real`, trading served-surface
  fidelity for the ability to gate this round at all without first building a new HTTP harness variant.
  Named as a residual (§5 item 1) rather than presented as complete coverage.

## Change log

See `gates/grounding-backend-parity/CONTRACT.md`'s own change log, row 1.
