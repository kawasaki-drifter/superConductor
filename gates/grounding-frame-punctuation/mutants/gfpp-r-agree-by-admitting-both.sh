#!/usr/bin/env sh
# MUTANT (G-FPP-r) — THE DEGENERATE FIX (`FPP-3`): the pinned pairs are made to AGREE by levelling them DOWN.
# Condition (5) is gated on condition (6)'s head table, so a fronted adjunct whose head nobody listed stops
# being refused even when the writer set it off with a comma — and `r1`/`r2`, `r3`/`r4`, `r5`/`r6` agree at
# last, by ADMITTING both halves.
#
# THE STORY, AND IT IS WHY A "THESE TWO VERDICTS MUST MATCH" PROPERTY IS NOT A GATE UNTIL ITS DEGENERATE IS
# MEASURED. This unit's property is *the verdict must not turn on the comma*. The honest way to satisfy it is
# to refuse both halves; the cheap way is to admit both. And the cheap way has a respectable-sounding
# rationale sitting in the product's own comments: (5) and (6) are described there as "the same property
# decided by syntax instead of by vocabulary", so unifying them onto one head table reads as tidying up
# rather than as weakening — while every unlisted fronted head silently stops being seen at either site.
#
# WHAT IT COSTS: the ONLY thing in `gates/` that observes the fronted-comma rule (`CONTRACT` §3), and three
# refusals the product performs today. `r2`, `r4` and `r6` are `on`, `following` and `in` — none on either
# table — so after this mutation nothing refuses them and `docs/00:47` loses the rows it currently holds.
#
# WHY BOTH `r` MUTANTS EXIST. `gfpp-r-delete-the-fronted-comma-rule` removes the rule; this one leaves it in
# place, fully readable, and narrows WHEN it fires. A gate that only catches deletion is defeated by a
# narrowing, and a narrowing is what a plausible refactor actually looks like.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the condition-(5) guard AND the whole `dropsFrontedAdjunct`
# body — its comma scan, its main-clause check and its survival test — plus the condition-(6) guard, the head
# table and the retained-token bound. Nothing is deleted; one precondition is added. A RED therefore
# attributes to the residual pair being levelled DOWN.
#
# PREDICTED (a hypothesis, measured at acceptance and recorded in REVIEW-r129): `G-FPP-r` RED (r2, r4, r6
# flip REFUSED -> ADMITTED, and the arm's own vacuity check then has no disagreeing pair left either);
# `-a` and `-b` GREEN (every one of their fronted heads IS on the table); `-c`, `-d`, `-e` GREEN.
#
# Verified against CODE, never comments: the anchor is the lead-tokenisation statement inside the function.
set -eu
s=api/grounding/support.go

nlead="$(grep -c -F '	lead := assertedTokens(sentence[:i])' "${s}" || true)"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}" || true)"
nfunc="$(grep -c -F 'func dropsFrontedAdjunct(sentence string, claimToks []string) bool {' "${s}" || true)"
nheadlen="$(grep -c -F 'func scopeAdjunctHeadLen(clean []string, i int) int {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
if [ "${nlead}" -ne 1 ] || [ "${nfronted}" -ne 1 ] || [ "${nfunc}" -ne 1 ] || [ "${nheadlen}" -ne 1 ] \
   || [ "${nscope}" -ne 1 ]; then
    echo "gfpp-r-agree-by-admitting-both: expected exactly one lead tokenisation, one condition-(5)" >&2
    echo "        guard, one dropsFrontedAdjunct definition, one scopeAdjunctHeadLen definition and one" >&2
    echo "        condition-(6) guard in ${s}; found ${nlead}, ${nfronted}, ${nfunc}, ${nheadlen}," >&2
    echo "        ${nscope}. The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# The fronted rule now fires only for a head condition (6) already knows about.
#
# RE-AUTHORED AT r138 (rot repair, REVIEW-r138 §3). `24GROUND-P21` renamed this insertion point's following
# line from `contentTokens(sentence[:i])` to `assertedTokens(sentence[:i])`, so both the mutation and its
# guard named a line that no longer exists and this mutant stopped applying at dddcb8fb2. THE MUTATION IS
# OTHERWISE UNCHANGED: the fronted rule is made to fire only for a head the condition-(6) table already
# lists, which is the "one site, one list" degenerate `G-FPP-r` exists to refuse.
perl -0pi -e 's/\tlead := assertedTokens\(sentence\[:i\]\)\n/\tleadClean := strings.Fields(strings.ToLower(sentence[:i]))\n\tif scopeAdjunctHeadLen(leadClean, 0) == 0 \{\n\t\treturn false \/\/ MUTANT: only a LISTED head fronts an adjunct\n\t\}\n\tlead := assertedTokens(sentence[:i])\n/' "${s}"

if ! grep -q -F '		return false // MUTANT: only a LISTED head fronts an adjunct' "${s}"; then
    echo "gfpp-r-agree-by-admitting-both: the head-table precondition is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	leadClean := strings.Fields(strings.ToLower(sentence[:i]))' "${s}"; then
    echo "gfpp-r-agree-by-admitting-both: the lead tokenisation for the precondition is absent —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	lead := assertedTokens(sentence[:i])' "${s}"; then
    echo "gfpp-r-agree-by-admitting-both: the function's own lead tokenisation was destroyed. The rule" >&2
    echo "        must SURVIVE intact and merely be NARROWED, so the RED attributes to the levelling" >&2
    echo "        down and not to the rule being gone (that is gfpp-r-delete-the-fronted-comma-rule)." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-r-agree-by-admitting-both: the condition-(5) guard was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-r-agree-by-admitting-both: the condition-(6) guard was removed as well." >&2
    exit 1
fi
