#!/usr/bin/env sh
# MUTANT (G-CEVAL-a, 24CODE-P31 ruling, CONTRACT.md §4(b) third named mutant) -- the refusal
# comparison itself is untouched (still reads GET /v1/code and still refuses correctly), but the row
# written to disk reports `bound_model` copied from the `--model` argument instead of the value the
# instance actually reported. A real ship-able bug: a developer wiring the row dict reaches for the
# nearer-looking local `model` instead of `bound_model`, and nothing short of reading the two values
# apart (as TestCeval_a_MismatchedModelRefuses does) would notice -- the refusal still fires.
#
# RUN:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-a-bound-model-copied.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-a-bound-model-copied: ${target} missing." >&2
    exit 1
fi

perl -0pi -e 's/"bound_model": bound_model, "run": run_idx,/"bound_model": model, "run": run_idx,  # MUTANT g-ceval-a-bound-model-copied/' "${target}"

if ! grep -q 'MUTANT g-ceval-a-bound-model-copied' "${target}"; then
    echo "g-ceval-a-bound-model-copied: the substitution did not land in ${target} -- mutation did not apply" >&2
    exit 1
fi
exit 0
