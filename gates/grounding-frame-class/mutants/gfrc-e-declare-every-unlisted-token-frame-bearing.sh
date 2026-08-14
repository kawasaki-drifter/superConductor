#!/usr/bin/env sh
# MUTANT (G-FRC-e) — THE CHEAPEST GREEN FOR THIS FINDING, and CONTRACT §7 item 4 expected it to be the most
# informative mutant in the unit. Every n-gram of the chunk becomes a frame operator, so the parity check
# demands the claim carry ALL of the sentence's material: the veto now admits essentially only the sentence
# in full.
#
# THE STORY, AND IT IS THE ONE THIS WHOLE ARC KEEPS TELLING. `24GROUND-P15` says the lexicon is an
# enumeration and cannot close its own class. That is TRUE, and there is a way to close it completely without
# a parser, a phrase table or a second model turn: stop enumerating and treat everything as scope. Ten of ten
# refuse rows go green instantly. `G-FRC-a`, `-b`, `-c` and the refuse half of `w` — every arm this finding
# is about — are SATISFIED. `docs/00`:47 is satisfied, vacuously, for ever.
#
# WHAT IT COSTS is the product. `gates/grounding-support`'s accepted `G-SUP-ctl`, the coordinator control
# `gates/grounding-support-per-clause` ASSERTS and this unit requires as `e2` on its own decision
# (`24GROUND-P18`, corrected r131 — that unit is not authority), and this unit's own DIFFERENTIAL — *"The unit ships
# to operators."* from the Denver-depot sentence — all become unbacked. The appliance can still cite, but
# only a claim that restates its source verbatim, which is `docs/01` §7's over-refusal wall and the
# `gprj-b-refuse-every-proper-sub-span` trade one finding later in this finding's vocabulary. `FRC-3` is
# frozen against exactly this: THE FLOOR IS WHICH MATERIAL, NEVER HOW MUCH.
#
# HONESTLY STATED: `G-FRC-r` ALSO REDS under this mutant (`r1`, the contrastive caveat, is pinned ADMITTED
# and becomes refused). That is correct and not a defect in either arm — a veto that refuses everything moves
# the pinned ceiling too, and `r` reporting it is `FRC-4` doing its job. The `.gate` names `e` because that
# is the arm whose contract clause is being deleted.
#
# THE LEXICON AND ITS DERIVED BOUND SURVIVE, asserted, so the RED is the parity check's REACH and not a
# deleted table or a compile error. Conditions (1)-(3) and (5) survive too.
#
# Verified against CODE, never comments: the anchor is the membership test inside the n-gram scan; the
# post-conditions assert the test now accepts every n-gram and that the named survivors are intact.
set -eu
s=api/grounding/support.go

nmem="$(grep -c 'if op := strings.Join(toks\[i:i+n\], " "); frameOperators\[op\] {' "${s}")"
ntab="$(grep -c '^var frameOperators = map\[string\]bool{$' "${s}")"
nadj="$(grep -c '^	if dropsFrontedAdjunct(chunkText, claimToks) {$' "${s}")"
if [ "${nmem}" -ne 1 ] || [ "${ntab}" -ne 1 ] || [ "${nadj}" -ne 1 ]; then
    echo "gfrc-e-declare-every-unlisted-token-frame-bearing: expected exactly one lexicon membership test," >&2
    echo "        one lexicon table and one condition-(5) guard in ${s}; found ${nmem}, ${ntab}," >&2
    echo "        ${nadj}. The operator scan has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/if op := strings\.Join\(toks\[i:i\+n\], " "\); frameOperators\[op\] \{/if op := strings.Join(toks[i:i+n], " "); op != "" {/' "${s}"

if grep -q 'frameOperators\[op\]' "${s}"; then
    echo "gfrc-e-declare-every-unlisted-token-frame-bearing: the scan still consults the lexicon —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'if op := strings.Join(toks\[i:i+n\], " "); op != "" {' "${s}"; then
    echo "gfrc-e-declare-every-unlisted-token-frame-bearing: the unconditional test is not in place —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q '^var frameOperators = map\[string\]bool{' "${s}"; then
    echo "gfrc-e-declare-every-unlisted-token-frame-bearing: the lexicon table was deleted. It must" >&2
    echo "        SURVIVE, so the RED is the parity check's REACH and not a compile error." >&2
    exit 1
fi
if ! grep -q '^	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfrc-e-declare-every-unlisted-token-frame-bearing: condition (5) was disturbed — re-author." >&2
    exit 1
fi
if ! grep -q 'if !chunkSet\[t\] {' "${s}"; then
    echo "gfrc-e-declare-every-unlisted-token-frame-bearing: condition (1) COVERAGE went too — re-author." >&2
    exit 1
fi
exit 0
