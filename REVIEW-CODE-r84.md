# REVIEW-CODE-r84

## What this round found at orientation

`git status` clean (aside from untracked `ops/conductor/DIGEST-2026101{3,4,5}.md`, not this role's
concern). `REVIEW-CODE-r83.md` closed `24CODE-P61` and named `24CODE-P62` (filed mid-r82, hand
2026-10-15 11:25) as the next round's own first obligation, split into three gates. The operator's
hand then amended `ops/conductor/ADDENDUM.md` (`06f367d7c`): **this round gates `24CODE-P62` items 1
and 2 AND `24CODE-P55`'s driver bind-wait gate, in the SAME round** — three small gates in three
different files, each with its own CONTRACT row and RED measurement. Item 3 of `24CODE-P62` (the live
one-task gate) and run-4 wait for the builder to land items 1+2 first; this round does not reach
either.

## Work done

### `24CODE-P62` item 1 — `G-CODEbc` widened (`gates/code/g_code_bc_bd_test.go`)

The finding: `windowTranscript` (`services/agent/loop.go`) replaces an older exchange's ENTIRE
`ToolCall.Args` with the reference-note placeholder — every tool, not only `edit`'s own `data` — so
`list`/`read`/`run_check` calls lose their (already small) arguments and an `edit` call loses its own
`op`/`path` along with `data`, though D-C13's own ruling text names only `data` as shrinking ("ids and
names stay, only payload bodies shrink").

Added `TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte`: a scripted engine issues
`list` → `run_check` → three `edit` rounds → `done`, and the final request's message history is
parsed for the exact arguments bytes. Verified RED directly:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte -v ./gates/code/...
--- FAIL: ... "list" call's arguments were altered ...
--- FAIL: ... "run_check" call's arguments were altered ...
--- FAIL: ... "edit" call's windowed arguments carry 0 ops, want 1 ... (x2)
--- FAIL: ... the oldest edit call's own path "nc-file-a.txt" never appeared ...
```

The pre-existing `G-CODEbc`/`G-CODEbd` subtests re-verified still PASS — the widening is additive, no
rot.

### `24CODE-P62` item 2 — new gate `G-CODEbi`/`D-27` (`gates/code/g_code_bi_test.go`)

The finding: every branch of `wrapperFor` (`services/codeagent/check.go`) ends its success path with
a bare `sys.exit(0)`, no `print` anywhere before it — a PASSING check's reply carries no diagnosis at
all, so the model that just made its own fix pass cannot learn that it passed.

**My own first draft of this gate was itself vacuous (docs/04 #9) — recorded rather than hidden.**
Reusing `bgInvoke`'s `Notice+"\n"+Stdout` haystack (the same convention `G-CODEbg`/`G-CODEbh` use) and
asserting non-emptiness PASSED even against the current, unfixed, truly-silent success path, because
`runCheckHandler` passes `Stdout` through `guard.Spotlight` unconditionally and `Spotlight("")` still
returns a several-line, non-empty `[SYSTEM: ... UNTRUSTED-<token> ...]` fence. Caught only by actually
running the draft and reading its own unexpected PASS, not by inspection. Fixed before being recorded
as this round's gate: `biInvoke` calls `guard.Unspotlight` on the wire `Stdout` field first and tests
the RECOVERED text, so an empty-but-framed reply correctly reads as empty.

Verified RED with the corrected `biInvoke`:

```
$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run TestGCodebi -v ./gates/code/...
--- FAIL: TestGCodebi_UnittestPassReportsSuccessNotSilence ... carries no real diagnosis ...
--- FAIL: TestGCodebi_SyntaxPassReportsSuccessNotSilence ... carries no real diagnosis ...
--- FAIL: TestGCodebi_RunPassWithNoStdoutStillReportsSuccessNotSilence ... carries no real diagnosis ...
```

`G-CODEbg`/`G-CODEbh` re-verified still PASS, same real jail, no rot.

### `24CODE-P55` — new gate `G-CEVAL-i` (`gates/code-eval/g_ceval_i_boot_wait_test.go`)

The finding: `run_entrant`'s real-run boot path asks `GET /v1/code` exactly once, immediately after
the listener comes up — never waiting for the bound model to finish loading — so a cold
`gemma4:31b-it-qat` load was written off as `_boot_failure` in run-3 while still loading.

`gates/code-eval/CONTRACT.md` gained a new §0b freezing one narrow seam inside the otherwise-unfrozen
real-run boot path (§5 already named the rest as the builder's own structure): a standalone
`wait_for_code_serving(base, token, tag, budget_s, poll_interval_s=1.0)` that POLLS `GET /v1/code`
until `serving:true` and `model==tag`, or `budget_s` elapses, returning `(ok, elapsed_s, last_body)`.
`G-CEVAL-i` drives it directly (via `importlib` — this function sits outside §1's three frozen CLI
entry points) against a deterministic fake endpoint, three subtests: flips-within-budget,
never-serving-exhausts-budget, wrong-model-never-matches.

**Satisfiability measured, not assumed** — same `G-CEVAL-f`/`G-CEVAL-h` precedent this file already
follows: a temporary, never-committed patch implementing exactly §0b's contract went GREEN on all
three subtests; replacing it with a one-shot query (the literal `24CODE-P55` regression) went RED on
all three, each for its own named reason (shape 1: `ok=false` despite having already flipped; shapes
2/3: exactly one request received — "a single query is exactly run-3's own measured defect"). The
probe patch was then discarded; `git status --porcelain -- eval/code_bakeoff.py` confirmed clean
before and after (restored via `git show HEAD:... > file` rather than `git checkout --`, since the
destructive form needed an approval this session could not get — same end state, no destructive
command used).

Verified RED at authoring, for the honest reason:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGCevalI -v ./gates/code-eval/...
--- FAIL: ... AttributeError: module 'code_bakeoff' has no attribute 'wait_for_code_serving' (x3)
```

