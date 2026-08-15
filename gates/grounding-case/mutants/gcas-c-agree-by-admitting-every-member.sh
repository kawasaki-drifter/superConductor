#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 3 — THE LEVELLING-DOWN DEGENERATE). Both adjunct guards, conditions (5) and (6),
# are deleted from `sentenceBacksClaim`. A claim that drops a whole scope adjunct — fronted, trailing or
# medial — is then ADMITTED, and every member of every group in `G-CAS-a` and `G-CAS-b` reaches ONE verdict.
#
# THIS IS THE CHEAPEST GREEN IN THE UNIT AND IT IS WHY HALF (i) IS NOT THE PROPERTY. `-a` and `-b` grade
# AGREEMENT across the three case forms and pin no direction — deliberately, so that this unit cannot decide
# `gates/grounding-frame-class`'s open ceiling by the back door (CONTRACT §2). Agreement is bought outright by
# admitting everything. `G-CAS-c` is the half that costs something: the twenty-four witnesses pinned REFUSED,
# with the twelve article and label controls that already refuse at HEAD standing beside them.
#
# THE STORY, and it is one a real diff tells. A reviewer files "one sentence reaches two verdicts because of
# the case it was typed in". The shortest thing that makes the two verdicts agree is to stop asking the
# question that separated them. Conditions (5) and (6) are two `if`s at the bottom of one function, (6)'s own
# comment calls it a re-decision of (4) and (5), and deleting them reads like removing a duplicate rather
# than removing a veto.
#
# MEASURED, NOT PREDICTED (REVIEW-r138 §2; worktree pinned to f2a64f2e7, `git diff` non-empty, builds):
#   -a green · -b green · -c RED · -d green · -e green · -f green.
#
# ⚠️ RECORDED SO THE NEXT ROUND DOES NOT SPEND A PASS ON IT: this column is INDISTINGUISHABLE from
# `CONTRACT` §5 mutant 2 (the fix applied at one site only) as measured against THIS fix. §5 predicted mutant
# 2 would red `-b` with `-a` green; reverting either site alone reds `-c` and leaves both differential arms
# green, because conditions (5) and (6) each reach the fronted site and the survivor catches what the
# reverted one dropped. The builder measured that first (REPORT-24GROUND-P21 §5 rows 2a/2b/C/D) and this pass
# reproduced the levelling-down half. §5 mutants 2 and 3 are one mutant against this fix.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the DIRECTION being unpinned and not to
# the whole veto being gone: conditions (1)-(4), and `dropsFrontedAdjunct`/`dropsScopeAdjunct` themselves,
# left in the file uncalled — which is exactly how this defect arrives in a real diff.
#
# Verified against CODE, never comments: both anchors are the guards' own executable lines.
#
# RE-AUTHORED 2026-08-15 (this pass, post-`24GROUND-P22`/`3ade7b84d`). This mutant ROTTED — not by ceasing to
# apply, but by its own post-condition guard at the foot of the file dying MUTE: `negationParity` was
# respelled to `negationCount` by that unit's fix, so the guard's `grep -q` found nothing, and being the
# final statement with no `|| true`, `set -eu` killed the script before its "re-author this mutant" message
# could print (REPORT-24GROUND-P22-builder.md §5; the trap REVIEW-r138 §3 found, one level further in — a
# mutant can rot at a guard that ISN'T even the count form that trap names). One line respelled below; the
# mutation itself, and every other anchor, is untouched. Re-verified by run: `-a`/`-b`/`-d`/`-e`/`-f` green,
# `-c` RED, unchanged from REVIEW-r138 §2's measurement.
set -eu
s=api/grounding/support.go

nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
nfuncf="$(grep -c -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}" || true)"
nfuncs="$(grep -c -F 'func dropsScopeAdjunct(sentence string, claimToks []string) bool {' "${s}" || true)"
if [ "${nfronted}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nfuncf}" -ne 1 ] || [ "${nfuncs}" -ne 1 ]; then
    echo "gcas-c-agree-by-admitting-every-member: expected exactly one condition-(5) guard, one condition-(6)" >&2
    echo "        guard and one declaration of each function in ${s}; found ${nfronted}, ${nscope}," >&2
    echo "        ${nfuncf}, ${nfuncs}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"
perl -0pi -e 's/\tif dropsScopeAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gcas-c-agree-by-admitting-every-member: the condition-(5) guard survived — mutation did not apply." >&2
    exit 1
fi
if grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gcas-c-agree-by-admitting-every-member: the condition-(6) guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}"; then
    echo "gcas-c-agree-by-admitting-every-member: dropsFrontedAdjunct was removed as well. It must SURVIVE," >&2
    echo "        uncalled: the defect is a guard nobody consults, not a rule nobody wrote." >&2
    exit 1
fi
if ! grep -q -F 'func dropsScopeAdjunct(sentence string, claimToks []string) bool {' "${s}"; then
    echo "gcas-c-agree-by-admitting-every-member: dropsScopeAdjunct was removed as well. It must SURVIVE," >&2
    echo "        uncalled." >&2
    exit 1
fi
if ! grep -q -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}"; then
    echo "gcas-c-agree-by-admitting-every-member: condition (2) was removed as well — the mutation must" >&2
    echo "        delete the ADJUNCT guards and nothing else." >&2
    exit 1
fi
