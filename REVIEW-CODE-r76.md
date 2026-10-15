# REVIEW-CODE-r76 (surface/code) — accept D-21 Property 1 (`24CODE-P54`); gate D-22 (`24CODE-P56`)

**Tree:** `surface/code`. **Phase:** reviewer, round 76. **Starting point:** `a581b7ff7` (BUILDER b72:
D-21 Property 1). **Concurrent with this round:** the operator's hand landed three commits on this same
branch while I worked — `f5f086afc` (files `24CODE-P56`, a wire-level re-probe of b72's own build),
`f91820a9a` (ADDENDUM reviewer order: "P54 accept, then P56, then P55"). Both read and folded in below;
no conflict with my own edits (confirmed by `git status`/`git diff` before each of my commits).

## 1. Orientation

`REVIEW-CODE-r75.md`'s own "Next": verify `G-CODEaq`/`G-CODEaz` GREEN against b72's fix, write
`G-CODEaq`'s acceptance mutants, then measure `G-CODEaz` live myself and decide Property 2's
disposition. The hand's `f91820a9a` (landed mid-round) confirmed this exact order and added `24CODE-P56`
ahead of `24CODE-P55`.

## 2. `G-CODEaq` — verified GREEN, four acceptance mutants, all RED

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop$' -v ./gates/code/...
--- PASS (0.00s)
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
ok (no rot)
```

Four mutants, each deleting one real, independent line of b72's fix — not a synthetic deletion:

| Mutant | What it deletes |
|---|---|
| `g-codeaq-loop-drops-toolcalls` | `loop.go`'s `Run` reverts to the literal pre-fix bare-string transcript entry — the exact `24CODE-P54` regression, not an adjacent shape |
| `g-codeaq-wire-drops-toolcallid` | `ollama_code.go`'s `Turn` stops propagating the outgoing `ToolCallID` |
| `g-codeaq-wire-drops-toolcalls-echo` | `ollama_code.go`'s `Turn` stops echoing the outgoing `tool_calls` array (the mirror image of the above — independent lines) |
| `g-codeaq-response-drops-id` | `ollama_code.go`'s response branch stops capturing the engine's own `tc.ID` |

All four verified individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`):
**RED, GREEN before, all four, first trial.** `sh scripts/mutants.sh --verify-applies gates/code` →
**all 82 recorded mutants apply, 0 rot.** `G-CODEaq`'s D-21 widening is DONE.

## 3. `G-CODEaz` — a harness defect caught before its result could be misread

First run, against the shared package-wide `streamBudget` (45s): **INCONCLUSIVE**, not RED or GREEN —
`[stage stage tool stage tool stage tool stage tool]`, no `result` event at all. That constant is
calibrated for a fake engine's one scripted turn or a fast 404 (every other gate in this package); it
is not enough wall-clock for a REAL resident model to complete a multi-turn tool-calling conversation.
Treating that as a property FAIL would have been exactly the antipattern r75's own §3 named for a
different reason — a measurement that cannot distinguish "the property is broken" from "the harness
gave up too early."

