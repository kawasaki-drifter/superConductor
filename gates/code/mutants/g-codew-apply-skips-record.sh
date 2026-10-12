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
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codew-apply-skips-record: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			if rerr := e.recordCodeAct(ctx, record, codeActRecord{
				Act: "apply", Session: reqSession, ApplyID: applyID, ChangeSet: changeSetID,
				Files: recFiles, Refused: toWireRefusals(rec.Refused),
			}); rerr != nil {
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
