#!/usr/bin/env sh
# MUTANT (G0.3m, arm 2) — the CONTROL half. "Names exactly one gate" is delivered as BYTE EQUALITY: the
# alternative is anchored end to end and compared to the gate names, instead of being asked how many gates
# it MATCHES.
#
# THIS IS THE WRONG FIX FOR 24MUT-P12, AND IT IS THE ONE A HURRIED ROUND WOULD SHIP. The finding says a
# `.gate` must name the gate it certifies; the cheapest reading of that is *the pattern IS the gate name*.
# It closes arm 1 perfectly — the bare prefix `TestG95_` is not equal to either gate name, so it is
# credited to none — which is exactly why the control is needed: a narrowing that satisfies the defect arm
# and nothing else is indistinguishable from a rule that rejects everything (G0.2a, G0.3a, and this
# reviewer's own recorded error).
#
# WHAT IT COSTS, measured in this tree rather than argued: 18 recorded mutants declare a pattern that is
# not byte-identical to a gate name — 13 written `Top/subtest` (gates/verbs-substance declares nine) and 5
# anchored `Test…$`. Every one of them would be reported as naming no gate, every gate they certify would
# join `MISSING`, and the reviewer would be sent to re-author 18 mutants that are fine. That is the false-
# ACCUSATION direction this function has already shipped twice, and it is why the predicate is a MATCH
# COUNT (`grep -Ec`, the same engine as the selection it guards) and not a string compare.
#
# A REAL BUG SOMEONE COULD SHIP: anchoring a regex is the standard remedy for "this pattern is too loose",
# and it is the correct remedy in most places. Here it silently changes the QUESTION from "how many gates
# does this claim select" to "is this claim spelled like a gate name", and a `-run` pattern is not a name —
# it is a regex over a '/'-split path, which is why the live rule takes `${ar_a%%/*}` and this one does not.
#
# ATTRIBUTION, stated rather than assumed and traced through all three arms. Arm 1: the bare prefix fails
# under BOTH rules, so both its gates still reach MISSING and it stays GREEN. Arm 3: each alternative of
# the declared alternation IS a bare gate name, matches itself anchored, so it stays GREEN. Only arm 2 —
# the two per-gate patterns that are not bare names — reddens. The control arm is the one this mutation
# exists for and the only one it moves.
#
# Verified against CODE (scripts/mutants.sh, alternatives_resolve_to_one): four-space indent, exactly one
# occurrence of the match-count line.
set -eu

OLD='    ar_n="$(printf '"'"'%s\n'"'"' "${ar_all}" | grep -Ec -- "${ar_a%%/*}" 2>/dev/null)" || ar_n=0'
NEW='    ar_n="$(printf '"'"'%s\n'"'"' "${ar_all}" | grep -Ec -- "^${ar_a}$" 2>/dev/null)" || ar_n=0 # MUTANT g03m2-byte-equality-instead-of-a-match'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03m2-byte-equality-instead-of-a-match: expected exactly 1 match-count line in" >&2
    echo "                                       scripts/mutants.sh, found ${before}." >&2
    echo "                                       alternatives_resolve_to_one has been reshaped —" >&2
    echo "                                       re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03m2-byte-equality-instead-of-a-match: the match-count line survived — mutation did not" >&2
    echo "                                       apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03m2-byte-equality-instead-of-a-match: the replacement is not present — mutation did not" >&2
    echo "                                       apply." >&2
    exit 1
fi
exit 0
