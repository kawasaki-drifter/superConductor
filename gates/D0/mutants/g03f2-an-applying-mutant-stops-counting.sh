#!/usr/bin/env sh
# MUTANT (G0.3f2) — the ANTI-VACUITY half. The per-GATE route stops treating an APPLYING mutant as
# evidence, so every gate it judges is reported MISSING, forever, whatever anyone records.
#
# This is the failure mode that makes the other half worthless, and it is this project's own recorded
# error twice over: "a rule that rejects everything passes *rejects a gates/ diff*", G0.2a and G0.3a
# exist for it, and the reviewer has shipped it. A coverage check that reports MISSING no matter what has
# not been made strict — it has been made useless, and the 33 long-standing MISSING gates mean the noise
# has somewhere to hide.
#
# A REAL BUG SOMEONE COULD SHIP: it is one character away from the 24MUT-P9 tightening that landed on
# this same line on 2026-07-30. Tighten the predicate, lose the positive branch, and every unit in the
# tree reads uncovered — with `just mutants` exiting 1 before and after, exactly as the project's own
# standing note says it always does.
#
# Verified against CODE: eight-space indent, the whole one-line if/else, exactly one occurrence.
set -eu

before="$(grep -cF '        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03f2-an-applying-mutant-stops-counting: expected exactly 1 per-GATE applies check in" >&2
    echo "                                         scripts/mutants.sh, found ${before}. The per-gate" >&2
    echo "                                         loop has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/        if \[ "\$\?" -eq 0 \]; then hit=1; else rot=1; fi/        if [ "\$?" -eq 0 ]; then hit=0; else rot=1; fi # MUTANT g03f2-an-applying-mutant-stops-counting/' scripts/mutants.sh

if ! grep -qF '        if [ "$?" -eq 0 ]; then hit=0; else rot=1; fi # MUTANT g03f2-an-applying-mutant-stops-counting' scripts/mutants.sh; then
    echo "g03f2-an-applying-mutant-stops-counting: the mutation did not land — an applying mutant still" >&2
    echo "                                         sets hit=1." >&2
    exit 1
fi
exit 0
