# REVIEW-CODE-r78

## Phase

Two phases in one round, per the ADDENDUM's standing order ("P56 accept, then P57, then P55"):

1. **A — acceptance.** D-22's gates (`G-CODEba`/`G-CODEbb`, widened round r77) were green against the
   builder's rebuild once it existed. `gates/code/mutants/` had no mutants yet for either gate — this
   round wrote them, verified the whole unit, and re-ran the live Property 3.
2. **C — gate the next unit.** `D-22`/`24CODE-P56` accepted, `ops/conductor/DECISIONS-LOG.md` `D-C13`
   (operator's hand, 06:35, landed while this round's builder dispatch was in flight) rules
   `24CODE-P57` (HIGH, prover pass 21) next, ahead of `24CODE-P55`. Gated it in the same round.

## Part 1 — D-22 acceptance

Dispatched the builder (via the `builder` subagent) to rebuild `services/codeagent/tools.go` against
round r77's widened `G-CODEba`/`G-CODEbb`. It landed as `546f1b872` (BUILDER b74) + `2099b4ce0`
(`REPORT-CODE-b74.md`): the `"edit"` description now carries a literal worked example
(`{"op": "modify", "path": "calc.py", "data": "<full new file text>"}`); `editHandler`'s `default` case
now distinguishes "the `op` key was never present" (names the missing key + the worked example) from
"the op key held an unrecognized value" (unchanged generic message).

**Verified GREEN myself, directly — not taken on the builder's report:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodeba_EditToolDescriptionNamesThePerOpContract|TestGCodebb_EditErrorsRestateTheContractAlone' -v ./gates/code/...
--- PASS: TestGCodeba_EditToolDescriptionNamesThePerOpContract
--- PASS: TestGCodebb_EditErrorsRestateTheContractAlone (all 4 subtests)
```

**Two acceptance mutants written, each verified individually in the foreground**
(`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`):

- `g-codeba-description-drops-literal-example` — reverts the description to b73's pre-widening text.
  RED, GREEN before.
- `g-codebb-wrongkey-collapses-to-generic-error` — collapses the op-key-absent branch back into the
  single generic message. **First draft failed to compile under the mutation** (`i` became
  declared-and-unused once the branch referencing `raw.Ops[i]` was deleted) —
  `mutants.sh` correctly reported `GATE DID NOT EXECUTE under the mutant — 0 tests ran. Runner error,
  NOT a passing gate`, never a false green. Widened the anchor to also drop the now-unused loop index
  (`for _, op := range a.Ops`), re-verified: RED, GREEN before.

**Rot found and repaired:** `sh scripts/mutants.sh --verify-applies gates/code` (run after committing
the two new mutants) reported `g-codeax-unknown-op-silently-applied` ROTTED — b74's split of the single
`default` error into two branches moved the anchor's exact text. Re-anchored to just the
unrecognized-value `else` branch (same mutation intent: a genuinely unrecognized op VALUE must stay
refused), verified RED, GREEN before.

**`--verify-applies gates/code` → all 84 recorded mutants apply, 0 rot.**

**Property 3 — live, against the resident model, run once:**
```
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestGCodeaz_OneRealTaskConvergesOnTheResidentModel' -v ./gates/code/...
--- PASS (21.63s)
```
Against `gpt-oss:20b`. This is the end-to-end witness D-22's own Property 3 promised: the per-op
contract now actually reaches the model and the task converges within the cap.

**`D-22` is DONE** (this role's §2/§3: gates green, `mutants/` non-empty, every mutant red, the unit's
own live acceptance measure passed). CONTRACT.md updated with the acceptance note.

## Part 2 — gating `D-C13` / `24CODE-P57`

While the builder dispatch for D-22 was in flight, the operator's hand ruled `D-C13` (`66b952658`,
06:35) on the prover's pass-21 finding: D-21's own tool-call echo retains every `edit` payload forever
(linear growth, ~23.6 KB/turn measured), with nothing checking the outgoing request against the pinned
`num_ctx` anywhere. Two-part fix, both halves ruled together.

Added `D-23` to `gates/code/CONTRACT.md` (the CONTRACT's own next number; the ruling's own id is
`D-C13`), freezing:

- **Property 1 (`G-CODEbc`)** — transcript windowing: once a tool call has been answered and at least
  one later turn made, an older `edit`'s echoed `data` shrinks to a reference; old `role:"tool"` results
  cap at a fixed byte budget. Pinned as an OBSERVABLE EFFECT (growth stops tracking payload size; final
  request stays within 4× one payload), not the exact wording or byte count.
- **Frozen constant `oldToolResultByteBudget = 4096`** — per the ruling, this reviewer's own pick (the
  hand's suggested default).
- **Property 2 (`G-CODEbd`)** — pre-send context bound: before sending, the provider estimates the
  prompt and refuses once it exceeds `turnContextWindow − maxTurnTokens` (16384 tokens), with a visible
  error containing `"exceed the context budget"`.
- **Named, not independently gated:** the divisor-3 derivation (vs. the rejected 4) — `G-CODEbd` uses a
  transcript over-budget under either divisor, deliberately not boundary-engineered to one, per this
  role's "assert the effect, not the arithmetic" (same precedent as D-C6's `num_ctx`/`reasoning_effort`
  shape-only gating).

New file `gates/code/g_code_bc_bd_test.go`, reusing `awaxSeededFixture`/`codeApAqProvider` unchanged — no
new Go symbol, no new lever.

**Verified RED against the real, unfixed tree, directly:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth|TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine' -v ./gates/code/...
G-CODEbc FAILED: the request grew by 23894 bytes between the last two rounds
    (all round sizes: [1954 25848 49742 73636 97530 121424 145318]) — over a quarter
    of one payload (5750 bytes).
G-CODEbd FAILED: a 100000-byte transcript ... was sent to the engine with no error at all.
```
`G-CODEbc`'s own measured growth (23,894 bytes/round) lands almost exactly on the prover's own
independent measurement (~23,656 bytes/turn, pass 21) — strong cross-confirmation this harness
reproduces the real defect rather than a proxy for it.

