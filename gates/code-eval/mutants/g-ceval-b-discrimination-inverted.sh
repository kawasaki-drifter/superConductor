#!/usr/bin/env sh
# MUTANT (G-CEVAL-b, CONTRACT.md §1/§3/§4) -- the fixture/reference pass-fail readout is inverted:
# a nonzero fixture exit now reports "pass" and a zero reference exit now reports "fail" -- exactly
# backwards. A real ship-able bug: a sign flipped while refactoring the ternaries. Kills the real
# task-set assertion (every one of the eight committed tasks would report fixture=pass
# reference=fail instead of fixture=fail reference=pass), not just the gate-local control.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-b-discrimination-inverted.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-b-discrimination-inverted: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/        fixture_state = "fail" if fixture_rc != 0 else "pass"\n        reference_state = "pass" if reference_rc == 0 else "fail"\n/        fixture_state = "pass" if fixture_rc != 0 else "fail"  # MUTANT g-ceval-b-discrimination-inverted\n        reference_state = "fail" if reference_rc == 0 else "pass"\n/' "${target}"

if ! grep -q 'MUTANT g-ceval-b-discrimination-inverted' "${target}"; then
    echo "g-ceval-b-discrimination-inverted: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
