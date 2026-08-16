#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 2 — THE NAIVE DEGENERATE: DISCARD endsMidValue ENTIRELY). splitLines' fact
# boundary decision drops the `&& !endsMidValue(cur)` half of its condition: every line that LOOKS like a
# new fact (list marker, or capital/digit start) becomes a boundary regardless of what the previous line
# ends in.
#
# THE STORY. A future editor, fixing 24GROUND-P25 under time pressure, reaches for the cheapest lever
# that buys G-BNV-a: "just always split when the next line looks new" — never noticing this also discards
# the word-wrap protection endsMidValue exists for (support.go:127-130's own comment), the exact shape
# 24GROUND-P15 cost a round over in the sibling gates/grounding-segmentation unit.
#
# PREDICTED (CONTRACT §5 item 2) and MEASURED (this round, direct edit-and-run before this script existed):
# -a GREEN (8/8 — every cross-line recombination now refused, the newline alone buys it) · -b GREEN
# (per-line admits unaffected — every line becomes its own fact) · -c GREEN (unaffected, same posture) ·
# -d RED — the bearing/sensor word-wrap fold splits into two fragments, neither carrying the whole value,
# the exact regression G-BNV-d exists to catch.
#
# Verified against CODE, never comments: the anchor is splitLines' own loop condition.
set -eu
s=api/grounding/support.go

n="$(grep -c -F '		if startsNewFact(line) && !endsMidValue(cur) {' "${s}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "gbnv-2-naive-degenerate-discard-endsmidvalue: expected exactly one splitLines condition in" >&2
    echo "        ${s}; found ${n}. Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PY'
import sys
path = sys.argv[1]
old = "\t\tif startsNewFact(line) && !endsMidValue(cur) {\n"
new = "\t\tif startsNewFact(line) {\n"
with open(path) as f:
    text = f.read()
if text.count(old) != 1:
    sys.exit(f"gbnv-2-naive-degenerate-discard-endsmidvalue: expected exactly one occurrence, found {text.count(old)}")
text = text.replace(old, new, 1)
with open(path, "w") as f:
    f.write(text)
PY

if grep -q -F '		if startsNewFact(line) && !endsMidValue(cur) {' "${s}"; then
    echo "gbnv-2-naive-degenerate-discard-endsmidvalue: the guarded condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func endsMidValue(prev string) bool {' "${s}"; then
    echo "gbnv-2-naive-degenerate-discard-endsmidvalue: endsMidValue itself was removed as well. It must" >&2
    echo "        SURVIVE unused — the RED must attribute to splitLines no longer CALLING it." >&2
    exit 1
fi
