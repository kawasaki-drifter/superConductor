# REVIEW-CODE-r18 — accept `G-CODEm`/`G-CODEo` (mutant pass); gate `24CODE-P11` (`G-CODEp`)

**Tree:** `surface/code`. **Phase:** reviewer, round 18. **Starting point:** `6b933e483` (b16) at
`HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`b16` (`d8f29df50`, `7d9ad848a`) greened `G-CODEm` and `G-CODEo` — r17's gates for `24CODE-P10` —
against the real handler: `applianceForbiddenPaths` now takes `storeRoot`/`appRoot` explicitly,
`writeCodeWorkspaceRefusal` answers the 422 with `{error, refusal}`, and `streamTask` stamps the
terminal result with the real session id. `gates/code/mutants/` had no mutant for either gate — Phase
A, acceptance (`PROMPT-REVIEW.md` §2).

## 2. Mutant pass

Four mutants, `gates/code/mutants/g-codem-*.sh` and `g-codeo-*.sh`, against `cmd/scd/code.go`:

- **`g-codem-store-root-not-forbidden.sh`** — drops the `storeRoot` append from
  `applianceForbiddenPaths`, reproducing the model-store half of `H-code-j`'s original defect. The
  registration still 422s (the mirror's own size cap still catches the 118 GB walk), but with the
  UNRELATED code `"over-cap"` instead of `"appliance-path"` — exactly the proxy failure this gate
  exists to catch, now produced by deleting the fix rather than reasoned about. Narrow gate
  (`TestCode/GCODEm_workspace_refuses_the_model_store_root$`): the subtest computes `storeRoot` itself
  via `inference.ResolveStoreRoot()`, independent of any earlier `t.Run`'s closure state.
- **`g-codem-app-root-not-forbidden.sh`** — the same drop, one parameter over, for `appRoot`. Same
  reasoning, same narrow pattern on the app-root subtest.
- **`g-codem-refusal-code-dropped.sh`** — drops the `ErrAppliancePath` case from
  `writeCodeWorkspaceRefusal`'s switch, so a genuine appliance-path refusal reaches the wire with
  `refusal:""` instead of `"appliance-path"`. The 422 status alone is untouched by this mutation —
  which is the whole reason `G-CODEm` asserts the closed code, not just the status (the same lesson
  `g-codeg`'s own CONTRACT amendment already recorded for this unit: a status-only check reads green
  for the wrong reason). Narrow gate, same subtest as the store-root mutant.
- **`g-codeo-session-not-stamped.sh`** — reverts `streamTask`'s result event to the original hardcoded
  `Session: ""`. Broad gate (`TestCode$`), matching `g-codej`/`g-coden`'s own recorded reason:
  `sessionID` (what the subtest compares against) is minted inside an earlier `t.Run`
  (`GCODEh_workspace_and_session_after_registration`); a narrower pattern skips that subtest, leaves
  `sessionID` at `""`, and the comparison would FAIL against the real session id even on the
  UNMUTATED baseline — INCONCLUSIVE, not a real RED.

I considered, and did not write, the third mutant `OPEN-FINDINGS.md:405` names for this row ("move
the appliance-path check after the size walk"): that ordering lives inside
`codeagent.NewWorkspace`/`Sessions.Open`'s call sites (`cmd/scd/code.go:404,412`, the two-call
sequence `openWorkspace` already has to run in that order because `Open` takes `ws` as an argument
`NewWorkspace` produces), and the deeper ordering guarantee inside `NewWorkspace` itself is
`gates/L3.9`'s own frozen territory, inherited whole by this unit (CONTRACT.md's own scope note). The
forbidden-set wiring my first two mutants reproduce is this unit's own practical regression surface;
reordering `NewWorkspace`/`Open`'s call sites in `code.go` directly is not possible without breaking
the data dependency between them, so there is no adjacent "real bug" shape to mutate into at this
layer.

```
sh scripts/mutants.sh --apply-live gates/code   (foreground, to completion)
  g-codem-app-root-not-forbidden.sh:     RED (GREEN before)
  g-codem-refusal-code-dropped.sh:       RED (GREEN before)
  g-codem-store-root-not-forbidden.sh:   RED (GREEN before)
  g-codeo-session-not-stamped.sh:        RED (GREEN before)
  [+ 13 pre-existing mutants, all RED, GREEN before — no rot]