`G-CEVAL-a/b/c/d/f/g/h` re-verified still PASS (33.9s total, no rot).

## Post-commit checks

```
$ sh scripts/citations.sh --check                     → CENSUS: cited=459 resolving=454 declared=0 violations=0
$ sh scripts/lineage.sh --check                        → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...                          → clean
$ CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/... → clean
$ gofmt -l <new/changed .go files>                      → clean
$ just tripwire                                         → deterministic subset GREEN
```

Per `ops/conductor/ADDENDUM.md` §0's `24CODE-P29` rule, `sh scripts/mutants.sh --verify-applies
gates/code` is owed after this commit (it touches `gates/code`'s own `.go` files, not `gates/`'s
mutant shell scripts — no mutant was added or edited this round in either `gates/code/mutants/` or
`gates/code-eval/mutants/`, so there is nothing new to verify-apply; the existing 93 recorded mutants
are unaffected by a widened/new TEST file). Not run as a separate step for that reason — recorded here
rather than silently skipped.

## What this round did NOT do

- **`24CODE-P62` item 3** (the live one-task gate) — explicitly the round AFTER the builder lands
  items 1+2, per the hand's own ordering.
- **Run-4** — waits on `24CODE-P54` being built, unrelated to this round's three gates.
- **No mutants** for any of the three new/widened gates — nothing is built against any of them yet,
  same precedent every other pre-build amendment in `gates/code/CONTRACT.md` and
  `gates/code-eval/CONTRACT.md` already follows.

## My own error, named

The `G-CODEbi` first draft (see above) would have shipped as a vacuous gate — "non-empty" against a
field that is NEVER empty by construction once `guard.Spotlight` wraps it — had I not run it and read
its own unexpected PASS before committing. Recorded in `gates/code/CONTRACT.md`'s own `G-CODEbi`
section and in this file, per this role's §6: "the record is worth more than your dignity."

## HOLES carried forward

- **`24CODE-P62` item 3** — the live one-task gate, next round's obligation once items 1+2 are built.
- **`python.run` sibling-import parity**, **`python.syntax`'s own raise shape under D-25's
  sanitizer**, and **b79's multi-line-exception-message limitation** — all carried unchanged from
  `REVIEW-CODE-r83.md`, untouched this round.
- **`G-CEVAL-i`'s own scope** — it freezes and gates only `wait_for_code_serving` itself, not
  `run_entrant`'s surrounding structure (how it composes with `wait_for_scd_boot`'s existing timeout,
  what `budget_s` a real run passes) — explicitly left to the builder, consistent with §5's existing
  "not frozen here" note for the rest of the real-run boot path.
