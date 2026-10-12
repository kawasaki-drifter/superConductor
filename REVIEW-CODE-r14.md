# REVIEW-CODE-r14 — acceptance mutant pass: `G-L39-C6g` and the five wire routes
`G-CODEh`–`G-CODEl`; two mutant-authoring bugs found and repaired

**Tree:** `surface/code`. **Phase:** reviewer, round 14. **Starting point:** a working tree
already carrying six uncommitted mutant pairs (`m-c6g-no-byte-compare`, `g-codeh`…`g-codel`) from
an interrupted prior session — `TODO-L3.9.md`'s own next-round item, written but never run or
committed. This round finished that work rather than re-deriving it, per r13's own precedent for
landing already-correct prior work honestly.

## 1. Verified the six pre-existing mutants against current source before touching anything

Read `services/codeagent/changeset.go` and `cmd/scd/code.go` directly and confirmed every mutant's
anchor text matches byte-for-byte (no rot): `m-c6g-no-byte-compare` against `Revert`'s byte-compare
block; `g-codeh` against `status()`'s final return; `g-codei` against `handleCodeCheck`'s error
branch; `g-codej` against `readFile`'s `case "workspace"`; `g-codek` against `apply()`'s return
statement; `g-codel` against `revert()`'s wiring-level tamper check. Committed them first
(`058e5242c`), per the ADDENDUM's standing rule (commit `gates/` edits before any `mutants.sh
--apply*`, or an aborted apply over a dirty `gates/` tree strands the exam-worktree-active marker).

## 2. Bug found and fixed: `m-c6g-no-byte-compare` broke compilation

`--apply-all gates/L3.9` reported `GATE DID NOT EXECUTE under the mutant — 0 tests ran`. Not a
rotted anchor (the anchor matched) — the REPLACEMENT (`_ = curBytes // MUTANT...`) dropped the only
use of `bytes.Equal` in the file, leaving the `bytes` import unused, which fails `go build` and so
`go test` matches zero tests, exactly the runner's own "false green the whole regime exists to
prevent" case, correctly refused rather than counted. Verified by hand: applied the mutation via
`Edit` (not the script, to study it safely), confirmed `go build` fails with `"bytes" imported and
not used`, reverted, then fixed the mutant's replacement to `_, _ = curBytes, bytes.Equal` (keeps
both names referenced, changes nothing else) and re-verified: builds clean, and
`TestGL39C6g_RevertRefusesTamperedApply` goes RED with the expected tamper message. Committed the
fix separately (`55923c5f9`) — not folded into round 1's commit, so the repair is visible as its
own act, per this role's "say so when you are wrong" rule.

## 3. Bug found and fixed: `g-codej`/`g-codek`/`g-codel`'s `.gate` patterns broke the test's own
shared state

`--apply-live gates/code` reported `g-codej`/`g-codek` as **INCONCLUSIVE** (baseline already
failing: `no open session named "" — register a workspace first`) and `g-codel` as **VACUOUS**
(baseline passed but the target subtest SKIPPED). None of these are product defects — confirmed by
running the full suite directly (`go test -run TestCode -v ./gates/code/`): 17/17 PASS, clean.

Root cause: `TestCode` is ONE test function whose subtests share state via closure variables —
`sessionID` is assigned inside `t.Run("GCODEh_workspace_and_session_after_registration", ...)`,
`applyID` inside `t.Run("GCODEk_apply_writes_exactly_the_diffed_bytes", ...)`. `go test -run`
selectively executes ONLY the matching `t.Run` closures; a narrow pattern like
`TestCode/GCODEj_file_pane_workspace_side_withholds_the_edit$` skips the earlier closures that
assign those variables, so later subtests that reference them run with `sessionID=""`/`applyID=""`
— the FIRST two subtests then genuinely 422/skip, independent of whatever the mutation does.
`G-CODEh`'s and `G-CODEi`'s own narrow patterns happen not to hit this: `G-CODEh`'s target subtest
is literally the first (before any registration), and `G-CODEi_off_enum_check_id_refused`'s
assertion (`if status == 200 { Fatal }`) holds whether the session is real or empty, so it
certifies the mutant either way — not a design to imitate, just confirmed harmless by checking.

Fixed by widening `g-codej`/`g-codek`/`g-codel`'s `.gate` files to the top-level `TestCode$`, so
every `t.Run` executes in its normal sequence and the closures that assign `sessionID`/`applyID`
run before the subtests that need them. Documented the reason inline in each `.sh`'s header comment
so a future reader does not "fix" the pattern back to the narrower, more-obviously-targeted form.
Committed separately (`f43d05220`).

## 4. The sweep — foreground, to completion, both units, both modes

```
sh scripts/mutants.sh --apply-all gates/L3.9     -> MUTANT PASS (PARTIAL): 19 RED, 2 livegate DEFERRED
sh scripts/mutants.sh --apply-live gates/L3.9    -> MUTANT PASS: every recorded mutant RED (21/21)
sh scripts/mutants.sh --apply-live gates/code    -> MUTANT PASS: every recorded mutant RED (10/10)
```

