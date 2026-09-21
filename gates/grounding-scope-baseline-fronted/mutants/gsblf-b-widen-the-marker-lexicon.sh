#!/usr/bin/env sh
# MUTANT (G-SBLF-b) — baselineConditionMarkers, the SAME closed set `dropsScopeAdjunct` (condition 6) and
# `frontedLeadIsBaselineCondition` (condition 5, this unit's own carve-out) both read, is widened to add
# two entries naming b3/b4's OWN exceptional conditions verbatim ("loss-of-coolant", "short-circuit"). No
# guard's code is touched; only the data both gatekeepers read is corrupted.
#
# THE STORY, AND WHY IT MUST BE THE SHARED LEXICON RATHER THAN dropsFrontedAdjunct'S OWN GUARD CODE:
# measured first (recorded here because the measurement mattered, not just the result) that mutating
# dropsFrontedAdjunct's guard alone to license any fronted adjunct on a flagged value — deleting the
# frontedLeadIsBaselineCondition call — is VACUOUS against G-SBLF-b: condition 6 (dropsScopeAdjunct) scans
# for the SAME adjunct at every position INCLUDING position 0 regardless of what condition 5 decided, so a
# fronted exceptional-condition adjunct that slips past a broken condition 5 is still independently caught
# and refused by condition 6 before sentenceBacksClaim returns true. Condition 5's own carve-out is
# load-bearing for the ADMIT direction (G-SBLF-a: an incorrect refusal in condition 5 returns immediately
# and condition 6 never runs) but NOT for the REFUSE direction of a same-site defect (G-SBLF-b), because
# condition 6 backstops it regardless. The one mutation that reaches BOTH gatekeepers at once, and so is
# not defeated by that backstop, is corrupting the DATA they share: widen baselineConditionMarkers itself
# and frontedLeadIsBaselineCondition wrongly exempts the fronted lead AND dropsScopeAdjunct wrongly
# exempts the same occurrence when it re-scans from position 0, so nothing refuses b3/b4 at all.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: both guard lines (condition 5's and condition 6's), hasValueFlag
# in both functions, valueFlagWords, and every entry baselineConditionMarkers already had — nothing is
# removed, two entries are added.
# PREDICTED: G-SBLF-b RED (b3 flips REFUSED -> ADMITTED on "loss-of-coolant" now matching fronted; b4 flips
# on "short-circuit" now matching fronted); G-SBLF-a GREEN, unchanged (none of its four rows' markers are
# these two words); G-SBLF-c GREEN, unchanged. This mutation ALSO reds `gates/grounding-scope-baseline`'s
# own G-SBL-b (same shared map, its trailing-site rows b3/b4) — expected and not a defect in either
# contract: the two gates observe the same corrupted data from two independent fixture sets, which is
# depth, not duplication.
#
# Verified against CODE, never comments: the anchor is the map literal's own closing line.
set -eu
s=api/grounding/support.go

norig="$(grep -c -F '	"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,' "${s}")"
if [ "${norig}" -ne 1 ]; then
    echo "gsblf-b-widen-the-marker-lexicon: expected exactly one baselineConditionMarkers closing row in" >&2
    echo "        ${s}; found ${norig}. The lexicon has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\t"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,\n/\t"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,\n\t"loss-of-coolant": true, "short-circuit": true,\n/' "${s}"

if ! grep -q -F '	"loss-of-coolant": true, "short-circuit": true,' "${s}"; then
    echo "gsblf-b-widen-the-marker-lexicon: the widened row is absent — mutation did not apply." >&2
    exit 1
fi
if [ "$(grep -c -F '	"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,' "${s}")" -ne 1 ]; then
    echo "gsblf-b-widen-the-marker-lexicon: the original closing row did not survive intact." >&2
    exit 1
fi
if ! grep -q -F '	if hasValueFlag && frontedLeadIsBaselineCondition(sentence[:i]) {' "${s}"; then
    echo "gsblf-b-widen-the-marker-lexicon: condition 5's guard line was changed as well. It must SURVIVE," >&2
    echo "        so the RED attributes to the shared lexicon being corrupted, not to either guard's own" >&2
    echo "        code changing." >&2
    exit 1
fi
