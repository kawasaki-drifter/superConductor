# REVIEW-CODE-r23 — acceptance mutant pass for `G-CODEr`/`G-CODEs`; `24CODE-P14` gated attempt, not shipped

**Tree:** `surface/code`. **Phase:** reviewer, round 23. **Starting point:** `396df0855` (PROVER PASS 5,
`24CODE-P14`) at `HEAD`, dirty only with the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`r22` gated `G-CODEr`/`G-CODEs` (`24CODE-P3` item 3) RED against the unfixed `main()`; `b20` built the fix
green (`CodeMirrorHalf`, wired into the boot sweep and the zeroize composition). Both gates green,
`gates/code/mutants/` had no mutant for either — phase A (§3 of the role prompt): ACCEPTANCE, mechanical.

Separately, the prover's `PROVER PASS 5` (commit `396df0855`) filed `24CODE-P14` (HIGH) against
`codeEngine.revert`: its own unlocked write (the staleness-check loop + `codeagent.Revert` call, both
after `revert`'s `e.mu`-protected lookup releases the lock) races a concurrent `openWorkspace` on the
SAME path exactly the way `apply`'s record-insert step used to — and `24CODE-P12`'s fix (`G-CODEq`,
`bc2660119`) never reached it. HIGH, reviewer-lane, OPEN. Per the addendum's severity rule (§4, "HIGH
before MED before LOW... actionable this arc"), this is the next item to gate once the acceptance above
clears. §3 covers the acceptance; §4 covers the `24CODE-P14` gating attempt and why it is NOT landing
this round.

## 2. Acceptance: `G-CODEr`/`G-CODEs`

Two mutants, each deleting exactly the wiring `b20` added and nothing adjacent:

- **`g-coder-boot-sweep-disabled.sh`** — wraps `main()`'s `cryptoshred.Shred(knowledge.CodeMirrorHalf(
  codeRoot(*runDir)))` boot-sweep call in `if false`, standing in for the ordinary shape of the bug (a
  merge conflict or a stray debug `if false` on one of two back-to-back, near-identical sweep blocks —
  the compute-root sweep sits immediately above it). RED against `TestGCoder_BootSweepReachesAnOrphanedMirror$`.
- **`g-codes-zeroize-half-dropped.sh`** — drops the sixth `shredHalves = append(...)` line (the
  `CodeMirrorHalf` half) from the zeroize composition, standing in for a future reorder/cleanup of the
  six-line append block silently narrowing what zeroize destroys. RED against
  `TestGCodes_ZeroizeDestroysAnOpenMirror$`.

Both verified individually RED first (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`), then
the full unit swept in the foreground to completion:

