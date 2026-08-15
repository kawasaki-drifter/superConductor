#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 2 — THE LEVELLING-UP DEGENERATE). Condition (2) stops comparing the counts and
# instead refuses outright whenever EITHER side carries more than one negation marker — "too much negation
# anywhere is suspicious", the over-correction a fix under pressure to close `24GROUND-P22` is likeliest to
# reach for, on a negatively-written specification corpus where two-marker clauses are common.
#
# ⚠️ MEASURED, NOT PREDICTED, AND IT CONTRADICTS CONTRACT §5 ITEM 2's OWN HYPOTHESIS — recorded here rather
# than silently fixed, because the discrimination is the point (CONTRACT §5's own standing instruction).
# §5 item 2 predicted "-b RED with -a and -c GREEN". Run against the shipped fix (tree pinned to
# `3ade7b84d`, `git diff` non-empty, builds):
#
#   -a RED (bearing/valve/latch at markers=1, pump at markers=2 — every family's FLOOR member) · -b RED
#   (every member with 2+ markers on either side) · -c green · -d green.
#
# WHY -a REDS TOO. At exactly one marker the mutated condition never fires (neither side exceeds one), so
# the verdict falls through to conditions (1) and (3) alone — and those two are blind to polarity by
# construction (docs/00's own architecture: coverage and adjacency read content tokens, and a negation
# marker is dropped from content by contentTokens because it is an operator, not content). A 1-marker chunk
# and its flat contradiction share every content token and every bigram once the marker is stripped, so with
# condition (2) not firing, claimN is admitted at the FLOOR of every family — the shortest possible witness of
# the finding this whole unit exists to gate. This is a real discrimination `G-NCT-a` was written to catch and
# a hand-reasoned prediction missed it; that is the whole reason CONTRACT §5 requires a run and not a read.
#
# Verified against CODE, never comments: the anchor is condition (2)'s own executable line.
set -eu
s=api/grounding/support.go

npol="$(grep -c -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}" || true)"
if [ "${npol}" -ne 1 ]; then
    echo "gnct-2-levelling-up-degenerate: expected exactly one condition-(2) count-equality guard in" >&2
    echo "        ${s}; found ${npol}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tif negationCount\(claim\) != negationCount\(chunkText\) \{\n\t\treturn false\n\t\}/\tif negationCount(claim) > 1 || negationCount(chunkText) > 1 {\n\t\treturn false\n\t}/' "${s}"

if grep -q -F '	if negationCount(claim) != negationCount(chunkText) {' "${s}"; then
    echo "gnct-2-levelling-up-degenerate: the count-equality guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	if negationCount(claim) > 1 || negationCount(chunkText) > 1 {' "${s}"; then
    echo "gnct-2-levelling-up-degenerate: the refuse-anything-over-one replacement is not present —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func negationCount(s string) int {' "${s}"; then
    echo "gnct-2-levelling-up-degenerate: negationCount itself was removed as well. It must SURVIVE." >&2
    exit 1
fi
