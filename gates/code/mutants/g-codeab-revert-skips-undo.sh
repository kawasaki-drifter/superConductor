#!/usr/bin/env sh
# MUTANT (G-CODEab, D-9, 24CODE-P17 ruling 2, H-code-l discharge, revert's half) — revert's
# record-fail error path answers the error but SKIPS the undo (never writes back the APPLIED bytes
# this revert started from, never re-inserts e.applies[applyID]). The call still answers non-200, so
# a shallow "did it error?" check would not catch this — G-CODEab's own revert subtest reads the
# folder's bytes back AND retries the same apply_id for exactly this reason: H-code-l's own named gap
# is "a record append that fails must leave nothing behind," independent of apply's own half
# (g-codeab-apply-skips-undo.sh) — apply and revert are separate call sites, per b24/H-code-l's own
# note, so either can regress without the other.
#
# A real ship-able bug: the same class as apply's — a refactor that adds the error return but drops
# the restore-and-reinsert lines that make the SAME apply_id still revertable afterward.
#
# .gate: the broad TestCode$ anchor, matching every other record/undo mutant in this unit.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeab-revert-skips-undo: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if rerr := e.recordCodeAct(ctx, codeActRecord{
		Act: "revert", Session: sessionID, ApplyID: applyID, ChangeSet: capp.changeSetID,
		Files: recFiles, Refused: []wireApplyRefusal{},
	}); rerr != nil {
		// H-code-l (D-9, 24CODE-P17 ruling 2): a record append that fails must leave nothing behind —
		// undo the restore (write back the APPLIED bytes this revert started from, never the pre-apply
		// bytes it just wrote) and put e.applies[applyID] back so a retry can still find it.
		for _, path := range capp.rec.Applied {
			target, terr := ws.Resolve(path)
			if terr != nil {
				return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded (%v), "+
					"and undoing the restore failed too: %w", rerr, terr)
			}
			if capp.afterExisted[path] {
				if werr := os.WriteFile(target, capp.after[path], 0o644); werr != nil {
					return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded (%v), "+
						"and undoing the restore failed too: %w", rerr, werr)
				}
			} else if werr := os.Remove(target); werr != nil && !os.IsNotExist(werr) {
				return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded (%v), "+
					"and undoing the restore failed too: %w", rerr, werr)
			}
		}
		e.mu.Lock()
		e.applies[applyID] = capp
		e.mu.Unlock()
		return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded, so it is not served: %w", rerr)
	}'''
replacement = '''	if rerr := e.recordCodeAct(ctx, codeActRecord{
		Act: "revert", Session: sessionID, ApplyID: applyID, ChangeSet: capp.changeSetID,
		Files: recFiles, Refused: []wireApplyRefusal{},
	}); rerr != nil {
		// MUTANT g-codeab-revert-skips-undo: the undo-on-fail logic never runs.
		return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded, so it is not served: %w", rerr)
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeab-revert-skips-undo: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeab-revert-skips-undo' "${target}" || { echo "g-codeab-revert-skips-undo: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
