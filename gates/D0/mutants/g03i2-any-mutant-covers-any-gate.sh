#!/usr/bin/env sh
# MUTANT (G0.3i, arm 2) — the per-GATE rule stops asking whether the mutant NAMES this gate: the pattern
# match is gone, so every recorded mutant in the unit is credited to every gate in it.
#
# OPEN-FINDINGS 24MUT-P10, THE OTHER SIDE OF IT, and this is why arm 2 exists. The fix is a NARROWING, and
# every narrowing can be delivered by loosening the other side instead: delete this one `|| continue` and
# the two routes agree perfectly, both at FILE granularity, and arm 1 goes green. That is the reconciliation
# downwards the gate file's header names in advance.
#
# A REAL BUG SOMEONE COULD SHIP: it reads as a redundant filter — the loop is already iterating this gate's
# mutants directory, so "does this one match" looks like a leftover. It is the only line in the function
# that ever asks the question the whole finding is about, and 21 of 33 gate directories take this route.
#
# ATTRIBUTION, stated rather than assumed: this reddens BOTH arm 1 and arm 2 — with the pattern match gone
# the id-route unit is decided by this same loop and is also falsely covered. The `.gate` names arm 2
# because arm 2 is the arm that exists for this direction, and a mutant certifies the gates it REDDENS
# (24MUT-P11); naming a subset under-claims, which is the honest direction.
#
# Verified against CODE (scripts/mutants.sh, verify_coverage's per-gate loop): eight-space indent, one
# occurrence, and it is the line the ordering comment above it calls load-bearing.
set -eu

OLD='        printf '"'"'%s\n'"'"' "${t}" | grep -Eq "${p%%/*}" || continue'
NEW='        : # MUTANT g03i2-any-mutant-covers-any-gate (the name match is gone)'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03i2-any-mutant-covers-any-gate: expected exactly 1 per-GATE pattern match in" >&2
    echo "                                  scripts/mutants.sh, found ${before}. The loop has been" >&2
    echo "                                  reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03i2-any-mutant-covers-any-gate: the pattern match survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03i2-any-mutant-covers-any-gate: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