MUTANT PASS: every recorded mutant made its gate RED.
```

`G-CODEm` and `G-CODEo` are DONE. `gates/code/CONTRACT.md`'s Change log records this pass.

**Commit discipline note:** per this tree's own standing rule (`ops/conductor/ADDENDUM.md` §0 — a
dirty `gates/` directory at apply time leaves the `exam-worktree-active` marker and jams every commit
in this tree), the four new mutant files were committed (`deb568a4c`) BEFORE running
`--apply-live`, not after.

## 3. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=407 resolving=402)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

## Where the builder was right

`b16`'s own `REPORT-CODE-b16.md` names the exact collision the first pass at `applianceAppRoot`
missed — `scripts/run.sh` builds the fixture binary INTO the run dir, so the naive fallback ("the
directory holding the executable") collapsed onto an entry `applianceForbiddenPaths` already
forbids on its own, leaving the clone directory itself unforbidden and falling through to the
mirror size cap — the SAME proxy failure `H-code-j` named, reproduced a second time, at one level
removed, exactly as the builder's report describes. This round's `g-codem-app-root-not-forbidden`
mutant exercises that same collision-aware fallback leg directly (it is, by construction, the only
leg this harness can reach — CONTRACT.md's own "What G-CODEm/G-CODEo cannot see").

## My own errors, named

- First draft of the mutant pass considered a fifth mutant that made `handleCodeWorkspace` refuse
  every registration unconditionally, to exercise the "both halves" principle against the
  accept-control subtest (`GCODEm_workspace_accepts_a_fresh_directory`). Dropped it: the only way to
  make that mutation land with the mutant's true cause observable is to short-circuit before
  `openWorkspace` is even called, which also breaks the FIRST workspace registration at the top of
  `TestCode` (not inside any `t.Run`) — so the `.gate` pattern would go RED for the right mutation but
  the wrong proximate reason (a `t.Fatalf` in the test's own setup, before any subtest runs), the same
  shape `g-codej`'s own CONTRACT text warns reads as INCONCLUSIVE rather than a clean RED. The accept
  control itself is already exercised and currently green; no mutant in this pass defeats it, and I am
  recording that as a gap rather than papering over it with a mutation whose RED would not mean what
  it claims to mean.

## 4. `24CODE-P11` — gating `H-code-f`'s discharge

While the acceptance above was in flight, the operator's session hand committed `c335c6db8`, ruling
the `24CODE-P7` fork (does `24CODE-P4` close with `H-code-f` as a residual, or stay open?) and filing
`24CODE-P11`: `24CODE-P4` stays OPEN until a gate observes `streamTask`'s `e.session == session`
re-check actually FIRE — "a check on the record that nothing has seen run is a claim, not a
property" — and names the lever: the mid-task pause goes in the gate build's fixture model
(`cmd/scd/code_gate.go`), never in shipped code. That makes `24CODE-P11` the highest-severity
actionable item the instant it exists (`ops/conductor/ADDENDUM.md` §4), exactly the same shape r17
found with `24CODE-P10` — so this round does both: accept `G-CODEm`/`G-CODEo` (above), then gate
`24CODE-P11`.

**`G-CODEp` (C9, C11, C13)** — frozen in `gates/code/CONTRACT.md`'s new gate-table row and `TestCode`
amendment. Four subtests, each self-contained (opens its own fresh workspace at the top, independent
of any earlier `t.Run`'s closure state):

- **`GCODEp_close_while_paused_discards_the_result`** — starts a task on the marker text
  `CODE_GATE_PAUSE`, waits (bounded 10s) for the fixture's own sentinel file to confirm its paused
  turn has begun, calls `POST /v1/code/close`, then releases the pause. Asserts: the stream ends in
  exactly one `error`, never a `result`; `/v1/transparency`'s row count is unchanged.
- **`GCODEp_new_workspace_while_paused_discards_the_result`** — same shape, but the interference is a
  second `POST /v1/code/workspace` naming a different folder instead of a close.
- **`GCODEp_resumed_cleanly_serves_and_records_the_result`** — the control arm: paused, then released
  with NO interference. Asserts exactly one `result` and the record growing by exactly one — so the
  gate cannot pass by a fixture (or a future product fix) that refuses everything.
- **`GCODEp_unresumed_pause_fails_its_turn_honestly`** — the pause is never released. Asserts the
  fixture's own 10s bound fires as an honest incomplete `result` (`Finished:false`, C11 — never an
  `error`), and that this STILL gets recorded, since nothing superseded it.

A background-goroutine HTTP helper (`postSSEAsync`) was added to the harness so the test can act
(close/supersede) while the streaming call is still in flight — it reports outcomes over a channel
rather than calling `t.Fatalf` directly from the goroutine, which the `testing` package documents as
unsafe off the test's own goroutine.

**Verified RED against the real, current handler:**

```
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  -> 23 pre-existing subtests PASS (no rot)
  -> GCODEp_close_while_paused_discards_the_result:              FAIL (sentinel never appeared within 10s)
  -> GCODEp_new_workspace_while_paused_discards_the_result:       FAIL (sentinel never appeared within 10s)
  -> GCODEp_resumed_cleanly_serves_and_records_the_result:        FAIL (sentinel never appeared within 10s)
  -> GCODEp_unresumed_pause_fails_its_turn_honestly:               FAIL (sentinel never appeared within 10s)
