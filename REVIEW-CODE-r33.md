# REVIEW-CODE-r33 — `G-CODEad`'s acceptance mutant pass; a third gate direction found and closed; `24CODE-P24` ACCEPTED, `24CODE-P23` CLOSED

**Tree:** `surface/code`. **Phase:** reviewer — §3 ACCEPTANCE for `24CODE-P24`'s `G-CODEad` (D-10, the
check-running flag). **Starting point:** `2fe493901` (BUILDER b31, `G-CODEad` green on all five call
sites) at `HEAD`.

## 0. Which work this is

Per `REVIEW-CODE-r32.md` §7's own "next actionable work": `D-10`'s check-running flag landed
(`REPORT-CODE-b31.md`), so this round is the owed acceptance mutant pass for `G-CODEad` — the gate
`24CODE-P23` names as its own closing condition ("`24CODE-P23` closes on this gate's acceptance, not
before," `gates/code/CONTRACT.md` line 711).

## 1. Reading the implementation (now permitted — the gate is frozen and green)

Read `cmd/scd/code.go`'s five call sites the builder's report names: `runCheck`'s check-and-set/
deferred-clear (lines 656-676), `apply`/`revert`'s sibling `if e.checkRunning` guards (884-886,
1033-1035), `streamTask`'s sibling guard (1209-1213), and the three `handleCode*` 409 mappings. All
five match `CONTRACT.md`'s D-10 text exactly — no ambiguity, same as the builder's own report says.

## 2. A gap found before writing any mutant

`CONTRACT.md`'s own gate table names two halves — "check-in-flight" (an operator check blocks
task/apply/revert/a second check) and "task-in-flight" (a task blocks a check). Between them they
exercise four of D-10's five call sites. Neither exercises the fifth: `runCheck`'s own check-and-set
being correctly EXCLUDED by an apply or revert already in flight. This matters because `runCheck`,
like `streamTask`, only briefly holds `actMu` to flip its flag — the property that it cannot start
while an apply/revert is mid-write depends entirely on `actMu` being the SAME mutex apply/revert hold
for their WHOLE body (D-6), not on any explicit check against `e.applyInFlight` (no such field exists,
by design — this is the identical "borrow the other side's lock-span" idiom `G-CODEz`'s own second
half already uses for the task side, and `G-CODEz`'s amendment text says so explicitly).

Asking "what would a defect look like that this cannot see" names it directly: a build that wires
`runCheck`'s check-and-set to the WRONG mutex (`e.mu` instead of `e.actMu`) would pass both existing
`G-CODEad` subtests — neither pauses an apply or revert and tries to start a check during it — and
would reopen `24CODE-P23`'s exact race from the check side. This is not hypothetical: `G-CODEz`'s own
history (`REVIEW-CODE-r30.md`) records this EXACT mutation, on the sibling flag, passing GREEN against
an under-specified subtest before being caught by a corrected one.

**Added before any mutant**, per the "once code exists, gates are frozen; adding one is legitimate
only when acceptance itself exposed a hole" rule:

- `gates/code/g_code_test.go`: `GCODEad_apply_in_flight_blocks_a_new_check_from_starting` — reuses
  D-4's read-pause lever (pauses a real apply AFTER it has written, holding `actMu` for its whole
  body) and the AD check-pause fixture verbatim, in the same deterministic presence/absence
  construction `GCODEz_apply_in_flight_blocks_a_new_task_from_starting` already uses: the check's own
  `ad-check-paused` sentinel is a pure in-process file write with no subprocess, so its ABSENCE for 2s
  while apply sits paused is real evidence of exclusion, not a race against sandbox-exec spawn
  overhead.
- `gates/code/CONTRACT.md`: a third row in `G-CODEad`'s gate table ("apply-in-flight half"), and a
  "What `G-CODEad` cannot see" note restating the same scope limit `G-CODEz`'s amendment already
  carries (apply tested, not revert — same mutex, same whole-body hold, same all-or-nothing argument).

Verified GREEN against the real, fixed handler before writing any mutant: `CGO_ENABLED=1 go test
-tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` — 41/41 subtests PASS, 35.2s,
including the new one. `go vet -tags "gate livegate" ./gates/code/...` clean.

**Committed before any `mutants.sh` call** (`26c9752f3`), per `ops/conductor/ADDENDUM.md` §0 — gate
and mutant files, uncommitted, read as self-mutation on the first attempt (`g-codead-apply-skips-
checkrunning.sh: SELF-MUTATION`); restored by committing first and re-running, exactly as that section
warns.

## 3. The mutant pass — seven mutants, each individually verified in the foreground

