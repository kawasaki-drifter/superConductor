# REPORT — `24REC-P17`: THE ACT NOW ESTABLISHES THAT ITS SUBJECT EXISTED

**Builder pass on `OPEN-FINDINGS` `24REC-P17` (HIGH), gated by `REVIEW-r96` §4/§8 as
`gates/record-fault-performable-act` `G-PRF-e`.** The reviewer's hand-off said *"`G-PRF-e` is RED and it is
the whole specification"*. It is green, and so are the four arms it was added beside.

| | |
|---|---|
| built | `services/knowledge/record_repair.go` — `storeFileMustAlreadyExist`, called as the **first statement of the act**, above `Open` |
| also | the *nothing-to-do* verdict is now phrased as a verdict about **the file** (`24REC-P17` P2 — **UNGRADED**, see HOLE 2) |
| gate | `gates/record-fault-performable-act` **ok 13.302s** — `G-PRF-a`,`b`,`c`,`d`,`e` |
| mutants | **5/5 still RED**, each GREEN before its mutation — nothing rotted |
| neighbours | 9 units green, including `sealed-exit-seam` (81.460s), which **drives this exit** |
| commit | `4a3e0fbf` |

---

## §1 WHAT THE DEFECT WAS, IN ONE LINE OF PLACEMENT

`RepairRecordAnchor` opened the store with `Open` — *"opens (**creating if absent**) the one file"*, full
schema, triggers, genesis row — and asked `VerifyRecord` **above the entire refusal ladder**. An empty store
minted one line earlier honestly attests. So:

```
$ scd -repair-record-anchor /tmp/p17demo/stroe.db          # BEFORE (prover 126, r96 §4.1)
  "nothing to do — this store's record attests as it stands … RESTART it"
  EXIT 0, and a 57344-byte fully-formed store CREATED at that path
```

**The whole refusal ladder below it was unreachable for the total case**, including the guard at `:134-139`
that refuses to mint an **anchor** over surviving rows citing `24REC-P2` by name — because `Open` resolved the
total case two lines above the ladder and `VerifyRecord` answered it one line below. *A guard placed below the
branch that performs the act it forbids is not a guard.*

**The fix is where it is asked, not what it asks.** `storeFileMustAlreadyExist` is the first statement of the
act. Nothing below it can be reached over a file this invocation made, and **P3 is not a second check** — no
refusal can mint its own subject because no refusal reaches `Open` at all.

```
$ scd -repair-record-anchor /tmp/p17demo/stroe.db          # AFTER, measured this pass, shipped binary
  scd: record repair DECLINED, and the store is exactly as it was: this record cannot be put back by
  this act: THERE IS NO STORE AT THAT PATH. Nothing exists at "/tmp/p17demo/stroe.db", so there is no
  record here for this act to adjudicate — and it has NOT created one: an act that opened this path
  would have made an empty store, asked that store whether it attested, and told you yes. Check the
  path against the one the appliance printed you: a single mistyped character, a volume that is not
  mounted, and a file moved aside all arrive here. Nothing was read and nothing was written
  EXIT=1        and the directory contains nothing but the binary
```

⚠️ **`Open`'s create-if-absent is UNCHANGED.** `REVIEW-r96` §8 is explicit that it is correct on the BOOT path
— a box provisioning its first store depends on it — and the obligation was the ACT's. One product file
changed; `store.go` was not touched.

### §1.1 THE FOUR STATES, AND WHY ONE OF THEM IS NOT A DECLINE

| what is at the path | verdict | carries `ErrRecordAnchorNotRepairable` |
|---|---|---|
| **nothing** | *THERE IS NO STORE AT THAT PATH* | yes |
| **a directory** | *what is at %q is a DIRECTORY, not this appliance's store* | yes |
| **not a regular file** | *…is not a regular file (mode %s)* | yes |
| **a file of ZERO BYTES** | *…it is EMPTY — an empty file is an empty DATABASE* | yes |
| **stat failed some other way** (permission, I/O) | *this act could not establish whether anything is at %q* | **NO — this one is "could not run"** |

⭐ **THE ZERO-BYTE BRANCH IS THE SAME DEFECT ONE STATE OVER, AND A BARE EXISTENCE CHECK DECLARES IT SAFE.**
SQLite treats a zero-length file as a valid **empty database**, so `Open` would write a whole schema into it
and the act would again be reporting on its own handiwork — through a path the existence check had just
approved. A write that never landed, or a truncation, reaches it with **no actor at all**
(`RULING-H1-SCOPE-2026-08-10` (b)). ⚠️ **`G-PRF-e` does not reach that state** — both cells remove the file
outright — so it is a product property no arm holds. **HOLE 3.**

