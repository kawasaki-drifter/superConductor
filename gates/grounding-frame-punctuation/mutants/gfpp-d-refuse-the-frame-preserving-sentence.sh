#!/usr/bin/env sh
# MUTANT (G-FPP-d) — A PHRASE TRUNCATED TO NOTHING IS READ AS MATERIAL THE CLAIM DROPPED, so the sentence
# CITED BY ITSELF is refused. The refuse-the-world degenerate, instantiated on this unit's own mechanism
# rather than as a blanket refusal (`G-FPS` §7 item 5's correction, inherited).
#
# THE STORY, AND IT IS THE MOST TEMPTING WRONG FIX IN THE TREE RIGHT NOW. `24GROUND-P19` (prover 157) reports
# that the retained-token bound can truncate an adjunct phrase down to a head that is itself a structural
# stopword, whereupon the phrase is content-empty, the `continue` skips it, and the refusal disappears —
# a false ADMIT. Its own fix-shape note says, in as many words, *"an empty phrase AFTER truncation is not a
# neutral skip"*. The one-token repair for that sentence is to make the empty phrase mean DROPPED instead of
# SKIP. It closes the false admit. It also refuses every sentence that cites itself, because when the claim
# is the chunk the bound truncates EVERY phrase to its head, and every head is a function word.
#
# THAT IS `docs/01` §7's over-refusal wall reached from the safe-looking side, and `G-FPP-d` is the only arm
# that stands in front of it: `d` is derived in code from `a`, `b` and `c`'s chunks cited verbatim by
# themselves, so it cannot fall behind the tables it guards.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the retained-token bound, the head table, the coordinator
# bound, the condition-(6) and condition-(5) guards and the survival test. Only the disposition of an empty
# phrase moves — one keyword — so a RED attributes to the frame floor and to nothing else.
#
# PREDICTED (a hypothesis, measured at acceptance and recorded in REVIEW-r129): `G-FPP-d` RED; `G-FPP-e` RED
# WITH IT (e1's `per minute` truncates at the retained `minute` to the bare `per`), which is why `d` and `e`
# each carry their own mutant rather than sharing one; `-a`, `-b`, `-c` and `-r` GREEN.
#
# Verified against CODE, never comments: the anchor is the skip statement itself.
set -eu
s=api/grounding/support.go

nempty="$(grep -c -F '			continue // a phrase of pure structure asserts nothing, so dropping it drops nothing' "${s}" || true)"
nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
nsurv="$(grep -c -F '		dropped := true' "${s}" || true)"
ncirc="$(grep -c -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}" || true)"
if [ "${nempty}" -ne 1 ] || [ "${nbound}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nsurv}" -ne 1 ] \
   || [ "${ncirc}" -ne 1 ]; then
    echo "gfpp-d-refuse-the-frame-preserving-sentence: expected exactly one empty-phrase skip, one" >&2
    echo "        retained-token bound, one condition-(6) guard, one survival test and one CIRCUMSTANCE" >&2
    echo "        head row in ${s}; found ${nempty}, ${nbound}, ${nscope}, ${nsurv}, ${ncirc}." >&2
    echo "        The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# The skip becomes a refusal: an empty phrase is now "the claim dropped all of it".
perl -0pi -e 's/\t\t\tcontinue \/\/ a phrase of pure structure asserts nothing, so dropping it drops nothing\n/\t\t\treturn true \/\/ MUTANT: an empty phrase AFTER truncation is read as material the claim dropped\n/' "${s}"

if grep -q -F '			continue // a phrase of pure structure asserts nothing, so dropping it drops nothing' "${s}"; then
    echo "gfpp-d-refuse-the-frame-preserving-sentence: the empty-phrase skip survived — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F '			return true // MUTANT: an empty phrase AFTER truncation is read as material the claim dropped' "${s}"; then
    echo "gfpp-d-refuse-the-frame-preserving-sentence: the refusal is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gfpp-d-refuse-the-frame-preserving-sentence: the retained-token bound was removed as well. It" >&2
    echo "        must SURVIVE — it is what truncates the phrase, and without it the mutation means" >&2
    echo "        something else entirely." >&2
    exit 1
fi
if ! grep -q -F '		dropped := true' "${s}"; then
    echo "gfpp-d-refuse-the-frame-preserving-sentence: the survival test was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-d-refuse-the-frame-preserving-sentence: the condition-(6) guard was removed as well." >&2
    exit 1
fi
