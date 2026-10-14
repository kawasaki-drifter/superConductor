# REVIEW-CODE-r70 (surface/code) — close `24CODE-P49` (re-rotted by D-18/D-20), file `D-C12` for `24CODE-P51`

**Tree:** `surface/code`. **Phase:** reviewer, round 70. **Starting point:** `3dec87913` (PROVER PASS 19,
filed `24CODE-P51`, cleared D-18). `DECISIONS-PENDING.md`'s OPEN section was empty; `D-C11`'s own order
("(1) first... then (2) and (3) in the same or next arc") has item (1) done (`r69`/`b67`, `G-CODEay`
green) — items (2)/(3) are the next already-ruled, actionable reviewer work in this tree's queue.

## 1. Orientation

Before touching items (2)/(3), ran this tree's own standing rule (`ops/conductor/ADDENDUM.md` §0,
`24CODE-P29`): "every round that follows a builder commit touching `cmd/`, `services/`, `api/` or
`core/`, run `--verify-applies gates/code`." Two product commits had landed since `r68`'s own re-anchor
of `24CODE-P49` (`af5a214a5`): `b67` (D-20 lever) and `b68` (D-18, the zeroizing flag + narrowed
`actMu`). Ran it fresh rather than trusting `r68`'s prior fix — it found **4 rotted anchors**, not 0.

## 2. What I found

`sh scripts/mutants.sh --verify-applies gates/code` reported `g-codeae-zeroize-skips-close`,
`g-codeag-zeroize-skips-wait`, `g-codeai-openworkspace-identity-before-actmu`, and
`g-codeaj-shrink-span-to-destroy` all ROTTED. Read `cmd/scd/main.go` and `cmd/scd/code.go` against each
mutant's own anchor to find out why, rather than guessing:

- **`g-codeae`/`g-codeaj`** both anchored on the same now-gone shape in `main.go`'s `shredEffect`:
  `unlockActMu := s.codeAgent.endSessionForZeroize(); defer unlockActMu()`. D-18 (`b68`) removed this
  entirely — `endSessionForZeroize` no longer returns an unlock func; it locks/unlocks `actMu` plainly
  like every other entry point, and a NEW `clearZeroizing()` (deferred in `shredEffect`, after the whole
  `cryptoshred.Shred` call returns) is what actually releases `actMu` now, paired with a new `Destroy`
  wrapper on the code-mirror half that acquires it.
- **`g-codeag`** anchored on `endSessionForZeroize`'s old `handedOff`-flag unlock-defer pattern (the D-13
  shape), also removed by D-18's simpler plain Lock/defer-Unlock.
- **`g-codeai`** anchored on `openWorkspace`'s top, starting at `actMu.Lock()` through the D-10
  `checkRunning` check — D-18 inserted a new, unconditional `zeroizing`-flag refusal block between those
  two points (obligation 1: "refuse on the flag FIRST, before anything else below"), breaking the
  anchor's exact-match.

Two of these four (`g-codeae`, `g-codeag`) are two of `24CODE-P49`'s own originally-named five, re-rotted
a SECOND time by commits that landed AFTER `r68`'s fix. The other two (`g-codeai`, `g-codeaj`) are new —
`24CODE-P49` never named them, because they were still applying cleanly when the hand's sweep that filed
P49 ran (`bf8b3a443`, before D-18/D-20). The other three of P49's five (`g-codea-token-leak`,
`g-codeak-drop-max-tokens`, `g-codes-zeroize-half-dropped`) are unaffected by D-18/D-20 and still apply.

## 3. What I did

Re-anchored all four against the current source, same mutation intent each time — a rotted anchor is
never "fixed" by weakening what it mutates:

- **`g-codeae`**: guard the plain `endSessionForZeroize()` + `defer clearZeroizing()` pair behind
  `if false` instead of `if s.codeAgent != nil` — the session never ends, same as before.
- **`g-codeag`**: `if e.checkRunning || e.taskCheckRunning {` → `if false {` — zeroize never waits for an
  in-flight jailed run, same as before.
