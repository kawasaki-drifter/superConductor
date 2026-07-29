#!/usr/bin/env sh
# MUTANT (G0.3d) — the runner stops distinguishing "red because of the mutant" from "red already".
#
# This is OPEN-FINDINGS 24RUN-P1 reproduced exactly: the baseline still runs, but an ALREADY-RED gate
# is classified GREEN, so the mutation that follows finds it red and the runner prints "RED (caught
# it)". Every mutant of a rotted, regressed or ingredient-starved gate is then certified, and the pass
# exits 0. Measured at HEAD by the prover: a clone in which one plausible rot made TestGRetB fail
# printed `MUTANT PASS`, 4/4, exit 0 — including both mutants of that unit's anti-vacuity half.
#
# A shippable bug: one word, in the safe-looking direction, and no other check in this file can see it
# (the three existing guards all catch the MIRROR failure — a false GREEN).
#
# Touches a TRACKED non-gate file (scripts/mutants.sh, which is not under gates/), so the runner
# temp-commits then restores it. Verifies against CODE, not comments.
set -eu

before="$(grep -c 'base_verdict="RED"' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03d-baseline-red-passes: expected exactly 1 'base_verdict=\"RED\"' in scripts/mutants.sh," >&2
    echo "                          found ${before}. The baseline classifier has been reshaped —" >&2
    echo "                          re-author this mutant against it." >&2
    exit 1
fi

perl -0pi -e 's#base_verdict="RED"#base_verdict="GREEN"#' scripts/mutants.sh

if grep -q 'base_verdict="RED"' scripts/mutants.sh; then
    echo "g03d-baseline-red-passes: the RED classification is still present — mutation did not apply" >&2
    exit 1
fi
exit 0
