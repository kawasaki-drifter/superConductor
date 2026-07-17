#!/usr/bin/env sh
# MUTANT (G-S2b) — citation resolution is dropped: a footnote pointing at nothing is accepted.
#
# firstDangling stops reporting dangling ids — the `if !known[id]` test is short-circuited so the
# loop never finds an unresolved citation. Every citation now reads as resolvable, including one
# naming an id absent from the known-set (docs/04 #3 in citation form — a name pointing at
# nothing). G-S2b must go RED; the valid-answer and per-claim gates are unaffected and stay green.
#
# Verified against CODE: firstDangling's membership test is gone; it can no longer return dangling.
set -eu

perl -0pi -e 's/\t\tif !known\[id\] \{/\t\tif false { \/\/ MUTANT: dangling check dropped/' api/grounding/grounding.go

if ! grep -q 'if false { // MUTANT: dangling check dropped' api/grounding/grounding.go; then
    echo "g-s2b: the dangling membership test was not dropped — mutation did not apply" >&2
    exit 1
fi
if grep -q 'if !known\[id\]' api/grounding/grounding.go; then
    echo "g-s2b: the membership test !known[id] still present — mutation did not fully apply" >&2
    exit 1
fi
exit 0
