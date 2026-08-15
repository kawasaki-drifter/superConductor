#!/usr/bin/env sh
# MUTANT (G-FPP-r) — THE FRONTED-COMMA RULE, DELETED, AND THIS IS THE ARC'S FIRST ARM THAT CAN SEE IT.
# Condition (5) — the syntactic rule that refuses a claim which keeps the main clause and drops the whole
# adjunct fronted before the sentence's first comma — is removed outright. The function survives unused so
# the tree builds and the verdict is behavioural.
#
# WHY THIS ONE IS RUN FIRST (`CONTRACT` §7 item 5). Two published ceiling probes measured this same deletion
# INVISIBLE: `gates/grounding-frame-class/ceiling/gfrc-x-delete-condition-five` moved no arm of `G-FRC` (7),
# and `gates/grounding-frame-position/ceiling/gfps-x-delete-condition-five` moved no arm of `G-FPS` (6) —
# 13 arms across two accepted units, and the rule was deletable without a single red. `CONTRACT` §3 claims
# `G-FPP-r` closes that, because `r2`, `r4` and `r6` are pinned REFUSED and their heads (`on`, `following`,
# `in`) are on NEITHER of the veto's tables, so nothing except the fronted-comma syntax can be refusing them.
#
# THAT CLAIM IS A HYPOTHESIS ABOUT A GATE, AND A CLAIM ABOUT A GATE IS WORTH NOTHING UNTIL IT IS RUN — the
# `gfps-x` probe's own README says so, and this pass's own `REVIEW-r127` claim about `G-FPS-c` observing
# condition (5) was falsified by exactly this experiment one round ago. If this mutant does NOT red
# `G-FPP-r`, `CONTRACT` §3's ⭐ must be STRUCK, and REVIEW-r129 records it either way.
#
# IT IS ALSO A REAL DEFECT, not only an instrument. A "simplification" that folds (5) into (6) — the two
# conditions are one property said twice, and the code says so — deletes it in exactly this way, and what
# goes with it is every fronted adjunct whose head nobody listed.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the condition-(6) guard, its retained-token bound and the
# `dropsFrontedAdjunct` definition itself (unused). A RED therefore attributes to the RULE's behaviour and
# not to a compile failure or to (6) having gone with it.
#
# PREDICTED (a hypothesis, measured at acceptance and recorded in REVIEW-r129): `G-FPP-r` RED (r2, r4, r6
# flip REFUSED -> ADMITTED); `-a` and `-b` GREEN, because condition (6) refuses their punctuated halves on
# its own head table; `-c`, `-d` and `-e` GREEN.
#
# Verified against CODE, never comments: the anchor is the guard's own two statements.
set -eu
s=api/grounding/support.go

nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
nfunc="$(grep -c -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}" || true)"
nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}" || true)"
if [ "${nfronted}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nfunc}" -ne 1 ] || [ "${nbound}" -ne 1 ]; then
    echo "gfpp-r-delete-the-fronted-comma-rule: expected exactly one condition-(5) guard, one" >&2
    echo "        condition-(6) guard, one dropsFrontedAdjunct definition and one retained-token bound" >&2
    echo "        in ${s}; found ${nfronted}, ${nscope}, ${nfunc}, ${nbound}. The veto has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi

# The guard, out. The function stays (unused) so the tree builds and the verdict is behavioural.
perl -0pi -e 's/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-r-delete-the-fronted-comma-rule: the condition-(5) guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}"; then
    echo "gfpp-r-delete-the-fronted-comma-rule: dropsFrontedAdjunct was deleted as well. It must SURVIVE" >&2
    echo "        unused, so a RED could only be behavioural." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-r-delete-the-fronted-comma-rule: the condition-(6) guard was removed as well, which is a" >&2
    echo "        different question entirely (that is the whole unit, not this arm)." >&2
    exit 1
fi
if ! grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gfpp-r-delete-the-fronted-comma-rule: the retained-token bound was removed as well (that is" >&2
    echo "        gfpp-a)." >&2
    exit 1
fi
