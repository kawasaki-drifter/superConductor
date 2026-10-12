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
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codew-revert-skips-record: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if rerr := e.recordCodeAct(ctx, record, codeActRecord{
		Act: "revert", Session: sessionID, ApplyID: applyID, ChangeSet: capp.changeSetID,
		Files: recFiles, Refused: []wireApplyRefusal{},
	}); rerr != nil {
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
