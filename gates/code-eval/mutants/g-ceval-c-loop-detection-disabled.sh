#!/usr/bin/env sh
# MUTANT (G-CEVAL-c, CONTRACT.md §2/§4) -- detect_loop always reports False, so a scripted run that
# repeats the same tool call to exhaustion (CODE_GATE_EVALSTRESS) is recorded with loop=false. A
# real ship-able bug: the function is stubbed out "temporarily" while the two trigger conditions are
# reworked, and the stub ships.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-c-loop-detection-disabled.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-c-loop-detection-disabled: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/\n    return repeated or starved\n/\n    return False  # MUTANT g-ceval-c-loop-detection-disabled\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-c-loop-detection-disabled' "${target}"; then
    echo "g-ceval-c-loop-detection-disabled: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
