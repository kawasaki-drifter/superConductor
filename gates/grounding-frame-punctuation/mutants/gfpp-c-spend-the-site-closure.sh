#!/usr/bin/env sh
# MUTANT (G-FPP-c) — THE FIX SHAPE THE FINDING RULES OUT BY NAME. The scope-adjunct scan is restricted to the
# SENTENCE-INITIAL position, so the comma-less FRONTED site closes (the finding's rows go green) and the
# TRAILING site — the site `24GROUND-P16` was filed and built to close — opens back up.
#
# THE STORY, AND IT IS THE CHEAPEST GREEN IN THE UNIT. `24GROUND-P17` reads as "the comma-less fronted
# adjunct is not being seen", and the smallest change that answers those words is "also treat the
# sentence-initial span as an adjunct". It greens `G-FPP-a` and `-b` on the first run. It is a POSITION rule
# wearing a punctuation rule's clothes, it is `24GROUND-P16` again with the comma as the enumerated variable,
# and the `24GROUND-P17` row body forbids it in those exact terms — but nothing about the finding's twelve
# rows can tell you that, which is precisely why `G-FPP-c` exists and why it was frozen as a floor rather
# than left implicit.
#
# WHY IT IS THIS MUTATION AND NOT A RE-BOUNDING. `REPORT-24GROUND-P17-builder.md` §1 proves that a change to
# the BOUND alone can only ever shorten the phrase and therefore cannot turn a refusal into an admission —
# so it predicts that any mutant which reds `G-FPP-c` must change how the phrase is FOUND or how "dropped" is
# DECIDED. This mutation changes how it is FOUND, and it is recorded here as the measurement of that
# prediction rather than as a coincidence.
#
# IT IS ALSO A DEFECT SOMEBODY COULD SHIP TODAY. It is four characters of guard at the top of a loop, it
# makes the failing arm pass, and it silently un-fixes an accepted, mutant-certified unit whose own arms live
# in a different directory.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the retained-token bound (`24GROUND-P17`'s own fix), the
# condition-(6) and condition-(5) guards, the head table, the coordinator bound and the survival test. A RED
# therefore attributes to POSITION-INDEPENDENCE and to nothing else.
#
# PREDICTED (a hypothesis, measured at acceptance and recorded in REVIEW-r129): `G-FPP-c` RED, all six rows;
# `-a`, `-b`, `-d`, `-e` and `-r` GREEN.
#
# Verified against CODE, never comments: the anchor is the head loop's own header.
set -eu
s=api/grounding/support.go

nloop="$(grep -c -F '	for i := range fields {' "${s}" || true)"
nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
nhead="$(grep -c -F '		n := scopeAdjunctHeadLen(clean, i)' "${s}" || true)"
if [ "${nloop}" -ne 1 ] || [ "${nbound}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nhead}" -ne 1 ]; then
    echo "gfpp-c-spend-the-site-closure: expected exactly one head loop, one retained-token bound, one" >&2
    echo "        condition-(6) guard and one head lookup in ${s}; found ${nloop}, ${nbound}," >&2
    echo "        ${nscope}, ${nhead}. The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# Every offset but the first, skipped: the adjunct is once again a thing that happens at a POSITION.
perl -0pi -e 's/\tfor i := range fields \{\n/\tfor i := range fields \{\n\t\tif i != 0 \{\n\t\t\tcontinue \/\/ MUTANT: only a SENTENCE-INITIAL span is an adjunct\n\t\t\}\n/' "${s}"

if ! grep -q -F '			continue // MUTANT: only a SENTENCE-INITIAL span is an adjunct' "${s}"; then
    echo "gfpp-c-spend-the-site-closure: the position restriction is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '		if i != 0 {' "${s}"; then
    echo "gfpp-c-spend-the-site-closure: the position guard is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gfpp-c-spend-the-site-closure: the retained-token bound was removed as well. It must SURVIVE," >&2
    echo "        so the RED attributes to POSITION and not to the bound being gone (that is gfpp-a)." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-c-spend-the-site-closure: the condition-(6) guard was removed as well." >&2
    exit 1
fi
if ! grep -q -F '		n := scopeAdjunctHeadLen(clean, i)' "${s}"; then
    echo "gfpp-c-spend-the-site-closure: the head lookup was removed as well." >&2
    exit 1
fi
