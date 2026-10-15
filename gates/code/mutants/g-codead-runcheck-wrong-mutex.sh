#!/usr/bin/env sh
# MUTANT (G-CODEad third direction, D-10, 24CODE-P24) — runCheck's own check-and-set locks `e.mu`
# instead of `e.actMu`, so it no longer contends with apply's/revert's whole-body `actMu` hold (D-6):
# a check can start running through the real sandbox while an apply or revert sits mid-flight,
# reopening 24CODE-P23/24CODE-P24's exact window from the check side even though the flag field
# itself still exists and both readers still read it correctly.
#
# A real ship-able bug: guarding the right FIELD with the wrong MUTEX — the same concurrency defect
# g-codez-task-wrong-mutex already proved real for streamTask's own check-and-set (D-8); runCheck's
# check-and-set is the identical idiom, one flag over, and was added at acceptance
# (REVIEW-CODE-r33.md, GCODEad_apply_in_flight_blocks_a_new_check_from_starting) precisely because
# the CONTRACT's first two G-CODEad halves never exercise this call site under apply/revert's hold.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-runcheck-wrong-mutex: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.actMu.Lock()
	if e.taskRunning {
		e.actMu.Unlock()
		return wireCheckResult{}, errCodeTaskRunning
	}
	if e.checkRunning {
		e.actMu.Unlock()
		return wireCheckResult{}, errCodeCheckRunning
	}
	e.checkRunning = true
	done := make(chan struct{})
	e.checkDone = done
	e.actMu.Unlock()'''
replacement = '''	e.mu.Lock() // MUTANT g-codead-runcheck-wrong-mutex: wrong mutex, no longer contends with apply's/revert's actMu hold.
	if e.taskRunning {
		e.mu.Unlock()
		return wireCheckResult{}, errCodeTaskRunning
	}
	if e.checkRunning {
		e.mu.Unlock()
		return wireCheckResult{}, errCodeCheckRunning
	}
	e.checkRunning = true
	done := make(chan struct{})
	e.checkDone = done
	e.mu.Unlock()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-runcheck-wrong-mutex: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-runcheck-wrong-mutex' "${target}" || { echo "g-codead-runcheck-wrong-mutex: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