```

All four fail identically and correctly: today's fixture (`code_gate.go`'s `codeScriptedModel`) does
not recognize `CODE_GATE_PAUSE` at all, so it runs the ordinary 3-turn script and never writes the
first sentinel — exactly `gates/README.md`'s correct starting state, not a hang (`waitForPauseSentinel`
is itself bounded).

**I considered and declined adding a mutant this round.** Per this role's §4/§6, mutants are
deferred to acceptance (`gates/code/CONTRACT.md`'s own "Mutants — deferred to acceptance" section) —
there is nothing to mutate yet because the fixture pause does not exist. `24CODE-P11`'s own text
names the mutant to write once it does: delete the `e.session == session` re-check in `streamTask`;
the first two subtests (close, supersede) should go RED under that deletion.

`H-code-f` stays OPEN. Per the operator's own stated order, authoring this gate does not discharge
it — only `G-CODEp`'s acceptance (after the builder adds the fixture pause and this round's
mutant-pass runs) does, and `24CODE-P4` closes with it.

## Next actionable work (named, not started this round)

Per `ops/conductor/ADDENDUM.md` §4 (HIGH before MED, actionable before blocked), the remaining OPEN
HIGH reviewer-lane findings on this tree's queue (`Q-L3.9`), none blocked:

- **`24CODE-P3` items (3) and (6)** — the mirror root in the boot sweep/zeroize set (C2), and real
  `refs[]`/`check_id` values or their documented absence (C8). Both still fully ungated, named by
  r15/r16/r17 and unchanged this round.
- **`24CODE-P4`/`24CODE-P11`** — `G-CODEp` is gated and RED (above); builder work next
  (`cmd/scd/code_gate.go` only), then this gate's own mutant pass.
- **`24CODE-P9`** — the same unguarded-mirror-read class, one layer over: `ChangeSet.Files`/`Apply`
  read `m.root` directly, bypassing the `Mirror.mu`/`m.closed` gate `G-L39-C13d` added for
  `WriteFile`/`Remove`/`Close`, so one inconsistent noted path can refuse every subsequent
  `/v1/code/apply` call for the rest of a session. Filed by the prover
  (`AUDIT-FINDINGS-2026-10-12-CODE-L39-apply-mirror-blast-radius.md`); not started this round — a
  second concurrency gate harness, independent of `G-CODEp`'s.

## Commits

- `deb568a4c` — the four `G-CODEm`/`G-CODEo` mutant `.sh`/`.gate` files, committed before running
  `--apply-live` per this tree's dirty-`gates/`-directory rule.
- `88529ef91` — `gates/code/CONTRACT.md`'s Change-log amendment for the acceptance pass, plus this
  review document's first revision.
- This round's `24CODE-P11`/`G-CODEp` amendment (`CONTRACT.md`, `g_code_test.go`) lands together with
  this review document's final revision, since no `--apply*` runs over a new, not-yet-implemented
  gate (RED is the correct state to commit, not a green to certify).