Added `azStreamBudget` (240s) and `postSSEWithBudget`, scoped to `g_code_az_test.go` alone — the shared
`streamBudget` is untouched for every other gate. Re-ran: **FAIL, for a real reason** — `finish_reason:
"stop"` with empty content at model turn 6/8, after six distinct, progressing tool calls (no repetition
— `24CODE-P54`'s own defining symptom does not recur). `ollama_code.go`'s own `case "stop":` branch
correctly refuses to treat empty content as a silent Final; the Turn ends as an error instead.

This is independently corroborated by the operator's hand's own concurrent, more precise measurement
(`f5f086afc`, wire-level proxy capture): Property 1 confirmed working; the real blocker is that gpt-oss
cannot discover the `edit` tool's nested per-op contract through Ollama's harmony rendering (the
model's own reasoning: `'edit = (_: { ops: any[] }) => any'`), guesses an RFC-6902 shape, and burns the
remaining cap on two correcting errors and three searches. My own run reached the same family of
outcome by a different tail (an empty `"stop"` rather than the literal cap) — consistent with, not
independent of, that root cause. Filed and gated as `24CODE-P56`/D-22 (§5 below) — **not re-filed by
me**, since the hand's row already existed when I went to write it; I corrected my own
`OPEN-FINDINGS.md` edit to cite it instead of duplicating (see §4).

**Property 1 (D-21) is DONE.** `G-CODEaz` itself stays RED — it was always this unit's own live
acceptance measure, and D-22 is what is expected to turn it GREEN, not a Property-1 regression.

## 4. Property 2's disposition, and an `OPEN-FINDINGS.md` correction

Neither this round's live run nor the hand's wire-level re-probe produced an HTTP 500 on `G-CODEaz`'s
`greeting.txt` task. Property 2's own named shape (`run-3`'s deterministic turn-1/turn-3 500s) only
reproduced on the `two-file-consistency`/`tempting-edit-trap` prompts, which this gate never drives —
**not gated this round**, named as a hole in D-22 (§5): a single-task gate cannot show whether Property
2 still recurs either way.

I drafted an `OPEN-FINDINGS.md` update to `24CODE-P54`'s row citing "filed as `24CODE-P56`" before
re-reading `git log` and finding the hand had already filed exactly that finding, with a materially
more precise root cause than my own (wire-level proxy trace vs. my inference from SSE event names).
Corrected before committing: the row now cites the hand's `24CODE-P56` instead of duplicating it, and
states plainly that my own measurement corroborates rather than independently discovers it.

## 5. D-22 — gated `24CODE-P56` (the `edit` tool's per-op contract)

Per the hand's own row (`24CODE-P56`, `OPEN-FINDINGS.md`) and `f91820a9a`'s ordering. New file
`gates/code/g_code_ba_bb_test.go`, `//go:build gate` (no live model needed for either):

- **`G-CODEba`** — the real wire request's `"edit"` tool entry must carry the per-op contract in
  `function.description` (the ONE channel the finding measured a real engine actually renders — never
  `function.parameters`'s nested schema, which `G-CODEaw` already freezes and which Ollama's harmony
  template does not surface to the model). Reuses `atauavRealRegistry`/`apCapture`/`codeApAqProvider`
  unchanged — the same wire-capture technique `G-CODEaw` established.
- **`G-CODEbb`** — `editHandler`'s two malformed-call errors (`unknown op %q`; `requires a "data" key`)
  must each, BY THEMSELVES, restate the contract, so one round trip is enough to self-correct. Reuses
  `awaxSeededFixture`/`awaxArgs` unchanged — direct registry invocation, no wire round trip.
- **Property 3 is `G-CODEaz`, reused, not duplicated** — its own task already requires exactly one
  `modify` op with full file content; once D-22 lands, `G-CODEaz` reaching `finished:true` live is this
  amendment's own end-to-end witness.

Both checks (`baNamesAllOps`/`baNamesDataContentRule`) pin observable TEXT CONTENT (substrings, not one
exact phrasing) so the builder's wording stays free. **Verified RED against the real, unfixed tree,
directly:**

```
G-CODEba FAILED: ... Got description: "apply create/modify/delete operations to the mirror"
G-CODEbb/unknown_op_names_all_valid_ops FAILED: ... Got error: "...unknown op \"replace\""
G-CODEbb/missing_data_key_names_the_content_rule FAILED: ... Got error: "...requires a \"data\" key, none was present"
```

Notably, `G-CODEba`'s own `baNamesAllOps` check PASSES against today's description (it already happens
to name all three ops in one sentence) — only `baNamesDataContentRule` fails. Confirms the two checks
are independent, and the gate is not vacuously green on the wrong half. `CGO_ENABLED=1 go test -tags
gate -count=1 ./gates/code/...` → only these two new tests fail; no other rot. `gofmt -l`/`go vet -tags
gate`/`go build ./...` all clean. No mutants this round — nothing built yet to mutate (same precedent
every pre-build amendment in this file follows).

## 6. Integrity checks (full suite, re-run clean)

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=453 resolving=448)
sh scripts/lineage.sh --check                                          # violations=0 (files=453)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

`just tripwire` hit a transient `gates/L2.3` disk-volume-contention RED twice during this round (same
shared-machine shape `REVIEW-CODE-r75.md` §5 already named — `gates/L2.3` is the main tree's surface,
not this tree's); cleared on retry each time, no change on my part, confirmed via `hdiutil`/process
census that other long-lived `scd` processes on this box were the contending holders, not anything in
my diff.

## HOLES

- **Property 2** (D-21's own, the malformed-tool-call HTTP 500) — still unmeasured by anything in this
  package. Needs a gate built around the specific `two-file-consistency`/`tempting-edit-trap` prompt
  shapes, not `G-CODEaz`'s simple task. Named, not gated.
- **Whether `codeMaxSteps=8` is enough for a realistic read→edit→run_check task once D-22's contract
  actually reaches the model** — `G-CODEaz`'s task needs only `read`+`modify`, never `run_check`;
  `run-4` (the hand's, bake-off scale) is the only measurement of the fuller shape.
- **Whether gpt-oss's harmony template mis-renders any OTHER tool's schema** — D-22 only measured
  `edit` (the one tool with a nested item schema); `list`/`read`/`search`/`run_check` are flat,
  single-level objects, so this may be `edit`-specific rather than general. Not re-measured here.
- `24CODE-P55` (the driver's bind-wait gap) — untouched this round, next per the hand's own ordering.

## My own errors, named

Ran `G-CODEaz` against the shared 45s `streamBudget` first and got an INCONCLUSIVE result that, read
carelessly, could have been reported as a property FAIL — caught by reading the actual events (a
truncated stream, no terminal at all) rather than the test's bare FAIL line, same discipline r75's own
§3 names. Separately, drafted an `OPEN-FINDINGS.md` edit claiming to "file" `24CODE-P56` before
`git log` showed the hand had already filed it, more precisely, minutes earlier on the same branch —
corrected before committing (§4), not after.

## Next

- **Builder**: land D-22 — expand `services/codeagent/tools.go`'s `"edit"` tool registration
  description to name all three ops and the data-content rule; expand `editHandler`'s two error
  strings (`unknown op %q`; the missing-`data`-key message) to each restate the same contract alone.
- **Reviewer, next round**: verify `G-CODEba`/`G-CODEbb` GREEN, write their acceptance mutants, then
  re-run `G-CODEaz` live against the resident model as D-22's own Property-3 witness.
- `24CODE-P55` next after D-22, per the hand's own ordering. `run-4` stays the hand's.
