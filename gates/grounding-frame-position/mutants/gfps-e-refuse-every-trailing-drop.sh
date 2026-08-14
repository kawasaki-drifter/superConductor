#!/usr/bin/env sh
# MUTANT (G-FPS-e) — EVERY token heads a scope adjunct, so any span the claim drops from the tail of a clause
# is frame material and is refused. CONTRACT §7 item 3: **the cheapest green for `24GROUND-P16`**, and the
# reason `G-FPS-e` exists at all.
#
# THIS IS THE MOST INFORMATIVE MUTANT IN THE UNIT because it is the fix a reasonable person reaches for
# first. The finding says trailing adjuncts are admitted; refusing trailing drops closes every row of
# `G-FPS-a` and `G-FPS-b` at a stroke, needs no head table, no sense distinction and no judgement — and it
# takes two claims the product SERVES `measured` and cited today with it (`FPS-2`): `verbs_gate.go:240`
# (`gates/verb-cite`) and `:357`/`:375` (`gates/grounding-projection`'s accepted admit floor). **This mutant
# is where that cost lands as a RED instead of as an outage**, which is the whole argument for `-e` being an
# arm rather than a note.
#
# WHY IT IS EXPRESSED AS "EVERY TOKEN IS A HEAD" RATHER THAN AS A NEW POSITIONAL RULE. It has to be the same
# rule the product ships, with one thing taken away — otherwise the RED attributes to a mutant-shaped
# artefact rather than to a defect someone could ship. Widening a recognition table to "everything" is an
# ordinary over-correction; it is `gfrc-e-declare-every-unlisted-token-frame-bearing` one axis on.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the guard, the phrase-boundary scan, the coordinator bound and
# the "none of it survived" escape — the last of these is why `G-FPS-d` is PREDICTED GREEN under this mutant
# even though CONTRACT §7 guessed "`d` likely too": a sentence cited by itself keeps every phrase, so the
# escape fires on every candidate and the floor holds. **That prediction is a hypothesis; the measurement is
# in REVIEW-r128 §3.** `G-FPS-r` is predicted RED with `-e` (`r5`/`r6` are pinned ADMITTED trailing drops).
#
# Verified against CODE, never comments: the anchor is the head-matching function's body.
set -eu
s=api/grounding/support.go

nfn="$(grep -c -F 'func scopeAdjunctHeadLen(clean []string, i int) int {' "${s}")"
nloop="$(grep -c -F '	for n := maxScopeAdjunctHeadWords; n >= 1; n-- {' "${s}")"
nsurv="$(grep -c -F '				dropped = false // some of the phrase survived into the claim: shortened, not dropped' "${s}")"
ncoord="$(grep -c -F 'if clauseCoordinators[clean[j]] {' "${s}")"
nguard="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
if [ "${nfn}" -ne 1 ] || [ "${nloop}" -ne 1 ] || [ "${nsurv}" -ne 1 ] || [ "${ncoord}" -ne 1 ] || [ "${nguard}" -ne 1 ]; then
    echo "gfps-e-refuse-every-trailing-drop: expected exactly one scopeAdjunctHeadLen definition, one" >&2
    echo "        longest-match loop, one survival test, one coordinator bound and one condition-(6)" >&2
    echo "        guard in ${s}; found ${nfn}, ${nloop}, ${nsurv}, ${ncoord}, ${nguard}. The veto has" >&2
    echo "        been reshaped — re-author this mutant." >&2
    exit 1
fi

# Every position heads a one-token adjunct. The table and its derived bound stay in the file (unused), so
# the RED is behavioural.
perl -0pi -e 's/\tfor n := maxScopeAdjunctHeadWords; n >= 1; n-- \{\n\t\tif i\+n > len\(clean\) \{\n\t\t\tcontinue\n\t\t\}\n\t\tif scopeAdjunctHeads\[strings\.Join\(clean\[i:i\+n\], " "\)\] \{\n\t\t\treturn n\n\t\t\}\n\t\}\n\treturn 0\n/\treturn 1\n/' "${s}"

if grep -q -F '	for n := maxScopeAdjunctHeadWords; n >= 1; n-- {' "${s}"; then
    echo "gfps-e-refuse-every-trailing-drop: the longest-match loop survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func scopeAdjunctHeadLen(clean []string, i int) int {' "${s}"; then
    echo "gfps-e-refuse-every-trailing-drop: the head-matching function was deleted rather than" >&2
    echo "        widened — a RED would then be a compile error, not a verdict." >&2
    exit 1
fi
if ! grep -q -F 'dropped = false // some of the phrase survived into the claim' "${s}"; then
    echo "gfps-e-refuse-every-trailing-drop: the 'none of it survived' escape was removed as well." >&2
    echo "        It must SURVIVE — otherwise this mutant is gfps-d's and the two arms stop being" >&2
    echo "        distinguishable." >&2
    exit 1
fi
if ! grep -q -F 'if clauseCoordinators[clean[j]] {' "${s}"; then
    echo "gfps-e-refuse-every-trailing-drop: the coordinator bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-e-refuse-every-trailing-drop: the condition-(6) guard was removed as well." >&2
    exit 1
fi
