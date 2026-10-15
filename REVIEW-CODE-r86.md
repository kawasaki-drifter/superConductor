# REVIEW-CODE-r86

## What this round found at orientation

HEAD at `27a054f58` (`REPORT-CODE-b82.md`): builder b82 ran the gates for, finished, and committed
b81's uncommitted `24CODE-P62` items 1+2 / `24CODE-P55` build (`ef023218d`), then reported one gate
defect it found but correctly did not route around (`G-CODEbc`'s widening subtest's own verification
switch had no `case` for the middle of three edit paths). Per the operator's hand's own ordering
(`37ae70e4c`, `06f367d7c`, and `D-C15`'s own closing line, `7de9805f0`): accept b82's commit first,
then gate `D-C15`'s two new properties.

## Work done — Part 1: accept `24CODE-P62` (both items) and `24CODE-P55`

**The gate bug b82 named.** `TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte`'s
switch had explicit `case`s only for the newest (`ncEditPath[2]`) and the very oldest
(`ncEditPath[0]`) of three edit paths; the correctly-windowed MIDDLE edit (`ncEditPath[1]`) fell to
`default` and FAILED even though the product is correct. Fixed the switch (`case ncEditPath[0],
ncEditPath[1]:`), re-verified GREEN:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte -v ./gates/code/...
--- PASS (0.01s)
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...            → ok
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...       → ok
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -v ./gates/code/... → only r85's own two
     already-known RED (24CODE-P65, G-CODEbg(b) set/short-list), everything else PASS
```

**Three acceptance mutants**, each verified individually in the foreground, RED/GREEN-before:

- `g-codebc-widening-blanks-non-edit-and-edit-metadata` — reverts `windowTranscript`'s edit-only
  scoping back to blanking every older tool call's entire `Args` (the exact pre-widening regression).
- `g-codebi-success-print-removed` — reverts all three of `wrapperFor`'s success branches to a bare
  `sys.exit(0)` (D-27's silent-success defect).
- `g-ceval-i-one-shot-query` — reverts `wait_for_code_serving` to a single `GET /v1/code` query
  (run-3's own historical regression).

`--verify-applies gates/code` surfaced two ROT casualties of b82's own diff, unrelated to either new
mutant: `g-codebg-pythonrun-no-except` and `g-codebh-syntax-reverts-to-py-compile` both anchor
`wrapperFor`'s `python.run`/`python.syntax` bodies, and b82's new success-`print` lines shifted both
anchors. Re-anchored both (keeping the new `print` line in the mutated replacement too — the
mutation's own intent is orthogonal to D-27), re-verified individually: RED, GREEN before, same as
before the rot.

```
$ sh scripts/mutants.sh --verify-applies gates/code        → all 95 recorded mutants apply, 0 rot
$ sh scripts/mutants.sh --verify-applies gates/code-eval   → all 14 recorded mutants apply, 0 rot
```

`24CODE-P62` (both items) and `24CODE-P55` are DONE. `OPEN-FINDINGS.md` updated: `24CODE-P55` CLOSED
(`delegated`); `24CODE-P62` stays OPEN (item 3, the live end-to-end gate, is not yet done) with items
1+2 recorded accepted.

## Work done — Part 2: gate `D-C15` (the hand's third measurement, `7de9805f0`)

New file `gates/code/g_code_bj_bk_test.go`:

- **G-CODEbj (D-28)** — the windowed `edit` reference must read exactly
  `"<applied: N bytes to <path>>"` and must never contain `"omitted"`, `"tool_call_id"`, or `"earlier"`
  (the three substrings the hand's own turn-6 quote shows the model misreading as a negation). Drives
  a real `agent.Loop` through three successive edits on three distinct paths/sizes; no new Go symbol.
- **G-CODEbk (D-29)** — once `maxSteps` is exhausted, `Loop.Run` must make exactly ONE more turn, no
  `"tools"` key on the wire, `"tool_choice":"none"`, closing with the frozen user text verbatim;
  content there is a real finish (nil error, that content returned); no content leaves the terminal
  exactly as today (`loop.Run`'s error must still contain `"reached maxSteps"` —
  `eval/code_bakeoff.py`'s own `STEP_CAP_MARKER`, so the bake-off's `step_cap` classification is not
  silently broken). Drives a real `agent.Loop` + the real `ollamaCodeModel` against a fake HTTP engine;
  also no new Go symbol — this CONTRACT deliberately does not freeze HOW the builder signals "this is
  the tool-less closing turn" (a new `Message` field, a second `Model` capability, or something else),
  only the wire effect and the return value, per this role's "observe the effect, not a proxy" rule.

Verified RED against the real, unfixed tree for the honest reason in all three subtests:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run 'TestGCodebj_|TestGCodebk_' -v ./gates/code/...
--- FAIL: TestGCodebj_WindowedEditReferenceIsAPositiveValueNotANegation
    (old-format text, all three forbidden substrings present)
--- FAIL: TestGCodebk_CapTurnOffersNoToolsAndFinishesWhenTheModelAnswers
    (3 requests captured, want 4 — no extra turn is ever made)
--- FAIL: TestGCodebk_CapTurnNoContentLeavesTheStepCapTerminalUnchanged
    (same — 3 requests, want 4)
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...   → only these 3 new failures, no rot
$ gofmt -l gates/code/g_code_bj_bk_test.go                      → clean
$ CGO_ENABLED=1 go vet -tags gate ./gates/code/...              → clean
$ CGO_ENABLED=1 go build ./...                                  → clean
```

No mutants written this round — nothing built yet to mutate against either bar (same precedent every
other pre-build amendment in this file follows).

## Post-commit checks (run after each commit this round)

```
$ sh scripts/citations.sh --check                                    → violations=0
$ sh scripts/lineage.sh --check                                      → violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
$ just tripwire                                                      → deterministic subset GREEN
```

`just tripwire` hit the shared-machine scratch-volume contention this round's own ADDENDUM names
("one machine, two loops... a sweep cannot share the machine with another lane's fixture boot") twice
(once before the first commit, once before the OPEN-FINDINGS.md commit) — both times a different
live-volume test (`TestGWALd_PullOnly`/`TestG_L23g_OrphanScratchSwept` the first time,
`TestG12j_ReadContainedByEnforcement` the second), both clean on an immediate retry with no code
change in between. Recorded, not investigated further — same flake b82's own report already named.

## The builder's own HOLES (carried from `REVIEW-CODE-r85.md`/`REPORT-CODE-b82.md`)

- **`python.run` sibling-import parity**, **`python.syntax`'s own raise shape under D-25's sanitizer**,
  and **b79's multi-line-exception-message limitation** — unchanged, not this round's actionable item.
- **`G-CEVAL-i`'s own scope** — still correctly narrow (`wait_for_code_serving` itself only).
- **`24CODE-P65`** (`G-CODEbg(b)`, set/short-list mismatch bare values) — still OPEN, unfixed, not
  touched this round; not blocking `D-C15`/item 3/run-4 (same wrapper file, different branch).

## What this round did NOT do

- **`24CODE-P62` item 3** (the live end-to-end gate) — per the hand's own ordering, this comes AFTER
  `D-C15`'s gates land and the builder builds them. Next round's (or the round after the builder's).
- **Build `D-C15`'s two fixes** — builder work, next.
- **`24CODE-P65`** — carried forward, unfixed, not this round's actionable item.

## HOLES carried forward

- Everything named above under "the builder's own HOLES."
- **`D-C15`'s mechanism is deliberately unfrozen** (see G-CODEbk's own CONTRACT section) — the builder
  may need a new `agent.Message` field, a second `Model` capability, or something else entirely; this
  gate only names the wire effect. If the builder's own report finds the "observe the effect, not a
  proxy" framing under-specified once it starts implementing, that is a legitimate basis to come back
  and ask this role to narrow it further — not to invent the mechanism itself.