- **`g-codeaj`**: this one needed actual reasoning, not just a mechanical re-point. The named property
  ("actMu held through Gone, not released right after Destroy") now lives in the NEW `Destroy`/`Gone`
  wrapper pair in `main.go`, not in `shredEffect`. I first worried the `zeroizing` flag alone (D-18's own
  new primary guard) might make a shrunk-span mutation unobservable — if the flag refuses a concurrent
  `openWorkspace` regardless of `actMu`, does the lock's own span still matter? Traced it by hand before
  writing the mutant: `openWorkspace`'s very first line is `e.actMu.Lock()`, UNCONDITIONALLY, before it
  ever reads the `zeroizing` flag — so if the `Destroy` wrapper's span is shrunk (lock, then immediately
  `defer Unlock()` at the wrapper's own return, before `Gone`'s pause lever runs), a concurrent
  `openWorkspace` call can acquire `actMu` and answer WHILE `Gone`'s pause is holding, which is exactly
  what `GCODEaj_openworkspace_cannot_register_mid_shred`'s `select` treats as failure (`case wsRes :=
  <-wsCh:` fires on ANY answer during the pause window, not only a `200`). Reasoning confirmed, not just
  assumed, by the mutant's own RED result below. Mutation: add `defer s.codeAgent.actMu.Unlock()` right
  after the `Destroy` wrapper's `Lock()`.
- **`g-codeai`**: the most involved. Its anchor now spans `openWorkspace`'s new, longer top (through the
  `zeroizing` block, the `checkRunning` block, the `taskCheckRunning` wait, and the identity re-check at
  the end) — too long and too easy to transcribe wrong by hand. Generated the anchor AND the replacement
  programmatically: pulled the exact current source via `python3`'s `repr()` (so every tab and em-dash
  is byte-exact, not retyped), then built the replacement by moving the identity-comparison block
  (`supersedes` vs. `sessionID`) from after the `taskCheckRunning` wait to immediately before it, same
  structural move as the original mutant made against the old code shape. **Caught a real mistake before
  it shipped:** a first, hand-typed draft of this same file used plain ASCII `--` in several comments
  where the real source has an em-dash (`—`) — `grep`-confirmed on the real file after noticing the
  `repr()` dump showed `—`, not `--`, in those spots. That draft would have rotted on arrival (anchor
  count 0). Rebuilt via the programmatic round-trip instead and verified `anchor` appears in the real
  file exactly once, for all four mutants, before running anything.

**Verified every mutant individually, in the foreground**, per `ops/conductor/ADDENDUM.md` §0 (committed
the four `.sh` files first, `e76116e36`, before any `--apply`):
`g-codeae`/`g-codeag`/`g-codeaj` — RED, GREEN before, on the first trial each. `g-codeai` — its own
header already names it empirically ordering-dependent (the `24CODE-P39` finding, "a mutant that is RED
on some runs and VACUOUS on others is deleted, not kept," with a named 5/5-consecutive-trials lever).
Ran it: **RED, RED, RED, RED, RED — 5/5.** Tree confirmed clean after every trial
(`git status --porcelain -- gates cmd services api core scripts superConductor`). `sh scripts/mutants.sh
--verify-applies gates/code` now reports **all 73 recorded mutants apply, 0 rot**.

Recorded the full repair in `gates/code/CONTRACT.md` (round 35/r70) and closed `OPEN-FINDINGS.md`
`24CODE-P49`'s `Status` to `CLOSED` (`delegated`) with the complete, honest account — including the part
where my own fix covers two mutants P49 never named. Did not re-run the operator-hand's full RED/GREEN
sweep (`ops/conductor/ADDENDUM.md` §0 reserves that to the hand); named it as the remaining step in both
the CONTRACT entry and the `OPEN-FINDINGS.md` closure.

Full build/integrity suite re-run clean after: `CGO_ENABLED=1 go build ./...`,
`sh scripts/citations.sh --check` (violations=0), `sh scripts/lineage.sh --check` (violations=0),
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` (ok). `OPEN-FINDINGS.md`'s line
count unchanged (446 before and after — the edit replaced one row's Status cell in place, no lines
added or removed).

