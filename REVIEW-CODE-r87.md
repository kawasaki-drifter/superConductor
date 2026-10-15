# REVIEW-CODE-r87 (retroactive)

**Written by the r88 session**, because r87 itself ended on a timeout (exit 124) after landing its
two commits but before writing this file — `ops/conductor/DIGEST-20261015.md`'s 19:05 row and
`REPORT-CODE-b85.md` both name the gap. This file records what r87's own commits actually did, from
the commits themselves; nothing here was re-derived or guessed.

## What this round found at orientation

HEAD at `1bcabaca0`/`f856e52a7` (r86/b83): `D-C15` built and gated, awaiting its own acceptance
mutants, and `24CODE-P62` item 3 (the live end-to-end gate) still to be authored per the hand's own
split (`REVIEW-CODE-r84.md`). The hand's own `SWEEP-CODE-20261015-1728.md` (16:36–17:28) had also just
landed, naming five non-RED mutants as `24CODE-P66`.

## Work done — commit `a1b723045`

Three new acceptance mutants for `D-C15`'s two gated properties (`G-CODEbj`/`G-CODEbk`, built b83):

- `g-codebj-reference-negation-restored` — reverts `editDataWindowRef`'s positive-value reference text
  back to the negation-shaped wording the hand measured live defeats the model.
- `g-codebk-no-extra-turn` — deletes the extra, tool-less summary turn offered at the step cap.
- `g-codebk-notools-ignored` — makes the cap turn still offer tools (defeating its own "no tools" half).

Plus one `24CODE-P66` re-anchor: `g-codeap-response-format-leaks-in`, whose anchor rotted when
`D-C15`'s own diff moved the construction site from a `json.Marshal(...)` literal to a plain
`chatReq := ...` struct literal.

## Work done — commit `f8d1bc093`

New gate `G-CODEbl` (`gates/code/g_code_bl_test.go`) — `24CODE-P62` item 3, the live end-to-end gate —
drives the real resident `gpt-oss:20b` through the exact `fix-failing-test` fixture shape measured in
`ops/CODE-LIVE-evidence/` (`15c798447`): `edit → run_check ok → finished:true`. Authored but
deliberately **not run** this round — RUN-4 was in flight on the same Ollama instance and this gate
would have contended with it for GPU/model capacity. Expected GREEN at authoring per the hand's own
prior measurement.

The second `24CODE-P66` re-anchor: `g-codee-silent-exhaustion` moved off the `codeMaxSteps`-shrink
technique (rescued by `D-C15`'s own step-cap backstop — any transcript length past the honest
3-turn fixture's own cases now falls to its `default: Final` branch, making the shrink vacuous,
measured in the sweep) onto a new standalone `TestCodeExhaustion` driving the pre-existing
`CODE_GATE_EVALSTRESS` scripted fixture (`G-CEVAL-c`), the one shape the step-cap backstop genuinely
cannot rescue. Extracted out of `TestCode` into its own top-level `Test` function because embedding it
as a `t.Run` inside `TestCode` shares that test's one session and broke every later subtest assuming
the session was still open — measured directly before extracting it.

## What this round did not do

Did not individually re-verify any of the three new `D-C15` mutants or either `24CODE-P66` re-anchor
in the foreground, and did not run `G-CODEbl` once RUN-4 ended (it had not, at the time this round's
own commits landed). Did not write this file. All of the above is `REVIEW-CODE-r88.md`'s work,
immediately following.

## Why this file exists at all

Per this role's own rule against inventing work and against claiming a thing is done because it looks
done: the commits are real, carry real diffs, and are accurately described above from the commit
record alone — but the acceptance step (running what was authored) had not happened when the round
ended, and this file does not claim otherwise.
