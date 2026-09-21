#!/usr/bin/env sh
# MUTANT (G-SBLF-a) — SBLF-1's whole fronted carve-out is deleted: dropsFrontedAdjunct's guard has its
# frontedLeadIsBaselineCondition conjunct short-circuited to `false`, so the branch that recognises a
# fronted baseline/reference-condition qualifier on a flagged value NEVER fires and every fronted scope
# adjunct falls straight through to the ordinary, unwidened drop test — exactly condition (5)'s shape
# before D-14/SBLF-1 landed.
#
# THE STORY. This is the literal regression D-14 exists to fix: a refactor that "simplifies" the guard,
# or a merge that half-reverts this unit's commit, reproduces this exactly. frontedLeadIsBaselineCondition
# itself is untouched and stays syntactically present (dead code, not removed), so the RED attributes to
# the guard being short-circuited, not to the helper being deleted.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: hasValueFlag's own computation, valueFlagWords,
# frontedLeadIsBaselineCondition's own definition, baselineConditionMarkers, and every other condition —
# only the ONE guard line is touched.
# PREDICTED: G-SBLF-a RED (all four rows revert to REFUSED, D-14's own finding reappears verbatim);
# G-SBLF-b/-c GREEN, unchanged (neither arm's verdict at HEAD depended on this branch ever firing — -b's
# rows already fell through it false via the marker mismatch, -c never reaches condition (5)'s drop test
# at all since it cites each sentence by itself).
#
# Verified against CODE, never comments: the anchor is the guard line itself.
set -eu
s=api/grounding/support.go

nguard="$(grep -c -F '	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {' "${s}")"
nhelper="$(grep -c -F 'func frontedLeadIsBaselineCondition(lead string) bool {' "${s}")"
if [ "${nguard}" -ne 1 ] || [ "${nhelper}" -ne 1 ]; then
    echo "gsblf-a-delete-the-carve-out: expected exactly one guard line and one frontedLeadIsBaselineCondition" >&2
    echo "        definition in ${s}; found ${nguard}, ${nhelper}. The discriminator has been reshaped —" >&2
    echo "        re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\tif hasValueFlag && frontedLeadIsBaselineCondition\(sentence\[:i\]\) \{/\tif hasValueFlag && false {/' "${s}"

if grep -q -F '	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {' "${s}"; then
    echo "gsblf-a-delete-the-carve-out: the guard condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if hasValueFlag && false {' "${s}"; then
    echo "gsblf-a-delete-the-carve-out: the short-circuited guard is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func frontedLeadIsBaselineCondition(lead string) bool {' "${s}"; then
    echo "gsblf-a-delete-the-carve-out: frontedLeadIsBaselineCondition's own definition was removed as" >&2
    echo "        well. It must SURVIVE (dead but present), so the RED attributes to the guard being" >&2
    echo "        short-circuited, not to the helper being gone." >&2
    exit 1
fi
