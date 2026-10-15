# REVIEW-EXP-r3 — `surface/export` tree, round 3: a03 hand-back #2 resolved; `gates/L2.7` mutant pass
accepted — unit DONE

*Tree: `surface/export`. Reads `REVIEW-EXP-r2.md` and `REPORT-EXP-b2.md` first — this round opens with
`REPORT-EXP-b2.md`'s hand-back and "what's next" item 1.*

## What this round did

**1. Resolved the builder's second a03-ledger hand-back (`REPORT-EXP-b2.md`).** The builder built
`services/export` to green against all of `gates/L3.6`'s E1–E9 but could not commit:
`export.NewLocalDestination` and `export.NewShell` are both exported, CONTRACT-frozen (`REVIEW-EXP-r1.md`/
`REVIEW-EXP-r2.md`), and still callerless in production by the CONTRACT's own design — `gates/L3.6/
CONTRACT.md` §3 and the tree addendum both reserve `POST /v1/export`'s wiring for the prepared-diff
channel, out of this round.

Verified independently before acting, not taken on the builder's word:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...
# FAIL — ADDED services/export/NewLocalDestination, services/export/NewShell; 29 -> 31
grep -rn "export\.NewLocalDestination\|export\.NewShell" --include="*.go" . | grep -v "_test.go:" | grep -v "/gates/"
# (no output) — no production caller anywhere, only each symbol's own definition
```

Same governance-precedes-consumer shape the ledger already carries twice for this tree
(`services/classification/NewScheme`, `UnknownMark`, r2). Added both to `a03Ledger` in
`gates/antipattern/g_a03_ledger_test.go` with their own recorded reason, re-ran, green:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...
# ok — "the standing zero-production-caller set is unchanged at 31 entries"
```

Confirmed the fix actually unblocks the tree, not just the one test, with the same check the builder's
report named as the thing blocking every commit from this role:

```
just tripwire
# TRIPWIRE: deterministic subset GREEN — every line printed its own observed count (full run, foreground)
```

Committed alone (`798e0c388`) — only `gates/antipattern/g_a03_ledger_test.go`, nothing under
`services/export/` or `core/auth/`, per the addendum's "stage only your own lane's paths, by name" rule.
The builder is right to have handed this back a second time rather than routing around `guard-bash.sh`;
recorded here as confirmation, not just correction, per this role's own rule that the builder's correct
calls are worth saying so.

**2. `gates/L2.7` — the owed mutant pass, `CONTRACT.md` §5's three recorded mutants.** `gates/L2.7` has
been fully green against committed `HEAD` since the builder's round-2 commit (`b0e20df20`,
`REPORT-EXP-b2.md` confirmed `G-L27-c1-wire`/`G-L27-c5-mutate` green against that commit); `gates/L2.7/
mutants/` was still empty. That is phase A of this role's own protocol (§2) — acceptance, not gating —
and it is now done:

| mutant | what it patches | gate | result |
|---|---|---|---|
| `g-l27-c3-max-to-min` | `Scheme.Max`: min-search replaces max-search (`docs/02` L2.7's own named mutant) | `TestG27c3_MaxIsMonotone` | RED (green before) |
| `g-l27-c2-failclosed-swallowed` | `Resolve`'s no-mark branch: `(Unmarked, nil)` instead of `("", ErrNoMark)` | `TestG27c2_NoMarkRefuses` | RED (green before) |
| `g-l27-c4-fallthrough` | `Resolve`: an out-of-scheme `machineMark` falls through to `operatorMark` instead of refusing | `TestG27c4_MachineMarkWinsOrRefuses` | RED (green before) |

```
sh scripts/mutants.sh --apply-all gates/L2.7
# MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**One of my own mistakes, named.** `g-l27-c4-fallthrough.sh`'s first draft asserted "exactly 1 remaining
`ErrOutOfScheme` site" over the *whole file* after mutation — and failed to apply, reporting 2 sites
found. The mutation HAD applied correctly; my check was wrong, because `Scheme.Max` (a different
function) has its own, unrelated `ErrOutOfScheme` return that the unmutated `Max` already contains —
my check conflated the two. Fixed by scoping the count to `Resolve`'s own body (`awk` isolating the
function) before re-running; re-ran and it passed on the real mutation. This is exactly the risk this
role's protocol names — "you are subject to the same rule… three of the first ten mutants were the
reviewer's and were broken" — caught by re-reading my own failure rather than assuming the mutant was
sound because I wrote it.

Confirmed the product file was left byte-identical after the full pass (restore verified, not assumed):

```
git diff --stat services/classification/      # (empty)
```

**`gates/L2.7` (classification at ingest) is ACCEPTED — DONE.** Gates green against committed `HEAD`,
all three recorded mutants caught, product file unchanged by the pass. Committed as `fdb58e14c`
(`gates/L2.7/mutants/` only).

## Verification run this round

```
CGO_ENABLED=1 go build ./...                                           # clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.7/...             # ok, against committed HEAD
sh scripts/citations.sh --check                                        # CENSUS: cited=420 resolving=415 declared=0 violations=0
sh scripts/lineage.sh --check                                          # files=416 json-bindings=11 violations=0
sh scripts/mutants.sh --exam-residue                                   # clean, no output
just tripwire                                                          # deterministic subset GREEN (run before the a03 fix landed, and again implicitly by the pre-commit hook on each commit this round)
```