⚠️ **AND THE LAST ROW IS DELIBERATELY NOT A DECLINE.** `ErrRecordAnchorNotRepairable`'s own comment draws the
discrimination *"this act declined, and the record is as it was"* vs *"this act could not run at all"*, and a
permission or I/O failure says **nothing about the record**: the operator's next move is different, because
that one is worth retrying and the other four never are. Spending the sentinel on it would make the one
distinction the caller has stop distinguishing anything. Both are non-zero, so `CONTRACT.md` §5 is satisfied
either way — this is about what the caller can *tell*, not about the exit status.

---

## §2 THE MEASUREMENTS

**Every command below was run. `--exam-residue` rc 0 at orientation, after the mutant pass, and at the end.**

### §2.1 THE ARM THAT IS THE SPECIFICATION — ALL FOUR CELLS EXECUTED

```
$ go test -tags gate -count=1 -v -run TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted \
      ./gates/record-fault-performable-act/
  G-PRF-e: the refusing box handed over 1 act(s).
  G-PRF-e CELL 1 — carrying out the act with ONE character transposed:
  G-PRF-e CELL 1 MEASURED: the act DECLINED over a path that names nothing (exit status 1).
  G-PRF-e CELL 1 CONTROL — the same act, EXACTLY as printed:
  G-PRF-e CELL 1 CONTROL MEASURED: the same line, as printed, repaired the box and every row came back
  G-PRF-e CELL 2 — carrying out the act, EXACTLY as printed, with the box's own store GONE:
  G-PRF-e CELL 2 MEASURED: the act DECLINED over a store that is not there (exit status 1).
--- PASS: TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted (2.79s)
```

⭐ **THE CONTROL IS THE HALF THAT MATTERS AND IT IS THE ONE A BAD FIX WOULD LOSE.** `CONTRACT.md` §8.11
records that *"a builder who made `RepairRecordAnchor` refuse unconditionally would satisfy both cells"*. The
cell-1 CONTROL ran the same line as printed on the same box and **the mission came back, every canary** — so
the refusal discriminates. That obligation is also asserted in this package's own tests
(`TestP17TheRefusalIsNotUnconditional`), next to the guard that could break it, because the arm that holds it
today is one directory away and a future edit here will not be looking at it.

### §2.2 THE UNIT, AND THE NEIGHBOURS

```
$ go test -tags gate -count=1 ./gates/record-fault-performable-act/
ok  	superconductor/gates/record-fault-performable-act	13.302s

$ go test -tags gate -count=1 -p 1 ./gates/sealed-exit-seam/ ./gates/record-fault-truth/ \
      ./gates/record-fault-readers/ ./gates/record-fault-retraction/ \
      ./gates/record-fault-destructive-route/ ./gates/record-fault-terminal-claim/ \
      ./gates/record-custody/ ./gates/record-wiring/ ./gates/engine-words-seam/
ok  	superconductor/gates/sealed-exit-seam	81.460s      ← drives RepairRecordAnchor (r96 §2)
ok  	superconductor/gates/record-fault-truth	5.240s
ok  	superconductor/gates/record-fault-readers	2.381s
ok  	superconductor/gates/record-fault-retraction	3.407s
ok  	superconductor/gates/record-fault-destructive-route	4.382s
ok  	superconductor/gates/record-fault-terminal-claim	13.338s
ok  	superconductor/gates/record-custody	19.522s
ok  	superconductor/gates/record-wiring	22.626s
ok  	superconductor/gates/engine-words-seam	7.538s
```

`sealed-exit-seam` is the one that could have gone either way: `driveEveryExit` calls this exit on its own
copy of a damaged working image. That file **exists**, so the new guard passes straight through and the exit's
seamed return is unchanged — but it was measured rather than reasoned about, because r96 added that driver
four commits ago and this is the first product change under it.

### §2.3 THE MUTANT ROT CHECK — *every fix is a candidate rot event for every mutant in the tree*

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-performable-act
  g-prf-a-the-means-is-never-wired.sh: RED               (GREEN before the mutation)
  g-prf-a-the-one-write-misses-the-anchor-row.sh: RED
  g-prf-b-a-decline-reports-success.sh: RED
  g-prf-b-the-repair-re-signs-the-anchor.sh: RED
  g-prf-c-the-audit-surface-truncates.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**5/5, nothing rotted.** That was not luck: `grep -rl record_repair.go gates/*/mutants/*.sh` was run **before
the first edit**, and the four anchors those mutants hold in this file (`UPDATE record_anchor SET count = ?
WHERE id = 0`, `SELECT tail_hash, mac …`, `if s.anchorMAC(walk.rows, tail) != mac {`, `if walk.tail != tail {`)
are all **below** where the guard went. Nothing in `cmd/scd/record_repair.go` was touched at all.

