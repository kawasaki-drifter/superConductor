#!/usr/bin/env sh
# MUTANT (G-CEVAL-c, CONTRACT.md §2/§4) -- tool_calls is always recorded as 0, regardless of how
# many `tool` SSE events the run actually produced. A real ship-able bug: a refactor moves the
# tool_events accumulation after the point tool_calls is captured, so the count is read before any
# events have landed.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-c-toolcalls-zeroed.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-c-toolcalls-zeroed: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/\n    tool_calls = len\(tool_events\)\n/\n    tool_calls = 0  # MUTANT g-ceval-c-toolcalls-zeroed\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-c-toolcalls-zeroed' "${target}"; then
    echo "g-ceval-c-toolcalls-zeroed: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
