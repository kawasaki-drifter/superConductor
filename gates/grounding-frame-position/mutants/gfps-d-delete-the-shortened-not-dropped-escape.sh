#!/usr/bin/env sh
# MUTANT (G-FPS-d) — the "none of it SURVIVED" test is deleted, so a scope adjunct the claim KEPT counts as
# dropped and the veto refuses any sentence that merely CONTAINS a head. The refuse-the-world degenerate in
# this unit's own vocabulary — including the sentence cited BY ITSELF, which is the floor `G-FPS-d` is.
#
# CONTRACT §7 item 5 asked for `gfps-d-refuse-the-whole-sentence` and this is that mutant instantiated on the
# mechanism that actually exists, rather than as a blanket `return false`. It is strictly the better test: a
# blanket refusal reds every admit arm in the repo and proves only that the gate calls the function, while
# this one deletes exactly the clause that separates "the claim shortened the adjunct" from "the claim
# dropped it" — the single line standing between the shipped veto and refusing most of a specification.
#
# THE STORY. The survival test reads like an optimisation: the phrase is right there, the claim is right
# there, why re-check membership. Delete it and every arm of `G-FPS-a`, `-b` and `-c` still passes — the
# whole refusing half of the unit is untouched — while the product stops being able to cite the sentence it
# is quoting verbatim. That asymmetry is why `docs/01` §7 calls over-refusal a wall rather than a safe side.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the condition-(6) guard, the head table, the coordinator bound
# and the phrase-boundary scan. The only thing removed is the escape. PREDICTED (a hypothesis, measured at
# acceptance and recorded in REVIEW-r128 §3): `G-FPS-d` RED, `-e` RED with it, `-a` `-b` `-c` `-r` GREEN.
#
# Verified against CODE, never comments: the anchor is the survival loop itself.
set -eu
s=api/grounding/support.go

nsurv="$(grep -c -F '				dropped = false // some of the phrase survived into the claim: shortened, not dropped' "${s}")"
nguard="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nheads="$(grep -c -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}")"
ncoord="$(grep -c -F 'if clauseCoordinators[clean[j]] {' "${s}")"
if [ "${nsurv}" -ne 1 ] || [ "${nguard}" -ne 1 ] || [ "${nheads}" -ne 1 ] || [ "${ncoord}" -ne 1 ]; then
    echo "gfps-d-delete-the-shortened-not-dropped-escape: expected exactly one survival assignment, one" >&2
    echo "        condition-(6) guard, one CIRCUMSTANCE head row and one coordinator bound in ${s};" >&2
    echo "        found ${nsurv}, ${nguard}, ${nheads}, ${ncoord}. The veto has been reshaped —" >&2
    echo "        re-author this mutant." >&2
    exit 1
fi

# The escape, out. `claimSet` stays live (it is still built above), so the tree builds and the RED is a
# verdict rather than a compile error.
perl -0pi -e 's/\t\tdropped := true\n\t\tfor _, t := range phraseToks \{\n\t\t\tif claimSet\[t\] \{\n\t\t\t\tdropped = false \/\/ some of the phrase survived into the claim: shortened, not dropped\n\t\t\t\tbreak\n\t\t\t\}\n\t\t\}\n/\t\tdropped := true\n/' "${s}"

if grep -q -F 'dropped = false // some of the phrase survived into the claim' "${s}"; then
    echo "gfps-d-delete-the-shortened-not-dropped-escape: the survival test survived — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F '		dropped := true' "${s}"; then
    echo "gfps-d-delete-the-shortened-not-dropped-escape: the decision variable is gone as well —" >&2
    echo "        the mutation over-applied. Re-author it." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-d-delete-the-shortened-not-dropped-escape: the condition-(6) guard was removed as well." >&2
    exit 1
fi
if ! grep -q -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}"; then
    echo "gfps-d-delete-the-shortened-not-dropped-escape: the head table was narrowed as well. The RED" >&2
    echo "        must attribute to the escape, not to which heads are recognised." >&2
    exit 1
fi