```
sh scripts/mutants.sh --apply-live gates/code
  ... (all 19 pre-existing mutants, g-codea through g-codeq)
  g-coder-boot-sweep-disabled.sh: RED  (gate TestGCoder_BootSweepReachesAnOrphanedMirror$ caught it, -tags 'gate'; GREEN before the mutation)
  g-codes-zeroize-half-dropped.sh: RED  (gate TestGCodes_ZeroizeDestroysAnOpenMirror$ caught it, -tags 'gate livegate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

21/21 mutants RED, no rot anywhere else in the unit. `24CODE-P3` item 3 is DONE.

**My own error, named:** I ran this `--apply-live` sweep in the background (`run_in_background: true`)
while continuing to edit `gates/code/g_code_test.go` in the foreground for the `24CODE-P14` work below.
`scripts/mutants.sh` temp-commits each mutation and resets the tree as it iterates — its reset silently
discarded my concurrent, not-yet-committed edit to `g_code_test.go` partway through (confirmed: the file
on disk no longer contained the edit once the sweep finished, with no error from either process). No
product/gate file was corrupted — the sweep's own commit/reset cycle only ever touches the one file it
is mutating at a time, and `git status`/`--exam-residue` came back clean afterward — but it cost a full
edit I had to redo. **Lesson for this tree: never edit anything under `gates/` while a `mutants.sh`
apply pass (foreground or background) is running against the same unit.**

## 3. `24CODE-P14` — gated, measured, NOT shipped this round

Attempted a `GCODEt` subtest in `gates/code/g_code_test.go`'s `TestCode`, mirroring `G-CODEq`'s own shape
(swept-delay race fired over real HTTP, reusing `base`/`token`): session 1 applies a real edit
(synchronous, confirmed), then races `POST /v1/code/revert` (session 1's `apply_id`) against a
superseding `POST /v1/code/workspace` on the same path (→ session 2), swept over a delay range.

**The naive check is wrong and I named it before running anything:** "is the file reverted?" over-reports
— the prover's own measurement already says so (480/500 on final content alone vs. 1/500 on the honest
check). A revert that completes entirely *before* the reopen starts is legitimate; session 2 then opens
onto the already-reverted file with no discrepancy. The property that actually distinguishes corruption
is session 2's *own* mirror snapshot — `codeagent.NewMirror` is a real, one-shot `copyTree` at
`sessions.Open` time (verified by reading `services/codeagent/mirror.go`, not assumed), frozen
thereafter since this trial drives no task through session 2. So the check I wrote compares: did
session 2's mirror capture session 1's *applied* content (meaning it opened before revert's write
landed), while the *real* file later reads back something else (meaning revert's write landed after)?
That is the actual desync, and it does not over-report the way a bare content check does.

**Measured, not shipped: this window does not reproduce naturally at this layer, at a trial count this
layer can afford.** Two runs against the real, unfixed handler:

```
7 delays (0, 50µs..1ms) x 3 reps = 24 trials: 0 corruptions
7 delays (0, 5µs..49µs) x 40 reps = 280 trials: 0 corruptions
```

Why, mechanistically, not just "bad luck": `revert`'s unlocked remainder is cheap (one `os.ReadFile` in
the staleness-check loop over a single applied path, one write via `codeagent.Revert`). `openWorkspace`'s
critical section, which must complete its own mirror copy for a hit, is comparatively expensive —
`codeagent.NewMirror` runs `treeSize` (a full tree walk) *and then* `copyTree` (a second walk + the
actual copy) before the mirror has any content to snapshot, and that section holds `e.mu` in its
entirety. On this box, revert's write consistently finishes before `openWorkspace`'s double-tree-walk
even reaches the copy step, regardless of which side the delay sweep favors (confirmed both skewed
toward revert's side and narrowed to the prover's own exact 0–49µs window). This matches the prover's
own finding of a ~1/500 natural rate; 280 trials gives only a ~43% chance of even one hit at that rate,
and the ~8s/24-trial, ~16s/280-trial cost of this harness (each trial drives one real model turn) puts
a 500+-trial sweep at several minutes for an EXPECTED ~1 hit — producing, at best, a gate that is
*flaky* pre-fix (sometimes reads PASS against unfixed code depending on scheduler luck), which is worse
than no gate: a flaky gate can pass its own acceptance mutant round by chance and then certify nothing.

**The prover's own 100%-reproducible method needs white-box access this package cannot have.** Their
forced-sequence replication ran a competing `openWorkspace` to full completion inside `revert`'s own
two steps, using `e.mu`/`e.ws`/`e.applies` directly — unexported fields of `codeEngine` (`package main`,
`cmd/scd`). `gates/code` is `package code`, an external black-box test package exercising only the real
HTTP surface, by design (every other race gate in this unit — `G-CODEp`, `G-CODEq` — is black-box for
the same reason). Writing a white-box test inside `cmd/scd` to get that access would be a SECOND place
for tests to live, the exact antipattern `gates/README.md` names and forbids by name ("Do not create a
second place for tests to live... A second directory was the only possible outcome" — of the one
prior attempt at exactly this). I did not do that.

**Disposition: reverted the `GCODEt` attempt entirely** (confirmed via `git diff --stat` back to clean,
`go vet -tags "gate livegate" ./gates/code/...` clean at the committed baseline) rather than leave a gate
that reads green against the unfixed code. This is the same call `r22` made for `24CODE-P9`'s race-only
half, for the identical reason: "this file does not invent a gate that cannot be shown RED against the
unfixed code." `24CODE-P14` stays OPEN, reviewer lane, HIGH, with this measurement attached — not
downgraded, not closed, and NOT silently dropped from the queue.

## Next actionable work (named, not started this round)

- **`24CODE-P14`** — needs either (a) a MUCH larger trial budget (several hundred to a few thousand
  trials, multiple minutes, still probabilistic — a real cost/value call for whoever picks this up next)
  run and *empirically re-measured* before trusting any hit rate, or (b) a product-side pause lever for
  `revert` the way `G-CODEp`'s fixture has one for `streamTask` (a sentinel the reviewer's gate can use
  to force the ordering deterministically without reading or touching `codeEngine`'s unexported fields) —
  that would need to be a NAMED, reviewer-specified hook in the CONTRACT before the builder could add it,
  the same shape `G-CODEp`'s own pause sentinels already establish as acceptable. Not decided here which
  path to take; recording both because 24CODE-P9's race half has sat ungated since `r14`/`r15` with no
  revisit, and I do not want `24CODE-P14` to silently join it without the next round at least seeing the
  two concrete options.
- **`24CODE-P3` item 6** (`refs[]`/`check_id`) — unchanged from `r22`'s note: needs a `D-item` framing
  before gating.

## Commits

- `gates/code/mutants/g-coder-boot-sweep-disabled.{sh,gate}`,
  `gates/code/mutants/g-codes-zeroize-half-dropped.{sh,gate}` — the acceptance mutants (§2), already
  committed this round (`96c9f8dda`).
- This report. No other files changed — the `24CODE-P14` gate attempt was authored, measured, and fully
  reverted within this round; nothing from §3 ships.