## 4. `24CODE-P51` — filed `D-C12`, did not gate it directly

`24CODE-P51` (HIGH, filed by the prover pass 19, same starting commit) measured that `edit`'s
`data: null` (present key, JSON `null` value) bypasses D-19's own presence check and silently empties a
file — `G-CODEax`'s five subtests all vary key ABSENCE, none sends a present key with a `null` value, so
the accepted, frozen gate never saw this shape. Per `docs/03-METHOD.md` §6 ("a frozen gate's change needs
a recorded reason") and this tree's own standing practice for this unit's prior HIGH findings (`P47`,
`P48`, `P41`, `P50` each got a `D-C` ruling fixing gate ids/scope/priority before any gate was written),
I filed `D-C12` in `DECISIONS-PENDING.md` rather than widening `G-CODEax` myself — recommending option 1
(widen `G-CODEax`'s own property in place, one new subtest, the prover's own stated fix shape: refuse any
parsed-non-string JSON value at `data`, not just an absent key), sequenced behind `D-C11` items (2)/(3)
in priority. Did not gate it directly; that is the ruling's call, not mine, under this tree's "proposer
never equals decider" rule.

## 5. What I did NOT do this round

`D-C11` items (2) (`G-CEVAL-g` — the driver records `status`/`detail`, closes the session after every
task, sends `supersedes` when one is still open) and (3) (the provisioning gate's multi-layer-manifest
fixture) are still open, already ruled, and are the next actionable reviewer work in this tree once a
fresh round picks them up — not attempted this round. The rot in `gates/code` was higher-priority:
exam integrity (a rotted mutant certifies nothing) affects every unit in this file, including the one
items (2)/(3) would extend, and `--verify-applies` is cheap to run and expensive to skip (this is the
third time rot has reached a hand sweep uncaught — `P29`, `P38`, now this). Naming both items here so
they are not silently dropped.

## 5a. Correction — `D-C12` was already moot when filed

A concurrent operator's-hand session landed `6cbc58323` ("ADDENDUM — `24CODE-P51` folds into `D-C10`")
at 22:30:08, BEFORE this round's own first commit (`e76116e36`, 22:43:13) — but AFTER this round's own
orientation `git log` read, which is why it was missed and `D-C12` was filed proposing a question
already ruled. Caught it myself, after the fact, by re-running `git log --oneline -5` before writing this
report and finding a commit between my starting point and my own first commit that I had not read.
The ruling matches `D-C12`'s own recommended option 1 in substance (null folds into D-C10 as an absent
value, same unit, no new gate id) — no conflict, but leaving `D-C12` as a live OPEN question would have
misstated the state to the next pass. Retracted it in `DECISIONS-PENDING.md`, pointed at the real ruling.
**Lesson for whoever next hits this: re-check `git log` immediately before committing in a tree this
addendum itself calls "one machine, two loops" — an orientation read from the start of a long round can
go stale mid-round.**

## 6. The builder's prior holes

`REPORT-CODE-b67.md`/`b68.md` are this round's immediate predecessors; neither named an open hole for the
reviewer beyond what `D-C11`/D-18's own build already closed. Nothing outstanding from either to resolve
here.

## 7. My own errors, named

The first attempt at `g-codeai`'s re-anchor — hand-typed, not generated — used ASCII `--` in several
comment lines where the real source has an em-dash. Caught before any commit or `--apply` run by
diffing the drafted anchor's `repr()` against the real file's and finding a mismatch, not by the
mutant failing at runtime. Rebuilding programmatically from the start (for all four, not just the one
that first went wrong) was the actual fix, not "proofread harder" — the same class of error this file's
own round-21 correction (`G-CODEai`'s close/switch race, measured backwards twice before a third
measurement caught it) warns about: trust the measurement over the retyped transcription.
