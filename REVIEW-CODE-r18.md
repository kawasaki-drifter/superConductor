# REVIEW-CODE-r18 — accept `G-CODEm`/`G-CODEo` (mutant pass)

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

## Next actionable work (named, not started this round)

Per `ops/conductor/ADDENDUM.md` §4 (HIGH before MED, actionable before blocked), the remaining OPEN
HIGH reviewer-lane findings on this tree's queue (`Q-L3.9`), none blocked:

- **`24CODE-P3` items (3) and (6)** — the mirror root in the boot sweep/zeroize set (C2), and real
  `refs[]`/`check_id` values or their documented absence (C8). Both still fully ungated, named by
  r15/r16/r17 and unchanged this round.
- **`24CODE-P4`** — a measured 5.45%-reproduction session-lifecycle race (`openWorkspace`/
  `closeSession` racing `streamTask`'s in-flight tool writes) that can resurrect files in a mirror the
  session registry believes is gone, and serve/record a superseded task's result as an ordinary
  success. Filed by the prover (`AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race.md`); not
  started — a concurrency gate harness is a round of its own, not a corollary of this one.
- **`24CODE-P9`** — the same unguarded-mirror-read class, one layer over: `ChangeSet.Files`/`Apply`
  read `m.root` directly, bypassing the `Mirror.mu`/`m.closed` gate `G-L39-C13d` added for
  `WriteFile`/`Remove`/`Close`, so one inconsistent noted path can refuse every subsequent
  `/v1/code/apply` call for the rest of a session. Filed by the prover
  (`AUDIT-FINDINGS-2026-10-12-CODE-L39-apply-mirror-blast-radius.md`); not started, same reason.

`24CODE-P7`'s unrouted fork remains open, carried unchanged from r16/r17 — not re-litigated here.

## Commits

- `deb568a4c` — the four mutant `.sh`/`.gate` files, committed before running `--apply-live` per this
  tree's dirty-`gates/`-directory rule.
- This round's `gates/code/CONTRACT.md` Change-log amendment lands together with this review document.
