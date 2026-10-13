#!/usr/bin/env sh
# MUTANT (G-CEVAL-c, CONTRACT.md §2/§4) -- a run that exhausted codeMaxSteps with no terminal result
# is always recorded as terminal="error", losing the step_cap signal item 5 names as its own closed
# enum value. A real ship-able bug: the step-cap branch is dropped while simplifying the terminal
# classification, collapsing two causes a reader needs told apart into one.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-c-stepcap-mapped-to-error.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-c-stepcap-mapped-to-error: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/                    terminal = "step_cap" if STEP_CAP_MARKER in reason else "error"\n/                    terminal = "error"  # MUTANT g-ceval-c-stepcap-mapped-to-error\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-c-stepcap-mapped-to-error' "${target}"; then
    echo "g-ceval-c-stepcap-mapped-to-error: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
