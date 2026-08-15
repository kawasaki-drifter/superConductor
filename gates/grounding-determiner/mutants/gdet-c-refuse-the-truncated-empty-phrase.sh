#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 5 — THE LEVELLING-UP DEGENERATE, refuse-the-world, and it is the finding's own
# second fix property implemented literally). `24GROUND-P19`'s row body offers TWO properties: (1) a
# membership test must range over sets produced by the same tokeniser, and (2) *"an empty phrase AFTER
# truncation is not a neutral skip"*. This mutant implements (2): when the adjunct's phrase was bounded
# before the end of the sentence and its residue carries no content, the sentence is treated as having
# DROPPED the adjunct rather than as having nothing to drop.
#
# IT IS A DEFECT SOMEONE COULD SHIP, AND VERY NEARLY WAS. It is written in the finding row a builder was
# handed, in the imperative, beside the property that was correct — and `REPORT-24GROUND-P19-builder.md` §4
# is the builder declining it with the argument: a sentence cited FOR ITSELF truncates at the first token it
# genuinely kept, and the residue `under a` genuinely is pure structure. Nothing was dropped. Refusing it is
# `docs/01` §7's over-refusal wall with EVERY self-citation behind it.
#
# WHAT IT COSTS, WHICH IS THE POINT OF THE FLOOR. `G-DET-d`'s nine rows are sentences that keep the material
# they cite: a chunk cited whole, a copula, a genuine content-preserving projection — each in a
# single-capital and a multi-letter form. A product that refuses those cites nothing, and it passes all three
# differential arms while doing it, because refusing every member of a group is agreement too.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the over-refusal and not to the veto
# being gone: the same-tokeniser bound, the coordinator bound, the "none of it survived" survival test, and
# both condition guards. The empty-phrase `continue` is still reachable — for a phrase that runs to the end
# of the sentence — which is what keeps this a CHANGE OF RULE rather than a deletion.
#
# PREDICTED (a hypothesis; the measurement is REVIEW-r137 §3): `G-DET-d` RED, `G-DET-a`, `-b`, `-c`, `-e`
# and `-f` GREEN.
#
# Verified against CODE, never comments: the anchor is the empty-phrase skip itself.
set -eu
s=api/grounding/support.go

nempty="$(grep -c -F '		if len(phraseToks) == 0 {' "${s}")"
nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}")"
ncoord="$(grep -c -F '			if clauseCoordinators[clean[j]] {' "${s}")"
nsurv="$(grep -c -F '		dropped := true' "${s}")"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
if [ "${nempty}" -ne 1 ] || [ "${nbound}" -ne 1 ] || [ "${ncoord}" -ne 1 ] || [ "${nsurv}" -ne 1 ] \
   || [ "${nscope}" -ne 1 ] || [ "${nfronted}" -ne 1 ]; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: expected exactly one empty-phrase skip, one" >&2
    echo "        same-tokeniser bound, one coordinator bound, one survival test, one condition-(6)" >&2
    echo "        guard and one condition-(5) guard in ${s}; found ${nempty}, ${nbound}, ${ncoord}," >&2
    echo "        ${nsurv}, ${nscope}, ${nfronted}. Re-author this mutant." >&2
    exit 1
fi

# The finding's second property, implemented: a truncated phrase with no content REFUSES.
perl -0pi -e 's/\t\tif len\(phraseToks\) == 0 \{\n\t\t\tcontinue \/\/ a phrase of pure structure asserts nothing, so dropping it drops nothing\n\t\t\}/\t\tif len(phraseToks) == 0 {\n\t\t\tif end < len(fields) {\n\t\t\t\treturn true \/\/ an empty phrase AFTER truncation is not a neutral skip (24GROUND-P19 property 2)\n\t\t\t}\n\t\t\tcontinue \/\/ a phrase of pure structure asserts nothing, so dropping it drops nothing\n\t\t}/' "${s}"

if ! grep -q -F '				return true // an empty phrase AFTER truncation is not a neutral skip' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the truncated-phrase refusal is not present —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '			continue // a phrase of pure structure asserts nothing, so dropping it drops nothing' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the empty-phrase skip was removed rather than" >&2
    echo "        narrowed. It must SURVIVE for the untruncated phrase, or this is a deletion." >&2
    exit 1
fi
if ! grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the same-tokeniser bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '			if clauseCoordinators[clean[j]] {' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the coordinator bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '		dropped := true' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the survival test was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the condition-(6) guard was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-c-refuse-the-truncated-empty-phrase: the condition-(5) guard was removed as well." >&2
    exit 1
fi
