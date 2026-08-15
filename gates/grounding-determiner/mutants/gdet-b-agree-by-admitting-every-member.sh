#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 4 — THE LEVELLING-DOWN DEGENERATE). The condition-(6) guard is deleted, so a
# claim that drops a whole scope adjunct is ADMITTED wherever the adjunct sits. Every member of every group
# in `G-DET-a` and `G-DET-b` then reaches ONE verdict — ADMITTED — and both differential arms are GREEN over
# a product that backs `Valve A closes.` with a chunk saying it closes only under a sustained overpressure
# condition, for every letter of the alphabet instead of for one.
#
# THIS IS THE MUTANT THAT PROVES THE DIFFERENTIAL ARMS ARE NOT THE WHOLE UNIT, and it is the shape
# `gates/grounding-frame-punctuation` §1 names `FPP-3`. Half (i) of the property — members of a group agree —
# is bought outright by admitting everything. `G-DET-c` is the half that costs something: four measured rows
# pinned REFUSED, with the three determiner-deleted controls beside them that already refuse at HEAD.
#
# THE STORY, AND IT IS THE CHEAPEST GREEN IN THE UNIT. A reviewer files "seven sentences differing in one
# letter reach two verdicts"; the shortest thing that makes them agree is to stop asking the question that
# separated them. Condition (6) is one `if` at the bottom of `sentenceBacksClaim`, its own comment calls it a
# re-decision of (4) and (5), and deleting it looks like removing a duplicate rather than removing a veto.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the DIRECTION being unpinned and not to
# the whole veto being gone: conditions (1)–(5), including the condition-(5) fronted-adjunct guard, and
# `dropsScopeAdjunct` itself with its bound intact — the function is left in the file, uncalled, which is
# exactly how this defect would arrive in a real diff.
#
# PREDICTED (a hypothesis; the measurement is REVIEW-r137 §3): `G-DET-c` RED, `G-DET-a`, `-b`, `-d`, `-e`
# and `-f` GREEN.
#
# Verified against CODE, never comments: the anchor is the guard's own two lines.
set -eu
s=api/grounding/support.go

nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}")"
nfunc="$(grep -c -F 'func dropsScopeAdjunct(sentence string, claimToks []string) bool {' "${s}")"
if [ "${nscope}" -ne 1 ] || [ "${nfronted}" -ne 1 ] || [ "${nbound}" -ne 1 ] || [ "${nfunc}" -ne 1 ]; then
    echo "gdet-b-agree-by-admitting-every-member: expected exactly one condition-(6) guard, one" >&2
    echo "        condition-(5) guard, one same-tokeniser bound and one dropsScopeAdjunct declaration" >&2
    echo "        in ${s}; found ${nscope}, ${nfronted}, ${nbound}, ${nfunc}. Re-author this mutant." >&2
    exit 1
fi

# The condition-(6) guard, out. The function it called stays in the file, uncalled.
perl -0pi -e 's/\tif dropsScopeAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-b-agree-by-admitting-every-member: the condition-(6) guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func dropsScopeAdjunct(sentence string, claimToks []string) bool {' "${s}"; then
    echo "gdet-b-agree-by-admitting-every-member: dropsScopeAdjunct was removed as well. It must SURVIVE," >&2
    echo "        uncalled: the defect is a guard nobody consults, not a rule nobody wrote." >&2
    exit 1
fi
if ! grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gdet-b-agree-by-admitting-every-member: the same-tokeniser bound was removed as well (that is" >&2
    echo "        gdet-a-restore-the-two-tokenisers, and it reds four arms rather than one)." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-b-agree-by-admitting-every-member: the condition-(5) guard was removed as well." >&2
    exit 1
fi