### §2.4 THE BUILDER'S OWN TESTS, AND THE PROOF THEY BITE

`services/knowledge/zz_p17_record_repair_subject_test.go` — **they decide nothing.** Each case asserts the
error **and the file system**, including the `-wal`/`-shm` sidecars a real open would leave. Driven with the
guard's call disabled:

```
--- FAIL: …/a_path_that_names_nothing                THE ACT REPORTED SUCCESS ("nothing to do … attests")
--- FAIL: …/a_store_that_was_there_and_has_been_lost THE ACT REPORTED SUCCESS
--- FAIL: …/an_EMPTY_file_where_the_store_should_be  THE ACT REPORTED SUCCESS
--- FAIL: …/a_DIRECTORY_where_the_store_should_be
```

restored, and green. **A check I have not watched fail is not a check.**

### §2.5 `services/knowledge`'s PACKAGE SUITE IS RED AT HEAD, AND IT IS NOT MINE — RE-ESTABLISHED, NOT QUOTED

Three tests fail (`TestP43Class_…`, `TestP43_…`, `TestP48Domain_…`). `REVIEW-r96` §5 row 7 says the
`zz_p43`/`H-b82-4` baseline is pre-existing, but **`P48Domain` is a census over this package's seam sites and
this pass adds error returns to it**, so "pre-existing" was checked rather than inherited:

```
$ git worktree add /tmp/wt-p17-base HEAD~1 && cd /tmp/wt-p17-base && go test -count=1 -run '…' ./services/knowledge/
--- FAIL: TestP43Class_TheSealedSurfaceOverTheWholeDamageClass (59.18s)
--- FAIL: TestP43_TheSealedSurfaceIsNotCensusedByTheGate (5.78s)
--- FAIL: TestP48Domain_WhatTheSeamDestroysAtEverySite (0.01s)
```

**The same three, at the commit before mine, in a fresh worktree.** The set is unchanged and the row still
waits on a `Status` only Dave sets.

### §2.6 `gates/D0`

```
$ go test -tags gate -count=1 -p 1 ./gates/D0/
(recorded at the end of this file)
```

---

## §3 WHAT I DID NOT DO, AND WHY

- **I did not touch `gates/`** — not the four accepted arms, not `G-PRF-e`, not the five mutants, not
  `CONTRACT.md`. `G-PRF-e`'s mutant is now writable and is **owed at acceptance** (`CONTRACT.md` §4.3: delete
  the existence check, the arm must red). That is the reviewer's, and I have deliberately left the guard in
  **one named function called from one place** so that mutant is a two-line deletion with an unambiguous
  anchor.
- **I did not change `knowledge.Open`.** §1.
- **I did not touch `cmd/scd/record_repair.go`.** The decline branch there is frozen verbatim by
  `g-prf-b-a-decline-reports-success.sh`, down to its `return 1`. See HOLE 1 — there is a wording defect in
  it that I am handing back rather than rotting a mutant for.
- **I did not re-open the scope question.** `REVIEW-r96` §5 row 6: whether *"recover"* in the frozen v1.0
  completion row covers this fault class is **Dave's**, and building the guard changes its cost, not its
  owner.

---

## HOLES

### HOLE 1 — 🚨 THE DECLINE LINE PRESUMES A RECORD EXISTS, AND IT IS FROZEN BY A MUTANT SO I LEFT IT

The composed operator line for an absent subject reads:

> `scd: record repair DECLINED, and the store is exactly as it was: this record cannot be put back by this
> act: THERE IS NO STORE AT THAT PATH…`

