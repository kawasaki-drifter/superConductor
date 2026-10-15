#!/usr/bin/env sh
# MUTANT (G-CODEw, D-7, H-code-g discharge) — apply's own recordCodeAct call is skipped entirely:
# a successful apply writes files and returns 200 with no "computation"/act:"apply" row ever
# appended. This is the exact gap 24CODE-P16's own finding text named before D-7 existed ("no
# record append at all") on apply's own call site specifically — revert's independent append
# (a separate code path, per b24/H-code-l's own note that apply/revert are separate call sites)
# is untouched by this mutant, so it is its own, independent regression from g-codew-revert-skips-
# record.sh.
#
# A real ship-able bug: a refactor that reorders apply's tail (moving the capability-exercised
# Invoke call, say) and accidentally drops the recordCodeAct call along the way, or guards it with
# a condition that is never true in the one code path this test exercises.
#
# .gate: the broad TestCode$ anchor — GCODEw's own subtest reuses session/change-set state minted
# by earlier t.Run blocks in the same TestCode body, matching every other record/lock mutant here.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# RE-AUTHORED round r32 (24CODE-P17's D-9 record lever, built b30): `e.recordCodeAct` dropped its
# `record` parameter (now reads the `e.record` field instead), and the ruling-2/H-code-l undo-on-fail
# logic (restore pre-call bytes, drop the orphaned e.applies entry) landed inside this same if-block's
# error path. The old anchor matched neither change, so --verify-applies correctly ROTTED it. Widened
# to the current call site AND its undo-on-fail body — still the one mutation this gate names (the
# append never happens at all), now including the undo logic that exists only to handle a FAILED
# append, which is moot once the append itself is deleted.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codew-apply-skips-record: ${target} missing — CODE unbuilt." >&2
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
replacement = '''			// MUTANT g-codew-apply-skips-record: the record append never happens.
			_ = recFiles'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codew-apply-skips-record: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codew-apply-skips-record' "${target}" || { echo "g-codew-apply-skips-record: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
