#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 5 — THE PUNCTUATED-CONTROL PATH REGRESSES). `splitSentences` stops resetting
# its builder after emitting each sentence, so every sentence after the first is the ACCUMULATION of every
# byte seen so far, not just the bytes since the last terminator — the whole chunk's text, prefix by prefix.
#
# THE STORY. A rewrite of splitSentences (a different loop shape, a different accumulator, a refactor for
# clarity) drops the reset as a side effect having nothing to do with 24GROUND-P23's own line axis — exactly
# the collateral CONTRACT §5 item 5 names as "not expected of any sane fix", caught here for free because -e
# exists at all.
#
# MEASURED, NOT PREDICTED. Run against the shipped fix (tree pinned to 8681be06, `git diff` non-empty,
# builds):
#
#   -a/-b/-c/-d green, unaffected (none of their fixtures contain a sentence terminator, so splitSentences'
#   loop never re-enters the mutated branch for them — the newline axis and the terminator axis are
#   orthogonal, which is the point of -e existing separately) · -e RED, all four families: the punctuated
#   two-fact chunk now yields a SECOND "sentence" that is the whole chunk concatenated (the un-reset builder
#   keeps growing), and factBacksClaim sees that second unit as ONE line-less fact — pooling both facts'
#   content tokens, negation counts, and adjacent bigrams together, which readmits the cross-line
#   recombination through the punctuated rendering the property is supposed to already refuse for free.
#
# Verified against CODE, never comments: the anchor is the one `b.Reset()` call in the file.
set -eu
s=api/grounding/support.go

nreset="$(grep -c -F '				b.Reset()' "${s}" || true)"
if [ "${nreset}" -ne 1 ]; then
    echo "gseg-5-punctuated-control-regresses: expected exactly one splitSentences builder reset in" >&2
    echo "        ${s}; found ${nreset}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\t\t\tb\.Reset\(\)\n\t\t\t\}\n/\t\t\t}\n/' "${s}"

if grep -q -F '				b.Reset()' "${s}"; then
    echo "gseg-5-punctuated-control-regresses: the builder reset survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func splitSentences(s string) []string {' "${s}"; then
    echo "gseg-5-punctuated-control-regresses: splitSentences itself was removed. It must SURVIVE with only" >&2
    echo "        the reset call missing." >&2
    exit 1
fi
