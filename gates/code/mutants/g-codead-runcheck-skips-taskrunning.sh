#!/usr/bin/env sh
# MUTANT (G-CODEad task-in-flight half, D-10, 24CODE-P24) — runCheck's own `if e.taskRunning` guard
# never runs: an operator-direct `POST /v1/code/check` proceeds into the real sandbox even while a
# `/v1/code/task` call sits mid-flight, reopening 24CODE-P24's OTHER named direction (a task in flight
# must also refuse a check, not only the reverse) — this is the one guard runCheck never had before
# D-10, so no prior mutant in this file exercises it.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-runcheck-skips-taskrunning: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.taskRunning {
		e.actMu.Unlock()
		return wireCheckResult{}, errCodeTaskRunning
	}'''
replacement = '''	if false { // MUTANT g-codead-runcheck-skips-taskrunning: the taskRunning guard never runs.
		e.actMu.Unlock()
		return wireCheckResult{}, errCodeTaskRunning
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-runcheck-skips-taskrunning: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-runcheck-skips-taskrunning' "${target}" || { echo "g-codead-runcheck-skips-taskrunning: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
