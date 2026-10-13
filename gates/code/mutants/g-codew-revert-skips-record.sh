#!/usr/bin/env sh
# MUTANT (G-CODEw, D-7, H-code-g discharge) — revert's own recordCodeAct call is skipped entirely:
# a successful revert restores the pre-apply bytes and returns 200 with no "computation"/
# act:"revert" row ever appended. Independent of g-codew-apply-skips-record.sh — apply and revert
# are separate call sites (per b24's own report and H-code-l's note), so either can regress without
# the other; this mutant proves the gate catches revert's half on its own, not merely as a side
# effect of apply's half already being caught.
#
# A real ship-able bug: the same class as apply's — a refactor to revert's own tail that drops the
# recordCodeAct call while moving the e.applies delete or the capability bookkeeping around it.
#
# .gate: the broad TestCode$ anchor, same reasoning as g-codew-apply-skips-record.sh.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# RE-AUTHORED round r32 (24CODE-P17's D-9 record lever, built b30): `e.recordCodeAct` dropped its
# `record` parameter (now reads the `e.record` field instead), and the ruling-2/H-code-l undo-on-fail
# logic (write back the applied bytes this revert started from, re-insert e.applies[applyID]) landed
# inside this same if-block's error path. The old anchor matched neither change, so --verify-applies
# correctly ROTTED it. Widened to the current call site AND its undo-on-fail body — still the one
# mutation this gate names (the append never happens at all), now including the undo logic that
# exists only to handle a FAILED append, which is moot once the append itself is deleted.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codew-revert-skips-record: ${target} missing — CODE unbuilt." >&2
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
replacement = '''	// MUTANT g-codew-revert-skips-record: the record append never happens.
	_ = recFiles'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codew-revert-skips-record: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codew-revert-skips-record' "${target}" || { echo "g-codew-revert-skips-record: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
