#!/usr/bin/env sh
# MUTANT (G-CODEz first half, D-8, 24CODE-P22 ruling (iii)) — streamTask's deferred clear never resets
# `taskRunning` to false: once any task has run to completion, the flag sticks forever, and every
# subsequent apply/revert/task call is refused 409 even though no task is actually in flight.
#
# A real ship-able bug: the single most common defer-cleanup mistake — writing the defer block but
# forgetting the one assignment that actually releases the resource, leaving the lock's STATE stuck
# even though the MUTEX itself is released correctly. 24CODE-P22 ruling (iii) names the clear as part
# of the mechanism, not an afterthought; this mutant drops exactly that half.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEy sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codez-flag-never-clears: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	defer func() {
		e.actMu.Lock()
		e.taskRunning = false
		e.actMu.Unlock()
	}()'''
replacement = '''	defer func() {
		e.actMu.Lock()
		_ = e.taskRunning // MUTANT g-codez-flag-never-clears: taskRunning is never reset to false.
		e.actMu.Unlock()
	}()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codez-flag-never-clears: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codez-flag-never-clears' "${target}" || { echo "g-codez-flag-never-clears: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
