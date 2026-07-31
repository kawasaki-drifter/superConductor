#!/usr/bin/env sh
# MUTANT (G0.3i, arm 1) — `verify_coverage` takes the id route's COVERED answer as a coverage decision
# again, `continue`ing to the next FILE without ever asking whether a mutant NAMES this gate.
#
# OPEN-FINDINGS 24MUT-P10 (HIGH), reproduced. This is the pre-fix behaviour restored in one condition: the
# `24MUT-P10` narrowing is exactly "rc 5 is the only answer this caller acts on", and the defect is exactly
# "rc 0 is acted on too". A REAL BUG SOMEONE COULD SHIP, and one that reads as a widening for safety — the
# id family DID find applying evidence, so crediting it looks generous rather than wrong.
#
# WHAT IT COSTS, measured by the round that fixed it: EIGHT gates tree-wide read COVERED with no mutant
# naming them, three of them in gates/D0 — `TestG02b`, `TestG03c` and `TestG04e` — and one of those is the
# gate CONTRACT.md credits with catching two of the reviewer's own restore bugs.
#
# ATTRIBUTION. This reddens ARM 1 and nothing else: arm 2's unit is bare-`g`, so `id_evidence` is never
# called for it and this condition is unreachable there, and arm 3 is fully covered on both routes so the
# id route's answer and the per-GATE rule's answer agree. That is what makes the RED attributable to the id
# route rather than to coverage in general — a RED is not a right-reason RED (REVIEW-q4).
#
# Verified against CODE (scripts/mutants.sh, verify_coverage): six-space indent, exactly one occurrence.
set -eu

OLD='      if [ "${ie_rc}" -eq 5 ]; then'
NEW='      if [ "${ie_rc}" -eq 5 ] || [ "${ie_rc}" -eq 0 ]; then # MUTANT g03i-the-id-route-decides-again'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03i-the-id-route-decides-again: expected exactly 1 id-route rc check in scripts/mutants.sh," >&2
    echo "                                 found ${before}. verify_coverage has been reshaped —" >&2
    echo "                                 re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03i-the-id-route-decides-again: the original condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03i-the-id-route-decides-again: the replacement is not present — mutation did not apply." >&2
    exit 1
fi
exit 0
