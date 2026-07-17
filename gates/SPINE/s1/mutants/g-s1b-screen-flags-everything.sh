#!/usr/bin/env sh
# MUTANT (G-S1b) — Screen flags EVERYTHING (the over-broad screen, the other vacuous half).
#
# The match guard now short-circuits true, so the first signal matches every input and Screen
# returns Tainted for ordinary corpus text. A screener that flags everything passes G-S1a for the
# wrong reason and teaches the operator to disable it — which is exactly when the adversary wins
# (docs/04). G-S1b must go RED; G-S1a stays green (injection is still, trivially, flagged).
#
# Verified against CODE: the match guard reads `if true || ...`.
set -eu

perl -0pi -e 's/\t\tif s\.re\.MatchString\(text\) \{/\t\tif true || s.re.MatchString(text) {/' services/guard/injection.go

if ! grep -q 'if true || s.re.MatchString(text) {' services/guard/injection.go; then
    echo "g-s1b: the match guard was not forced true — mutation did not apply" >&2
    exit 1
fi
exit 0
