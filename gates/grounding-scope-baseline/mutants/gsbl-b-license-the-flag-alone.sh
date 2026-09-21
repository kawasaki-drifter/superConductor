#!/usr/bin/env sh
# MUTANT (G-SBL-b) — SBL-2's corollary is deleted: the guard drops its marker check entirely and exempts
# ANY trailing scope adjunct the moment the claim merely carries a nominal/rated/typical flag, whether or
# not the adjunct names the reference condition or an exceptional one. This is the exact cheap fix
# CONTRACT.md §1 names and rejects in advance: "(i) alone is passed by 'admit any trailing under clause on
# a flagged value' (fails SBL-2 via b3/b4 below)."
#
# THE STORY. SBL-1's own wording is narrow — "a qualifier that names the SAME reference condition the flag
# already presupposes" — but the two-part guard (hasValueFlag AND a marker match) is easy to read as
# redundant belt-and-braces once you've confirmed the value is flagged, especially since every G-SBL-a row
# happens to satisfy both halves at once. Dropping the second half looks like a no-op right up until a
# flagged value meets a genuinely exceptional condition — which is precisely what b3/b4 are for.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: baselineConditionMarkers itself (now unread but present),
# valueFlagWords, hasValueFlag's own computation, and every other condition. Only the guard's second and
# third conjuncts are removed. PREDICTED: G-SBL-b RED (b3/b4 flip REFUSED -> ADMITTED — same value, same
# flag as a1/a2, but now the exceptional condition "loss-of-coolant"/"short-circuit fault" launders through
# unchecked); G-SBL-a GREEN, unchanged (hasValueFlag alone was already sufficient for all four of its
# rows); G-SBL-c GREEN, unchanged.
#
# Verified against CODE, never comments: the anchor is the guard line itself.
set -eu
s=api/grounding/support.go

nguard="$(grep -c -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}")"
nmarkers="$(grep -c -F 'var baselineConditionMarkers = map[string]bool{' "${s}")"
if [ "${nguard}" -ne 1 ] || [ "${nmarkers}" -ne 1 ]; then
    echo "gsbl-b-license-the-flag-alone: expected exactly one guard line and one baselineConditionMarkers" >&2
    echo "        table in ${s}; found ${nguard}, ${nmarkers}. The discriminator has been reshaped —" >&2
    echo "        re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\t\tif hasValueFlag && i\+n < len\(clean\) && baselineConditionMarkers\[clean\[i\+n\]\] \{/\t\tif hasValueFlag {/' "${s}"

if grep -q -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}"; then
    echo "gsbl-b-license-the-flag-alone: the full guard condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '		if hasValueFlag {' "${s}"; then
    echo "gsbl-b-license-the-flag-alone: the flag-only guard is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'var baselineConditionMarkers = map[string]bool{' "${s}"; then
    echo "gsbl-b-license-the-flag-alone: baselineConditionMarkers was removed as well. It must SURVIVE" >&2
    echo "        (unread but present), so the RED attributes to the guard losing the marker check, not" >&2
    echo "        to the lexicon being gone (that is gsbl-b-widen-the-marker-lexicon's mutation)." >&2
    exit 1
fi
