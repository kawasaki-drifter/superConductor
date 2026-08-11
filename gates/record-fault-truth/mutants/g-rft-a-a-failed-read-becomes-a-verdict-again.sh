#!/usr/bin/env sh
# MUTANT (G-RFT-a, the OTHER direction) — the walk's non-verdict branch starts classifying itself as a
# statement about the record. This is 24REC-P10 REINSTATED, and it is the regression this unit exists for.
#
# THE STORY. `verifyRecord`'s first branch has two arms: `errors.As(werr, &verdict)` returns
# `unattestedf(...)`, and everything else returns `fmt.Errorf("record read: %w", werr)`. Those two lines
# differ by one identifier and one prefix word. Somebody tidying the function — "both arms return an error
# about the record, why are they different?" — makes them the same, or a merge takes the `unattestedf` from
# the line above. The result compiles, reads well, and is the exact defect the finding named: a cancelled
# client context, an expired deadline and a closed store all become publishable, so five operator surfaces
# refuse until reboot because a browser tab closed.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-RFT-a's `healthy record × broken read` row asserts
# that an error carrying nothing about the record must NOT be publishable. Under this mutation every cell
# of that row at the `attestRecord` detector goes publishable, at BOTH the store-closed shape (which no
# context-shaped fix reaches) and the two context shapes.
#
# ⚠️ IT IS NOT THE SAME MUTANT AS ITS SIBLING. The sibling deletes the classification from the VERDICT
# branch (fail-open, a tamper becomes silence); this one adds it to the PLUMBING branch (fail-closed, a
# closed laptop becomes a tamper). A fix that satisfied only one of the two would leave the other red, and
# that is the point of running both: CONTRACT.md §1's property has two halves that fail in opposite
# directions, so one mutant cannot certify it.
#
# THE VERDICT ARM IS DELIBERATELY LEFT STANDING, which keeps G-RFT-a's anti-vacuity clause 2 satisfied
# (both graded buckets occupied at that detector) so the arm FAILS on its assertion rather than reporting
# INCONCLUSIVE.
#
# Verified against CODE: the anchor is the RETURN EXPRESSION `fmt.Errorf("record read: %w", werr)`, which
# appears exactly once. The long comment above it is not matched, so rewording it does not rot this mutant.
set -eu
f=services/knowledge/record_chain.go

before="$(grep -c 'return fmt.Errorf("record read: %w", werr)' "${f}")"
if [ "${before}" -ne 1 ]; then
    echo "g-rft-a-a-failed-read-becomes-a-verdict-again: expected exactly one plumbing return in ${f};" >&2
    echo "                                              found ${before}. verifyRecord's first branch has" >&2
    echo "                                              been reshaped — re-author." >&2
    exit 1
fi

verdict="$(grep -c 'return unattestedf("record verify: %s", verdict.sentence)' "${f}")"
if [ "${verdict}" -ne 1 ]; then
    echo "g-rft-a-a-failed-read-becomes-a-verdict-again: the VERDICT arm this mutant must leave standing" >&2
    echo "                                              is not there (found ${verdict}). Without it a RED" >&2
    echo "                                              cannot be attributed. Re-author." >&2
    exit 1
fi

perl -0pi -e 's/return fmt\.Errorf\("record read: %w", werr\)/return unattestedf("record read: %v", werr)/' "${f}"

if grep -q 'return fmt.Errorf("record read: %w", werr)' "${f}"; then
    echo "g-rft-a-a-failed-read-becomes-a-verdict-again: the plumbing return survived — mutation did not" >&2
    echo "                                              apply." >&2
    exit 1
fi
if ! grep -q 'return unattestedf("record read: %v", werr)' "${f}"; then
    echo "g-rft-a-a-failed-read-becomes-a-verdict-again: the mutated return is not there either — the edit" >&2
    echo "                                              landed somewhere unintended." >&2
    exit 1
fi
if [ "$(grep -c 'return unattestedf("record verify: %s", verdict.sentence)' "${f}")" -ne 1 ]; then
    echo "g-rft-a-a-failed-read-becomes-a-verdict-again: the VERDICT arm was changed too. This mutant must" >&2
    echo "                                              leave it standing or the arm reports INCONCLUSIVE." >&2
    exit 1
fi
exit 0
