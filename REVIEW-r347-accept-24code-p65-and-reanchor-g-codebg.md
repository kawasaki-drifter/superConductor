# REVIEW r347 — accept `24CODE-P65` (G-CODEbg(b) widening) and re-anchor the rotted mutant

## Context

Post-D-46 merge (`1fcdea601`), `main`'s HEAD (`a6941080e`) carried a sweep record: `gates/code`
97/98 RED, one mutant FAILED TO APPLY — `g-codebg-unittest-last-line-not-scanned`, the
`24CODE-P65` re-anchor flagged as owed in `ops/conductor/MERGE-PROMPT-surface-code.md` §5. The fix
itself (builder b86, `surface/code` `156d9e62a`) and the widened gate (reviewer r85, `79fc0163d`)
both merged in already; what was missing was a reviewer round on `main` accepting the fix against
the widened gate and repairing the mutant the fix rotted.

## What I did

1. Ran the widened `G-CODEbg(b)` subtests directly (`go test -tags 'gate livegate' -run
   TestGCodebg ./gates/code/...`): all six PASS, including the two `24CODE-P65` fixtures
   (`TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue`,
   `TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue`) and the pre-existing dict
   fixture (`24CODE-P61`). Confirms b86's signal-scan (`^\w+(Error|Exception):` from the end,
   falling back to the first line) resolves all three shapes the prover measured: set-vs-set,
   short plain list-vs-list, and dict.
2. Re-anchored `gates/code/mutants/g-codebg-unittest-last-line-not-scanned.sh`: the old anchor
   matched the pre-fix skip-char-class scan (`_sc_ln[0] not in " +-?"`), which b86 replaced
   wholesale with the regex signal-scan. Same mutation intent preserved — revert the extraction
   back to the bare last line of `tb_text`. Committed separately (`30ca6acf7`) before running
   `mutants.sh`, per the standing rule (an apply over a dirty gate directory reads as
   self-mutation).
3. Verified: `sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-unittest-last-line-not-scanned.sh`
   → `RED (gate ^TestGCodebg_UnittestNonScalarAssertEqualNamesExceptionNotDiffFragment$ caught it,
   -tags 'gate livegate'; GREEN before the mutation)`. Clean revert confirmed
   (`git status --porcelain` empty over gate/product paths), subtests re-verified GREEN at HEAD.
4. `sh scripts/mutants.sh --verify-applies gates/code` → `all 98 recorded mutant(s) in gates/code
   still apply` (98, not 97 — the fix adds the repaired mutant back to the applying set).
5. Integrity checks: `citations.sh --check` violations=0, `lineage.sh --check` violations=0,
   `go test -tags gate -run TestG09 ./gates/D0/` green.
6. Closed `24CODE-P65` in `OPEN-FINDINGS.md` with the measurements above in the disposition field
   (did not touch any other row, did not reorder).

## Verdict

`G-CODEbg` is DONE, including this widening — unittest diagnosis extraction now names the
exception for scalar, dict, set, and short-list `assertEqual` mismatches alike, and the mutant
corpus for it is 100% applying and RED-by-construction.

## The builder was right about

Nothing to adjudicate this round — b86's fix shape matches exactly what the prover's own row
prescribed (scan for the signal, not a closed set of noise characters), and it passed the widened
gate with no further correction needed.

## My own errors, named

None surfaced this round; this was a clean accept-and-repair, not a fresh gate.

## Next

Per `ops/conductor/MERGE-PROMPT-surface-code.md` §5, the remaining merge-brought items are:
`24CODE-P67` (HIGH, artefact-identity vs Ollama ≥0.40 manifest shape — blocks new model pulls),
`24CODE-P63` (MED, live-gate oscillation under load), and the five pre-existing `main` unit-test
reds (`api/grounding`, `cmd/scd`, `eval`, `services/knowledge` — reproduced identically on a
pristine pre-merge clone per the merge prompt, filed as `24TEST-P2`/`P3` per the D-46 green-list
record, `29621e1cd`). None of those is reviewer-gate work for this round; the next actionable item
is whichever of those is HIGHEST severity and actionable per the addendum's work-selection rule.
