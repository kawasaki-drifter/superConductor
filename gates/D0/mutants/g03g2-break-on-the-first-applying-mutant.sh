#!/usr/bin/env sh
# MUTANT (G0.3g2) — the per-GATE route goes back to `break`ing out of the mutant loop on the first
# `.gate` whose `.sh` applies, so a gate's SECOND mutant can rot silently forever.
#
# OPEN-FINDINGS 24RUN-P5 (3), the same wrong question by a different mechanism. It is the same defect as
# `id_evidence`'s first-hit return and it is a SEPARATE MUTANT because it is a separate line in a
# separate function serving a separate route — and this route is the one that judges bare-`g` filenames:
# 21 of 33 gate directories, gates/L2.3's twelve gate files and gates/guard-output's five among them.
#
# A REAL BUG SOMEONE COULD SHIP, and one that reads as an optimisation: the loop's whole purpose looks
# satisfied once a mutant has been found that applies, and `applies_cached` makes the remaining
# iterations cheap enough that the `break` buys nothing. What it costs is every rot behind the first hit.
#
# WHY THE `break` AND NOT THE `rot` DENIAL: the `break` is what makes the rot UNOBSERVED. Denying
# coverage on a rot the loop never reaches is a rule about a value nothing ever sets.
#
# Verified against CODE: eight-space indent, the whole one-line if/else, exactly one occurrence.
set -eu

before="$(grep -cF '        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03g2-break-on-the-first-applying-mutant: expected exactly 1 per-GATE applies check in" >&2
    echo "                                          scripts/mutants.sh, found ${before}. The per-gate" >&2
    echo "                                          loop has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/        if \[ "\$\?" -eq 0 \]; then hit=1; else rot=1; fi/        if [ "\$?" -eq 0 ]; then hit=1; break; else rot=1; fi # MUTANT g03g2-break-on-the-first-applying-mutant/' scripts/mutants.sh

if ! grep -qF '        if [ "$?" -eq 0 ]; then hit=1; break; else rot=1; fi # MUTANT g03g2-break-on-the-first-applying-mutant' scripts/mutants.sh; then
    echo "g03g2-break-on-the-first-applying-mutant: the mutation did not land — the per-GATE mutant loop" >&2
    echo "                                          does not break on the first mutant that applies." >&2
    exit 1
fi
exit 0
