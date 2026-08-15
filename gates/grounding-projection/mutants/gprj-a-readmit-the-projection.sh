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
# THE FRAME IS NOW CARRIED BY TWO CONDITIONS AND THIS MUTANT DELETES BOTH — RE-AUTHORED 2026-08-13
# (REVIEW-r127 §4). When this mutant was written the frame lived only in condition (4)'s lexicon parity.
# `24GROUND-P15`'s fix (`4161373a`) added condition (5), the DROPPED FRONTED ADJUNCT — and `G-PRJ-a`'s
# witness is *"Once provisioned, X"* ⊢ *"X"*, a comma-fronted strip, so condition (5) refuses it too.
# Deleting (4) alone stopped changing the verdict, and this mutant went **VACUOUS**: MEASURED at HEAD, before
# this repair, `--apply-all gates/grounding-projection` reported *"GPRJa … STAYED GREEN under this mutant"*.
#
# THAT IS A DIFFERENT AND WORSE FAILURE THAN THE ROT NEXT DOOR, AND IT IS WHY THIS FILE SAYS SO AT LENGTH.
# `gprj-c` was killed by the same commit and reported ROTTED — `--verify-applies` caught it, because the
# mutation stopped APPLYING. This one kept applying perfectly and stopped REDDING. **`--verify-applies`
# cannot see that; only `--apply-all` can.** A rot sweep that greps for ROTTED therefore UNDERCOUNTS, and
# `G-PRJ` sat one-fifth uncertified by rot and a SECOND fifth uncertified by vacuity for the same commit,
# with one of the two invisible to the sweep that exists to find it. Recorded in `REVIEW-r127` §4.
#
# THE STORY IS UNCHANGED and is now told by removing the whole frame half: the veto stops asking whether the
# frame survived, by either mechanism, and returns to the state prover pass 153 measured.
#
# CONDITIONS (1)-(3) ARE DELIBERATELY LEFT STANDING, and asserted after the mutation. A RED here must
# attribute to the FRAME and not to "the veto stopped working": with (1)-(3) intact, `G-VCV`'s contradiction
# witness is still refused and `G-PRJ-c`'s verbatim floor is still admitted.
#
# Verified against CODE, never comments: the anchors are the four-line parity loop with its `claimFrames`
# binding and the condition-(5) guard statement; the post-conditions assert both are gone, that both frame
# helpers survive unused (so a RED cannot be blamed on a compile change), and that conditions (1)-(3)
# survived.
#
# RE-AUTHORED 2026-08-15 (this pass, post-`24GROUND-P22`/`3ade7b84d`). This mutant ROTTED, and MUTE: the
# `negationParity` census on the line above died at `npol="$(grep -c … )"` with no `|| true`, so `set -eu`
# killed the script at `set` time, before this file's OWN "the veto has been reshaped — re-author this
# mutant" message could print — the exact trap REVIEW-r138 §3 names, on the one line in this file it had not
# yet reached. Fixed two ways: the anchor text respelled `negationParity` → `negationCount`
# (REPORT-24GROUND-P22-builder.md §5), and `|| true` added to every count on this page per CONTRACT §5's
# standing instruction, so a future rename dies with its message intact rather than mute. Re-verified by
# run: `-a` RED, `-b`/`-c`/`-h`/`-w` green, unchanged from prior measurement.
set -eu
s=api/grounding/support.go

nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}" || true)"
nloop="$(grep -c 'for op := range frameOperatorsIn(chunkText) {' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
ncov="$(grep -c 'if !chunkSet\[t\] {' "${s}" || true)"
npol="$(grep -c 'if negationCount(claim) != negationCount(chunkText) {' "${s}" || true)"
nbig="$(grep -c 'if !chunkBigrams\[bg\] {' "${s}" || true)"
if [ "${nframe}" -ne 1 ] || [ "${nloop}" -ne 1 ] || [ "${nadj}" -ne 1 ] || [ "${ncov}" -ne 1 ] || [ "${npol}" -ne 1 ] || [ "${nbig}" -ne 1 ]; then
    echo "gprj-a-readmit-the-projection: expected exactly one frame-parity loop, one condition-(5) guard" >&2
    echo "                              and one each of the three earlier conditions in ${s}; found" >&2
    echo "                              ${nframe}, ${nloop}, ${nadj}, ${ncov}, ${npol}, ${nbig}. The veto" >&2
    echo "                              has been reshaped — re-author this mutant. NOTE: if a THIRD frame" >&2
    echo "                              condition has landed, deleting these two will go VACUOUS again and" >&2
    echo "                              --verify-applies will NOT tell you; run --apply-all." >&2
    exit 1
fi

perl -0pi -e 's/\tclaimFrames := frameOperatorsIn\(claim\)\n\tfor op := range frameOperatorsIn\(chunkText\) \{\n\t\tif !claimFrames\[op\] \{\n\t\t\treturn false\n\t\t\}\n\t\}\n\n//' "${s}"
perl -0pi -e 's/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q 'claimFrames := frameOperatorsIn(claim)' "${s}"; then
    echo "gprj-a-readmit-the-projection: the frame condition is still in the veto — mutation did not apply." >&2
    exit 1
fi
if grep -q 'for op := range frameOperatorsIn(chunkText) {' "${s}"; then
    echo "gprj-a-readmit-the-projection: the frame-parity loop survived — mutation did not apply." >&2
    exit 1
fi
if grep -q 'if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gprj-a-readmit-the-projection: condition (5) survived — mutation did not apply, and the mutant" >&2
    echo "                              would be VACUOUS rather than failed." >&2
    exit 1
fi
if ! grep -q '^func dropsFrontedAdjunct(' "${s}"; then
    echo "gprj-a-readmit-the-projection: dropsFrontedAdjunct was deleted as well. It must SURVIVE unused," >&2
    echo "                              so the RED is the veto's behaviour and not a compile error." >&2
    exit 1
fi
if ! grep -q 'if !chunkSet\[t\] {' "${s}"; then
    echo "gprj-a-readmit-the-projection: condition (1) COVERAGE was removed too. This mutant must leave the" >&2
    echo "                              other three conditions standing, or a RED cannot attribute to the" >&2
    echo "                              FRAME." >&2
    exit 1
fi
if ! grep -q 'if negationCount(claim) != negationCount(chunkText) {' "${s}"; then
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
