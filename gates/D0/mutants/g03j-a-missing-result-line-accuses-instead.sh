#!/usr/bin/env sh
# MUTANT (G0.3j, arm 1) — `apply_one`'s certification test is inverted on the POST side: a gate observed
# still PASSING under the mutation is skipped, and a gate with no post-mutation result line is accused.
#
# OPEN-FINDINGS 24MUT-P11 (MED), reproduced at the line that fixed it. With this inversion the uncertified
# set is empty for exactly the case the finding is about — one gate red, one gate left green under the same
# `-run` pattern — so the runner prints `RED (gate <PATTERN> caught it)` and the unqualified
# `MUTANT PASS:` banner over a gate that was GREEN before the mutation and GREEN under it, which is
# verbatim the runner's own definition of VACUOUS.
#
# A REAL BUG SOMEONE COULD SHIP, and the report records it as the live residual (`H-r19-3`): this is a
# two-line predicate whose two lines mean opposite things — `in post_red -> skip` and
# `NOT in post_live -> skip` — and the second is the one the builder deliberately wrote as POSITIVE
# evidence rather than as "no FAIL line". Flipping `||` to `&&` there is one character and it reads as
# tidying an inconsistency between two adjacent lines. It is the difference between "certify from what was
# observed" and "certify from what was not".
#
# ATTRIBUTION. This reddens ARM 1 only, and by construction: in arm 2 BOTH gates are in `post_red`, so the
# first line of the loop skips them before this one is reached, the uncertified set is empty either way,
# and the control still passes. The RED is therefore attributable to the left-green case and to nothing
# else.
#
# Verified against CODE (scripts/mutants.sh, apply_one): four-space indent, one occurrence.
set -eu

OLD='    printf '"'"'%s\n'"'"' "${post_live}" | grep -qxF "${bg}" || continue'
NEW='    printf '"'"'%s\n'"'"' "${post_live}" | grep -qxF "${bg}" && continue # MUTANT g03j-a-missing-result-line-accuses-instead'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03j-a-missing-result-line-accuses-instead: expected exactly 1 post_live membership test in" >&2
    echo "                                            scripts/mutants.sh, found ${before}. apply_one's" >&2
    echo "                                            certification loop has been reshaped — re-author." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03j-a-missing-result-line-accuses-instead: the original test survived — did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03j-a-missing-result-line-accuses-instead: the replacement is not present — did not apply." >&2
    exit 1
fi
exit 0
