#!/usr/bin/env sh
# MUTANT (G0.3i, arm 3 — THE CONTROL) — the per-GATE verdict is inverted: a gate whose recorded mutant
# names it AND applies is reported MISSING, and a gate nothing names is reported covered.
#
# THE FAILURE THIS CONTROL EXISTS FOR. `24MUT-P10`'s fix makes the coverage check stricter, and the way a
# strictness change fails is by becoming a check that flags everything — which is the same uselessness as a
# rule that rejects everything (G0.2a, G0.3a, and this reviewer's own recorded error). It fails silently,
# because `just mutants` exits 1 before and after any normal pass, and the 47 long-standing MISSING gates
# are exactly the noise that would hide a tree-wide flip for a round.
#
# A REAL BUG SOMEONE COULD SHIP: an inverted comparison in a two-variable predicate, in a loop where the
# neighbouring line sets the other variable. That is not hypothetical in this file — `24MUT-P9` was
# `-eq 1` where `-eq 0` was meant, one line away, and G0.3g3 mutates the rot half of the same pair.
#
# WHY THIS LINE AND NOT THE ROT DENIAL: G0.3g3 already owns the rot denial. This is the `hit` half — the
# one 24MUT-P10's fix newly made reachable for the 21 bare-`g` directories that could never be judged by
# this rule at all before F-vc-1.
#
# Verified against CODE (scripts/mutants.sh, verify_coverage's per-gate loop): six-space indent, one
# occurrence.
set -eu

OLD='      [ "${hit}" -eq 0 ] && uncovered="${uncovered} ${t}"'
NEW='      [ "${hit}" -eq 1 ] && uncovered="${uncovered} ${t}" # MUTANT g03i3-a-covered-gate-is-flagged'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03i3-a-covered-gate-is-flagged: expected exactly 1 uncovered-accumulation line in" >&2
    echo "                                 scripts/mutants.sh, found ${before}. verify_coverage's" >&2
    echo "                                 per-gate loop has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03i3-a-covered-gate-is-flagged: the original predicate survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03i3-a-covered-gate-is-flagged: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
