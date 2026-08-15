#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 3 — THE POLARITY TEST IS DELETED OUTRIGHT). Condition (2) is removed from
# `sentenceBacksClaim` entirely. Coverage, order and frame are left standing; only the polarity check is
# gone, so a claim sharing every token and bigram with the chunk is admitted whatever its negation count.
#
# MEASURED, NOT PREDICTED — CONTRACT §5 item 3 states the -c outcome is "unknown, measure it". Run against
# the shipped fix (tree pinned to `3ade7b84d`, `git diff` non-empty, builds):
#
#   -a RED (all 16 members, every family) · -b green · -c green · -d green.
#
# -c GREEN IS THE PROOF ITEM 3 ASKS FOR: with condition (2) gone, coverage/order/frame do not distinguish
# claimN from claimP on these witnesses — both are admitted together (backsN=true, backsP=true), so
# `backsN && !backsP` never fires and `-c` cannot tell this mutant from a correct veto that admits both.
# `-c` is therefore NOT a second copy of `-a`; a fix that satisfies `-c` alone is not thereby polarity-sound.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: conditions (1) and (3), and `negationCount` itself, left in the
# file uncalled by this site (it is still used by `contentTokens`' negation-marker filter via the shared
# `negationMarkers` map — that is a DIFFERENT symbol and this mutant does not touch it).
#
# Verified against CODE, never comments: the anchor is condition (2)'s own three-line block.
set -eu
s=api/grounding/support.go

npol="$(grep -c -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}" || true)"
ncov="$(grep -c -F 'if !chunkSet[t] {' "${s}" || true)"
nbig="$(grep -c -F 'if !chunkBigrams[bg] {' "${s}" || true)"
if [ "${npol}" -ne 1 ] || [ "${ncov}" -ne 1 ] || [ "${nbig}" -ne 1 ]; then
    echo "gnct-3-polarity-test-deleted: expected exactly one condition-(2) guard, one condition-(1) guard" >&2
    echo "        and one condition-(3) guard in ${s}; found ${npol}, ${ncov}, ${nbig}. Re-author this" >&2
    echo "        mutant." >&2
    exit 1
fi

perl -0pi -e 's/\n\tif negationCount\(claim\) != negationCount\(chunkText\) \{\n\t\treturn false\n\t\}\n//' "${s}"

if grep -q -F 'if negationCount(claim) != negationCount(chunkText) {' "${s}"; then
    echo "gnct-3-polarity-test-deleted: the condition-(2) guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func negationCount(s string) int {' "${s}"; then
    echo "gnct-3-polarity-test-deleted: negationCount itself was deleted as well. It must SURVIVE unused —" >&2
    echo "        the RED must attribute to the missing CALL, not to a compile error." >&2
    exit 1
fi
if ! grep -q -F 'if !chunkSet[t] {' "${s}"; then
    echo "gnct-3-polarity-test-deleted: condition (1) COVERAGE was removed too. It must survive so a RED" >&2
    echo "        cannot be blamed on coverage instead of polarity." >&2
    exit 1
fi
if ! grep -q -F 'if !chunkBigrams[bg] {' "${s}"; then
    echo "gnct-3-polarity-test-deleted: condition (3) ORDER was removed too. It must survive so a RED" >&2
    echo "        cannot be blamed on order instead of polarity." >&2
    exit 1
fi
