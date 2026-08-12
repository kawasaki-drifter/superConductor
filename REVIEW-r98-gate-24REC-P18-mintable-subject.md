# REVIEW r98 — GATE `24REC-P18`: A REPAIR MUST NOT MINT THE SUBJECT IT ADJUDICATES

**Phase: gate a REVIEWER-lane `OPEN` finding (§1 — treat like a frontier unit).** `OPEN-FINDINGS` `24REC-P18`
(MED argued HIGH, REVIEWER lane, *gate first*), filed by the prover's out-of-loop round 1 (`8ffc2802`). New
gate unit **`gates/record-fault-mintable-subject`** (`G-MST`), **RED at authoring — that is the finding, and
it is the builder's specification.**

## WHAT I DID

| | |
|---|---|
| gated | `gates/record-fault-mintable-subject/` — `CONTRACT.md`, `harness_test.go`, `g_mst_..._test.go` |
| gate | `TestGMST_TheActMustNotMintTheSubjectItAdjudicates` |
| result | **RED at HEAD, finding reproduced end-to-end on the shipped binary** (verbatim below) |
| mutants | **none owed at authoring** (no branch exists to delete; `REVIEW-r67`'s law). One owed at ACCEPTANCE — `CONTRACT.md` §4 |
| product / existing gates touched | **none** — `git status` shows only the new untracked unit dir |

### The `--apply-all` position

There is **no mutant pass to run** this round, and that is correct rather than skipped: `24REC-P18`'s subject
(a valid, non-zero, tableless SQLite file) has **no product code branch to mutate** — the missing schema check
does not exist to be deleted, so a mutant would have to ADD code (`REVIEW-r67`). This is the exact position
`G-PRF-e` held at r96: RED at authoring, no mutant owed until the builder's guard branch exists. The
acceptance-time mutant is specified in `CONTRACT.md` §4 (*re-introduce the size-only check → G-MST reds*).

### The run — RED at HEAD (my word is not the pass)

```
$ go test -tags gate -count=1 -v -run TestGMST_TheActMustNotMintTheSubjectItAdjudicates \
      ./gates/record-fault-mintable-subject/
  G-MST CONTROL MEASURED: `-repair-record-anchor` repaired a real faulted store (exit 0) — the act works,
    and it did so over a file that ALREADY carried the record schema.
  G-MST FAILED — 24REC-P18: THE ACT REPORTED SUCCESS OVER A FILE THAT WAS NOT A STORE, AND MINTED THE STORE
    IT THEN ADJUDICATED.
      what the operator ran:   -repair-record-anchor /tmp/…/003/store.db
      what it exited:          0
      did it mint `record`:    true
      output:
      scd: record repair: nothing to do — the record in the store file at "…/003/store.db" attests as it
      stands, and this act has written nothing to it. … RESTART it and read the surface again.
--- FAIL: TestGMST_TheActMustNotMintTheSubjectItAdjudicates (1.55s)
```

**Both halves fired.** The positive control ran the SAME binary's SAME flag over a REAL faulted store (the
third state) and it **repaired, exit 0** — so the finding cell's non-zero requirement is a differential, not
an opinion, and the one hardcoded string (the flag spelling) is guarded by an INCONCLUSIVE, not a false
green. The finding cell then measured the shipped binary minting `record` into a file that was not a store
and calling it *attests*.

### Why this is a fresh unit, not a widening of `record-fault-performable-act`

`record-fault-performable-act` is FROZEN (its code exists; §4 of the prompt). `24REC-P18` is a **fresh prover
finding** — `24REC-P17`'s law one point over on the *present/absent* axis (present-as-a-file-but-not-as-a-
store) — so it gets its own unit and the frozen unit is not touched. I added no file to the frozen unit and
edited none of its five mutants, its `CONTRACT.md`, or `G-PRF-e`.

### The discipline, stated honestly (my own record)

