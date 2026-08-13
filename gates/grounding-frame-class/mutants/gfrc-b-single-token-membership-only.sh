#!/usr/bin/env sh
# MUTANT (G-FRC-b) — THE SPINE OF THIS UNIT. The operator scan goes back to testing SINGLE whitespace-
# delimited tokens against the membership set, so a frame operator that is a PHRASE becomes inexpressible
# again — not missing from the list, but unreachable by the design. CONTRACT §7 item 2.
#
# WHY IT IS THE SPINE. Every other mutant here can be answered by putting more words on a list. This one
# cannot: it is the only arm that separates *"the mechanism can express a phrase"* from *"more words are on
# the list"*, which is the distinction `24GROUND-P15` (b) filed and the reason `G-FRC-b` was frozen. A fix
# that greened `a` and `c` by extending the lexicon and left `frameOperatorsIn` single-token would pass every
# other arm in the unit and fail this one.
#
# THE STORY, AND IT IS A PERFORMANCE COMMIT. The n-gram scan runs `maxFrameOperatorWords` lookups per token
# where one would do. Someone profiling the veto over a large corpus caps the loop at 1, sees every test
# still green except one, and concludes the phrases were speculative. The bound is a single character.
#
# `maxFrameOperatorWords` AND THE PHRASE ROWS ARE LEFT IN PLACE and asserted, so the mutation is exactly the
# lost CAPABILITY and not a lexicon edit wearing its clothes. The lexicon still declares `subject to`,
# `as long as` and `in theory`; nothing can reach them.
#
# HONESTLY STATED, AND IT IS THE MOST INTERESTING THING THIS MUTANT MEASURES: only `b3` (*"In theory the
# valve opens at 300 psi."*) actually reds. `b1` and `b2` are comma-fronted, so condition (5) refuses them
# whatever the lexicon can express — the same double cover recorded in `gfrc-a`. The arm reds on ONE of its
# three rows, and that row is the one whose operator sits where syntax cannot see it. `G-FRC-w`, whose served
# witness is `b1`, therefore stays GREEN under this mutant; CONTRACT §7's prediction that `b` reds is correct,
# its implicit assumption that all three rows carry it is not.
#
# Verified against CODE, never comments: the anchor is the n-gram loop's bound; the post-conditions assert
# the bound changed, that the phrase rows and the derived maximum survive, and that condition (5) is intact
# (so the RED attributes to the LOST PHRASE CAPABILITY and not to a second, silent edit).
set -eu
s=api/grounding/support.go

nloop="$(grep -c '^		for n := 1; n <= maxFrameOperatorWords \&\& i+n <= len(toks); n++ {$' "${s}")"
nmax="$(grep -c '^var maxFrameOperatorWords = func() int {$' "${s}")"
nphrase="$(grep -c '"in theory": true' "${s}")"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}")"
if [ "${nloop}" -ne 1 ] || [ "${nmax}" -ne 1 ] || [ "${nphrase}" -ne 1 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-b-single-token-membership-only: expected exactly one n-gram loop, one" >&2
    echo "        maxFrameOperatorWords definition, one 'in theory' entry and one condition-(5) guard in" >&2
    echo "        ${s}; found ${nloop}, ${nmax}, ${nphrase}, ${nadj}. The operator scan has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/^\t\tfor n := 1; n <= maxFrameOperatorWords && i\+n <= len\(toks\); n\+\+ \{$/\t\tfor n := 1; n <= 1 \&\& i+n <= len(toks); n++ {/' "${s}"

if grep -q 'n <= maxFrameOperatorWords' "${s}"; then
    echo "gfrc-b-single-token-membership-only: the scan still consults the derived maximum — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q 'for n := 1; n <= 1 && i+n <= len(toks); n++ {' "${s}"; then
    echo "gfrc-b-single-token-membership-only: the single-token bound is not in place — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q '"subject to": true' "${s}"; then
    echo "gfrc-b-single-token-membership-only: the phrase rows were deleted too. They must SURVIVE, or" >&2
    echo "        this mutant is a lexicon edit and not the lost CAPABILITY." >&2
    exit 1
fi
if ! grep -q '"in theory": true' "${s}"; then
    echo "gfrc-b-single-token-membership-only: the multi-word HEDGE row went too — see above." >&2
    exit 1
fi
if ! grep -q '^var maxFrameOperatorWords = func() int {' "${s}"; then
    echo "gfrc-b-single-token-membership-only: the derived maximum was deleted. It must survive, so the" >&2
    echo "        RED is the scan's reach and not a compile error." >&2
    exit 1
fi
if ! grep -q '^	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-b-single-token-membership-only: condition (5) was disturbed. This mutant must leave the" >&2
    echo "        syntactic half exactly as it is, or the RED cannot attribute to the phrase capability." >&2
    exit 1
fi
exit 0
