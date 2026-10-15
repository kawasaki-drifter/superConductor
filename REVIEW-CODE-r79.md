# REVIEW-CODE-r79

## Phase

Two phases in one round, per the ADDENDUM's standing order ("`24CODE-P57` accept → `P58` → `P55`"):

1. **A — acceptance.** D-23's gates (`G-CODEbc`/`G-CODEbd`) were green against builder b75's build
   once it existed. `gates/code/mutants/` had no mutants yet — this round wrote them, verified the
   whole unit.
2. **C — gate the next unit.** `24CODE-P58` (HIGH, operator's hand) is next per the standing order.
   Gated two of its three fix-shape items; the third conflicts with a frozen `docs/01` invariant and
   is parked for adjudication rather than gated or silently dropped.

## Part 1 — D-23 acceptance

Builder b75 (`9f91e87c6`) wired `windowTranscript` into `Loop.Run`'s one call site and
`estimateTranscriptTokens`/`contextBudgetTokens` into `ollamaCodeModel.Turn`'s opening lines.

**Verified GREEN myself, directly:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth|TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine' -v ./gates/code/...
--- PASS: TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth
--- PASS: TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine
```

**Two acceptance mutants, each verified individually in the foreground:**

- `g-codebc-windowing-call-dropped` — reverts `Loop.Run`'s one call site from
  `windowTranscript(transcript)` back to the raw `transcript`, `windowTranscript` itself left intact
  but never invoked. RED, GREEN before.
- `g-codebd-presend-check-removed` — deletes `Turn`'s pre-send guard clause while
  `estimateTranscriptTokens`/`contextBudgetTokens` stay intact and compiling. RED, GREEN before.

`sh scripts/mutants.sh --verify-applies gates/code` → all 86 recorded mutants apply, 0 rot (the two
new ones plus the 84 from before).

`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...` → full package green, no regressions.
`CGO_ENABLED=1 go build ./...` clean. Post-commit checks (`citations.sh --check`,
`lineage.sh --check`, `TestG09`) all pass, violations=0.

**`D-23` is DONE.** `gates/code/CONTRACT.md` updated with the acceptance note.

No live acceptance gate exists for this unit (D-23 has no Property-3-style live task, unlike D-21/D-22)
— `G-CODEbc`/`G-CODEbd` are the whole of its own acceptance measure, both green with verified mutants.

## Part 2 — gating `24CODE-P58` as `D-24`

`24CODE-P58` (operator's hand, 07:20): with `P54`/`P56` fixed, gpt-oss:20b lands the first real edit
this tree has ever seen, then cannot discover `run_check`'s contract — same class of defect `edit`'s
was before D-22 (wire description names neither the check ids nor that `script` is a path, not source;
schema's `script` is undescribed and not required).

The finding's own fix shape names three items. I gated two:

- **G-CODEbe** — the wire-rendered `function.description` for `"run_check"` names all three check ids
  (`python.syntax`/`python.unittest`/`python.run`), states `script` is a mirror-relative PATH (not
  source), and carries a literal worked example with the quoted keys `"check_id"`/`"script"` together
  (same literal-example bar `G-CODEba`'s own second measurement established for `edit`, applied here
  from the start). The schema's `script` property gets a `description` and joins `"required"`.
- **G-CODEbf** — a `script` that does not resolve to a real file inside the mirror is refused, by
  name, BEFORE the jail ever runs, and the refusal lists the mirror's own current files.

**Verified RED against the real, unfixed tree, directly, with no crash:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebe_RunCheckDescriptionNamesChecksAndScriptIsAPath|TestGCodebf_MissingScriptRefusedPreJailListsMirrorFiles' -v ./gates/code/...
--- FAIL: TestGCodebe... "run a closed-enum check (e.g. python.run) inside the jail"
--- FAIL: TestGCodebf... INCONCLUSIVE: a script path that does not exist in the mirror was never refused at all
```
```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
FAIL — only the two new failures above; no other rot, no crash.
```
`gofmt -l gates/code/g_code_be_bf_test.go` clean. `go vet -tags gate ./gates/code/...` clean.
`go build ./...` clean.

**My own error, caught before committing:** my first draft of `G-CODEbf` reused
`awaxSeededFixture`'s `atauavNoRunRunner`, which `panic`s on `Run` — correct for gates that never call
`run_check` at all, but wrong here: this gate's own RED state against today's unfixed `RunCheck` is
exactly a call reaching `Run`, and an unrecovered panic in a test crashes the WHOLE test binary (Go's
own documented behavior), not just the one test — which would have taken every other gate in the
package's verification run down with it on every round until the builder's fix lands. Caught by
actually running the full package (`go test ./gates/code/...`) before committing, not assumed from the
single-test run. Replaced with a counting fixture runner (`bfCountingRunner`, local to the new file)
that records the call instead of panicking; re-verified both in isolation and as part of the full
package, cleanly, no crash either way.

**Item 2 of the finding (stderr surfaced to the model) is NOT gated.** `services/sandbox/sandbox.go`'s
own stderr capture is commented, in the product today, "captured for outcome classification; NEVER
surfaced", and `docs/01-ARCHITECTURE.md` §8 freezes exactly this as an invariant ("never a raw
traceback — a stack trace is a terminal leaking through 'no terminal, ever'"). Surfacing Python's own
stderr on an uncaught exception is a raw traceback under any ordinary reading. This role may not relax
a frozen `docs/01` invariant on its own reading of one finding's prose. Filed as `ops/conductor/
DECISIONS-PENDING.md` `D-C14` (three options, a recommendation, not ruled by me) rather than gated or
silently dropped. Item 3 (the agent's own task-framing prompt naming available checks) is the finding's
own words call optional ("the hand does not rank these") — not gated, does not block items 1/2.

No mutants written this round — D-24's fix does not exist yet, same precedent every other pre-build
amendment in this file follows.

## Required post-commit checks (this round)

```
$ sh scripts/citations.sh --check   → CENSUS: cited=455 resolving=450 declared=0 violations=0
$ sh scripts/lineage.sh --check     → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ sh scripts/mutants.sh --verify-applies gates/code   → all 86 recorded mutant(s) apply
```

## Ledger

`OPEN-FINDINGS.md` row 452 (`24CODE-P57`) is now covered by this round's acceptance text in
`gates/code/CONTRACT.md`'s own change log; row 453 (`24CODE-P58`) Status cell updated in place this
round to name exactly what is gated, what is parked, and what is unranked — per `24CODE-P59`'s own
lesson (filed by the auditor against the PRIOR round, the exact "stale row after the work that fixes it
lands" shape), fixed here on the same round the work landed rather than deferred to a later pass.

## Builder credit

b75 built exactly what round r78's gates asked, correctly, first try — no regression, no shortcut, and
its own `REPORT-CODE-b75.md` named every judgment call plainly (the exact-wording of the reference
string, the Assistant+ToolCalls+ToolReply adjacency assumption) rather than overclaiming.

## My own errors, named

- First draft of `G-CODEbf` used a panicking fixture that would have crashed the whole package's test
  run on every round until the fix lands — caught by actually running the full package before
  committing, not assumed from a single-test pass. See Part 2 above for the fix.

## Disposition

- `24CODE-P57` / D-23: **ACCEPTED**, this round.
- `24CODE-P58` / D-24: gated this round, items 1+2 of 3 (`G-CODEbe`/`G-CODEbf`, RED). Item 2's
  stderr-surfacing half parked as `D-C14` for adjudication. Builder next on G-CODEbe/bf; `D-C14`'s
  ruling, then `24CODE-P55` per the standing order.
