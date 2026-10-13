#!/usr/bin/env sh
# MUTANT (G-CEVAL-d, CONTRACT.md §3/§4 static half) -- a real task's own committed workspace/ file
# is overwritten to be byte-identical to its reference/ solution, simulating the authoring mistake
# the static half exists to catch directly in the task-set DATA (not the driver code): a future task
# author accidentally commits the solved file into workspace/ instead of the unsolved one. Targets
# eval/code-bakeoff/tasks/fix-failing-test/workspace/calc.py, the real committed fixture -- restored
# byte-for-byte by the runner after the gate observes it.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-d-reference-leaks-into-fixture.sh
set -eu

ref=eval/code-bakeoff/tasks/fix-failing-test/reference/calc.py
ws=eval/code-bakeoff/tasks/fix-failing-test/workspace/calc.py
if [ ! -f "${ref}" ] || [ ! -f "${ws}" ]; then
    echo "g-ceval-d-reference-leaks-into-fixture: ${ref} or ${ws} missing." >&2
    exit 1
fi

cp "${ref}" "${ws}"

if ! cmp -s "${ref}" "${ws}"; then
    echo "g-ceval-d-reference-leaks-into-fixture: ${ws} is not byte-identical to ${ref} -- mutation did not apply" >&2
    exit 1
fi
exit 0
