#!/usr/bin/env sh
# MUTANT (G-FPP-a, and -b with it) — the adjunct phrase is bounded by MARKS ALONE again, so an adjunct with
# no mark after it runs to the end of the sentence and swallows the main clause. `24GROUND-P17` restored
# exactly: the claim IS the main clause, so the main clause's tokens survive by definition, the "none of it
# survived" test reads the whole sentence as SHORTENED rather than the adjunct as DROPPED, and the row is
# ADMITTED — served `class=measured` and cited, which is how the prover found it.
#
# THE STORY, AND IT IS THE ORDINARY ONE. Bounding a phrase by punctuation and coordinators reads like the
# complete list of things that end a phrase: a comma, a semicolon, a colon, an `and`. What is missing is not
# a mark at all — it is the observation that the material the CLAIM KEPT is itself a boundary, because a
# scope adjunct is precisely the run of material the claim did not keep. Delete that one test and the rule
# still looks finished; every arm about the punctuated site stays green; and the verdict goes back to turning
# on whether the corpus author happened to type a comma.
#
# WHY THIS IS THE UNIT'S SPINE. `G-FPP-a`'s twelve rows are six pairs differing in ONE BYTE, and this
# mutation moves exactly the unpunctuated half of every pair — which is both the census failure AND the
# `assertPairsAgree` failure, from one deletion. `G-FPP-b` is the same defect on the SHIPPED corpus sentence.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the claim-material bound and not to
# "the veto stopped working": the condition-(6) guard, the condition-(5) guard, the head table, the
# coordinator bound, the empty-phrase skip and the "none of it survived" survival test.
#
# PREDICTED (a hypothesis, measured at acceptance and recorded in REVIEW-r129): `G-FPP-a` and `-b` RED;
# `-c`, `-d`, `-e` and `-r` GREEN.
#
# Verified against CODE, never comments: the anchor is the break statement itself.
set -eu
s=api/grounding/support.go

nbound="$(grep -c -F '				if claimSet[clean[j]] {' "${s}")"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
ncoord="$(grep -c -F '			if clauseCoordinators[clean[j]] {' "${s}")"
nempty="$(grep -c -F '		if len(phraseToks) == 0 {' "${s}")"
nsurv="$(grep -c -F '		dropped := true' "${s}")"
if [ "${nbound}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nfronted}" -ne 1 ] || [ "${ncoord}" -ne 1 ] \
   || [ "${nempty}" -ne 1 ] || [ "${nsurv}" -ne 1 ]; then
    echo "gfpp-a-restore-the-comma-dependence: expected exactly one retained-token bound, one" >&2
    echo "        condition-(6) guard, one condition-(5) guard, one coordinator bound, one empty-phrase" >&2
    echo "        skip and one survival test in ${s}; found ${nbound}, ${nscope}, ${nfronted}," >&2
    echo "        ${ncoord}, ${nempty}, ${nsurv}. The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# The bound, out. Everything else stands.
perl -0pi -e 's/\t\t\t\tif claimSet\[clean\[j\]\] \{\n\t\t\t\t\tbreak \/\/ the claim kept this token, so the material it DROPPED ended before it \(24GROUND-P17\)\n\t\t\t\t\}\n//' "${s}"

if grep -q -F '				if claimSet[clean[j]] {' "${s}"; then
    echo "gfpp-a-restore-the-comma-dependence: the retained-token bound survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-a-restore-the-comma-dependence: the condition-(6) guard was removed as well. It must" >&2
    echo "        SURVIVE, so the RED attributes to the BOUND and not to the condition being gone." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfpp-a-restore-the-comma-dependence: the condition-(5) guard was removed as well (that is" >&2
    echo "        gfpp-r-delete-the-fronted-comma-rule, a different arm)." >&2
    exit 1
fi
if ! grep -q -F '			if clauseCoordinators[clean[j]] {' "${s}"; then
    echo "gfpp-a-restore-the-comma-dependence: the coordinator bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '		if len(phraseToks) == 0 {' "${s}"; then
    echo "gfpp-a-restore-the-comma-dependence: the empty-phrase skip was removed as well (that is" >&2
    echo "        gfpp-d-refuse-the-frame-preserving-sentence)." >&2
    exit 1
fi
if ! grep -q -F '		dropped := true' "${s}"; then
    echo "gfpp-a-restore-the-comma-dependence: the survival test was removed as well." >&2
    exit 1
fi
