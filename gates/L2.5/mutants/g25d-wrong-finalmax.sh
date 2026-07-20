#!/usr/bin/env sh
# MUTANT (G25d, constant half) — the kept-set cap is set to the WRONG bound: FinalMax = 3 instead of 5.
#
# G25d guards two distinct facts: (1) Trim enforces the cap (see g25d-uncapped-trim), and (2) the cap
# is 5 — the upper end of "keep 3–5" (docs/01 §7). This mutant deletes fact (2): it collapses the cap
# to the FLOOR, the exact "keep 3–5 -> I'll cap at 3" off-by-two a builder could ship after misreading
# the range. The gate's `FinalMax != 5` assertion must go RED. Distinct from g25d-uncapped-trim, which
# leaves the constant alone and removes the enforcement — the two halves of the same gate.
#
# Verified against CODE: keyed on the `const FinalMax = 5` declaration in funnel.go, not a comment
# (docs/04 #5).
set -eu

perl -pi -e 's/^const FinalMax = 5$/const FinalMax = 3 \/\/ MUTANT g25d: cap collapsed to the floor/' services/knowledge/funnel.go

if grep -qE '^const FinalMax = 5$' services/knowledge/funnel.go; then
    echo "g25d-wrong-finalmax: FinalMax is still 5 — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'const FinalMax = 3 // MUTANT g25d' services/knowledge/funnel.go; then
    echo "g25d-wrong-finalmax: FinalMax was not changed to 3 — mutation did not apply" >&2
    exit 1
fi
exit 0
