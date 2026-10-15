# REVIEW-CODE-r44 — ledger hygiene: seven stale `24CODE-P*` rows closed against the sweep each named as its own last bar

**Tree:** `surface/code`. **Phase:** reviewer, round 44. **Starting point:** `a66715159` (`REVIEW-CODE-r43`)
at `HEAD`.

## 1. Which work this is

`gates/code-eval`'s reviewer-lane work (`TODO-CODE-EVAL.md`) is done as of r43: CONTRACT, four gates RED,
task set, registry entry, 11 mutants individually verified RED. What is left on `Q-CODE-EVAL` — the hand's
full-unit `gates/code-eval` sweep, and the first real run — is explicitly not a lane's to do
(`ops/conductor/ADDENDUM.md` §0: "Do NOT run `mutants.sh --apply-live`... Your acceptance work is now...
look at the newest `ops/conductor/SWEEP-CODE-*.md`"). The newest one, `SWEEP-CODE-20261013-1401.md`
(commit `70fff5ffe`), is a `gates/code` sweep, not `gates/code-eval` — it does not discharge that bar.

Reading it anyway surfaced the actual round's work. Seven `24CODE-P*` rows (`P16`, `P17`, `P18`, `P19`,
`P24`, `P27`, `P28`) each read, verbatim, some form of *"closes, pending only the operator's hand's
full-unit `gates/code` sweep citation"* — every one of their own gates/mutants already individually
foreground-verified RED by a prior reviewer round. `SWEEP-CODE-20261013-1401.md` is exactly that citation:
PASS, 51/51 mutants RED, zero NOT CERTIFIED, zero FAILED TO APPLY, and `git log --oneline 70fff5ffe..HEAD
-- gates/code/` is empty — nothing in `gates/code/` has changed since it ran, so it certifies the unit
exactly as it stands at `HEAD` today. r39 cited this same sweep to close `24CODE-P3`/`24CODE-P29` but did
not check whether it also cleared these seven rows' own named bar; r40's "next actionable work" repeated
only the already-known ungated rows (`24CODE-P9`/`P18`/`P21`) without re-checking the ones waiting on a
sweep that had, by then, already landed. That gap sat for four rounds (r40–r43) while reviewer-lane work
went to `gates/code-eval` instead. This round is closing it — the same "fix-on-sight" precedent `24CODE-P13`
and `24CODE-P26` already set for a stale `Status` cell.

## 2. What I verified before touching the ledger

For each of the seven rows, read the row's own text for which mutant name(s) its gate/acceptance entry
names, then grepped `SWEEP-CODE-20261013-1401.md`'s own verbatim output for every one of them:

