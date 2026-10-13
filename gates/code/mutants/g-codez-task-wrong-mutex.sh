#!/usr/bin/env sh
# MUTANT (G-CODEz second half, D-8, 24CODE-P21/24CODE-P22) — streamTask's check-and-set locks `e.mu`
# instead of `e.actMu`, so it no longer contends with apply's/revert's whole-body `actMu` hold (D-6): a
# task can start and begin running tool calls while an apply sits mid-flight, reopening 24CODE-P21's
# exact window from the task side even though the flag field itself still exists and still gets read.
#
# A real ship-able bug: guarding the right FIELD with the wrong MUTEX — a classic concurrency defect
# that compiles clean, passes every single-actor test, and only shows up under the exact race this
# unit exists to close. 24CODE-P22 ruling (iii)'s whole point is that the check-and-set and apply's/
# revert's own check share ONE mutex; this mutant breaks only that sharing.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEy sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codez-task-wrong-mutex: ${target} missing — CODE unbuilt." >&2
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
replacement = '''	e.mu.Lock() // MUTANT g-codez-task-wrong-mutex: wrong mutex, no longer contends with apply's actMu hold.
	if e.taskRunning {
		e.mu.Unlock()
		writeCodeTaskRunningRefusal(w)
		return
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		e.mu.Unlock()
		writeCodeCheckRunningRefusal(w)
		return
	}
	e.taskRunning = true
	e.mu.Unlock()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codez-task-wrong-mutex: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codez-task-wrong-mutex' "${target}" || { echo "g-codez-task-wrong-mutex: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
