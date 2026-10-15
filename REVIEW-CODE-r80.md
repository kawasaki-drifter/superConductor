# REVIEW-CODE-r80

## What I did

**1. Resolved `REPORT-CODE-b76.md`'s named `G-CODEat` conflict.** The builder (correctly) reported
that D-24's `G-CODEbe` (which demands `"script"` be in `run_check`'s wire-rendered `required` array)
and `G-CODEat`'s own frozen table (which pinned `required: ["check_id"]` — exactly, not "at least")
were mutually exclusive on the identical wire field, and recommended widening `G-CODEat`'s table
rather than weakening `G-CODEbe`. I verified the builder's diagnosis directly (both tests inspect
`tools[].function.parameters.required` for `run_check`; no value satisfies both), agreed it was the
right call — the same precedent `G-CODEba`'s own second-measurement widening for `edit` already
established, cited by D-24's own CONTRACT text — and:
- widened `gates/code/g_code_at_au_av_test.go`'s frozen table entry for `run_check` to
  `required: {"check_id", "script"}` (the only change);
- recorded the reconciliation, with full reasoning, in `gates/code/CONTRACT.md` at both the D-17
  prose (the original table) and the "What G-CODEat/au/av cannot see" bullet that named the gap
  `G-CODEbe` later closed the other way;
- re-ran the full `gates/code` (non-`livegate`) suite: **green, zero failures** — the conflict is
  gone, `G-CODEat` and `G-CODEbe` now agree.