`just tripwire`'s prior three-time `/Volumes/sc-*` scratch-contention symptom (`REVIEW-EXP-r1.md`,
`REPORT-EXP-b1.md`, `REVIEW-EXP-r2.md`) did **not** recur this round — `seal-persistent-custody-decision`
ran green. Fourth data point toward "intermittent shared-machine contention, not a standing fault of this
tree's work" — still not this tree's to chase either way.

## Why `gates/L3.6`'s mutant pass is explicitly NOT this round's, even though `services/export` is
sitting in the tree, built and green

`REPORT-EXP-b2.md`'s own "what's next" ordered the builder's commit BEFORE the reviewer's real mutant
pass, and having now read `scripts/mutants.sh`'s own mechanism closely (not assumed), that ordering is
load-bearing, not just tidy sequencing:

- `--apply-all`/`--apply`'s whole restore mechanism (`snapshot_dirty`, `restore_tree`, the `pre_sig`
  no-op check) operates on `git diff HEAD` — **tracked** content only (`tree_sig`'s own header: `git
  status --porcelain --untracked-files=no`, deliberately). `services/export/export.go` is currently
  **untracked** (never `git add`-ed). A mutant that edits it in place would not appear in `git diff HEAD`
  before OR after the mutation, so the runner's own no-op detector would most likely read the mutation as
  "changed nothing" and fail the pass outright — and, more importantly, `restore_tree`'s repair path is
  keyed off that same tracked-diff list, so if anything DID go wrong mid-pass there is no mechanical
  guarantee the runner would even attempt to put the file back. For a file that exists ONLY on this
  disk, with no commit to fall back to, that is not a theoretical risk worth running past: it is an
  untracked, un-backed-up, builder-authored implementation with no `git checkout` to recover it.
- I verified this tree's own copy of `scripts/mutants.sh` was checked, not assumed from memory, by
  re-running the already-committed `gates/L2.7` pass FIRST (safe: that unit's product file,
  `services/classification/classification.go`, is committed) specifically to see whether an unrelated
  dirty/untracked file elsewhere in the tree (`services/export/`, `core/auth/auth.go` both still dirty at
  the time) got touched. It did not (`git status --short` before/after identical on those two paths) —
  which is reassuring evidence the mechanism behaves as designed for ALREADY-TRACKED dirty files, but
  that is a different case from mutating an UNTRACKED file directly, which the design explicitly does not
  cover (`tree_sig`'s own comment: "an untracked path is not restore_tree's responsibility").

So: the builder commits `services/export/` first (now unblocked — the a03 row landed), and the real
`gates/L3.6` mutant pass (`g-l36-e1-confirm-bypassed` at minimum, against REAL code now that `Shell.
authorize` exists; `g-l36-e4-max-to-min` and `g-l36-e3-unknown-dropped` were already demonstrated sound
against the reference `RenderFunc` at r2-authoring time, per `CONTRACT.md` §7, and do not need
re-demonstrating against a concrete renderer that this unit's design never asked the builder to write)
runs next round, against committed `HEAD`, exactly as `gates/L2.7`'s pass just did.

## Holes

- **Whether `services/export` is "done" with zero concrete `RenderFunc` ever written** (`REPORT-EXP-b2.md`
  HOLES) — unresolved, carried forward. `Shell` takes `RenderFunc` as a constructor argument by design
  (`CONTRACT.md` §2); no gate in this unit requires a concrete PDF/A writer to exist. This is an
  acceptance-reading question for next round, not a new hole.
- **`H-L36-home`, `H-L36-live-mount`, `H-L36-pdfa-conformance`, `H-L36-operator-id-derivation`** (r1/r2,
  unchanged) — still open, none block the builder's commit.
- **No prepared diff for `POST /v1/export`'s `docs/07` row** (`REPORT-EXP-b2.md`) — still not written;
  nothing in `gates/L3.6` requires it yet.
- **`gates/L3.8` FAILED when the builder independently re-ran it this round** (`REPORT-EXP-b2.md`) —
  confirmed out of this tree's scope (main tree's `24L38-P2`/`P3`/`D-29`), not re-verified here; not this
  tree's to act on.

## What's next (not this round)

1. **Builder**: `git add core/auth/auth.go services/export/ REPORT-EXP-b2.md && git commit` — the a03
   row that blocked this landed (`798e0c388`); `just tripwire` should now be fully green on a commit
   attempt. Then confirm `G-L36-*` green against committed `HEAD` (the same clone-HEAD check
   `REPORT-EXP-b2.md` already ran against the dirty tree).
2. **Reviewer, once `services/export` is committed**: the real `gates/L3.6` mutant pass —
   `sh scripts/mutants.sh --apply-all gates/L3.6`, foreground, to completion. At minimum
   `g-l36-e1-confirm-bypassed` against the real `Shell.authorize`; `e4`/`e3` are already demonstrated
   against the reference `RenderFunc` (re-pointing the checker at a concrete renderer is moot — none
   exists by design) — record that reasoning in the acceptance review rather than silently skipping the
   two mutants.
3. Once both units are accepted, the operator's "coming home" merge (`ops/conductor/EXPORT-TREE.md`) is
   next — not this loop's.
