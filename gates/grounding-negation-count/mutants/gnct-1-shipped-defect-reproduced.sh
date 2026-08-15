#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 1 — THE SHIPPED DEFECT, REPRODUCED). Condition (2) stops comparing the two
# COUNTS for equality and goes back to comparing their PARITY — `negationParity`'s own bug, `n % 2`, without
# even reverting the rename. A claim can drop an EVEN number of the chunk's negation markers for free and
# the verdict alternates with the parity of a marker count, which is exactly `24GROUND-P22`'s finding.
#
# THE STORY. A future editor "simplifies" condition (2) back toward the shorter comparison — parity instead
# of count feels like the same idea one step cheaper, and nothing in the type signature stops it: both sides
# are still `int`, the mutation is two `%2`s, and it still compiles and still reads as "the two sides agree
# on negation".
#
# MEASURED, NOT PREDICTED (this pass; tree pinned to 3ade7b84d, `git diff` non-empty, builds):
#   -a RED · -b green · -c RED · -d green.
# `-d`'s green under this mutant is the whole of its certification (CONTRACT §5 item 1): the census asks
# nothing of the product, so a defect this loud in the product must not move it.
#
# Verified against CODE, never comments: the anchor is condition (2)'s own executable line.
set -eu
s=api/grounding/support.go

npol="$(grep -c -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}" || true)"
if [ "${npol}" -ne 1 ]; then
    echo "gnct-1-shipped-defect-reproduced: expected exactly one condition-(2) count-equality guard in" >&2
    echo "        ${s}; found ${npol}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tif negationCount\(claim\) != negationCount\(chunkText\) \{/\tif negationCount(claim)%2 != negationCount(chunkText)%2 {/' "${s}"

if grep -q -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}"; then
    echo "gnct-1-shipped-defect-reproduced: the count-equality guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if negationCount(claim)%2 != negationCount(chunkText)%2 {' "${s}"; then
    echo "gnct-1-shipped-defect-reproduced: the parity-comparison replacement is not present — mutation" >&2
    echo "        did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func negationCount(s string) int {' "${s}"; then
    echo "gnct-1-shipped-defect-reproduced: negationCount itself was removed as well. It must SURVIVE — this" >&2
    echo "        mutant changes how condition (2) USES the count, it does not remove the counter." >&2
    exit 1
fi
