#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 1 — THE SHIPPED DEFECT, REPRODUCED). `factBacksClaim` stops splitting either
# side on the line axis at all and falls straight back to the pre-fix call: one `sentenceBacksClaim` over
# the whole sentence and the whole claim, pooled. This is 24GROUND-P23 itself, reintroduced by deleting the
# fix rather than by never having written it — the floor every other prediction in this file is measured
# against.
#
# THE STORY. A future editor "simplifies" `factBacksClaim` back to its pre-24GROUND-P23 shape — the
# line-splitting loop looks like unnecessary machinery once nobody remembers why it is there, and collapsing
# it to a single delegating call still compiles, still type-checks, and still reads as "does the sentence
# back the claim".
#
# PREDICTED (CONTRACT §5 item 1, to be MEASURED, not assumed, same as every other mutant here):
#   -a RED (cross-line recombination admitted again) · -c RED (hedge pooled across the line it does not
#   belong to, again) · -b/-d/-e unaffected (no newline in their own per-line/self-cite/punctuated
#   fixtures' relevant calls once each side collapses back to one unit).
#
# Verified against CODE, never comments: the anchor is factBacksClaim's own body.
set -eu
s=api/grounding/support.go

nbody="$(grep -c -F '	for _, claimFact := range claimFacts {' "${s}" || true)"
if [ "${nbody}" -ne 1 ]; then
    echo "gseg-1-shipped-defect-reproduced: expected exactly one factBacksClaim loop body in" >&2
    echo "        ${s}; found ${nbody}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/func factBacksClaim\(sentence, claim string\) bool \{\n\tchunkFacts := splitLines\(sentence\)\n\tclaimFacts := splitLines\(claim\)\n\tfor _, claimFact := range claimFacts \{\n\t\tbacked := false\n\t\tfor _, chunkFact := range chunkFacts \{\n\t\t\tif sentenceBacksClaim\(chunkFact, claimFact\) \{\n\t\t\t\tbacked = true\n\t\t\t\tbreak\n\t\t\t\}\n\t\t\}\n\t\tif !backed \{\n\t\t\treturn false\n\t\t\}\n\t\}\n\treturn true\n\}/func factBacksClaim(sentence, claim string) bool {\n\treturn sentenceBacksClaim(sentence, claim)\n}/' "${s}"

if grep -q -F '	for _, claimFact := range claimFacts {' "${s}"; then
    echo "gseg-1-shipped-defect-reproduced: the per-line loop survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F '	return sentenceBacksClaim(sentence, claim)' "${s}"; then
    echo "gseg-1-shipped-defect-reproduced: the direct pooled delegation is not present — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F 'func splitLines(s string) []string {' "${s}"; then
    echo "gseg-1-shipped-defect-reproduced: splitLines itself was removed as well. It must SURVIVE unused —" >&2
    echo "        the RED must attribute to factBacksClaim no longer CALLING it, not to a compile error." >&2
    exit 1
fi
