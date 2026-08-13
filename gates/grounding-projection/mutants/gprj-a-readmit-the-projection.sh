#!/usr/bin/env sh
# MUTANT (G-PRJ-a) — the veto stops asking whether the frame survived, so a contiguous projection of the
# cited sentence is certified as "the chunk states this" again. CONTRACT §6 item 1. This is `24GROUND-P14`
# itself, restored.
#
# THE STORY, AND IT IS THE ORIGINAL ONE. `sentenceBacksClaim`'s first three conditions — content coverage,
# negation parity, claim-bigram containment — are each CLOSED UNDER CONTIGUOUS PROJECTION: a span's content
# tokens are a subset of the sentence's, its negation markers a subset, its bigrams a subset. So all three
# say yes to a claim built by DELETING material, and a sentence's epistemic frame is exactly such material,
# usually a prefix. Delete the fourth condition and the veto returns to the state prover pass 153 measured:
# 189 of 190 contiguous spans of one ordinary sentence ADMITTED, on the wire, in the report and in the
# append-only record, on 2/2 roster models by both doors.
#
# NOTHING ABOUT THE RESULT LOOKS WRONG, WHICH IS THE WHOLE POINT. The answer is served, the citation
# resolves, the class validates, and every arm of `gates/grounding-support` stays green — that family is
# built entirely on the CONTRADICTION axis and a frame-strip carries NOTHING the chunk lacks.
#
# THE OTHER THREE CONDITIONS ARE DELIBERATELY LEFT STANDING, and asserted after the mutation. A RED here
# must attribute to the FRAME and not to "the veto stopped working": with (1)-(3) intact, `G-VCV`'s
# contradiction witness is still refused and `G-PRJ-c`'s verbatim floor is still admitted.
#
# Verified against CODE, never comments: the anchor is the four-line parity loop with its `claimFrames`
# binding, and the post-conditions assert the loop is gone, the lexicon and its reader are untouched (so a
# RED cannot be blamed on a compile change), and conditions (1)-(3) survived.
set -eu
s=api/grounding/support.go

nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}")"
nloop="$(grep -c 'for op := range frameOperatorsIn(chunkText) {' "${s}")"
ncov="$(grep -c 'if !chunkSet\[t\] {' "${s}")"
npol="$(grep -c 'if negationParity(claim) != negationParity(chunkText) {' "${s}")"
nbig="$(grep -c 'if !chunkBigrams\[bg\] {' "${s}")"
if [ "${nframe}" -ne 1 ] || [ "${nloop}" -ne 1 ] || [ "${ncov}" -ne 1 ] || [ "${npol}" -ne 1 ] || [ "${nbig}" -ne 1 ]; then
    echo "gprj-a-readmit-the-projection: expected exactly one frame-parity loop and one each of the three" >&2
    echo "                              earlier conditions in ${s}; found ${nframe}, ${nloop}, ${ncov}," >&2
    echo "                              ${npol}, ${nbig}. The veto has been reshaped — re-author this" >&2
    echo "                              mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tclaimFrames := frameOperatorsIn\(claim\)\n\tfor op := range frameOperatorsIn\(chunkText\) \{\n\t\tif !claimFrames\[op\] \{\n\t\t\treturn false\n\t\t\}\n\t\}\n\n//' "${s}"

if grep -q 'claimFrames := frameOperatorsIn(claim)' "${s}"; then
    echo "gprj-a-readmit-the-projection: the frame condition is still in the veto — mutation did not apply." >&2
    exit 1
fi
if grep -q 'for op := range frameOperatorsIn(chunkText) {' "${s}"; then
    echo "gprj-a-readmit-the-projection: the frame-parity loop survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'if !chunkSet\[t\] {' "${s}"; then
    echo "gprj-a-readmit-the-projection: condition (1) COVERAGE was removed too. This mutant must leave the" >&2
    echo "                              other three conditions standing, or a RED cannot attribute to the" >&2
    echo "                              FRAME." >&2
    exit 1
fi
if ! grep -q 'if negationParity(claim) != negationParity(chunkText) {' "${s}"; then
    echo "gprj-a-readmit-the-projection: condition (2) POLARITY was removed too — see above." >&2
    exit 1
fi
if ! grep -q 'if !chunkBigrams\[bg\] {' "${s}"; then
    echo "gprj-a-readmit-the-projection: condition (3) ORDER was removed too — see above." >&2
    exit 1
fi
if ! grep -q 'func frameOperatorsIn(' "${s}"; then
    echo "gprj-a-readmit-the-projection: the frame lexicon's reader was deleted as well. It must SURVIVE" >&2
    echo "                              unused, so the RED is the veto's behaviour and not a compile error." >&2
    exit 1
fi
exit 0
