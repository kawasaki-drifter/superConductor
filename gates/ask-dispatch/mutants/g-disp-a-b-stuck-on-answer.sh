#!/usr/bin/env sh
# MUTANT (G-DISP-a/b, "stuck-on-answer") — CONTRACT.md §3: "the dispatcher never routes anywhere but
# AssembleAnswer -> G-DISP-a/G-DISP-b red." Disables classifyAskKind's two leave-the-default branches so
# EVERY request, however unambiguous, falls through to envelope.Answer — reproducing today's pre-unit
# behaviour (handleAsk always called streamAnswer) as a REGRESSION rather than the honest starting state.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-a-b-stuck-on-answer: ${f} missing" >&2; exit 1; }

for marker in \
  'if looksLikeCalculation(q) {|if false && looksLikeCalculation(q) { // MUTANT g-disp-a-b-stuck-on-answer: never leaves the default on the calculation arm' \
  'if looksLikeDocumentRequest(q) {|if false && looksLikeDocumentRequest(q) { // MUTANT g-disp-a-b-stuck-on-answer: never leaves the default on the document arm' \
  ; do
    before="${marker%%|*}"
    after="${marker#*|}"
    if [ "$(grep -cF "${before}" "${f}")" != "1" ]; then
        echo "g-disp-a-b-stuck-on-answer: '${before}' not found exactly once in ${f} — ROTTED" >&2
        exit 1
    fi
    BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"
done

grep -qF 'MUTANT g-disp-a-b-stuck-on-answer' "${f}" || { echo "g-disp-a-b-stuck-on-answer: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-disp-a-b-stuck-on-answer' "${f}")" != "2" ]; then
    echo "g-disp-a-b-stuck-on-answer: expected exactly 2 markers, got a different count" >&2
    exit 1
fi
if grep -qF 'if looksLikeCalculation(q) {' "${f}" || grep -qF 'if looksLikeDocumentRequest(q) {' "${f}"; then
    echo "g-disp-a-b-stuck-on-answer: an un-disabled classification branch still stands" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-a-b-stuck-on-answer: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-a-b-stuck-on-answer: applied and compiles"
