#!/usr/bin/env sh
# MUTANT (G-PRJ-a) — the veto stops asking whether the frame survived, so a contiguous projection of the
# cited sentence is certified as "the chunk states this" again. CONTRACT §6 item 1. This is `24GROUND-P14`
# itself, restored.
#
# RE-AUTHORED 2026-10-13 (REVIEW-r285, this round's own acceptance of D-30 bind 3). ROTTED by 24GROUND-P41
# (the frame/adjunct hoist, `5a80379bd` and after), landed between this mutant's last re-authoring (r138,
# 2026-08-15) and today — not by this round's own `downgrade_reason` wiring, which touches neither
# function this mutant mutates. Measured, not assumed: `--apply-all` failed to apply with
# `claimFrames := frameOperatorsIn(claim)` found TWICE (was 1) and
# `for op := range frameOperatorsIn(chunkText) {` found ZERO (the loop's own call was renamed to
# `frameOperatorsScoped` by the same hoist, with a clause-boundary parameter added).
#
# THE STORY, UPDATED. Conditions (4) and (5) used to live ONLY inside `sentenceBacksClaim` (the lexical
# stub's own `Entails`). 24GROUND-P41 found that put them unreachable from any OTHER `Entailer` backend,
# and HOISTED them into `frameGuard`/`adjunctGuard` — deterministic, backend-independent guards that now
# run in `sentenceBacks`/`sentenceScore` BEFORE the Entailer (lexical or real) is ever consulted.
# `sentenceBacksClaim`'s OWN condition (4)/(5) code was deliberately LEFT IN PLACE as "redundant, not
# load-bearing, on the path that reaches them" (`support.go`:2519's own comment) — which means a mutation
# that deletes ONLY the inline copy, as this mutant used to, is now VACUOUS: `frameGuard`/`adjunctGuard`
# refuse the frame-stripped witness upstream, before `sentenceBacksClaim` is ever reached under the
# lexical backend this gate's fixture binary runs (`defaultVeto` is `NewLexicalVeto()`).
#
# SO THE MUTATION MOVES TO THE SHARED HELPERS, NOT THE CALL SITES. `frameOperatorsScoped` and
# `dropsFrontedAdjunct` are each called from EXACTLY TWO places — the hoisted guard (`frameGuard`/
# `adjunctGuard`) and `sentenceBacksClaim`'s own inline condition (4)/(5) — "one computation" by the
# hoist's own design (`support.go`:1427's comment: "frameGuard and condition (4) of sentenceBacksClaim
# both call this... cannot drift apart the way a second, independently-maintained copy... would risk").
# Neutralising the TWO SHARED FUNCTIONS therefore neutralises BOTH layers with one mutation each, is immune
# to either layer being renamed again, and is a truer test of "the veto stops asking whether the frame
# survived" than patching either call site alone ever was.
#
# `dropsScopeAdjunct` (condition 6, the TRAILING scope adjunct) is DELIBERATELY left standing, as it always
# was: `G-PRJ`'s witness ("Once provisioned," — a FRONTED condition) never reaches it, measured by the
# original mutant's own success before this rot (REVIEW-r126/r127).
#
# CONDITIONS (1)-(3) (content coverage, polarity, order) and `numericGuard`/`denialGuard`/`redactionGuard`
# are DELIBERATELY LEFT STANDING, and asserted after the mutation. A RED here must attribute to the FRAME,
# not to "the veto stopped working": with them intact, `G-VCV`'s contradiction witness is still refused and
# `G-PRJ-c`'s verbatim floor is still admitted.
#
# Verified against CODE, never comments: the anchors are the two shared functions' own signatures; the
# post-conditions assert each now opens with an unconditional early return, that every helper each used to
# call survives UNUSED (so a RED cannot be blamed on a compile error), and that conditions (1)-(3) and
# `dropsScopeAdjunct` survived untouched.
set -eu
s=api/grounding/support.go

nscoped="$(grep -c '^func frameOperatorsScoped(sentence, claim string) map\[string\]bool {$' "${s}" || true)"
nfronted="$(grep -c '^func dropsFrontedAdjunct(sentence string, claimToks \[\]string) bool {$' "${s}" || true)"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}" || true)"
ncov="$(grep -c 'if !chunkSet\[t\] {' "${s}" || true)"
npol="$(grep -c 'if negationCount(claim) != negationCount(chunkText) {' "${s}" || true)"
nbig="$(grep -c 'if !chunkBigrams\[bg\] {' "${s}" || true)"
nscopeadj="$(grep -c '^func dropsScopeAdjunct(sentence string, claimToks \[\]string) bool {$' "${s}" || true)"
if [ "${nscoped}" -ne 1 ] || [ "${nfronted}" -ne 1 ] || [ "${nadj}" -ne 1 ] || [ "${ncov}" -ne 1 ] || [ "${npol}" -ne 1 ] || [ "${nbig}" -ne 1 ] || [ "${nscopeadj}" -ne 1 ]; then
    echo "gprj-a-readmit-the-projection: expected exactly one each of frameOperatorsScoped, dropsFrontedAdjunct" >&2
    echo "                              (def'n), the inline condition-(5) call, dropsScopeAdjunct (def'n)," >&2
    echo "                              and the three earlier conditions in ${s}; found ${nscoped}," >&2
    echo "                              ${nfronted}, ${nadj}, ${ncov}, ${npol}, ${nbig}, ${nscopeadj}. The" >&2
    echo "                              veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/^func frameOperatorsScoped\(sentence, claim string\) map\[string\]bool \{$/func frameOperatorsScoped(sentence, claim string) map[string]bool {\n\treturn map[string]bool{} \/\/ MUTANT gprj-a: the frame never requires anything of the claim/' "${s}"
perl -pi -e 's/^func dropsFrontedAdjunct\(sentence string, claimToks \[\]string\) bool \{$/func dropsFrontedAdjunct(sentence string, claimToks []string) bool {\n\treturn false \/\/ MUTANT gprj-a: a fronted adjunct is never dropped/' "${s}"

if ! grep -q 'return map\[string\]bool{} // MUTANT gprj-a' "${s}"; then
    echo "gprj-a-readmit-the-projection: frameOperatorsScoped was not neutralised — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'return false // MUTANT gprj-a' "${s}"; then
    echo "gprj-a-readmit-the-projection: dropsFrontedAdjunct was not neutralised — mutation did not apply." >&2
    exit 1
fi
if ! grep -q '^func frameClauseSplit(' "${s}"; then
    echo "gprj-a-readmit-the-projection: frameClauseSplit was deleted as well. It must SURVIVE unused, so" >&2
    echo "                              the RED is the veto's behaviour and not a compile error." >&2
    exit 1
fi
if ! grep -q '^func leadDenotesEntity(' "${s}"; then
    echo "gprj-a-readmit-the-projection: a helper dropsFrontedAdjunct used was deleted too — see above." >&2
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
if ! grep -q '^func dropsScopeAdjunct(sentence string, claimToks \[\]string) bool {$' "${s}"; then
    echo "gprj-a-readmit-the-projection: dropsScopeAdjunct (condition 6) was disturbed too — this witness" >&2
    echo "                              never reaches it, and disturbing it is not this mutant's story." >&2
    exit 1
fi
exit 0