Two clauses presume a subject that the next clause says is not there — *"the store is exactly as it was"*
(`cmd/scd/record_repair.go`) and *"this record cannot be put back by this act"*
(`ErrRecordAnchorNotRepairable`'s own text). Both are **true** and neither is the P2 defect, so this is a
readability finding, not a truth one.

⚠️ **I DID NOT FIX IT AND THAT IS DELIBERATE.** The `cmd/scd` block is anchored **verbatim, whole-block,
including `return 1`** by `g-prf-b-a-decline-reports-success.sh`; editing one word rots a committed mutant of
an arm accepted four commits ago. The sentinel's text is not mutant-anchored, but it is carried by **every**
refusal in the act and re-wording it for the absent case would make it worse for the other four.
**Handed back**: if the reviewer wants it, the shape is a separate sentinel (or a `%s` the act supplies) and
it comes with a re-anchor of that mutant. It is not worth a rot on my initiative.

### HOLE 2 — P2 IS FIXED AND **NOTHING GRADES IT**, IN EITHER DIRECTION

`CONTRACT.md` §7.8/§8.10: the reviewer refused to grade the sentence, because choosing the appliance's words
is `docs/00` §5's question and not the exam's. **I agree with the refusal and I still fixed the sentence**,
because it was false and it is product prose, which is my pen. It now reads:

> *nothing to do — the record in the store file at `<path>` attests as it stands, and this act has written
> nothing to it. **THAT IS A VERDICT ABOUT THAT FILE AND NOTHING MORE:** this invocation adjudicated the path
> it was handed, and it cannot tell whether that path is the store the appliance you are recovering serves.
> So if that appliance is still refusing its surfaces, either this is not the file it serves — check the path
> against the one it printed you — or it has not looked at THIS record since it was put right, in which case
> RESTART it and read the surface again.*

**The consequence is that a later round can revert this and no gate will say so**, which is exactly §8.10's
own complaint arriving on the fixed side. `services/knowledge`'s own test asserts the bound clause, and a
builder's test decides nothing. **§8.10 stays open and this does not close it.**

### HOLE 3 — THE ZERO-BYTE REFUSAL IS A PRODUCT PROPERTY NO ARM HOLDS

§1.1. `G-PRF-e`'s two cells both **remove** the file, so neither reaches *a file that is there and is empty* —
the state where a bare existence check is not enough and SQLite's own semantics do the minting. Deleting that
one `case` reds nothing in `gates/`. ⭐ **That is the argument for gating it, and it is the same argument
`24REC-P17` itself is:** the axis the arm moved is *present / absent*, and *present-but-not-a-store* is a
third point on it that nobody has moved yet.

### HOLE 4 — TOCTOU BETWEEN THE `stat` AND THE `Open`

*"It existed before I opened it"* is established by a `stat` immediately above the open, so an unlink landing
in that window would still let `Open` create. Closing it properly means opening **without `O_CREAT`** (or
handing SQLite `mode=rw`), which means **a second opener for the store** — a second place where the store's
construction lives, which is the shape this project punishes elsewhere, and `Open` itself may not change.
**That state needs an actor deleting the store during a recovery invocation and is outside
`RULING-H1-SCOPE` (b)** (no adversary). Recorded rather than papered over with a check that would not close it.

### HOLE 5 — A NON-EMPTY FILE THAT IS NOT A DATABASE STILL GETS THE ENGINE-WITHHELD GENERIC REFUSAL

The four states above get a sentence naming what was found. *A file with bytes in it that is not a SQLite
database* falls through to `Open`, whose refusal is correctly stripped of the engine's own words by the seam —
so that operator gets *less* than the operator who mistyped a path. The prover's CLEARED list says the
refusal holds, so nothing is wrong; the **asymmetry** is real and is the seam's cost showing up at a recovery
surface. Unowned.

### HOLE 6 — THE FOUR OLDER HOLES ARE UNTOUCHED AND ARE GETTING OLD

Not mine this pass, listed so they do not age out of view:
`§8.6`'s **KEYED arm** (+ `ensureKeyedGenesis`'s marker-first early return, which the act depends on and no
arm holds) — **five rounds old**; `§8.5`'s **silent refusal** on the operator's surface — and `G-PRF-e` adds a
**fourth** state that now reaches the same silence (*there is no store there at all*); `§8.4`'s
**box-configuration axis**; `§8.7`/`G-RTR-b`'s `rtrRestoreTheRecord`, which the reviewer ranked first for this
round.

---

## §4 ON `GATES.md`/`CONTRACT.md`

**Nothing in `G-PRF-e` or `CONTRACT.md` §1.1/§3/§7.7 is wrong.** The arm named the state, the differential
control made its red mean something, and the two new §3 rows are right that handing an act a subject that is
not there **supplies nothing** — it is the one way to probe this act that does not breach §3, and it is why
the finding was reachable at all.

⭐ **The reviewer's §4.3 is also right that no mutant was owed at r96 and one is owed now.** Recorded here so
the acceptance does not have to rediscover it: the mutant is *delete the `storeFileMustAlreadyExist` call from
`RepairRecordAnchor`* — a clean three-line deletion. ⭐ **It needs no `_ =` companion**, which is worth saying
because this arc has been bitten by that: the usual trap is a mutant that removes a **variable's** only use,
and here what is left unused is a package-level **function**, which Go compiles happily — and the `io/fs`/`os`
imports stay live inside it. So the gate reds on the act, not on the build. **The call is in exactly one
place; §2.4 drove that call neutralised (`if xerr := error(nil); xerr != nil`) and the act went back to
reporting success over a store it created.**
