#!/usr/bin/env sh
# MUTANT (G0.3g3) — the CONTROL half. The rot denial is inverted: a gate whose recorded mutants ALL
# apply is reported MISSING, and a gate with a rot keeps its coverage.
#
# G0.3g and G0.3g2 assert that a rot reaches the MISSING line. Without this control both are satisfied
# by a coverage check that reports MISSING no matter what — the same uselessness as a rule that rejects
# everything (G0.2a, G0.3a, and this reviewer's own recorded error). The `does EVERY recorded mutant
# still apply` change landed on 2026-07-30 across two routes on one day; making it stricter in the wrong
# direction is the way it fails, and it fails silently because `just mutants` exits 1 before and after
# any normal pass.
#
# A REAL BUG SOMEONE COULD SHIP: an inverted comparison in a two-variable predicate written the same day
# in two functions. The blast radius is the whole tree — every covered unit flips to MISSING, and the
# 33 long-standing MISSING gates are exactly the noise that would hide it for a round.
#
# WHAT THIS MUTANT CANNOT REACH, recorded rather than assumed: G0.3g3's ARM 1 drives the id route, and
# coverage there is the OR of two routes — `id_evidence` returning 1 falls THROUGH to this per-GATE
# check, which then certifies the unit correctly. So no mutation of `id_evidence` alone can make arm 1
# read MISSING, and the red this mutant produces comes from ARM 2. See REVIEW-r17-accept.md §4.
#
# Verified against CODE: six-space indent on the rot-denial condition, exactly one occurrence.
set -eu

before="$(grep -cF '      if [ "${rot}" -eq 1 ]; then' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03g3-no-rot-denies-coverage: expected exactly 1 rot-denial condition in scripts/mutants.sh," >&2
    echo "                              found ${before}. verify_coverage's per-gate loop has been" >&2
    echo "                              reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/      if \[ "\$\{rot\}" -eq 1 \]; then/      if [ "\$\{rot\}" -eq 0 ]; then # MUTANT g03g3-no-rot-denies-coverage/' scripts/mutants.sh

if grep -qF '      if [ "${rot}" -eq 1 ]; then' scripts/mutants.sh; then
    echo "g03g3-no-rot-denies-coverage: the rot-denial condition survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '      if [ "${rot}" -eq 0 ]; then # MUTANT g03g3-no-rot-denies-coverage' scripts/mutants.sh; then
    echo "g03g3-no-rot-denies-coverage: the replacement is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
