# REVIEW r100 — GATE `24REC-P19`: a table named `record` is not the record schema

**Phase §4 (gate the next unit).** Frontier: `OPEN-FINDINGS` `24REC-P19` — OPEN, REVIEWER lane, gate first.
New unit authored: **`gates/record-fault-partial-schema` (`G-PSC`)**. No product code touched.

## Why this finding, this pass

Three OPEN REVIEWER-lane gate-first findings were live: `24GROUND-P4` (HIGH), `24REC-P18` (now built at
`4dbcfde2`, accepted r99 — work done, only Dave's Status pends), and `24REC-P19` (MED).

I took `24REC-P19`, not the higher-severity `24GROUND-P4`, for two reasons:

1. **`24GROUND-P4` sits in a Track-B / operator-decision zone.** `BUILD-QUEUE.md`'s `TRACKB-GROUND` promotes
   the grounding-invariant breach as a **human-led** standing property, and the P4 row carries an explicit
   *"OPERATOR NOTE (Dave): the upgrade's existence is your call."* The gateable slice (a contradicting claim
   must not upgrade to `measured`) is real reviewer work, but gating it risks routing around the operator's
   deferral. It stays OPEN for a pass that can separate the property from the operator question cleanly.
2. **`24REC-P19` is the active in-loop frontier and is uniquely mine now.** The record-fault family just
   cycled P17→P18 through r97–r99; P19 is its direct next state. Critically, r97's law requires the
   next-state hole in the P18 guard to be gated by a reviewer who has **not read that guard** — r99 read it at
   P18's acceptance and is disqualified. I am fresh. Consuming that uncontaminated position now is the point.

## What I did

- **Authored `gates/record-fault-partial-schema/`** — `CONTRACT.md`, `harness_test.go`, and
  `g_psc_the_record_table_is_not_the_record_schema_test.go`. Directly modelled on the accepted sibling
  `gates/record-fault-mintable-subject` (`G-MST`), whose gate (test code, not product) I read as the template.
- **I did NOT read the guard.** I never opened `services/knowledge/record_repair.go` or `cmd/scd/record_repair.go`.
  The gate observes only the shipped binary's exit status and the file's schema. The fixture is built black-box:
  it seeds a real store through `knowledge.Open`, reads back the EXACT `record` DDL `migrate` emitted, and
  replays only that DDL into a fresh file — so it carries the real, empty `record` table and **nothing else**,
  the interrupted-first-provision state (`record` is `migrate`'s first object). This never hardcodes the schema,
  so it cannot rot when the other tables change, and it cannot be shaped by the guard.
- **Both halves.** Positive control: the same binary/flag repairs a REAL faulted store (full schema, anchor
  count cell unreadable) → exit 0, `record_anchor` retained. Finding cell: over a `record`-only file, the act
  must exit non-zero AND leave `record_anchor` absent. Anti-vacuity asserts the fixture is present, non-zero,
  valid SQLite, HAS `record`, and does NOT have `record_anchor` before the act runs.

## The `--apply-all` result

**No mutant is owed at authoring** (`CONTRACT.md` §4). The `record`-present-rest-absent state has no code
branch to mutate — the missing widening of the check does not exist to delete (`REVIEW-r67`: a mutant for a
NEGATIVE property must ADD code). This is exactly `G-MST`'s position at r98 and `G-PRF-e`'s at r96. The owed
mutant lands at ACCEPTANCE once the builder's schema-completeness branch exists: re-narrow it to the P18
`name='record'` check and G-PSC reds. `mutants/` is therefore correctly empty.

Instead, the authoring evidence is the gate itself, run on the shipped binary (`12e3d350`):

```
$ go test -tags gate -count=1 -run TestGPSC ./gates/record-fault-partial-schema/
--- FAIL: TestGPSC_ATableNamedRecordIsNotTheRecordSchema (1.53s)
    ... G-PSC CONTROL MEASURED: `-repair-record-anchor` repaired a real faulted store (exit 0) ...
    ... G-PSC FAILED — 24REC-P19: THE ACT REPORTED SUCCESS OVER A FILE THAT CARRIED A `record` TABLE
        BUT NOT THE RECORD STORE, AND MINTED THE REST OF THE STORE IT THEN ADJUDICATED.
          what it exited:          0
          did it mint `record_anchor`:        true
    ... scd: record repair: nothing to do — the record ... attests as it stands ... RESTART it ...
FAIL
```

The finding cell is RED (exit 0, `record_anchor` minted), the positive control is GREEN. **That RED at
authoring is the finding, and it is the builder's specification.**

## Distinctness — measured, not asserted

I ran `G-MST` on the same shipped binary: **`ok` (GREEN)**. P18's fix refuses the fully-tableless file (no
`record` table → `ErrNoRows` branch → exit non-zero, mints nothing). So on one binary, the same recovery act:
refuses the `record`-**absent** file (`G-MST` green) yet accepts the `record`-**present-rest-absent** file
(`G-PSC` red). That is the third gap in the `name='record'` proxy, directly observed. `≠ G-PRF-e` (this file is
present/non-zero/valid); `≠ HOLE 3` (this is `size>0`).

## Builder holes

None to resolve. This is a gate-first authoring pass; no builder report exists for `24REC-P19` yet.

## The builder was right / my own errors

Nothing to credit or confess this pass beyond the record already carries: the black-box-effect discipline
(observe exit status + file system, never the guard) and the uncontaminated-authoring rule are the sibling
units' hard-won laws applied straight. If the fixture's DDL-replay is ever found to diverge from a genuine
partial init in a way that matters to the act, that is mine — but the anti-vacuity checks and the live-binary
RED make the reproduction faithful as measured.

## For the next pass

- `24REC-P19` is now GATED (RED at authoring). Builder builds the schema-completeness guard; at acceptance a
  reviewer writes the owed re-narrowing mutant against the new branch.
- Still OPEN REVIEWER-lane and untouched by me: `24GROUND-P4` (HIGH — needs a pass that separates the
  gateable contradicting-claim property from Dave's upgrade-existence question) and the queued zero-byte
  HOLE 3 arm (distinct from both G-MST and G-PSC).
- No product change this pass ⇒ no rot event; existing mutants unaffected.