| Mutant | Targets | Result |
|---|---|---|
| `g-codead-apply-skips-checkrunning.sh` | `apply`'s `if e.checkRunning` guard | RED |
| `g-codead-revert-skips-checkrunning.sh` | `revert`'s `if e.checkRunning` guard | RED |
| `g-codead-task-skips-checkrunning.sh` | `streamTask`'s `if e.checkRunning` guard | RED |
| `g-codead-runcheck-skips-taskrunning.sh` | `runCheck`'s `if e.taskRunning` guard (the one check with no prior mutant in this file) | RED |
| `g-codead-runcheck-never-sets-flag.sh` | `runCheck`'s `e.checkRunning = true` write | RED |
| `g-codead-flag-never-clears.sh` | `runCheck`'s deferred `e.checkRunning = false` write | RED |
| `g-codead-runcheck-wrong-mutex.sh` | `runCheck`'s check-and-set locking `e.mu` instead of `e.actMu` | RED — caught ONLY by this round's new third subtest |

Each run individually, foreground, `sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`: all
seven report `RED (gate TestCode$ caught it... GREEN before the mutation)`. The seventh is the one
worth dwelling on — it is the exact mutation class (`g-codez-task-wrong-mutex`'s sibling, one flag
over) that the original two `G-CODEad` halves could NOT have caught, which is why §2's gap was worth
closing before, not after, writing the mutant pass. Per the ADDENDUM, I did not run `--verify-applies`
or any sweep over `gates/code` myself — each mutant was verified on its own, as instructed.

## 4. Full integrity set, this round

`sh scripts/citations.sh --check` violations=0 (cited=421 resolving=416, unchanged); `sh
scripts/lineage.sh --check` violations=0 (files=420, json-bindings=9); `CGO_ENABLED=1 go test -tags
gate -count=1 -run TestG09 ./gates/D0/` ok; `just tripwire` (foreground, to completion) deterministic
subset GREEN. (The LIVE `seal-fails-closed` tripwire reported `UNREACHABLE-THIS-ROUND` — screen
locked, the SEP will not issue a key — unrelated to Code work, environmental, named rather than
silently ignored.)

## 5. Ledger updates

- `gates/code/CONTRACT.md`: the acceptance paragraph replacing round r32's "no mutants written this
  round" placeholder, the new third gate-table row, and the new scope-limit note.
- `OPEN-FINDINGS.md`: `24CODE-P24`'s Status cell — ACCEPTED, naming all seven mutants and the
  third-direction addition. `24CODE-P23`'s Status cell — CLOSED, citing `24CODE-P24`'s acceptance per
  the contract's own named closing condition. `24CODE-P3` item 1's Status cell — CLOSED (the C6
  property now holds against all four named mirror writers); item 7 remains the only open sub-item.
  Verified `wc -l` unchanged (419) and `citations.sh --check` violations=0 after editing, per
  `CLAUDE.md`'s own post-edit discipline for this file.

## 6. The builder's `## HOLES`

`REPORT-CODE-b31.md` recorded none newly; its own carried note (the Revert byte-mismatch check
`codeagent.Revert`'s frozen implementation does not perform) is the reviewer's own prior scope-limit
record, unchanged by this round.

## 7. What I got right / wrong, named

- **Right:** reading `G-CODEz`'s own amendment history (`REVIEW-CODE-r30.md`) before writing this
  round's mutants — it names the EXACT prior incident (a wrong-mutex mutant passing GREEN against an
  under-specified subtest) this round's gap is the sibling of. Not a coincidence worth re-discovering
  blind; a precedent worth reading first.
- **A process note, not a mistake:** adding a gate at acceptance is the exception, not the rule, and I
  want to name explicitly why this one qualifies — neither existing `G-CODEad` subtest, nor any
  subtest anywhere else in the file, pauses an apply/revert and starts a check during it. Without the
  addition, the wrong-mutex mutant (a real, ship-able concurrency defect, the same class the builder's
  own doc comments at `code.go:656-660` and `1196-1202` show the design is explicitly reasoning about)
  would have had no gate able to see it at all.
- **Expect to be wrong, say so (nothing caught yet beyond this round's own mutants):** this round's
  seven mutants are the full acceptance evidence for `G-CODEad`; no further claim is made about
  `24CODE-P3`'s remaining item 7 (the full sweep, the LIVE full-bait mutant, declaring L3.9 ready) —
  that is still owed to the operator's hand.

## 8. Next actionable work

Per `OPEN-FINDINGS.md`'s own severity ordering (HIGH before MED): `24CODE-P19` (the zeroize/check-
running interaction) is the one remaining ungated HIGH in this tree's queue — gate it next. `24CODE-P20`
(MED, rails) is dual-hand gated per the ADDENDUM's reserved-set note, not solo reviewer work. `24CODE-P3`
item 7 (the full `gates/code` sweep, the LIVE full-bait mutant, declaring L3.9 ready) waits on the
operator's hand's own sweep over a commit that includes this round's work, per `ops/conductor/ADDENDUM.md`
§0 — not re-attempted here.
