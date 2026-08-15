#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 5 — THE FIX IS KEYED TO THE CHUNK ALONE). Condition (2) stops comparing the
# claim's count to the chunk's and instead refuses ANY claim once the CHUNK carries two or more negation
# markers — the claim's own count never enters the decision. "A chunk this negative is too risky to cite
# from" reads as caution, and it is the shape a fix chasing `G-NCT-a`'s multi-marker witnesses without
# re-reading what the arm actually asks (a relation between the two counts, not a property of the chunk
# alone) is likely to land on.
#
# MEASURED, NOT PREDICTED — CONTRACT §5 item 5 predicts "-b RED" alone, offered as a second `-b` witness by
# a different route from mutant 2. Run against the shipped fix (tree pinned to `3ade7b84d`, `git diff`
# non-empty, builds):
#
#   -a RED (bearing/valve/latch at markers=1 — every one-marker family's FLOOR member) · -b RED (every
#   member, every family, with 2 or more markers — the admit floor collapses across the whole two-plus range,
#   not just a sample of it) · -c green · -d green.
#
# WHY -a REDS TOO, THE SAME SHAPE AS MUTANT 2's SURPRISE: at exactly one marker the mutated condition never
# fires (the chunk has fewer than two), so the verdict falls through to conditions (1) and (3) alone, which
# are blind to polarity once the marker is stripped from content — admitting the flat contradiction at the
# shortest witness in every affected family. `pump` (which starts at two markers) has no one-marker member
# and so contributes no `-a` witness here; it is fully caught by `-b` instead, at every one of its members.
#
# Verified against CODE, never comments: the anchor is condition (2)'s own executable line.
set -eu
s=api/grounding/support.go

npol="$(grep -c -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}" || true)"
if [ "${npol}" -ne 1 ]; then
    echo "gnct-5-keyed-to-the-chunk-alone: expected exactly one condition-(2) count-equality guard in" >&2
    echo "        ${s}; found ${npol}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tif negationCount\(claim\) != negationCount\(chunkText\) \{\n\t\treturn false\n\t\}/\tif negationCount(chunkText) >= 2 {\n\t\treturn false\n\t}/' "${s}"

if grep -q -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}"; then
    echo "gnct-5-keyed-to-the-chunk-alone: the count-equality guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if negationCount(chunkText) >= 2 {' "${s}"; then
    echo "gnct-5-keyed-to-the-chunk-alone: the chunk-only replacement is not present — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func negationCount(s string) int {' "${s}"; then
    echo "gnct-5-keyed-to-the-chunk-alone: negationCount itself was removed as well. It must SURVIVE." >&2
    exit 1
fi
