#!/usr/bin/env sh
# MUTANT (G-CEVAL-a, 24CODE-P31 ruling, CONTRACT.md §4(b) second named mutant) -- the comparison
# fetches GET /v1/code's model field, but then compares the `model` ARGUMENT with itself instead of
# with `bound_model` -- the exact tautology 24CODE-P30 found in the original withdrawn lever, now
# reintroduced one call deeper. A real ship-able bug: a copy-paste of the comparison that renames one
# side and not the other.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-a-compare-self.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-a-compare-self: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/\n    if bound_model != model:\n/\n    if model != model:  # MUTANT g-ceval-a-compare-self: compares the argument with itself\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-a-compare-self' "${target}"; then
    echo "g-ceval-a-compare-self: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