**2. Re-anchored the rotted `gates/L3.9/mutants/m-c4-sixth-tool.sh`** (b76's second named HOLE): its
anchor was the pre-D-24 one-line `run_check` description; D-24's item 1 changed that line's text
(now names all three check ids and states `script` is a path), rotting the anchor. Re-anchored to the
current line verbatim. **First attempt used the ORIGINAL script's `grep -c` (basic regex) pre-check,
which choked under `sh` on the anchor's own parens/periods/quotes (`"[: too many arguments"`) — my
own error, caught by `mutants.sh`'s SELF-MUTATION detector when I ran `--apply` with the fix still
uncommitted** (restored cleanly, no residue — confirms that guard works as intended). Fixed to
`grep -cF` (fixed-string), the convention every other mutant in `gates/code/mutants/` already uses
for exactly this reason. Verified in the foreground: `sh scripts/mutants.sh --apply gates/L3.9/
mutants/m-c4-sixth-tool.sh` → **RED** (`TestGL39C4a_ClosedSetRegistered` caught it), **GREEN before**
the mutation. Tree clean after.

**3. Per the standing `24CODE-P29` rule** (b76 touched `services/codeagent/`): ran
`sh scripts/mutants.sh --verify-applies gates/code` in the foreground — **all 86 recorded mutants
still apply, 0 rot.**

**4. Gated `D-25`/`G-CODEbg`** — `D-C14`'s ruling (`ops/conductor/DECISIONS-LOG.md`, operator's
session hand, 2026-10-15 08:40, delegated) on D-24's parked item 3 (`24CODE-P58`): on a raising
check, the model must get back a SANITIZED diagnosis (exception type + one-line message; for
`python.unittest`, the run counts + first failure's name/message; a `truncated` marker past a named
cap — I picked **512 bytes**, the ruling's own suggested value), never `docs/01-ARCHITECTURE.md` §8's
forbidden raw traceback, produced by the wrapper's own stdout-side self-report rather than a
read-back of `cappedWriter`'s swallowed stderr (which stays "NEVER surfaced," unchanged). New file
`gates/code/g_code_bg_test.go` (`//go:build gate && livegate` — needs the real jail, same precedent
`gates/L1.2`'s own live test uses), new CONTRACT.md section `D-25`. Three subtests, each driving a
REAL `codeagent.RegisterTools` registry wired to a REAL `sandbox.NewRunner()` jail through
`reg.Invoke(ctx, "run_check", ...)`, checking the combined `notice`+`stdout` wire reply (never one
prescribed internal Go field — that plumbing choice is the builder's).

```
$ CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...
(clean)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run \
  'TestGCodebg_SanitizedTypeAndMessageNoFrames|TestGCodebg_UnittestCountsAndFirstFailure|TestGCodebg_LongMessageTruncated' \
  -v ./gates/code/...
--- FAIL: TestGCodebg_SanitizedTypeAndMessageNoFrames (0.04s)
    reply does not name the exception TYPE ("ValueError") at all -- today's one-size-fits-all
    sentence carries no diagnosis.
--- FAIL: TestGCodebg_UnittestCountsAndFirstFailure (0.11s)
    reply does not carry the run counts ("ran N, failures F, errors E" ...) in that relative order.
--- FAIL: TestGCodebg_LongMessageTruncated (0.04s)
    the over-cap message was cut (good) but the reply carries no "truncated" marker.
FAIL
```

Correct starting RED — no compile failure, no signature drift; `sandbox.go` collapses every raise to
the same hardcoded sentence today. No mutants written — nothing built yet to mutate.

**An anomaly observed, not caused by this round, not chased.** The full `-tags "gate livegate"` sweep
(step 4's compile/rot check) also ran the existing live-model gate `G-CODEaz`
(`TestGCodeaz_OneRealTaskConvergesOnTheResidentModel`), and it **FAILED at 241.62s** — r78's report
recorded this same gate **PASS at 21.63s** against `546f1b872`. `G-CODEaz`'s own task never calls
`run_check` (one `modify`-op edit only, per `CONTRACT.md`'s own words), and nothing this round or b76
touched `services/inference` or the live wiring, so I do not believe this round's changes caused it.
I did not retry it — `ops/conductor/ADDENDUM.md` §0 is explicit that a live-model gate runs "once,
never in a sweep or a retry loop," and this box runs two lanes' Ollama traffic concurrently (the same
section's own named risk: "a sweep cannot share the machine with another lane's fixture boot").
Flagging for the next round/prover to measure fresh rather than silently absorbing a ten-times
slowdown into "probably fine" — **not filed as a new `OPEN-FINDINGS.md` row yet**, since I have no
error detail beyond the timing (my own capture was grep-filtered to `FAIL`/`ok` lines only) and do not
want to guess at a mechanism I did not observe directly.

## Post-commit checks

```
$ sh scripts/citations.sh --check        → CENSUS: cited=456 resolving=451 declared=0 violations=0
$ sh scripts/lineage.sh --check          → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...           → clean
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...   → ok
```

## The builder's HOLES (REPORT-CODE-b76.md), resolved or deferred

- **`gates/L3.9/mutants/m-c4-sixth-tool.sh` rotted anchor** — RESOLVED (item 2 above).
- **The `G-CODEat` conflict** — RESOLVED (item 1 above). D-24 items 1+2 are now fully GREEN in the
  "every existing gate in the package is green" sense the builder's report asked for.
- **Item 2 of the original finding (sandbox stderr) stays ungated/unbuilt** — RESOLVED into a gate:
  `D-C14` ruled it, this round gates it as `D-25`/`G-CODEbg`. Not built yet — next builder round.
- **`mirrorFiles`'s unsorted/uncapped error listing** — left as the builder's own named judgment call;
  no gate in this round touches it, and nothing in `D-C14`'s ruling bears on it either.

## What the builder was right about

The builder's own diagnosis of the `G-CODEat`/`G-CODEbe` conflict — exact field, exact mutual
exclusivity, exact precedent to cite — was correct in full; I verified it independently and found
nothing to add beyond confirming and applying the fix it already named. It also correctly declined to
touch `gates/g_code_at_au_av_test.go` itself (gates/ is reviewer-owned) and correctly routed the
question back rather than guessing which side should move.

## My own errors, named

- Ran `sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c4-sixth-tool.sh` once with my own fix to
  that same script still uncommitted — tripped the SELF-MUTATION detector (correctly). No damage (the
  tool restored cleanly), but it is exactly the mistake `ops/conductor/ADDENDUM.md` §0 names as having
  cost this tree four hours before; committed first on every subsequent `mutants.sh` call this round.
- The re-anchored mutant's first draft kept the original script's fragile `grep -c` (basic regex)
  pre-check instead of switching to the `grep -cF` convention every sibling mutant in `gates/code/
  mutants/` already uses — should have matched the established pattern on the first pass rather than
  discovering the shell error empirically.

## Next

Builder: build `D-25` (`wrapperFor`'s own `except`-catching diagnosis, `services/codeagent/check.go`)
to green against `G-CODEbg`. Per the ADDENDUM's standing order this is the only actionable HIGH work
left in `24CODE-P58`'s own arc; `24CODE-P55` (the `gemma4` bind-check row) follows once this lands and
the hand's own full `--apply-live gates/code` sweep passes.
