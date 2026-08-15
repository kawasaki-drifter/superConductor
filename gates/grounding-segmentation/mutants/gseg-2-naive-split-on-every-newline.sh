#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 2 — THE NAIVE DEGENERATE: SPLIT ON EVERY \n). `splitLines` stops asking whether
# a following line LOOKS like a new fact (list marker, or a capital/digit start not preceded by a dangling
# bare number) and treats every `\n` as a hard fact boundary, full stop.
#
# THE STORY. A future editor closes some fresh false ADMIT under time pressure and reaches for the cheapest
# lever that buys `-a`/`-e`: "just split on `\n` too", the same shape `24GROUND-P15` cost a round over
# (a fix keyed to the cheapest working lever instead of the property).
#
# MEASURED, NOT PREDICTED (CONTRACT §5 item 2's own standing instruction — the finding's own §5
# self-correction is precisely a hand-traced prediction the run later refused). Run against the shipped fix
# (tree pinned to 8681be06, `git diff` non-empty, builds):
#
#   -a green (every cross-line recombination now refused, the newline alone buys it) · -b green (per-line
#   admits are unaffected — the mutation still finds each line, it just finds MORE lines) · -c green (the
#   hedge and the flat line are now on two of these finer "facts" too, so the converse still holds — this is
#   NOT what CONTRACT §5 item 2 hedged; measured, not the "possibly -c still RED" guess) · -d RED (the
#   word-wrapped sentence splits at its own soft wrap into two fragments, and neither fragment alone carries
#   every content token wrapFull() asserts) · -e green (unaffected, no newline in the punctuated rendering).
#
# -d IS THE ARM THIS MUTANT EXISTS TO CATCH — the exact "split on every newline" degenerate CONTRACT §3
# names as the counterweight to -a, reproduced here as a real defect rather than argued about.
#
# Verified against CODE, never comments: the anchor is splitLines' own conditional-guard loop.
set -eu
s=api/grounding/support.go

nguard="$(grep -c -F '		if startsNewFact(line) && !endsMidValue(cur) {' "${s}" || true)"
if [ "${nguard}" -ne 1 ]; then
    echo "gseg-2-naive-split-on-every-newline: expected exactly one splitLines guard condition in" >&2
    echo "        ${s}; found ${nguard}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tcur := stripListMarker\(rawLines\[0\]\)\n\tfor _, line := range rawLines\[1:\] \{\n\t\tif startsNewFact\(line\) && !endsMidValue\(cur\) \{\n\t\t\tout = append\(out, strings\.TrimSpace\(cur\)\)\n\t\t\tcur = stripListMarker\(line\)\n\t\t\} else \{\n\t\t\tcur = cur \+ "\\n" \+ line\n\t\t\}\n\t\}\n\tout = append\(out, strings\.TrimSpace\(cur\)\)\n/\tfor _, line := range rawLines {\n\t\tout = append(out, strings.TrimSpace(stripListMarker(line)))\n\t}\n/' "${s}"

if grep -q -F '		if startsNewFact(line) && !endsMidValue(cur) {' "${s}"; then
    echo "gseg-2-naive-split-on-every-newline: the conditional guard survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	for _, line := range rawLines {' "${s}"; then
    echo "gseg-2-naive-split-on-every-newline: the unconditional split loop is not present — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F 'func startsNewFact(line string) bool {' "${s}"; then
    echo "gseg-2-naive-split-on-every-newline: startsNewFact itself was removed as well. It must SURVIVE" >&2
    echo "        unused — the RED must attribute to splitLines no longer CALLING it, not to a compile" >&2
    echo "        error." >&2
    exit 1
fi
if ! grep -q -F 'func endsMidValue(prev string) bool {' "${s}"; then
    echo "gseg-2-naive-split-on-every-newline: endsMidValue itself was removed as well. It must SURVIVE" >&2
    echo "        unused, same reason." >&2
    exit 1
fi