| Row | Mutants (all confirmed RED in the 1401 sweep's own output) |
|---|---|
| `P16` | `g-codet-revert-releases-lock-before-write`, `g-codev-apply-releases-lock-before-write`, `g-codew-apply-skips-record`, `g-codew-revert-skips-record`, `g-codex-task-dropped`, `g-codex-tool-calls-dropped` |
| `P17` | `g-codeaa-record-outside-lock`, `g-codeab-apply-skips-undo`, `g-codeab-revert-skips-undo`, `g-codeac-task-serves-despite-record-fail` |
| `P18` | closes with `P19` (own ruling text: "`24CODE-P18` closes with it") |
| `P19` | `g-codeae-zeroize-skips-close` |
| `P24` | `g-codead-apply-skips-checkrunning`, `g-codead-revert-skips-checkrunning`, `g-codead-task-skips-checkrunning`, `g-codead-runcheck-skips-taskrunning`, `g-codead-runcheck-never-sets-flag`, `g-codead-flag-never-clears`, `g-codead-runcheck-wrong-mutex` |
| `P27` | `g-codeaf-openworkspace-skips-checkrunning`, `g-codeaf-closesession-skips-checkrunning` |
| `P28` | `g-codeag-closesession-skips-wait`, `g-codeag-zeroize-skips-wait`, `g-codeag-runtaskcheck-skips-ending-handoff` |

All present, all `RED (... GREEN before the mutation)` in the sweep's own verbatim block. Also confirmed:
every `.sh`/`.gate` file named still exists under `gates/code/mutants/`; `CGO_ENABLED=1 go test -tags
"gate livegate" -count=1 -run 'TestCode$' ./gates/code/...` passes clean at `HEAD` before I touched
anything (48.0s); `D-C2` (cited by `P27`/`P28`) is already RULED (`ops/conductor/DECISIONS-LOG.md`), not a
live blocker.

**`P19`'s own residual, carried forward, not swept under:** its acceptance entry names one predicted
mutant that was NOT built — `actMu` is released between `closeSession()` returning and the shred running,
so a brand-new, unrelated `openWorkspace` call could still race the destroyer. That is a different actor
than the defect `G-CODEae` certifies (the paused task's own resumed write), has no deterministic lever yet
(the fixture shreds in sub-millisecond time), and is explicitly named in `gates/code/CONTRACT.md`'s own
round-15 acceptance entry as next-round authoring work, not something this sweep could ever certify. `P19`
closes on the property its own ruling text and gate actually certify; the residual stays open, named, in
`CONTRACT.md`'s Holes section, exactly where it already was — not promoted to a new ledger row this round
(no new measurement, nothing beyond what the acceptance entry already says).

## 3. `OPEN-FINDINGS.md` edits

Backed up to `tmp-openfindings-r44.bak` (repo-root — `/tmp` is outside this sandbox's allowed directories,
confirmed by trying), diffed after (`diff` shows exactly the seven rows changed, nothing else), line count
unchanged (426/426), `sh scripts/citations.sh --check` violations=0 before and after. Deleted the backup
**before** running `just tripwire`/`TestG09` — `REVIEW-CODE-r39.md`'s own near-miss (a stray ledger-shaped
scratch file tripping `TestG09_CitedFindingIdsHaveLedgerRows`) is the exact failure mode that recipe exists
to avoid, and it was still sitting there to avoid.

Each row: appended a `**Round r44 (reviewer): CLOSED.**` note citing `SWEEP-CODE-20261013-1401.md` and its
own mutant names, and declared the row CLOSED (delegated — `OPEN-FINDINGS.md`'s own preamble: `Status`
closure is standing-delegated to the reviewer lane, substance independently re-verified, never presented
as operator-reviewed). Did not touch the leading `OPEN —`/`CLOSED —` word of any row — this ledger's own
practice (confirmed by reading `24CODE-P3`'s current text, whose leading word is still literally `OPEN`
even though its own body says "row CLOSED" three rounds ago) is append-only narrative, not a rewritten
header; the closing signal is the appended sentence, read in full, not the first word. `P24`'s edit
originally said "`24CODE-P23` closes with it" — caught before committing that `24CODE-P23` was already
closed at r33, independent of the sweep; corrected to say so instead of implying a second closure that
didn't happen.

## 4. A self-inflicted near-miss, named

Wrote a `python3` extraction script to `tmp-extract-rows.py` at the repo root to parse `OPEN-FINDINGS.md`'s
row structure (the table cells are not pipe-splittable naively — prose and code spans inside cells contain
literal `|`). Deleted it before committing, but ran `just tripwire` once while it was still present:
`TestA05_PythonZoning` went **RED** — "Python outside `ingestion/` and the sandbox: `tmp-extract-rows.py`"
(`docs/05-REPO.md` §2, the core is Python-free). Exactly the antipattern this tripwire exists to catch, and
it caught it. Deleted the file, re-ran `just tripwire` clean. Recorded here rather than silently fixed —
the same discipline this role's §6 asks of the builder's holes.

## 5. Integrity checks, after the edits and after the cleanup

```
CGO_ENABLED=1 go build ./...                                        clean
sh scripts/citations.sh --check                                     violations=0 (cited=428, resolving=423)
sh scripts/lineage.sh --check                                       violations=0 (files=453, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                           deterministic subset GREEN
```

## 6. What I did NOT do

- Did not touch `gates/`, `cmd/`, `services/`, `api/`, `core/` — this round is ledger-only.
- Did not run any `mutants.sh --apply*` over `gates/code` or `gates/code-eval` — both are the operator's
  hand's per the ADDENDUM; I only read the sweep file it already produced.
- Did not gate `24CODE-P19`'s residual (the actMu-released-before-shred race). It is real, named, and
  owed — `gates/code/CONTRACT.md`'s own round-15 entry already calls it "reviewer-authored product-test
  seam design, appropriately the next round's own authoring work." That is this unit's next actionable
  reviewer work if `Q-CODE-EVAL`'s own queue is blocked on the hand before then.
- Did not start, or ask anyone to start, `gates/code-eval`'s full sweep or the bake-off run. Both stay the
  operator's hand's, per `TODO-CODE-EVAL.md`.
- Noticed `ops/conductor/STOP` appear mid-round. Per the ADDENDUM: read by the driver between arcs, not by
  me; finished this round exactly as planned.

## 7. Next actionable work

- **This tree's queue is otherwise idle on the reviewer side of `Q-CODE-EVAL`** until the operator's hand
  runs the `gates/code-eval` sweep and then the first real bake-off run — neither is a lane's to start.
- **The `24CODE-P19` shred-race residual** (§2 above) is the one real, un-gated gap left in `gates/code` —
  next round's authoring work if nothing else is unblocked: a pause-the-destroyer lever (same family as
  D-11's pause-the-task lever) inside `cryptoshred.Shred`'s own `Destroy`→`Gone` walk, so a NEW
  `openWorkspace` racing the shred (not the already-certified paused-task-resumes case) has a deterministic
  window to gate.
- `24CODE-P9`'s race half and `24CODE-P21` remain reviewer-first and ungated, unchanged from r39/r40's own
  accounting — lower priority than the residual above (same unit, same acceptance round already open) but
  still outstanding.
