#!/usr/bin/env sh
# MUTANT (G-SBL-a) — SBL-1's whole carve-out is deleted: the discriminator's guard condition has its
# marker/bounds conjuncts replaced with a constant `false`, so the branch that recognises a
# baseline/reference-condition qualifier on a flagged value NEVER fires — `hasValueFlag` is still
# SYNTACTICALLY read (so the mutant compiles: dropping the read entirely makes it an unused local and the
# package fails to build, which is a runner error, not a red gate) but the conjunction it feeds is dead,
# and dropsScopeAdjunct falls straight through to the ordinary, unwidened drop test on every scope adjunct —
# exactly condition (6)'s shape before D-13/SBL-1 landed.
#
# THE STORY. This is the literal regression D-13 exists to fix: the SBL-1/SBL-2 comment stays, the
# valueFlagWords and baselineConditionMarkers lexicons stay, hasValueFlag is still computed — but the
# conjuncts that actually consult the marker table are short-circuited to `false`, so all of that machinery
# becomes dead code that decides nothing. A refactor that "simplifies" the condition, or a merge that
# half-reverts the D-13 commit, reproduces this exactly.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: valueFlagWords, baselineConditionMarkers, the hasValueFlag
# computation loop (and one syntactic read of it, so the package still compiles), scopeAdjunctHeadLen, the
# drop-test loop below the guard, and every earlier condition — only the ONE guard line is touched.
# PREDICTED: G-SBL-a RED (all four rows revert to REFUSED, D-13's own finding reappears verbatim); G-SBL-b/
# -c GREEN, unchanged (neither arm's verdict at HEAD depended on this branch ever firing — -b's rows already
# fell through it false, -c never reaches condition (6)'s drop test at all).
#
# Verified against CODE, never comments: the anchor is the guard line itself.
set -eu
s=api/grounding/support.go

nguard="$(grep -c -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}")"
nflag="$(grep -c -F '	hasValueFlag := false' "${s}")"
nmarkers="$(grep -c -F 'var baselineConditionMarkers = map[string]bool{' "${s}")"
if [ "${nguard}" -ne 1 ] || [ "${nflag}" -ne 1 ] || [ "${nmarkers}" -ne 1 ]; then
    echo "gsbl-a-delete-the-carve-out: expected exactly one guard line, one hasValueFlag init and one" >&2
    echo "        baselineConditionMarkers table in ${s}; found ${nguard}, ${nflag}, ${nmarkers}. The" >&2
    echo "        discriminator has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\t\tif hasValueFlag && i\+n < len\(clean\) && baselineConditionMarkers\[clean\[i\+n\]\] \{/\t\tif hasValueFlag \&\& false {/' "${s}"

if grep -q -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}"; then
    echo "gsbl-a-delete-the-carve-out: the guard condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '		if hasValueFlag && false {' "${s}"; then
    echo "gsbl-a-delete-the-carve-out: the short-circuited guard is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	hasValueFlag := false' "${s}"; then
    echo "gsbl-a-delete-the-carve-out: hasValueFlag's own computation was removed as well. It must" >&2
    echo "        SURVIVE (dead but present), so the RED attributes to the guard being short-circuited," >&2
    echo "        not to the flag computation being gone." >&2
    exit 1
fi
if ! grep -q -F 'var baselineConditionMarkers = map[string]bool{' "${s}"; then
    echo "gsbl-a-delete-the-carve-out: baselineConditionMarkers was removed as well." >&2
    exit 1
fi
