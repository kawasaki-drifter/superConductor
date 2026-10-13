#!/usr/bin/env sh
# MUTANT (G-CODEz first half, D-8, 24CODE-P22 ruling (iii)) — streamTask's own check-and-set never
# refuses a second in-flight task: the `if e.taskRunning` guard is defeated, so a second `/v1/code/task`
# call always proceeds and overwrites the flag, instead of being refused 409 while a sibling task runs.
#
# A real ship-able bug: the same "guard present, wired to a condition that can never be true" shape as
# the apply/revert mutants, this time on the one call site that is NOT behind the whole-body actMu hold
# — the exact seam 24CODE-P22 ruling (iii) singles out as needing its own explicit check.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEy sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codez-task-skips-inflight-check: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.actMu.Lock()
	if e.taskRunning {
		e.actMu.Unlock()
		writeCodeTaskRunningRefusal(w)
		return
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		e.actMu.Unlock()
		writeCodeCheckRunningRefusal(w)
		return
	}
	e.taskRunning = true
	e.actMu.Unlock()'''
replacement = '''	e.actMu.Lock()
	if false { // MUTANT g-codez-task-skips-inflight-check: never refuses a second in-flight task.
		e.actMu.Unlock()
		writeCodeTaskRunningRefusal(w)
		return
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		e.actMu.Unlock()
		writeCodeCheckRunningRefusal(w)
		return
	}
	e.taskRunning = true
	e.actMu.Unlock()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codez-task-skips-inflight-check: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codez-task-skips-inflight-check' "${target}" || { echo "g-codez-task-skips-inflight-check: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