All previously-certified mutants in both units stayed RED — no rot introduced by this round's own
edits. `G-L39-C6g` (`24CODE-P5`) and `G-CODEh`–`G-CODEl` (`24CODE-P3` item 1, the five wire routes)
are now both green AND mutant-certified. `gates/code`'s own remaining gap (`G-CODEj`/`k`/`l`'s
staleness/tamper-check mutants only drive ONE actor per call, per `AUDIT-CONFORM-2026-10-12B-CODE.md`
and `24CODE-P9` below) is unaffected by this round — it is the next finding, not this one's gap.

## 5. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=403 resolving=398)
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

## 6. Read `24CODE-P9` (HIGH, filed by the prover, `d178bfc77`) — not gated this round, named here
so the next round starts from a decision, not a re-read

`services/codeagent/changeset.go`'s `Files`/`Apply` read mirror content directly
(`confine(m.root,...)` + bare `os.ReadFile`), bypassing the `Mirror.mu`/`m.closed` generation lock
`G-L39-C13d` added to `WriteFile`/`Remove`/`Close` — the same unguarded-read class, one layer over,
never in that mutant's call graph. Two distinct properties, confirmed by reading the code directly
(lines cited below are current, re-checked against `HEAD`):

- **Deterministic, no race needed** (`changeset.go:206`): `Apply` calls `cs.Files(m)` once, up
  front, over the *entire noted set* — not just the requested `paths` — so one unrelated noted
  path's unreadable mirror entry aborts the WHOLE call before the per-path loop (which DOES refuse
  independently, line 216 on) ever runs. `Apply`'s own doc comment ("refusing... independently,
  before anything is written for that file") is false by construction for this case. Session-
  lifetime blast radius once triggered: `Files(m)` is recomputed over the full noted set on every
  subsequent call, so every future `apply` for that session fails, including requests that never
  name the broken path.
- **Race-only** (`changeset.go:98-104`, `263-266`): both direct mirror reads sit outside any lock,
  so a concurrent `Mirror.Close`/`Remove` (the same class `24CODE-P4` already named for
  `streamTask`, now reachable via `apply`/`revert`'s own wiring which drops `e.mu` before calling
  into `codeagent.Apply`/`Revert`) can race either read. The prover's own goroutine races (20000
  trials/5 files, 500/60 files swept) did not land the worse shape (a partial write silently
  discarded) — recorded honestly as not-reproduced, not cleared.

This is squarely this unit's next reviewer-lane work (`Q-L3.9` is still the tree's active queue
entry; a HIGH inside it outranks starting `Q-L5.8`/`Q-CODE-EVAL`). Not started this round — this
round's time went to landing the already-written acceptance mutants (§1–§4) and diagnosing their
two authoring bugs (§2–§3) honestly rather than rushing a new gate in what remained. **Next round:**
gate the deterministic property first (it reproduces with no race and is the one `Apply`'s own doc
comment contradicts) — likely as an extension of `G-L39-C6` (a request for an untouched, healthy
path must not be refused by an unrelated noted path's own defect) — and record the race property's
gate as a separate, explicitly-probabilistic item if a deterministic reproduction is not available,
rather than silently dropping it for being harder.

## Where prior rounds, and the operator, were right

- `TODO-L3.9.md`'s own framing of the acceptance mutant pass as "not mine to do this round" (the
  builder's) held exactly as stated — nothing in this round needed the builder to re-touch
  anything; the fix was entirely in the mutants themselves.
- `AUDIT-CONFORM-2026-10-12B-CODE.md`'s verdict ("the five wire routes' gates were authored and
  verified RED before the routes existed... no report claims their acceptance mutant pass has run")
  held precisely — this round is exactly the step it named as outstanding, not a re-derivation.
- The operator's own concurrent commit (`f6c628e90`, `TODO-L5.8.md`) landed cleanly alongside this
  round's commits with no collision, confirming the ADDENDUM's "stage only your own lane's paths by
  name" rule is sufficient on its own, without needing to serialize around a shared working tree.

## My own errors, named

- The two mutant-authoring bugs in §2–§3 were not mine (authored by whatever ran before this
  session), but I want to record precisely what I verified before trusting them: I read every
  anchor against current source (confirming no ROT) but did not, in that first pass, actually
  execute any of the six mutants by hand before running the full sweep — the sweep itself is what
  surfaced both bugs. A faster diagnosis next time: hand-run each new mutant individually
  (`sh scripts/mutants.sh --apply gates/<unit>/mutants/<name>.sh`) before the first `--apply-all`,
  the way `REVIEW-CODE-r5.md` describes doing for its own eleven.

## Commits

`058e5242c` (author the six mutants, verified not-rotted), `55923c5f9` (fix `m-c6g`'s unused-import
bug), `f43d05220` (fix `g-codej`/`k`/`l`'s `.gate` patterns). `f6c628e90` is the operator's own,
landed concurrently, not mine.
