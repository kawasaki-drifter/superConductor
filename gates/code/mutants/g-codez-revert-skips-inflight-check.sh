#!/usr/bin/env sh
# MUTANT (G-CODEz first half, D-8, 24CODE-P22 ruling (iii)) — revert's in-flight check never runs: the
# `if e.taskRunning` guard is defeated, so revert proceeds to the apply-id lookup and the write even
# while a task is mid-flight — the sibling half of the apply mutant, same ruling, different route.
#
# A real ship-able bug: the same "guard added but wired to a condition that can never be true" shape
# as the apply mutant, this time on revert's copy of the check — proving the gate catches BOTH call
# sites independently, not just whichever one happens to be probed first.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEz/G-CODEy sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codez-revert-skips-inflight-check: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the apply lookup/staleness check.
		return wireApplyResult{}, errCodeTaskRunning
	}'''
replacement = '''	if false { // MUTANT g-codez-revert-skips-inflight-check: the in-flight check never runs.
		return wireApplyResult{}, errCodeTaskRunning
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codez-revert-skips-inflight-check: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codez-revert-skips-inflight-check' "${target}" || { echo "g-codez-revert-skips-inflight-check: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
