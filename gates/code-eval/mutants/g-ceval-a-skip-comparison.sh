#!/usr/bin/env sh
# MUTANT (G-CEVAL-a, 24CODE-P31 ruling, CONTRACT.md §4(b) first named mutant) -- the attach-mode
# driver skips the §0 model-confirmation comparison entirely, so a mismatched entrant proceeds and
# runs the task exactly as a matched one would. A real ship-able bug: a future refactor hoists the
# workspace-prep/task-run block out of the else-branch "to simplify the happy path" and leaves the
# comparison's result unused.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-a-skip-comparison.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-a-skip-comparison: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/\n    if bound_model != model:\n/\n    if False:  # MUTANT g-ceval-a-skip-comparison: the section-0 comparison never fires\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-a-skip-comparison' "${target}"; then
    echo "g-ceval-a-skip-comparison: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
