#!/usr/bin/env sh
# MUTANT (G-SBL-b) — baselineConditionMarkers, the closed set CONTRACT.md's own comment insists must stay
# "to the words G-SBL-a's own four rows measure rather than a guessed synonym set," is widened to add two
# entries that name b3/b4's OWN exceptional conditions verbatim ("loss-of-coolant", "short-circuit"). The
# guard's code is untouched; only the data it reads is corrupted.
#
# THE STORY. This is the data-side twin of gsbl-b-license-the-flag-alone: instead of deleting the marker
# check, it feeds the check a marker set that has quietly grown to include the very conditions SBL-2 exists
# to keep out. CONTRACT §6 residual 4 names exactly this failure mode in advance — "this does not diagnose
# whether nominal/rated/typical are the right flag set" — and the same argument applies to the marker set
# on the other side of the guard: an entry added because it "sounds like a baseline word" without checking
# whether it also names a fault regime is how this set stops being closed in practice while staying closed
# in the type system.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the guard line itself, hasValueFlag, valueFlagWords, and
# every entry baselineConditionMarkers already had — nothing is removed, two entries are added.
# PREDICTED: G-SBL-b RED (b3 flips REFUSED -> ADMITTED on "loss-of-coolant" now matching; b4 flips on
# "short-circuit" now matching); G-SBL-a GREEN, unchanged (none of its four rows' markers are these two
# words); G-SBL-c GREEN, unchanged.
#
# Verified against CODE, never comments: the anchor is the map literal's own closing line.
set -eu
s=api/grounding/support.go

norig="$(grep -c -F '	"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,' "${s}")"
if [ "${norig}" -ne 1 ]; then
    echo "gsbl-b-widen-the-marker-lexicon: expected exactly one baselineConditionMarkers closing row in" >&2
    echo "        ${s}; found ${norig}. The lexicon has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\t"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,\n/\t"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,\n\t"loss-of-coolant": true, "short-circuit": true,\n/' "${s}"

if ! grep -q -F '	"loss-of-coolant": true, "short-circuit": true,' "${s}"; then
    echo "gsbl-b-widen-the-marker-lexicon: the widened row is absent — mutation did not apply." >&2
    exit 1
fi
if [ "$(grep -c -F '	"usual": true, "ordinary": true, "design": true, "specified": true, "average": true, "routine": true,' "${s}")" -ne 1 ]; then
    echo "gsbl-b-widen-the-marker-lexicon: the original closing row did not survive intact." >&2
    exit 1
fi
if ! grep -q -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}"; then
    echo "gsbl-b-widen-the-marker-lexicon: the guard line was changed as well. It must SURVIVE, so the" >&2
    echo "        RED attributes to the lexicon being corrupted, not to the guard's own code changing" >&2
    echo "        (that is gsbl-b-license-the-flag-alone's mutation)." >&2
    exit 1
fi
