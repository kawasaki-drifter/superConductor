#!/usr/bin/env sh
# MUTANT (G-CODEad check-in-flight half, D-10, 24CODE-P24) — revert's check-running guard never runs:
# the `if e.checkRunning` guard is defeated, so revert proceeds to the apply-id lookup and the write
# even while a check is mid-flight — the sibling half of the apply mutant, same ruling, different
# route (proving the gate catches BOTH call sites independently, the same reasoning
# g-codez-revert-skips-inflight-check already used for D-8's sibling flag).
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-revert-skips-checkrunning: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the apply lookup/staleness check.
		return wireApplyResult{}, errCodeTaskRunning
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		return wireApplyResult{}, errCodeCheckRunning
	}'''
replacement = '''	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the apply lookup/staleness check.
		return wireApplyResult{}, errCodeTaskRunning
	}
	if false { // MUTANT g-codead-revert-skips-checkrunning: the checkRunning guard never runs.
		return wireApplyResult{}, errCodeCheckRunning
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-revert-skips-checkrunning: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-revert-skips-checkrunning' "${target}" || { echo "g-codead-revert-skips-checkrunning: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
