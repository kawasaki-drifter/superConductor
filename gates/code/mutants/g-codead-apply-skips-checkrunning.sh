#!/usr/bin/env sh
# MUTANT (G-CODEad check-in-flight half, D-10, 24CODE-P24) — apply's check-running guard never runs:
# the `if e.checkRunning` guard is defeated, so apply proceeds to the session/change-set-id check and
# the write even while a check is mid-flight through the real sandbox, reopening 24CODE-P23's exact
# second-writer window from the apply side.
#
# A real ship-able bug: the same "guard added but wired to a condition that can never be true" shape
# g-codez-apply-skips-inflight-check already proved for D-8's taskRunning sibling — this is the
# identical defect one flag over, on the fourth member of the exclusion D-10 just added.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-apply-skips-checkrunning: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the session/change-set-id check.
		return wireApplyResult{}, errCodeTaskRunning
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		return wireApplyResult{}, errCodeCheckRunning
	}'''
replacement = '''	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the session/change-set-id check.
		return wireApplyResult{}, errCodeTaskRunning
	}
	if false { // MUTANT g-codead-apply-skips-checkrunning: the checkRunning guard never runs.
		return wireApplyResult{}, errCodeCheckRunning
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-apply-skips-checkrunning: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-apply-skips-checkrunning' "${target}" || { echo "g-codead-apply-skips-checkrunning: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
