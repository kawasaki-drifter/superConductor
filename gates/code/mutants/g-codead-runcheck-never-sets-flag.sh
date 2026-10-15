#!/usr/bin/env sh
# MUTANT (G-CODEad check-in-flight half, D-10, 24CODE-P24) — runCheck's own check-and-set never
# actually sets `checkRunning` to true: the assignment is dropped, so apply/revert/streamTask/a second
# check all read a flag that is permanently false while a check runs through the real sandbox, and the
# check-in-flight half of G-CODEad is unreachable no matter how correctly every READER's own guard is
# wired — the defect sits at the ONE WRITE this whole mechanism depends on, not at any of the reads
# g-codead-apply-skips-checkrunning/revert-skips-checkrunning/task-skips-checkrunning already cover.
#
# A real ship-able bug: adding the field and every reader's guard correctly, but never actually
# flipping it on — the mutation half of the "flag never clears" defect this file's G-CODEz sibling
# already names, on the other side of the same lifecycle.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEad sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codead-runcheck-never-sets-flag: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	e.checkRunning = true
	done := make(chan struct{})
	e.checkDone = done
	e.actMu.Unlock()'''
replacement = '''	_ = e.checkRunning // MUTANT g-codead-runcheck-never-sets-flag: checkRunning is never actually set to true.
	done := make(chan struct{})
	e.checkDone = done
	e.actMu.Unlock()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codead-runcheck-never-sets-flag: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codead-runcheck-never-sets-flag' "${target}" || { echo "g-codead-runcheck-never-sets-flag: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