```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...
FAIL — only the two new failures above; no other rot.
$ gofmt -l gates/code/g_code_bc_bd_test.go   → clean (after one -w pass; first draft's wrapped
                                                string-concat spacing was off)
$ CGO_ENABLED=1 go vet -tags gate ./gates/code/...   → clean
$ CGO_ENABLED=1 go build ./...   → clean
```

No mutants written this round — D-23's fix does not exist yet, same precedent every other pre-build
amendment in this file follows.

## Required post-commit checks (this round)

```
$ sh scripts/citations.sh --check   → CENSUS: cited=454 resolving=449 declared=0 violations=0
$ sh scripts/lineage.sh --check     → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ sh scripts/mutants.sh --verify-applies gates/code   → all 84 recorded mutant(s) apply
```

## Builder credit

b74 built exactly what round r77's widened gates asked, correctly, first try. No regression, no
shortcut.

## My own errors, named

- The first draft of `g-codebb-wrongkey-collapses-to-generic-error` deleted the `opKeyPresent` branch
  without accounting for the loop variable `i` becoming unused elsewhere in the same loop body —
  `mutants.sh`'s own "0 tests ran under the mutant" backstop caught it before any false result was
  recorded. Fixed by widening the anchor to the whole loop header, not just the branch.
- `gofmt` flagged my first draft of `g_code_bc_bd_test.go` (a wrapped string-concatenation operator's
  spacing) — caught and fixed before commit, not after.

## Disposition

- `24CODE-P56` / D-22: **ACCEPTED**, this round.
- `24CODE-P57` / D-23: gated this round (`G-CODEbc`/`G-CODEbd`, RED). Builder next; then `24CODE-P55`
  per the standing order.
