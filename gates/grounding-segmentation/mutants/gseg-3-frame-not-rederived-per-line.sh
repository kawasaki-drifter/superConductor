#!/usr/bin/env sh
# MUTANT (CONTRACT §5 mutant 3 — THE FRAME/HEDGE SCOPING IS NOT RE-DERIVED PER LINE). `sentenceBacksClaim`
# gains a third parameter, `frameSentence`, and conditions (4)-(6) — the frame lexicon, the fronted-adjunct
# drop and the scope-adjunct drop — read it instead of the (correctly split) `chunkText`. The single call
# site passes the ORIGINAL, unsplit `sentence` for it, so segmentation is genuinely fixed for coverage,
# polarity and order (conditions (1)-(3), still fed the split `chunkFact`), but the frame half keeps pooling
# across the whole multi-line unit exactly as it did before 24GROUND-P23 — two independent repairs to one
# function, and this mutant undoes only the second.
#
# THE STORY. An editor threads the line-split fix through the three content conditions and stops there
# because conditions (4)-(6) "already worked" pre-fix and nothing about them LOOKS wrong in isolation — the
# frame lexicon was never the thing 24GROUND-P23 was about, so it is the naturally-skipped half of a partial
# repair.
#
# MEASURED, NOT PREDICTED (CONTRACT §5 item 3 states the outcome is exactly this, to be run, not assumed).
# Run against the shipped fix (tree pinned to 8681be06, `git diff` non-empty, builds):
#
#   -a green (content/order/polarity are genuinely per-line now, so the cross-line recombination is still
#   refused) · -b green (unaffected) · -c RED (the hedge on line 1 is checked against the WHOLE unsplit
#   chunk again via frameSentence, so it still refuses line 2's flat, unhedged claim — the converse this
#   mutant exists to catch) · -d green (unaffected, the wrap fixture has no hedge to pool) · -e green
#   (unaffected, no newline in the punctuated rendering).
#
# Verified against CODE, never comments: the anchors are the function signature, the one call site, and all
# three frame-condition call sites.
set -eu
s=api/grounding/support.go

nsig="$(grep -c -F 'func sentenceBacksClaim(chunkText, claim string) bool {' "${s}" || true)"
ncall="$(grep -c -F '			if sentenceBacksClaim(chunkFact, claimFact) {' "${s}" || true)"
nfop="$(grep -c -F '	for op := range frameOperatorsIn(chunkText) {' "${s}" || true)"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}" || true)"
nscope="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}" || true)"
if [ "${nsig}" -ne 1 ] || [ "${ncall}" -ne 1 ] || [ "${nfop}" -ne 1 ] || [ "${nfronted}" -ne 1 ] || [ "${nscope}" -ne 1 ]; then
    echo "gseg-3-frame-not-rederived-per-line: expected exactly one each of the signature, the call site" >&2
    echo "        and the three frame-condition call sites in ${s}; found ${nsig}, ${ncall}, ${nfop}," >&2
    echo "        ${nfronted}, ${nscope}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e '
s/func sentenceBacksClaim\(chunkText, claim string\) bool \{/func sentenceBacksClaim(chunkText, claim, frameSentence string) bool {/;
s/\t\t\tif sentenceBacksClaim\(chunkFact, claimFact\) \{/\t\t\tif sentenceBacksClaim(chunkFact, claimFact, sentence) {/;
s/\tfor op := range frameOperatorsIn\(chunkText\) \{/\tfor op := range frameOperatorsIn(frameSentence) {/;
s/\tif dropsFrontedAdjunct\(chunkText, claimToks\) \{/\tif dropsFrontedAdjunct(frameSentence, claimToks) {/;
s/\tif dropsScopeAdjunct\(chunkText, claimToks\) \{/\tif dropsScopeAdjunct(frameSentence, claimToks) {/;
' "${s}"

if grep -q -F 'func sentenceBacksClaim(chunkText, claim string) bool {' "${s}"; then
    echo "gseg-3-frame-not-rederived-per-line: the original two-parameter signature survived — mutation" >&2
    echo "        did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func sentenceBacksClaim(chunkText, claim, frameSentence string) bool {' "${s}"; then
    echo "gseg-3-frame-not-rederived-per-line: the three-parameter signature is not present — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F '			if sentenceBacksClaim(chunkFact, claimFact, sentence) {' "${s}"; then
    echo "gseg-3-frame-not-rederived-per-line: the call site does not pass the unsplit sentence — mutation" >&2
    echo "        did not apply." >&2
    exit 1
fi
if ! grep -q -F '	for op := range frameOperatorsIn(frameSentence) {' "${s}"; then
    echo "gseg-3-frame-not-rederived-per-line: condition (4) still reads chunkText — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(frameSentence, claimToks) {' "${s}"; then
    echo "gseg-3-frame-not-rederived-per-line: condition (5) still reads chunkText — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(frameSentence, claimToks) {' "${s}"; then
    echo "gseg-3-frame-not-rederived-per-line: condition (6) still reads chunkText — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
