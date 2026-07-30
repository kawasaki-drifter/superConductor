#!/usr/bin/env sh
# MUTANT (G0.3f) — the per-GATE coverage route goes back to counting a NO-OP as coverage.
#
# OPEN-FINDINGS 24MUT-P9, reproduced verbatim: the applies check read `-ne 1`, which drops ROTTED (1)
# and lets a NO-OP (3) straight through. `mutant_applies` has declared since 2026-07-30 that all three
# of its failure modes are disqualifying; the change landed in the producer and in two of its three
# consumers, and this was the third. So the strict rc-0 rule in `id_evidence` is bypassable one line
# later — a gate whose id-prefixed evidence fails does not go to MISSING, it FALLS THROUGH TO HERE.
#
# A mutant that mutates nothing and reports success is docs/04 #3, and this carve-out sat inside the
# mechanism built to catch it. The route is not a corner: bare-`g` filenames are 21 of 33 gate
# directories, gates/L2.3's twelve gate files and gates/guard-output's five among them.
#
# NOT `-eq 3` or any other invention: `-ne 1` is the predicate this line actually carried, and the
# defect is what that predicate admits.
#
# Verified against CODE: eight-space indent, the whole one-line if/else, exactly one occurrence.
set -eu

before="$(grep -cF '        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03f-a-noop-still-counts: expected exactly 1 per-GATE applies check in scripts/mutants.sh," >&2
    echo "                          found ${before}. verify_coverage's per-gate loop has been reshaped" >&2
    echo "                          — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/        if \[ "\$\?" -eq 0 \]; then hit=1; else rot=1; fi/        if [ "\$?" -ne 1 ]; then hit=1; else rot=1; fi # MUTANT g03f-a-noop-still-counts/' scripts/mutants.sh

if ! grep -qF '        if [ "$?" -ne 1 ]; then hit=1; else rot=1; fi # MUTANT g03f-a-noop-still-counts' scripts/mutants.sh; then
    echo "g03f-a-noop-still-counts: the mutation did not land — the per-GATE applies check does not" >&2
    echo "                          read -ne 1." >&2
    exit 1
fi
exit 0
