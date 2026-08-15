#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 3 — THE SHIPPED DEFECT, REPRODUCED). The scope adjunct's bound asks the
# sentence's side of its membership test with the RAW LOWERCASED FIELD again, while the claim's side stays
# `contentTokens` output. That is `24GROUND-P19` restored exactly: the article `a` inside the adjunct
# lowercases to the same three bytes as the entity label `A` the claim carries, so the article — a token
# `contentTokens` would have DISCARDED — bounds the phrase at the head, the head (`under`, `for`) is itself a
# structural stopword, the residue is content-empty, the empty-phrase skip takes it, and the refusal
# disappears. `Valve A closes under a sustained overpressure condition.` backs `Valve A closes.` and
# `Valve B …` does not.
#
# THE STORY, AND IT IS ORDINARY. The bound is a one-line membership test written against the array the
# function already had in its hand — `clean`, built at the top of the loop for the coordinator test on the
# line above it. Reaching for the same array for the next test is the natural motion. Nothing at the call
# site says the two sides of the comparison were produced by different rules, and on every input but one
# they agree.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION, so a RED attributes to the two tokenisers and not to "the veto
# stopped working": `contentTokenOf` itself, the condition-(5) guard, the condition-(6) guard, the
# coordinator bound, the empty-phrase skip and the "none of it survived" survival test.
#
# PREDICTED — a hypothesis, and CONTRACT §5 mutant 3 says it must be MEASURED at acceptance and never
# predicted, so the measurement is in REVIEW-r137 §3: `G-DET-a`, `-b`, `-c` and `-e` RED, `-d` and `-f`
# GREEN. `-f`'s green under this mutant is the whole of its certification: an arm that fails whenever the
# product is broken is not a vacuity check, it is a fourth copy of the differential.
#
# Verified against CODE, never comments: the anchor is the bound's `if` line itself.
set -eu
s=api/grounding/support.go

nbound="$(grep -c -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}")"
ntok="$(grep -c -F 'func contentTokenOf(raw string) (string, bool) {' "${s}")"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
ncoord="$(grep -c -F '			if clauseCoordinators[clean[j]] {' "${s}")"
nempty="$(grep -c -F '		if len(phraseToks) == 0 {' "${s}")"
nsurv="$(grep -c -F '		dropped := true' "${s}")"
if [ "${nbound}" -ne 1 ] || [ "${ntok}" -ne 1 ] || [ "${nscope}" -ne 1 ] || [ "${nfronted}" -ne 1 ] \
   || [ "${ncoord}" -ne 1 ] || [ "${nempty}" -ne 1 ] || [ "${nsurv}" -ne 1 ]; then
    echo "gdet-a-restore-the-two-tokenisers: expected exactly one same-tokeniser bound, one" >&2
    echo "        contentTokenOf declaration, one condition-(6) guard, one condition-(5) guard, one" >&2
    echo "        coordinator bound, one empty-phrase skip and one survival test in ${s}; found" >&2
    echo "        ${nbound}, ${ntok}, ${nscope}, ${nfronted}, ${ncoord}, ${nempty}, ${nsurv}." >&2
    echo "        The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# The two tokenisers, back. Everything else stands.
perl -0pi -e 's/\t\t\t\tif tok, isContent := contentTokenOf\(fields\[j\]\); isContent && claimSet\[tok\] \{/\t\t\t\tif claimSet[clean[j]] {/' "${s}"

if ! grep -q -F '				if claimSet[clean[j]] {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the raw-field bound is not present — mutation did not apply." >&2
    exit 1
fi
if grep -q -F '				if tok, isContent := contentTokenOf(fields[j]); isContent && claimSet[tok] {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the same-tokeniser bound survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func contentTokenOf(raw string) (string, bool) {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: contentTokenOf was removed as well. It must SURVIVE — the" >&2
    echo "        defect is that the BOUND stopped asking it, not that the rule stopped existing." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the condition-(6) guard was removed as well, so a RED would" >&2
    echo "        attribute to the condition being gone (that is gdet-b-agree-by-admitting-every-member)." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the condition-(5) guard was removed as well." >&2
    exit 1
fi
if ! grep -q -F '			if clauseCoordinators[clean[j]] {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the coordinator bound was removed as well." >&2
    exit 1
fi
if ! grep -q -F '		if len(phraseToks) == 0 {' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the empty-phrase skip was removed as well (that is" >&2
    echo "        gdet-c-refuse-the-truncated-empty-phrase, and it is a different arm)." >&2
    exit 1
fi
if ! grep -q -F '		dropped := true' "${s}"; then
    echo "gdet-a-restore-the-two-tokenisers: the survival test was removed as well." >&2
    exit 1
fi
