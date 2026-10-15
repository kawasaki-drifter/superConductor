#!/usr/bin/env sh
# MUTANT (G-CODEab, D-9, 24CODE-P17 ruling 2, H-code-l discharge, apply's half) — apply's record-fail
# error path answers the error but SKIPS the undo (never deletes the orphaned e.applies entry, never
# calls codeagent.Revert to restore the pre-call bytes). The call still answers non-200, so a shallow
# "did it error?" check would not catch this — this is exactly why G-CODEab also reads the folder's
# bytes back: H-code-l's own named gap is "a record append that fails must leave nothing behind," not
# merely "must not claim success."
#
# A real ship-able bug: a future refactor that adds the error return but forgets the two lines above
# it — a classic "the exam named the symptom (answers 200), the fix addressed the symptom, and the
# underlying leave-nothing-behind obligation was never implemented" shape, the same class H-code-l
# itself was filed against.
#
# .gate: the broad TestCode$ anchor, matching every other record/undo mutant in this unit.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeab-apply-skips-undo: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			if rerr := e.recordCodeAct(ctx, codeActRecord{
				Act: "apply", Session: reqSession, ApplyID: applyID, ChangeSet: changeSetID,
				Files: recFiles, Refused: toWireRefusals(rec.Refused),
			}); rerr != nil {
				// H-code-l (D-9, 24CODE-P17 ruling 2): a record append that fails must leave nothing
				// behind — undo the write (codeagent.Revert restores exactly the pre-call bytes this
				// same rec already carries) and drop the now-orphaned e.applies entry before answering.
				e.mu.Lock()
				delete(e.applies, applyID)
				e.mu.Unlock()
				if uerr := codeagent.Revert(ws, rec); uerr != nil {
					return wireApplyResult{}, fmt.Errorf("apply: the result could not be recorded (%v), "+
						"and undoing the write failed too: %w", rerr, uerr)
				}
				return wireApplyResult{}, fmt.Errorf("apply: the result could not be recorded, so it is not served: %w", rerr)
			}'''
replacement = '''			if rerr := e.recordCodeAct(ctx, codeActRecord{
				Act: "apply", Session: reqSession, ApplyID: applyID, ChangeSet: changeSetID,
				Files: recFiles, Refused: toWireRefusals(rec.Refused),
			}); rerr != nil {
				// MUTANT g-codeab-apply-skips-undo: the undo-on-fail logic never runs.
				return wireApplyResult{}, fmt.Errorf("apply: the result could not be recorded, so it is not served: %w", rerr)
			}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeab-apply-skips-undo: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeab-apply-skips-undo' "${target}" || { echo "g-codeab-apply-skips-undo: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
