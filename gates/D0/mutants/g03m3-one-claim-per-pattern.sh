#!/usr/bin/env sh
# MUTANT (G0.3m, arm 3) — the SECOND CONTROL. The alternation split is gone: the whole `-run` pattern is
# treated as ONE claim, so the rule collapses to the bare arity rule *a `.gate` must select exactly one
# gate*.
#
# THIS IS THE FIX SHAPE 24MUT-P12 FIRST OFFERED AND THE ONE G0.3m REFUSES. It closes arm 1 — the bare
# prefix selects two gates, so it is credited to none — and it is one line shorter than the rule that
# shipped. What it cannot express is a TRUE statement: one mutation really can red two gates.
# `gates/L1.3/mutants/g13c-refuse-all.gate` is that shape today, it names both of its gates in an explicit
# alternation, and those two gates have no other covering evidence. Under this mutation g13c names nothing,
# both its gates join `MISSING`, and the only honest way to get them back out is to split one mutation into
# two `.gate` files that lie about what they redden — an exam that cannot record a true statement gets
# routed around. `G0.3j2` makes the identical choice one route over, so this mutation would also put the
# two routes back into disagreement, from the opposite side.
#
# A REAL BUG SOMEONE COULD SHIP: `set -- $(top_alternatives "${ar_pat}")` is three tokens of indirection
# over what looks like a single value, and the tree has ONE multi-alternative `.gate` in 440. A cleanup
# that inlines the "obvious" case — one pattern, one claim — passes every other arm, leaves
# `top_alternatives` defined and unit-testable and unused, and the census that would catch it prints
# 439/440 unchanged.
#
# ATTRIBUTION, stated rather than assumed and traced through all three arms. Arm 1: `TestG95_` is one
# alternative either way and matches two gates either way, so it stays GREEN. Arm 2: neither pattern
# contains a `|`, so the split is the identity there and it stays GREEN. Only arm 3 — the declared
# alternation — reddens, and it reddens because its one mutant is credited to neither of the two gates it
# genuinely makes red.
#
# WHY NOT MUTATE `top_alternatives` ITSELF (e.g. drop its paren/bracket awareness): that would be a mutant
# for a property NO arm of G0.3m observes — this tree holds no `A(B|C)` or `A[B|C]` pattern — and a mutant
# whose gate cannot see it is theatre. The split's presence is observable; its cleverness is not, and that
# is recorded in REVIEW-r21-accept.md rather than papered over.
#
# Verified against CODE (scripts/mutants.sh, alternatives_resolve_to_one): two-space indent, exactly one
# occurrence of the positional-parameter split.
set -eu

OLD='  set -- $(top_alternatives "${ar_pat}")'
NEW='  set -- "${ar_pat}" # MUTANT g03m3-one-claim-per-pattern (the alternation split is gone)'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03m3-one-claim-per-pattern: expected exactly 1 alternation split in scripts/mutants.sh," >&2
    echo "                            found ${before}. alternatives_resolve_to_one has been" >&2
    echo "                            reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03m3-one-claim-per-pattern: the alternation split survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03m3-one-claim-per-pattern: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
