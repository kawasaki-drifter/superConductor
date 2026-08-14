#!/usr/bin/env sh
# MUTANT (G-FPS-a) — the scope-adjunct scan stops at the FIRST head it finds instead of testing EVERY
# occurrence, so a sentence whose first head belongs to a phrase the claim KEPT is admitted without the
# second head — the dropped one — ever being reached. `24GROUND-P16` restored for the rows that carry two.
#
# THE STORY, AND IT IS THE ORDINARY ONE. A loop that computes `dropped` per candidate and returns at the end
# of the first iteration reads like the obvious shape: find the adjunct, decide, return. Nothing in the
# function's name or signature says the sentence may carry more than one. The row that breaks is
# *"The pump delivers 300 litres per minute under sustained thermal load."*, whose FIRST head is the `per` of
# the RATE (*"per minute"*, which the claim keeps, so it is shortened and not dropped) and whose SECOND is the
# `under` of the finding. A first-match rule reports "not dropped" and returns.
#
# WHY THIS IS THE ARM'S OWN MUTANT AND NOT A GENERIC ONE. `G-FPS-a` is the POSITION differential: the same
# adjunct in both sites must reach the same verdict. This defect reintroduces exactly that asymmetry and by
# exactly the mechanism the site-independent rule was written to avoid — the fronted row (`a1F`) still
# refuses, because there the dropped phrase IS the first head; the trailing row (`a1T`) admits, because in
# the trailing site the rate `per` comes first. Same adjunct, same claim, verdict moves with the site.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the every-occurrence property and not to
# "the veto stopped working": the condition-(6) guard itself, the head table, the coordinator bound, the
# "none of it survived" test, and conditions (1)-(5). PREDICTED (a hypothesis, measured at acceptance and
# recorded in REVIEW-r128): `G-FPS-a` RED; `-b` GREEN (its shipped row carries ONE head, so first-match and
# every-occurrence agree on it) — which is why `-b` has a mutant of its own.
#
# Verified against CODE, never comments: the anchor is the decision statement inside the head loop.
set -eu
s=api/grounding/support.go

nloop="$(grep -c -F '		if dropped {' "${s}")"
nguard="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nheads="$(grep -c -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}")"
ncoord="$(grep -c -F 'if clauseCoordinators[clean[j]] {' "${s}")"
nsurv="$(grep -c -F '		dropped := true' "${s}")"
if [ "${nloop}" -ne 1 ] || [ "${nguard}" -ne 1 ] || [ "${nheads}" -ne 1 ] || [ "${ncoord}" -ne 1 ] || [ "${nsurv}" -ne 1 ]; then
    echo "gfps-a-decide-on-the-first-head-only: expected exactly one head-loop decision, one condition-(6)" >&2
    echo "        guard, one CIRCUMSTANCE head row, one coordinator bound and one survival test in" >&2
    echo "        ${s}; found ${nloop}, ${nguard}, ${nheads}, ${ncoord}, ${nsurv}. The veto has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi

# Return the first candidate's verdict instead of continuing to the next head.
perl -0pi -e 's/\t\tif dropped \{\n\t\t\treturn true\n\t\t\}\n/\t\treturn dropped\n/' "${s}"

if grep -q -F '		if dropped {' "${s}"; then
    echo "gfps-a-decide-on-the-first-head-only: the head-loop decision survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '		return dropped' "${s}"; then
    echo "gfps-a-decide-on-the-first-head-only: the first-match return is absent — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-a-decide-on-the-first-head-only: the condition-(6) guard was removed as well. It must" >&2
    echo "        SURVIVE, so the RED attributes to the every-occurrence property and not to the" >&2
    echo "        condition being gone (that is gfps-b's mutation, one arm over)." >&2
    exit 1
fi
if ! grep -q -F '"under": true, "given": true, "absent": true, "notwithstanding": true,' "${s}"; then
    echo "gfps-a-decide-on-the-first-head-only: the CIRCUMSTANCE head row was removed as well." >&2
    exit 1
fi
if ! grep -q -F 'if clauseCoordinators[clean[j]] {' "${s}"; then
    echo "gfps-a-decide-on-the-first-head-only: the coordinator bound was removed as well." >&2
    exit 1
fi
