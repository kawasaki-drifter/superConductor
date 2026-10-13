#!/usr/bin/env sh
# MUTANT (G-CODEz first half, D-8, 24CODE-P22 ruling (iii)) — apply's in-flight check never runs: the
# `if e.taskRunning` guard is defeated, so apply proceeds to the change-set-id check and the write even
# while a task is mid-flight, reopening 24CODE-P21's exact window from the apply side.
#
# A real ship-able bug: a refactor that adds the flag field but wires the read wrong (e.g. guards it
# behind a condition that can never be true), which is indistinguishable from "the check compiles and
# looks present" on a casual read — exactly the shape docs/04 names for a check that exists but never
# fires.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEy sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codez-apply-skips-inflight-check: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the session/change-set-id check.
		return wireApplyResult{}, errCodeTaskRunning
	}'''
replacement = '''	if false { // MUTANT g-codez-apply-skips-inflight-check: the in-flight check never runs.
		return wireApplyResult{}, errCodeTaskRunning
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codez-apply-skips-inflight-check: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codez-apply-skips-inflight-check' "${target}" || { echo "g-codez-apply-skips-inflight-check: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