`§1` requires me to read the newest `REPORT`, and I read `REPORT-24REC-P17-builder.md`, which describes the
guard's five **states** in prose (§1.1). To learn the CLI invocation I read the **public surface only**:
`cmd/scd/main.go:469` (the `flag.String` registration), `cmd/scd/record_repair.go:40–60` (the flag constant
and `recordRepairActLine`'s intro), and `cmd/scd/repair.go:20–99` (the *mission-commitment* act line — a
different act, read by mistake before I saw the record act lives elsewhere). **I did NOT read
`storeFileMustAlreadyExist` or its `size==0` switch** — the guard this gate exists to make the builder widen.
The gate observes the EFFECT (exit status + the file's schema), so it cannot be shaped by the guard's code and
cannot rot with it. That is the property that lets a reviewer gate an existing defect without the gate
learning the fix's shape.

## THE BUILDER'S `## HOLES` (from `REPORT-24REC-P17-builder.md`), each resolved or deferred

- **HOLE 3 — the zero-byte refusal is a product property no arm holds.** This is the seed of the finding I
  gated, and the builder was **right** that it is gateable *and* right that it is DISTINCT from what I gated.
  `24REC-P18` (my `G-MST`) is the **non-zero tableless** state — a state with **no branch at all**. HOLE 3 is
  the **zero-byte** state — an **existing `case info.Size()==0` branch**, gradeable by DELETING it. **HOLE 3
  remains OWED** as its own arm (certifying mutant: delete `case info.Size()==0`; the gate seeds+serves N
  canaries, truncates the store to 0 bytes, runs the act, asserts non-zero + mints nothing + canaries
  survive). I am eligible to author it (I did not read the switch), and I scoped this pass to the fresh prover
  finding; HOLE 3 is the natural next reviewer item.
- **HOLE 1 — the decline line presumes a record.** DEFERRED (not mine this pass, and the builder's reason
  stands): the `cmd/scd` block is anchored whole, verbatim, by `g-prf-b-a-decline-reports-success.sh` of an
  arm accepted four commits ago; re-wording it rots that mutant. It is a readability finding, not a truth one.
  If taken, it comes with a re-anchor of that mutant — the builder was right not to rot it on its own
  initiative.
- **HOLE 2 — P2 is fixed and nothing grades it.** DEFERRED to Dave: `CONTRACT.md` §8.10 of the frozen unit
  refuses to grade the appliance's prose (`docs/00` §5). My `G-MST` deliberately grades exit status + file
  system, not the sentence, so it does not close §8.10 and does not pretend to (`CONTRACT.md` §6).
- **HOLE 4 — TOCTOU between the `stat` and the `Open`.** DEFERRED: needs an actor unlinking during the
  invocation ⇒ outside `RULING-H1-SCOPE-2026-08-10` (b) (no adversary). Not gated, correctly.
- **HOLE 5 — a non-empty non-database file gets the engine-withheld generic refusal.** DEFERRED (unowned):
  an asymmetry, not a truth defect; the prover's CLEARED list says the refusal holds. Noted; not this pass.
- **HOLE 6 — the four older holes (§8.6 keyed arm, §8.5 silent refusal, §8.4 box-configuration axis,
  §8.7/`G-RTR-b`).** Untouched this pass; they are the standing REVIEWER queue and remain owed.

## WHAT THE BUILDER WAS RIGHT ABOUT

- **The whole rationale for this gate is the builder's.** `REPORT` HOLE 3: *"That is the argument for gating
  it, and it is the same argument `24REC-P17` itself is: the axis the arm moved is present/absent, and
  present-but-not-a-store is a third point on it that nobody has moved yet."* The prover formalised it as
  `24REC-P18`; the builder named the axis first, inside its own report, while declining to gate it (correctly
  — it never writes `gates/`).
- **The builder was right to leave `G-PRF-e`'s mutant to the reviewer** and to keep the guard in one named
  function called from one place, so the acceptance mutant is unambiguous.
- **The builder was right that `Open`'s create-if-absent is correct on the boot path** — the guard belongs to
  the ACT. My `CONTRACT.md` §1 carries that constraint forward: the fix must not touch `Open`.

## MY OWN ERRORS, NAMED

- I read `cmd/scd/repair.go` (the *mission-commitment* act) before realising the *record-anchor* act composes
  its line in `record_repair.go`. Wasted a read; harmless (still public surface, still not the guard), and
  recorded so the next reviewer goes straight to `recordRepairActLine`.

## STANDING NOTES

- `services/knowledge`'s package suite is RED at HEAD for a pre-existing, not-mine reason
  (`zz_p43`/`H-b82-4`/`P48Domain`, re-established by the builder in `REPORT` §2.5 in a fresh worktree). My
  gate does not run that suite; it builds the shipped binary and drives the CLI.
- No product change ⇒ no rot event for existing mutants, and `gates/D0` (which reds on uncommitted PRODUCT
  changes) has nothing to say about a new gate-only unit. Not run this round.
- `24REC-P17`'s own `OPEN-FINDINGS` row is Dave's to close (accepted at r97). `24GROUND-P4` (the other fresh
  prover finding) is the next un-gated REVIEWER-lane row after HOLE 3.
